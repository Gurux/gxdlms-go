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
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/Gurux/gxdlms-go/enums"
)

// GXPkcs8 represents a PKCS #8 private key container.
//
// It holds the raw encoded form as well as decoded private/public key objects.
// This type supports parsing from DER/PEM and serializing back to those formats.
//
// See: https://tools.ietf.org/html/rfc5208
type GXPkcs8 struct {
	// Loaded PKCS #8 certificate as raw bytes.
	_rawData []byte

	// Algorithm holds the key algorithm identifier.
	algorithm enums.X9ObjectIdentifier

	// Private key.
	privateKey *ecdsa.PrivateKey

	// Public key.
	publicKey *ecdsa.PublicKey

	// Description is optional metadata stored in the PEM comment header.
	Description string

	// Version is the PKCS #8 version value.
	Version enums.CertificateVersion
}

// NewGXPkcs8 parses a PKCS #8 blob and returns a GXPkcs8 instance.
func NewGXPkcs8(data []byte) (*GXPkcs8, error) {
	ret := &GXPkcs8{}
	err := ret.init(data)
	if err != nil {
		return nil, err
	}
	return ret, nil
}

// NewGXPkcs8FromKeys creates a GXPkcs8 object from an existing public/private key pair.
func NewGXPkcs8FromKeys(keyValuePair *GXKeyValuePair[*ecdsa.PublicKey, *ecdsa.PrivateKey]) (*GXPkcs8, error) {
	if keyValuePair == nil || keyValuePair.Value == nil {
		return nil, errors.New("missing private key")
	}
	key := keyValuePair.Value
	if _, err := x509PublicKey(&key.PublicKey); err != nil {
		return nil, err
	}
	if keyValuePair.Key != nil && !key.PublicKey.Equal(keyValuePair.Key) {
		return nil, errors.New("PKCS #8 public key does not match private key")
	}
	return &GXPkcs8{privateKey: key, publicKey: &key.PublicKey, algorithm: enums.X9ObjectIdentifierIdECPublicKey}, nil
}

// PrivateKey returns the wrapped private key.
func (g *GXPkcs8) PrivateKey() *ecdsa.PrivateKey {
	return g.privateKey
}

// PublicKey returns the wrapped public key.
func (g *GXPkcs8) PublicKey() *ecdsa.PublicKey {
	return g.publicKey
}

// encoded returns the PKCS #8 DER-encoded byte array for this instance.
func (g *GXPkcs8) encoded() ([]byte, error) {
	if g._rawData != nil {
		return g._rawData, nil
	}
	if g.privateKey == nil {
		return nil, errors.New("missing private key")
	}
	return x509.MarshalPKCS8PrivateKey(g.privateKey)
}

func (g *GXPkcs8) init(data []byte) error {
	parsed, err := x509.ParsePKCS8PrivateKey(data)
	if err != nil {
		return err
	}
	key, ok := parsed.(*ecdsa.PrivateKey)
	if !ok {
		return errors.New("expected an ECDSA private key")
	}
	if _, err := x509PublicKey(&key.PublicKey); err != nil {
		return err
	}
	g._rawData = data
	g.Version = enums.CertificateVersionVersion1
	g.algorithm = enums.X9ObjectIdentifierIdECPublicKey
	g.privateKey = key
	g.publicKey = &key.PublicKey
	return nil
}

// GetFilePathFromSystemTitle returns the default file path for storing a PKCS #8 key.
//
// The returned path includes a prefix based on certificateType and the systemTitle.
func (g *GXPkcs8) GetFilePathFromSystemTitle(scheme enums.Ecc, certificateType enums.CertificateType, systemTitle []byte) (string, error) {
	var path string
	switch certificateType {
	case enums.CertificateTypeDigitalSignature:
		path = "D"
	case enums.CertificateTypeKeyAgreement:
		path = "A"
	case enums.CertificateTypeTLS:
		path = "T"
	default:
		return "", errors.New("unknown certificate type")
	}
	path = path + ToHex(systemTitle, false) + ".pem"
	if scheme == enums.EccP256 {
		path = filepath.Join("Keys", path)
	} else {
		path = filepath.Join("Keys384", path)
	}
	return path, nil
}

// GetFilePath returns the default file path for storing the PKCS #8 key.
//
// The returned path differs based on certificate type and the key's unique identifier.
func (g *GXPkcs8) GetFilePath(scheme enums.Ecc, certificateType enums.CertificateType) (string, error) {
	var path string
	switch certificateType {
	case enums.CertificateTypeDigitalSignature:
		path = "D"
	case enums.CertificateTypeKeyAgreement:
		path = "A"
	case enums.CertificateTypeTLS:
		path = "T"
	default:
		return "", errors.New("unknown certificate type")
	}
	path = path + PrivateKeyToHex(g.privateKey)[1:] + ".pem"
	if scheme == enums.EccP256 {
		path = filepath.Join("Certificates", path)
	} else {
		path = filepath.Join("Certificates384", path)
	}
	return path, nil
}

// Pkcs8FromPem creates PKCS #8 from PEM string.
//
// Pkcs8FromPem parses a PEM-encoded PKCS #8 key and returns a GXPkcs8 instance.
//
// The input should include the "-----BEGIN PRIVATE KEY-----" header.
func Pkcs8FromPem(data string) (*GXPkcs8, error) {
	block, _ := pem.Decode([]byte(data))
	if block == nil || block.Type != "PRIVATE KEY" {
		return nil, errors.New("invalid PKCS #8 PEM")
	}
	return NewGXPkcs8(block.Bytes)
}

// FromHexString returns the create PKCS 8 from hex string.
//
// FromHexString parses a hex-encoded PKCS #8 value and returns a GXPkcs8.
func (g *GXPkcs8) FromHexString(data string) GXPkcs8 {
	cert := GXPkcs8{}
	_ = cert.init(HexToBytes(data))
	return cert
}

// Pkcs8FromDer parses a Base64-encoded DER PKCS #8 key and returns a GXPkcs8.
//
// The input should be the Base64 encoding of an ASN.1 DER PKCS #8 structure.
func Pkcs8FromDer(der string) (*GXPkcs8, error) {
	der = strings.ReplaceAll(der, "\r\n", "")
	der = strings.ReplaceAll(der, "\n", "")
	key, err := base64.StdEncoding.DecodeString(der)
	if err != nil {
		return nil, err
	}
	cert := GXPkcs8{}
	err = cert.init(key)
	if err != nil {
		return nil, err
	}
	return &cert, nil
}

// String implements fmt.Stringer and returns a compact description of the PKCS #8 key.
func (g *GXPkcs8) String() string {
	bb := strings.Builder{}
	bb.WriteString("PKCS #8:")
	bb.WriteString("Version: ")
	bb.WriteString(g.Version.String())
	bb.WriteString("Algorithm: ")
	bb.WriteString(g.algorithm.String())
	bb.WriteString("PrivateKey: ")
	bb.WriteString(PrivateKeyToHex(g.privateKey))
	bb.WriteString("PublicKey: ")
	bb.WriteString(PublicKeyToHex(g.publicKey))
	return bb.String()
}

// Pkcs8Load reads a PEM file and returns a parsed GXPkcs8 instance.
func Pkcs8Load(path string) (*GXPkcs8, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Pkcs8FromPem(string(data))
}

// Save writes the PKCS #8 key to a PEM file at the given path.
func (g *GXPkcs8) Save(path string) error {
	ret, err := g.ToPem()
	if err != nil {
		return err
	}
	return os.WriteFile(path, []byte(ret), 0644)
}

// ToPem returns the private key encoded as a PEM string.
func (g *GXPkcs8) ToPem() (string, error) {
	sb := strings.Builder{}
	if g.privateKey == nil {
		return "", errors.New("public or private key is not set")
	}
	sb.WriteString("-----BEGIN PRIVATE KEY-----\n")
	sb.WriteString(g.ToDer())
	sb.WriteString("\n-----END PRIVATE KEY-----\n")
	return sb.String(), nil
}

// ToDer returns the PKCS #8 key as a Base64-encoded DER string.
func (g *GXPkcs8) ToDer() string {
	ret, err := g.encoded()
	if err != nil {
		return ""
	}
	return base64.StdEncoding.EncodeToString(ret)
}

// Import parses a PKCS #8 key from a string in PEM, DER (base64), or raw private-key formats.
//
// The method attempts multiple parsing strategies until one succeeds.
func (g *GXPkcs8) Import(value string) (*GXPkcs8, error) {
	ret, err := Pkcs8FromPem(value)
	if err == nil {
		return ret, nil
	}
	ret, err = Pkcs8FromDer(value)
	if err == nil {
		return ret, nil
	}
	ret = &GXPkcs8{}
	ret.privateKey, err = PrivateKeyFromRawBytes(HexToBytes(value))
	if err == nil {
		ret.publicKey = &ret.privateKey.PublicKey
		ret.algorithm = enums.X9ObjectIdentifierIdECPublicKey
		return ret, nil
	}
	ret.publicKey, err = PublicKeyFromRawBytes(HexToBytes(value))
	if err != nil {
		return nil, err
	}
	return nil, errors.New("invalid private key format")
}

// Equals reports whether the specified object represents the same PKCS #8 key.
func (g *GXPkcs8) Equals(obj any) bool {
	if o, ok := obj.(GXPkcs8); ok {
		if g.privateKey.Curve == o.PrivateKey().Curve &&
			g.privateKey.D.Cmp(o.PrivateKey().D) == 0 {
			return true
		}
	}
	return false
}
