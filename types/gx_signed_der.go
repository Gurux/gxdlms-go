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

package types

import (
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"errors"
	"math/big"
)

// Standard X.509 types retain the public API. The signed bytes and signature
// are constructed separately to keep the algorithm under DLMS suite control.
func gxAlgorithm(key *ecdsa.PrivateKey) pkix.AlgorithmIdentifier {
	last := 2
	if gxWidth(key.Curve) == 48 {
		last = 3
	}
	return pkix.AlgorithmIdentifier{Algorithm: asn1.ObjectIdentifier{1, 2, 840, 10045, 4, 3, last}}
}

func gxSignedDER(key *ecdsa.PrivateKey, body any) ([]byte, error) {
	tbs, err := asn1.Marshal(body)
	if err != nil {
		return nil, err
	}
	signer, err := NewGXEcdsaFromPrivateKey(key)
	if err != nil {
		return nil, err
	}
	raw, err := signer.Sign(tbs)
	if err != nil {
		return nil, err
	}
	w := len(raw) / 2
	der, err := asn1.Marshal(struct{ R, S *big.Int }{new(big.Int).SetBytes(raw[:w]), new(big.Int).SetBytes(raw[w:])})
	if err != nil {
		return nil, err
	}
	return asn1.Marshal(struct {
		Body      asn1.RawValue
		Algorithm pkix.AlgorithmIdentifier
		Signature asn1.BitString
	}{
		asn1.RawValue{FullBytes: tbs}, gxAlgorithm(key), asn1.BitString{Bytes: der, BitLength: len(der) * 8}})
}

func gxRequest(key *ecdsa.PrivateKey, t *x509.CertificateRequest) ([]byte, error) {
	if PrivateKeyToBytes(key) == nil {
		return nil, errors.New("invalid signing key")
	}
	if len(t.RawTBSCertificateRequest) == 0 {
		return x509.CreateCertificateRequest(rand.Reader, t, key)
	}
	// Rebuilding a parsed request with crypto/x509 drops attributes such as
	// challengePassword. Keep the original tagged attribute set intact.
	var info struct {
		Version         int
		Subject, Public asn1.RawValue
		Attributes      asn1.RawValue `asn1:"tag:0"`
	}
	rest, err := asn1.Unmarshal(t.RawTBSCertificateRequest, &info)
	if err != nil || len(rest) != 0 {
		return nil, errors.New("invalid request attributes")
	}
	public, err := PublicKeyFromECDSAPrivate(key)
	if err != nil {
		return nil, err
	}
	spki, err := x509.MarshalPKIXPublicKey(public)
	if err != nil {
		return nil, err
	}
	info.Subject = asn1.RawValue{FullBytes: t.RawSubject}
	info.Public = asn1.RawValue{FullBytes: spki}
	return gxSignedDER(key, info)
}

func gxCertificate(key *ecdsa.PrivateKey, issuer []byte, public *ecdsa.PublicKey, t *x509.Certificate) ([]byte, error) {
	if t.SerialNumber == nil || t.SerialNumber.Sign() <= 0 || t.SerialNumber.BitLen() > 159 {
		return nil, errors.New("invalid certificate serial number")
	}
	if PrivateKeyToBytes(key) == nil {
		return nil, errors.New("invalid signing key")
	}
	for _, usage := range t.ExtKeyUsage {
		if usage != x509.ExtKeyUsageServerAuth && usage != x509.ExtKeyUsageClientAuth {
			return nil, errors.New("unsupported extended usage")
		}
	}
	tmpl := *t
	tmpl.BasicConstraintsValid = true
	if tmpl.IsCA && len(tmpl.SubjectKeyId) == 0 {
		// crypto/x509 generates a subject key ID for CAs. Encode the CA
		// constraint explicitly so an omitted identifier stays omitted.
		constraints, err := asn1.Marshal(struct{ CA bool }{true})
		if err != nil {
			return nil, err
		}
		tmpl.IsCA = false
		tmpl.ExtraExtensions = append([]pkix.Extension{{
			Id: asn1.ObjectIdentifier{2, 5, 29, 19}, Critical: true, Value: constraints,
		}}, t.ExtraExtensions...)
	}
	parent := &x509.Certificate{RawSubject: issuer}
	return x509.CreateCertificate(rand.Reader, &tmpl, parent, public, key)
}
