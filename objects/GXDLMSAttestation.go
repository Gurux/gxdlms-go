// --------------------------------------------------------------------------
// Gurux Ltd
//
// Copyright (c) Gurux Ltd.
//
// This file is part of Gurux Device Framework.
//
// Commit: $Format:%H$
// Date:   $Format:%cI$
//
// This software is available under either of the following licenses:
//
// 1. GNU General Public License, version 2 only (GPL-2.0-only).
//    See the LICENSE file included with this distribution.
//
// 2. A commercial license granted by Gurux Ltd under a separate written
//    agreement. Use under this option requires a valid commercial license
//    and is governed by the terms of that agreement.
//
// If you have not obtained a commercial license from Gurux Ltd,
// use of this software is governed by GPL-2.0-only.
//
// Commercial licensing: https://www.gurux.fi/
//
// SPDX-License-Identifier: GPL-2.0-only OR LicenseRef-Gurux-Commercial
// --------------------------------------------------------------------------

package objects

import (
	"github.com/Gurux/gxdlms-go/dlmserrors"
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
)

// GXDLMSAttestationCertificate identifies an attestation certificate by its role
// and ASN.1 encoded identity fields. Octets are retained without ASN.1 parsing.
type GXDLMSAttestationCertificate struct {
	// CertificateEntity is zero for root CA, one for qualification CA, two for
	// manufacturer CA, or three for a device certificate.
	CertificateEntity uint8
	// SerialNumber is the ASN.1 encoded certificate serial number.
	SerialNumber []byte
	// Issuer is the ASN.1 encoded issuer name.
	Issuer []byte
	// Subject is the ASN.1 encoded subject name.
	Subject []byte
}

// GXDLMSAttestation exposes device authenticity and qualification evidence.
// Instances require external synchronization when shared between goroutines.
type GXDLMSAttestation struct {
	GXDLMSObject
	// AttestationToken contains CMS SignedData returned by the attestor.
	AttestationToken []byte
	// Certificates identifies certificates available in the attestor.
	Certificates []GXDLMSAttestationCertificate
	// QualificationDeclaration contains the CMS compliance declaration.
	QualificationDeclaration []byte
}

// NewGXDLMSAttestation validates ln and creates an attestation object with sn.
func NewGXDLMSAttestation(ln string, sn int16) (*GXDLMSAttestation, error) {
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSAttestation{GXDLMSObject: GXDLMSObject{objectType: enums.ObjectTypeAttestation, logicalName: ln, ShortName: sn}, AttestationToken: []byte{}, Certificates: []GXDLMSAttestationCertificate{}, QualificationDeclaration: []byte{}}, nil
}

// Base returns the common object metadata.
func (g *GXDLMSAttestation) Base() *GXDLMSObject { return &g.GXDLMSObject }

// GetValues returns the four attribute values in protocol order.
func (g *GXDLMSAttestation) GetValues() []any {
	return []any{g.LogicalName(), g.AttestationToken, g.Certificates, g.QualificationDeclaration}
}

// GetAttributeCount returns the four attributes of class 170.
func (g *GXDLMSAttestation) GetAttributeCount() int { return 4 }

// GetMethodCount returns the token-generation method count.
func (g *GXDLMSAttestation) GetMethodCount() int { return 1 }

// GetMaxSupportedVersion returns the implemented class version.
func (g *GXDLMSAttestation) GetMaxSupportedVersion() int { return 0 }

// GetAttributeIndexToRead selects unread readable attributes, or all attributes.
func (g *GXDLMSAttestation) GetAttributeIndexToRead(all bool) []int { return cosemReadIndices(g, all) }

// GetNames returns localized attribute labels with English fallback.
func (g *GXDLMSAttestation) GetNames() []string {
	return cosemNames(g.Base(), "LogicalNameTxt", "CosemAttestationToken", "CosemCertificates", "CosemQualificationDeclaration")
}

// GetMethodNames returns the localized token-generation label.
func (g *GXDLMSAttestation) GetMethodNames() []string {
	return cosemNames(g.Base(), "CosemGenerateAttestationToken")
}

// GetDataType returns the protocol type or ErrInvalidAttributeIndex.
func (g *GXDLMSAttestation) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1, 2, 4:
		return enums.DataTypeOctetString, nil
	case 3:
		return enums.DataTypeArray, nil
	}
	return enums.DataTypeNone, dlmserrors.ErrInvalidAttributeIndex
}

// GetValue returns scalar octets or the complete encoded certificate array.
func (g *GXDLMSAttestation) GetValue(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		return g.AttestationToken, nil
	case 3:
		e.ByteArray = true
		return cosemEncode(s, enums.DataTypeArray, g.certificateValues())
	case 4:
		return g.QualificationDeclaration, nil
	}
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

func (g *GXDLMSAttestation) certificateValues() types.GXArray {
	values := make(types.GXArray, 0, len(g.Certificates))
	for _, c := range g.Certificates {
		values = append(values, types.GXStructure{types.GXEnum{Value: c.CertificateEntity}, c.SerialNumber, c.Issuer, c.Subject})
	}
	return values
}

func attestationCertificates(value any) ([]GXDLMSAttestationCertificate, error) {
	rows, err := cosemArray(value)
	if err != nil {
		return nil, err
	}
	ret := make([]GXDLMSAttestationCertificate, 0, len(rows))
	for _, row := range rows {
		f, err := cosemStructure(row, 4)
		if err != nil {
			return nil, err
		}
		role, err := cosemUint(f[0], 8)
		if err != nil {
			return nil, err
		}
		serial, err := cosemBytes(f[1])
		if err != nil {
			return nil, err
		}
		issuer, err := cosemBytes(f[2])
		if err != nil {
			return nil, err
		}
		subject, err := cosemBytes(f[3])
		if err != nil {
			return nil, err
		}
		ret = append(ret, GXDLMSAttestationCertificate{CertificateEntity: uint8(role), SerialNumber: serial, Issuer: issuer, Subject: subject})
	}
	return ret, nil
}

// SetValue validates and applies one decoded attribute. Invalid composites leave
// the previous certificate collection intact and set the unmatched-type error.
func (g *GXDLMSAttestation) SetValue(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	var err error
	switch e.Index {
	case 1:
		return cosemSetLogicalName(g.Base(), e)
	case 2:
		var v []byte
		v, err = cosemBytes(e.Value)
		if err == nil {
			g.AttestationToken = v
		}
	case 3:
		var v []GXDLMSAttestationCertificate
		v, err = attestationCertificates(e.Value)
		if err == nil {
			g.Certificates = v
		}
	case 4:
		var v []byte
		v, err = cosemBytes(e.Value)
		if err == nil {
			g.QualificationDeclaration = v
		}
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil
	}
	if err != nil {
		e.Error = enums.ErrorCodeUnmatchedType
	}
	return err
}

// GenerateAttestationToken encodes action 1 with the verifier challenge octets.
// The caller sends the returned frames; this method performs no I/O.
func (g *GXDLMSAttestation) GenerateAttestationToken(client IGXDLMSClient, data []byte) ([][]byte, error) {
	return client.Method(g, 1, data, enums.DataTypeOctetString)
}

// Invoke denies local token generation, which requires an actual attestor.
func (g *GXDLMSAttestation) Invoke(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// Load restores certificate identities and evidence from reference-compatible XML.
func (g *GXDLMSAttestation) Load(r *GXXmlReader) error {
	token, err := cosemReadHex(r, "AttestationToken")
	if err != nil {
		return err
	}
	value, err := r.ReadElementContentAsObject("Certificates", types.GXArray{}, nil, 0)
	if err != nil {
		return err
	}
	certs, err := attestationCertificates(value)
	if err != nil {
		return err
	}
	qualification, err := cosemReadHex(r, "QualificationDeclaration")
	if err != nil {
		return err
	}
	g.AttestationToken = token
	g.Certificates = certs
	g.QualificationDeclaration = qualification
	return nil
}

// Save writes evidence and typed certificate records in reference XML order.
func (g *GXDLMSAttestation) Save(w *GXXmlWriter) error {
	if err := cosemWriteHex(w, "AttestationToken", g.AttestationToken); err != nil {
		return err
	}
	if err := w.WriteElementObject("Certificates", g.certificateValues(), enums.DataTypeArray, enums.DataTypeNone); err != nil {
		return err
	}
	return cosemWriteHex(w, "QualificationDeclaration", g.QualificationDeclaration)
}

// PostLoad completes loading; attestation has no external object references.
func (g *GXDLMSAttestation) PostLoad(r *GXXmlReader) error { return nil }

var _ IGXDLMSBase = (*GXDLMSAttestation)(nil)
