package types

//
// --------------------------------------------------------------------------
//  Gurux Ltd
//
//
//
// Filename:        $HeadURL$
//
// Version:         $Revision$,
//                  $Date$
//                  $Author$
//
// Copyright (c) Gurux Ltd
//
//---------------------------------------------------------------------------
//
//  DESCRIPTION
//
// This file is a part of Gurux Device Framework.
//
// Gurux Device Framework is Open Source software you can redistribute it
// and/or modify it under the terms of the GNU General Public License
// as published by the Free Software Foundation version 2 of the License.
// Gurux Device Framework is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.
// See the GNU General Public License for more details.
//
// More information of Gurux products: https://www.gurux.org
//
// This code is licensed under the GNU General Public License v2.
// Full text may be retrieved at http://www.gnu.org/licenses/gpl-2.0.txt
//---------------------------------------------------------------------------

import (
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"log"
	"math/big"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal/buffer"
	"github.com/Gurux/gxdlms-go/internal/constants"
)

// GXx509Certificate represents a DLMS x509 certificate (RFC 5280).
type GXx509Certificate struct {
	// Loaded x509Certificate as raw data.
	rawData []byte

	// Raw Issuer in ASN1 format.
	issuerRaw []byte

	// Version.
	// Version is read-only because DLMS supports only v3.
	version enums.CertificateVersion

	// Description is extra metadata that is saved to PEM file.
	Description string

	// This extension identifies the public key being certified.
	SubjectKeyIdentifier []byte

	// May be used either as a certificate or CRL extension. It identifies the
	// public key to be used to verify the signature on this certificate or CRL.
	// It enables distinct keys used by the same CA to be distinguished.
	AuthorityKeyIdentifier []byte

	// Authority certification serial number.
	AuthorityCertificationSerialNumber big.Int

	// Indicates if the Subject may act as a CA.
	BasicConstraints bool

	// Indicates that a certificate can be used as an TLS server or client certificate.
	ExtendedKeyUsage enums.ExtendedKeyUsage

	// Signature algorithm.
	SignatureAlgorithm enums.HashAlgorithm

	// Signature Parameters.
	SignatureParameters any

	// Public key.
	PublicKey *ecdsa.PublicKey

	// Public Key algorithm.
	PublicKeyAlgorithm enums.HashAlgorithm

	// Parameters.
	PublicKeyParameters any

	// Signature.
	Signature []byte

	// Subject. Example: "CN=Test, O=Gurux, L=Tampere, C=FI".
	Subject string

	// Subject Alternative Name.
	SubjectAlternativeName string

	// Issuer. Example: "CN=Test O=Gurux, L=Tampere, C=FI".
	Issuer string

	// Authority Cert Issuer. Example: "CN=Test O=Gurux, L=Tampere, C=FI".
	AuthorityCertIssuer string

	// Serial number.
	SerialNumber *big.Int

	// Validity from.
	ValidFrom time.Time

	// Validity to.
	ValidTo time.Time

	// Indicates the purpose for which the certified public key is used.
	KeyUsage enums.KeyUsage
}

// NewGXx509Certificate parses a DER-encoded certificate.
func NewGXx509Certificate(data []byte) (*GXx509Certificate, error) {
	ret := &GXx509Certificate{}
	err := ret.init(data)
	if err != nil {
		return nil, err
	}
	return ret, nil
}

// RawData returns the original certificate bytes.
func (g *GXx509Certificate) RawData() []byte {
	return g.rawData
}

// IssuerRaw returns the issuer field encoded as ASN.1.
func (g *GXx509Certificate) IssuerRaw() []byte {
	return g.issuerRaw
}

// Version returns the certificate version.
// The value is read-only because DLMS supports only v3 certificates.
func (g *GXx509Certificate) Version() enums.CertificateVersion {
	return g.version
}

// Encoded returns the certificate encoded as DER bytes.
func (g *GXx509Certificate) Encoded() ([]byte, error) {
	if g.rawData != nil {
		return g.rawData, nil
	}
	ret, err := HashAlgorithmToString(g.SignatureAlgorithm)
	if err != nil {
		return nil, err
	}
	tmp := []any{NewGXAsn1ObjectIdentifier(ret)}
	l, err := g.GetDataList()
	if err != nil {
		return nil, err
	}
	s, err := NewGXBitString(g.Signature, 0)
	if err != nil {
		return nil, err
	}
	list := []any{l, tmp, s}
	g.rawData, err = Asn1ToByteArray(list)
	if err != nil {
		return nil, err
	}
	return g.rawData, nil
}

// x509Algorithm restricts both certificates and CSRs to the DLMS ECDSA algorithms.
func x509Algorithm(alg x509.SignatureAlgorithm) (enums.HashAlgorithm, error) {
	switch alg {
	case x509.ECDSAWithSHA256:
		return enums.HashAlgorithmSha256WithEcdsa, nil
	case x509.ECDSAWithSHA384:
		return enums.HashAlgorithmSha384WithEcdsa, nil
	default:
		return 0, errors.New("DLMS requires ECDSA with SHA256 or SHA384")
	}
}

func x509PublicKey(key any) (*ecdsa.PublicKey, error) {
	pub, ok := key.(*ecdsa.PublicKey)
	if !ok || pub == nil || pub.Curve == nil {
		return nil, errors.New("missing or invalid ECDSA public key")
	}
	if _, err := PublicKeyScheme(pub); err != nil {
		return nil, err
	}
	return pub, nil
}

// Preserve the Gurux distinguished name ordering and aliases across languages.
func x509Name(name pkix.Name) string {
	parts := make([]string, 0, len(name.Names))
	for _, attr := range name.Names {
		parts = append(parts, fmt.Sprintf("%s=%v", X509NameFromString(attr.Type.String()), attr.Value))
	}
	return strings.Join(parts, ", ")
}

func x509RawName(name string) ([]byte, error) {
	pairs, err := Asn1EncodeSubject(name)
	if err != nil {
		return nil, err
	}
	if len(pairs) == 0 {
		return nil, errors.New("empty distinguished name")
	}
	seq := GXAsn1Sequence{}
	for _, pair := range pairs {
		seq = append(seq, NewGXKeyValuePair[any, any](pair.Key, pair.Value))
	}
	return Asn1ToByteArray(&seq)
}

// The standard library exposes only the key identifier part of this extension.
type authorityKeyID struct {
	ID     []byte          `asn1:"optional,tag:0"`
	Issuer []asn1.RawValue `asn1:"optional,tag:1"`
	Serial *big.Int        `asn1:"optional,tag:2"`
}

func (g *GXx509Certificate) readAuthority(value []byte) error {
	var authority authorityKeyID
	if rest, err := asn1.Unmarshal(value, &authority); err != nil || len(rest) != 0 {
		return errors.New("invalid authority key identifier")
	}
	if authority.Serial != nil {
		g.AuthorityCertificationSerialNumber.Set(authority.Serial)
	}
	for _, generalName := range authority.Issuer {
		if generalName.Class == asn1.ClassContextSpecific && generalName.Tag == 4 {
			var names pkix.RDNSequence
			if rest, err := asn1.Unmarshal(generalName.Bytes, &names); err != nil || len(rest) != 0 {
				return errors.New("invalid authority issuer")
			}
			var name pkix.Name
			name.FillFromRDNSequence(&names)
			g.AuthorityCertIssuer = x509Name(name)
			break
		}
	}
	return nil
}

func (g *GXx509Certificate) init(data []byte) error {
	cert, err := x509.ParseCertificate(data)
	if err != nil {
		return err
	}
	alg, err := x509Algorithm(cert.SignatureAlgorithm)
	if err != nil {
		return err
	}
	key, err := x509PublicKey(cert.PublicKey)
	if err != nil {
		return err
	}
	result := GXx509Certificate{
		rawData:                cert.Raw,
		issuerRaw:              cert.RawIssuer,
		version:                enums.CertificateVersion(cert.Version - 1),
		Description:            g.Description,
		SerialNumber:           cert.SerialNumber,
		Subject:                x509Name(cert.Subject),
		Issuer:                 x509Name(cert.Issuer),
		PublicKey:              key,
		PublicKeyAlgorithm:     alg,
		SignatureAlgorithm:     alg,
		Signature:              cert.Signature,
		ValidFrom:              cert.NotBefore,
		ValidTo:                cert.NotAfter,
		BasicConstraints:       cert.IsCA,
		SubjectKeyIdentifier:   cert.SubjectKeyId,
		AuthorityKeyIdentifier: cert.AuthorityKeyId,
		KeyUsage:               enums.KeyUsage(cert.KeyUsage),
	}
	if len(cert.DNSNames) > 0 {
		result.SubjectAlternativeName = "DNS:" + strings.Join(cert.DNSNames, ", DNS:")
	}
	for _, ext := range cert.Extensions {
		if ext.Id.Equal(asn1.ObjectIdentifier{2, 5, 29, 35}) {
			if err := result.readAuthority(ext.Value); err != nil {
				return err
			}
		}
	}
	if len(cert.UnknownExtKeyUsage) != 0 {
		return errors.New("invalid extended key usage")
	}
	for _, usage := range cert.ExtKeyUsage {
		switch usage {
		case x509.ExtKeyUsageServerAuth:
			result.ExtendedKeyUsage |= enums.ExtendedKeyUsageServerAuth
		case x509.ExtKeyUsageClientAuth:
			result.ExtendedKeyUsage |= enums.ExtendedKeyUsageClientAuth
		default:
			return errors.New("invalid extended key usage")
		}
	}
	if !cert.BasicConstraintsValid && len(cert.Subject.CommonName) != 16 {
		return errors.New("system title is not included in Common Name")
	}
	if err := result.validateUsage(cert.BasicConstraintsValid); err != nil {
		return err
	}
	*g = result
	return nil
}

func (g *GXx509Certificate) validateUsage(hasConstraints bool) error {
	if g.KeyUsage == enums.KeyUsageNone {
		return errors.New("key usage is mandatory")
	}
	if g.KeyUsage&(enums.KeyUsageKeyCertSign|enums.KeyUsageCrlSign) != 0 && !hasConstraints {
		return errors.New("basic constraints are mandatory")
	}
	tls := g.KeyUsage == enums.KeyUsageDigitalSignature|enums.KeyUsageKeyAgreement
	if tls != (g.ExtendedKeyUsage != enums.ExtendedKeyUsageNone) {
		return errors.New("extended key usage is required only for TLS")
	}
	return nil
}

// GetDataList builds the public ASN.1 field list for callers assembling an
// unsigned certificate. Signed bytes are available through GetData.
func (g *GXx509Certificate) GetDataList() ([]any, error) {
	if g.Issuer == "" {
		return nil, errors.New("issuer is empty")
	}
	if g.Subject == "" {
		return nil, errors.New("subject is empty")
	}
	encodeSubject := func(value string) (GXAsn1Sequence, error) {
		pairs, err := Asn1EncodeSubject(value)
		if err != nil {
			return nil, err
		}
		seq := GXAsn1Sequence{}
		for _, pair := range pairs {
			seq = append(seq, NewGXKeyValuePair[any, any](pair.Key, pair.Value))
		}
		return seq, nil
	}

	oid, err := HashAlgorithmToString(g.SignatureAlgorithm)
	if err != nil {
		return nil, err
	}
	a := NewGXAsn1ObjectIdentifier(oid)
	p := NewGXAsn1Context()
	p.Items = append(p.Items, int8(g.version))
	extensions := GXAsn1Sequence{}

	if len(g.SubjectKeyIdentifier) != 0 {
		s1 := GXAsn1Sequence{}
		oid, err := X509CertificateTypeToString(enums.X509CertificateTypeSubjectKeyIdentifier)
		if err != nil {
			return nil, err
		}
		s1 = append(s1, NewGXAsn1ObjectIdentifier(oid))
		bb := GXByteBuffer{}
		if err := bb.SetUint8(byte(constants.BerTypeOctetString)); err != nil {
			return nil, err
		}
		if err := SetObjectCount(len(g.SubjectKeyIdentifier), &bb); err != nil {
			return nil, err
		}
		if err := bb.Set(g.SubjectKeyIdentifier); err != nil {
			return nil, err
		}
		s1 = append(s1, bb.Array())
		extensions = append(extensions, s1)
	}

	if len(g.AuthorityKeyIdentifier) != 0 || g.AuthorityCertIssuer != "" || g.AuthorityCertificationSerialNumber.BitLen() != 0 {
		s1 := GXAsn1Sequence{}
		oid, err := X509CertificateTypeToString(enums.X509CertificateTypeAuthorityKeyIdentifier)
		if err != nil {
			return nil, err
		}
		s1 = append(s1, NewGXAsn1ObjectIdentifier(oid))
		c1 := GXAsn1Sequence{}
		if len(g.AuthorityKeyIdentifier) != 0 {
			c4 := NewGXAsn1Context()
			c4.Constructed = false
			c4.Index = 0
			c4.Items = append(c4.Items, g.AuthorityKeyIdentifier)
			c1 = append(c1, c4)
		}
		if g.AuthorityCertIssuer != "" {
			c2 := NewGXAsn1Context()
			c2.Index = 1
			c3 := NewGXAsn1Context()
			c3.Index = 4
			issuer, err := encodeSubject(g.AuthorityCertIssuer)
			if err != nil {
				return nil, err
			}
			c3.Items = append(c3.Items, issuer)
			c2.Items = append(c2.Items, c3)
			c1 = append(c1, c2)
		}
		if g.AuthorityCertificationSerialNumber.BitLen() != 0 {
			c4 := NewGXAsn1Context()
			c4.Constructed = false
			c4.Index = 2
			tmp := g.AuthorityCertificationSerialNumber.Bytes()
			if len(tmp) != 0 {
				tmp2 := make([]byte, len(tmp))
				copy(tmp2, tmp)
				buffer.Reverse(tmp2)
				c4.Items = append(c4.Items, tmp2)
			}
			c1 = append(c1, c4)
		}
		if len(c1) != 0 {
			ext, err := Asn1ToByteArray(&c1)
			if err != nil {
				return nil, err
			}
			s1 = append(s1, ext)
		}
		extensions = append(extensions, s1)
	}

	// BasicConstraints
	s1 := GXAsn1Sequence{}
	oid, err = X509CertificateTypeToString(enums.X509CertificateTypeBasicConstraints)
	if err != nil {
		return nil, err
	}
	s1 = append(s1, NewGXAsn1ObjectIdentifier(oid))
	seq := GXAsn1Sequence{}
	if g.BasicConstraints {
		// BasicConstraints is critical if it exists.
		s1 = append(s1, true)   // critical
		seq = append(seq, true) // cA
	} else if g.KeyUsage == enums.KeyUsageNone {
		return nil, errors.New("key usage not present")
	}
	ext, err := Asn1ToByteArray(&seq)
	if err != nil {
		return nil, err
	}
	s1 = append(s1, ext)
	extensions = append(extensions, s1)

	// KeyUsage
	s1 = GXAsn1Sequence{}
	oid, err = X509CertificateTypeToString(enums.X509CertificateTypeKeyUsage)
	if err != nil {
		return nil, err
	}
	s1 = append(s1, NewGXAsn1ObjectIdentifier(oid))
	value := byte(0)
	min := 255
	keyUsage := SwapBits(byte(g.KeyUsage))
	keyUsages := []enums.KeyUsage{
		enums.KeyUsageDigitalSignature,
		enums.KeyUsageNonRepudiation,
		enums.KeyUsageKeyEncipherment,
		enums.KeyUsageDataEncipherment,
		enums.KeyUsageKeyAgreement,
		enums.KeyUsageKeyCertSign,
		enums.KeyUsageCrlSign,
		enums.KeyUsageEncipherOnly,
		enums.KeyUsageDecipherOnly,
	}
	for _, it := range keyUsages {
		if (byte(it) & keyUsage) != 0 {
			val := byte(it)
			value |= val
			if int(val) < min {
				min = int(val)
			}
		}
	}
	ignore := 0
	for tmpMin := min; (tmpMin >> 1) != 0; {
		tmpMin >>= 1
		ignore++
	}
	bs, err := NewGXBitString([]byte{value}, ignore%8)
	if err != nil {
		return nil, err
	}
	tmp, err := Asn1ToByteArray(bs)
	if err != nil {
		return nil, err
	}
	s1 = append(s1, tmp)
	extensions = append(extensions, s1)

	// ExtendedKeyUsage
	if g.ExtendedKeyUsage != enums.ExtendedKeyUsageNone {
		s1 = GXAsn1Sequence{}
		oid, err = X509CertificateTypeToString(enums.X509CertificateTypeExtendedKeyUsage)
		if err != nil {
			return nil, err
		}
		s1 = append(s1, NewGXAsn1ObjectIdentifier(oid))
		s2 := GXAsn1Sequence{}
		if (g.ExtendedKeyUsage & enums.ExtendedKeyUsageServerAuth) != 0 {
			s2 = append(s2, NewGXAsn1ObjectIdentifier("1.3.6.1.5.5.7.3.1"))
		}
		if (g.ExtendedKeyUsage & enums.ExtendedKeyUsageClientAuth) != 0 {
			s2 = append(s2, NewGXAsn1ObjectIdentifier("1.3.6.1.5.5.7.3.2"))
		}
		tmp, err := Asn1ToByteArray(&s2)
		if err != nil {
			return nil, err
		}
		s1 = append(s1, tmp)
		extensions = append(extensions, s1)
	}

	valid := GXAsn1Sequence{}
	valid = append(valid, g.ValidFrom)
	valid = append(valid, g.ValidTo)

	var alg *GXAsn1ObjectIdentifier
	sc, err := PublicKeyScheme(g.PublicKey)
	if err != nil {
		return nil, err
	}
	if sc == enums.EccP256 {
		alg = NewGXAsn1ObjectIdentifier("1.2.840.10045.3.1.7")
	} else {
		alg = NewGXAsn1ObjectIdentifier("1.3.132.0.34")
	}

	tmp3 := []any{NewGXAsn1ObjectIdentifier("1.2.840.10045.2.1"), alg}
	tmp4 := NewGXAsn1Context()
	tmp4.Index = 3
	tmp4.Items = append(tmp4.Items, extensions)
	point, err := g.PublicKey.Bytes()
	if err != nil {
		return nil, err
	}
	bs, err = NewGXBitString(point, 0)
	if err != nil {
		return nil, err
	}
	tmp2 := []any{tmp3, bs}
	var p2 []any
	if g.SignatureParameters == nil {
		p2 = []any{a}
	} else {
		p2 = []any{a, g.SignatureParameters}
	}

	issuer, err := encodeSubject(g.Issuer)
	if err != nil {
		return nil, err
	}
	subject, err := encodeSubject(g.Subject)
	if err != nil {
		return nil, err
	}
	if g.SerialNumber == nil || g.SerialNumber.Sign() <= 0 {
		return nil, errors.New("invalid certificate serial number")
	}
	serial := g.SerialNumber.Bytes()
	if serial[0]&0x80 != 0 {
		serial = append([]byte{0}, serial...)
	}
	list := []any{p, NewGXAsn1Integer(serial), p2, issuer, valid, subject, tmp2, tmp4}
	return list, nil
}

// GetFilePath returns the default file path.
func (g *GXx509Certificate) GetFilePath(cert *GXx509Certificate) (string, error) {
	var path string
	switch cert.KeyUsage {
	case enums.KeyUsageDigitalSignature:
		path = "D"
	case enums.KeyUsageKeyAgreement:
		path = "A"
	case enums.KeyUsageDigitalSignature | enums.KeyUsageKeyAgreement:
		path = "T"
	default:
		return "", errors.New("unknown certificate type")
	}
	sc, err := PublicKeyScheme(g.PublicKey)
	if err != nil {
		return "", err
	}
	ret, err := HexSystemTitleFromSubject(strings.TrimSpace(cert.Subject))
	if err != nil {
		return "", err
	}
	path = filepath.Join(path, ret+".pem")
	if sc == enums.EccP256 {
		path = filepath.Join("Certificates", path)
	} else {
		path = filepath.Join("Certificates384", path)
	}
	return path, nil
}

// FromHexString parses a certificate from a hexadecimal DER string.
func (g *GXx509Certificate) FromHexString(data string) GXx509Certificate {
	cert := GXx509Certificate{}
	_ = cert.init(buffer.HexToBytes(data))
	return cert
}

// X509CertificateFromPem parses a certificate from PEM text.
func X509CertificateFromPem(data string) (*GXx509Certificate, error) {
	block, _ := pem.Decode([]byte(data))
	if block == nil {
		// Older Go output omitted the newline before the footer.
		data = strings.ReplaceAll(data, "-----END CERTIFICATE-----", "\n-----END CERTIFICATE-----")
		block, _ = pem.Decode([]byte(data))
	}
	if block == nil || block.Type != "CERTIFICATE" {
		return nil, errors.New("invalid certificate PEM")
	}
	cert, err := NewGXx509Certificate(block.Bytes)
	if err != nil {
		return nil, err
	}
	prefix, _, _ := strings.Cut(data, "-----BEGIN CERTIFICATE-----")
	for _, line := range strings.Split(prefix, "\n") {
		if value, ok := strings.CutPrefix(line, "#Description"); ok {
			cert.Description = strings.TrimSpace(value)
		}
	}
	return cert, nil
}

// X509CertificateFromDer parses a certificate from a base64-encoded DER string.
func X509CertificateFromDer(der string) (*GXx509Certificate, error) {
	der = strings.ReplaceAll(der, "\r\n", "")
	der = strings.ReplaceAll(der, "\n", "")
	key, err := base64.StdEncoding.DecodeString(der)
	if err != nil {
		return nil, err
	}
	cert := GXx509Certificate{}
	err = cert.init(key)
	if err != nil {
		return nil, err
	}
	return &cert, nil
}

// GetData returns the certificate body bytes without the signature wrapper.
func (g *GXx509Certificate) GetData() []byte {
	if g.rawData != nil {
		cert, err := x509.ParseCertificate(g.rawData)
		if err != nil {
			return nil
		}
		return cert.RawTBSCertificate
	}
	ret, err := g.GetDataList()
	if err != nil {
		return nil
	}
	ret2, err := Asn1ToByteArray(ret)
	if err != nil {
		return nil
	}
	return ret2
}

// String returns a human-readable summary of the certificate.
func (g *GXx509Certificate) String() string {
	bb := strings.Builder{}
	switch g.ExtendedKeyUsage {
	case enums.ExtendedKeyUsageServerAuth:
		bb.WriteString("Server certificate")
	case enums.ExtendedKeyUsageClientAuth:
		bb.WriteString("Client certificate")
	case enums.ExtendedKeyUsageServerAuth | enums.ExtendedKeyUsageClientAuth:
		bb.WriteString("TLS certificate")
	}
	bb.WriteString("")
	bb.WriteString("Version: ")
	bb.WriteString(g.version.String())
	bb.WriteString("SerialNumber: ")
	fmt.Fprint(&bb, g.SerialNumber)
	bb.WriteString("Signature: ")
	bb.WriteString(g.SignatureAlgorithm.String())
	bb.WriteString(", OID = ")
	ret, err := HashAlgorithmToString(g.SignatureAlgorithm)
	if err != nil {
		log.Println("Error in String(): " + err.Error())
		return ""
	}
	sc, err := PublicKeyScheme(g.PublicKey)
	if err != nil {
		return ""
	}
	bb.WriteString(ret)
	bb.WriteString("\n")
	bb.WriteString("Issuer: ")
	bb.WriteString(g.Issuer)
	bb.WriteString("\n")
	bb.WriteString("Validity: [From: ")
	bb.WriteString(g.ValidFrom.String())
	bb.WriteString(" GMT To: ")
	bb.WriteString(g.ValidTo.String())
	bb.WriteString(" GMT]\n")
	bb.WriteString("Subject: ")
	bb.WriteString(g.Subject)
	bb.WriteString("\n")
	bb.WriteString("Public Key Algorithm: ")
	bb.WriteString(g.PublicKeyAlgorithm.String())
	bb.WriteString("\n")
	bb.WriteString("Key: ")
	bb.WriteString(PublicKeyToHex(g.PublicKey))
	bb.WriteString("\n")
	if sc == enums.EccP256 {
		bb.WriteString("ASN1 OID: prime256v1\n")
		bb.WriteString("NIST CURVE: P-256")
	} else {
		bb.WriteString("ASN1 OID: prime384v1\n")
		bb.WriteString("\n")
		bb.WriteString("NIST CURVE: P-384")
	}
	bb.WriteString("\n")
	bb.WriteString("Basic constraints: ")
	bb.WriteString(strconv.FormatBool(g.BasicConstraints))
	bb.WriteString("\n")
	bb.WriteString("ExtendedKeyUsage: ")
	ExtendedKeyUsage := ""
	if (g.ExtendedKeyUsage & enums.ExtendedKeyUsageServerAuth) != 0 {
		ExtendedKeyUsage += "ServerAuth "
	}
	if (g.ExtendedKeyUsage & enums.ExtendedKeyUsageClientAuth) != 0 {
		ExtendedKeyUsage += "ClientAuth "
	}
	bb.WriteString(ExtendedKeyUsage)
	bb.WriteString("\n")
	bb.WriteString("SubjectKeyIdentifier: ")
	bb.WriteString(buffer.ToHex(g.SubjectKeyIdentifier, true))
	bb.WriteString("\n")
	bb.WriteString("KeyUsage: ")
	bb.WriteString(g.KeyUsage.String())
	bb.WriteString("\n")
	bb.WriteString("Signature Algorithm: ")
	bb.WriteString(g.SignatureAlgorithm.String())
	bb.WriteString("\n")
	bb.WriteString("Signature: ")
	bb.WriteString(buffer.ToHex(g.Signature, false))
	bb.WriteString("\n")
	return bb.String()
}

// X509CertificateLoad loads a PEM certificate from a file path.
func X509CertificateLoad(path string) (*GXx509Certificate, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return X509CertificateFromPem(string(data))
}

// Save writes the certificate to a PEM file.
func (g *GXx509Certificate) Save(path string) error {
	ret, err := g.ToPem()
	if err != nil {
		return err
	}
	return os.WriteFile(path, []byte(ret), 0644)
}

// ToPem returns the certificate in PEM format.
func (g *GXx509Certificate) ToPem() (string, error) {
	data, err := g.Encoded()
	if err != nil {
		return "", err
	}
	text := string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: data}))
	if g.Description != "" {
		if strings.ContainsAny(g.Description, "\r\n") {
			return "", errors.New("certificate description must be one line")
		}
		text = "#Description" + g.Description + "\n" + text
	}
	return text, nil
}

// ToDer returns the certificate in base64-encoded DER format.
func (g *GXx509Certificate) ToDer() string {
	ret, err := g.Encoded()
	if err != nil {
		return ""
	}
	return base64.StdEncoding.EncodeToString(ret)
}

// Equals determines whether the specified object is equal to the current GXx509Certificate instance.
func (g *GXx509Certificate) Equals(obj any) bool {
	if o, ok := obj.(GXx509Certificate); ok {
		return g.SerialNumber.Cmp(o.SerialNumber) == 0
	}
	return false
}

// Sign sets the issuer's algorithm identifiers and writes the ECDSA signature as DER.
func (g *GXx509Certificate) Sign(key *ecdsa.PrivateKey) error {
	if key == nil || key.Curve == nil {
		return errors.New("missing issuer key")
	}
	if _, err := PrivateKeyScheme(key); err != nil {
		return err
	}
	if _, err := x509PublicKey(g.PublicKey); err != nil {
		return err
	}
	if g.SerialNumber == nil || g.SerialNumber.Sign() <= 0 {
		return errors.New("invalid certificate serial number")
	}
	if err := g.validateUsage(true); err != nil {
		return err
	}
	subject, err := x509RawName(g.Subject)
	if err != nil {
		return err
	}
	issuer, err := x509RawName(g.Issuer)
	if err != nil {
		return err
	}
	template := &x509.Certificate{
		RawSubject:            subject,
		SerialNumber:          g.SerialNumber,
		NotBefore:             g.ValidFrom,
		NotAfter:              g.ValidTo,
		BasicConstraintsValid: true,
		IsCA:                  g.BasicConstraints,
		KeyUsage:              x509.KeyUsage(g.KeyUsage),
		SubjectKeyId:          g.SubjectKeyIdentifier,
		AuthorityKeyId:        g.AuthorityKeyIdentifier,
	}
	if g.SubjectAlternativeName != "" {
		for _, name := range strings.Split(g.SubjectAlternativeName, ", ") {
			template.DNSNames = append(template.DNSNames, strings.TrimPrefix(name, "DNS:"))
		}
	}
	if g.ExtendedKeyUsage&enums.ExtendedKeyUsageServerAuth != 0 {
		template.ExtKeyUsage = append(template.ExtKeyUsage, x509.ExtKeyUsageServerAuth)
	}
	if g.ExtendedKeyUsage&enums.ExtendedKeyUsageClientAuth != 0 {
		template.ExtKeyUsage = append(template.ExtKeyUsage, x509.ExtKeyUsageClientAuth)
	}
	if g.AuthorityCertIssuer != "" || g.AuthorityCertificationSerialNumber.Sign() != 0 {
		authority := authorityKeyID{ID: g.AuthorityKeyIdentifier}
		if g.AuthorityCertIssuer != "" {
			name, err := x509RawName(g.AuthorityCertIssuer)
			if err != nil {
				return err
			}
			authority.Issuer = []asn1.RawValue{{Class: asn1.ClassContextSpecific, Tag: 4, IsCompound: true, Bytes: name}}
		}
		if g.AuthorityCertificationSerialNumber.Sign() != 0 {
			authority.Serial = &g.AuthorityCertificationSerialNumber
		}
		value, err := asn1.Marshal(authority)
		if err != nil {
			return err
		}
		template.ExtraExtensions = []pkix.Extension{{Id: asn1.ObjectIdentifier{2, 5, 29, 35}, Value: value}}
	}
	parent := &x509.Certificate{RawSubject: issuer, PublicKey: &key.PublicKey}
	raw, err := x509.CreateCertificate(rand.Reader, template, parent, g.PublicKey, key)
	if err != nil {
		return err
	}
	return g.init(raw)
}

// IsCertified verifies that certifier signed this certificate.
func (g *GXx509Certificate) IsCertified(certifier *ecdsa.PublicKey) (bool, error) {
	if certifier == nil {
		return false, errors.New("certifier")
	}
	// Get raw data
	encoded, err := g.Encoded()
	if err != nil {
		return false, err
	}
	cert, err := x509.ParseCertificate(encoded)
	if err != nil {
		return false, err
	}
	alg, err := x509Algorithm(cert.SignatureAlgorithm)
	if err != nil || alg != g.SignatureAlgorithm {
		return false, errors.New("invalid certificate signature algorithm")
	}
	if _, err = x509PublicKey(certifier); err != nil {
		return false, err
	}
	issuer := x509.Certificate{PublicKey: certifier}
	return issuer.CheckSignature(cert.SignatureAlgorithm, cert.RawTBSCertificate, cert.Signature) == nil, nil
}

// X509CertificateSearch finds certificates in a folder matching type and system title.
func X509CertificateSearch(folder string, type_ enums.CertificateType, systemtitle []byte) []GXx509Certificate {
	var usage enums.KeyUsage
	switch type_ {
	case enums.CertificateTypeDigitalSignature:
		usage = enums.KeyUsageDigitalSignature
	case enums.CertificateTypeKeyAgreement:
		usage = enums.KeyUsageKeyAgreement
	case enums.CertificateTypeTLS:
		usage = enums.KeyUsageDigitalSignature | enums.KeyUsageKeyAgreement
	default:
		usage = enums.KeyUsageNone
	}
	subject := Asn1SystemTitleToSubject(systemtitle)
	certificates := []GXx509Certificate{}
	entries, err := os.ReadDir(folder)
	if err != nil {
		log.Printf("Failed to read directory %s: %v", folder, err)
		return nil
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		full := filepath.Join(folder, e.Name())
		ext := strings.ToLower(filepath.Ext(full))
		if ext == ".pem" || ext == ".cer" {
			cert, err := X509CertificateLoad(full)
			if err != nil {
				log.Printf("Failed to load PKCS #8 certificate. %s: %v", full, err)
				continue
			}
			if (usage == enums.KeyUsageNone || cert.KeyUsage == usage) && strings.Contains(cert.Subject, subject) {
				certificates = append(certificates, *cert)
			}
		}
	}
	return certificates
}

// GetSystemTitle returns the system title from the certificate.
func (g *GXx509Certificate) GetSystemTitle() ([]byte, error) {
	if g.Subject == "" {
		return nil, nil
	}
	ret, err := HexSystemTitleFromSubject(g.Subject)
	if err != nil {
		return nil, err
	}
	return buffer.HexToBytes(ret), nil
}
