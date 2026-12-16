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
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal/buffer"
	"github.com/Gurux/gxdlms-go/internal/helpers"
)

// GXPkcs10 represents a PKCS#10 Certificate Signing Request (CSR).
//
// A CSR contains the requestor's public key, subject information, and a
// signature binding the request to the private key.
//
// See: https://tools.ietf.org/html/rfc2986
type GXPkcs10 struct {
	// Raw PKCS#10 data (DER encoded) if loaded from an existing request.
	rawData []byte

	// Certificate version.
	version enums.CertificateVersion

	// Subject distinguished name.
	subject string

	// Collection of attributes providing additional information about the subject.
	attributes []GXKeyValuePair[enums.PkcsObjectIdentifier, []any]

	// Public key algorithm identifier (usually an OID).
	algorithm enums.X9ObjectIdentifier

	// Subject public key.
	publicKey *ecdsa.PublicKey

	// Signature algorithm used to sign the request.
	signatureAlgorithm enums.HashAlgorithm

	// Optional signature parameters.
	signatureParameters any

	// Signature over the request data.
	signature []byte
}

// Version returns the certificate version.
func (g *GXPkcs10) Version() enums.CertificateVersion {
	return g.version
}

// Subject returns the distinguished name of the CSR subject.
func (g *GXPkcs10) Subject() string {
	return g.subject
}

// Attributes returns the CSR attribute collection.
func (g *GXPkcs10) Attributes() []GXKeyValuePair[enums.PkcsObjectIdentifier, []any] {
	return g.attributes
}

// Algorithm returns the public key algorithm identifier.
func (g *GXPkcs10) Algorithm() enums.X9ObjectIdentifier {
	return g.algorithm
}

// PublicKey returns the subject public key.
func (g *GXPkcs10) PublicKey() *ecdsa.PublicKey {
	return g.publicKey
}

// SignatureAlgorithm returns the signature algorithm used to sign the CSR.
func (g *GXPkcs10) SignatureAlgorithm() enums.HashAlgorithm {
	return g.signatureAlgorithm
}

// SignatureParameters returns any optional signature parameters.
func (g *GXPkcs10) SignatureParameters() any {
	return g.signatureParameters
}

// Signature returns the CSR signature bytes.
func (g *GXPkcs10) Signature() []byte {
	return g.signature
}

// Encoded returns the original DER bytes of the signed request.
func (g *GXPkcs10) Encoded() ([]byte, error) {
	if len(g.rawData) == 0 {
		return nil, errors.New("sign first")
	}
	return g.rawData, nil
}

func (g *GXPkcs10) init(data []byte) error {
	req, err := x509.ParseCertificateRequest(data)
	if err != nil {
		return err
	}
	key, err := x509PublicKey(req.PublicKey)
	if err != nil {
		return err
	}
	alg, err := x509Algorithm(req.SignatureAlgorithm)
	if err != nil {
		return err
	}
	if err = req.CheckSignature(); err != nil {
		return err
	}
	result := GXPkcs10{
		rawData:            req.Raw,
		version:            enums.CertificateVersion(req.Version),
		subject:            x509Name(req.Subject),
		algorithm:          enums.X9ObjectIdentifierIdECPublicKey,
		publicKey:          key,
		signatureAlgorithm: alg,
		signature:          req.Signature,
	}
	// Decode the original attribute sets, including non-extension attributes.
	var info struct {
		Version    int
		Subject    asn1.RawValue
		PublicKey  asn1.RawValue
		Attributes []asn1.RawValue `asn1:"tag:0,optional"`
	}
	if _, err := asn1.Unmarshal(req.RawTBSCertificateRequest, &info); err != nil {
		return err
	}
	for _, raw := range info.Attributes {
		var attr pkix.AttributeTypeAndValueSET
		if rest, err := asn1.Unmarshal(raw.FullBytes, &attr); err != nil || len(rest) != 0 {
			continue
		}
		values := make([]any, 0, len(attr.Value))
		for _, set := range attr.Value {
			for _, item := range set {
				values = append(values, item)
			}
		}
		id := PkcsObjectIdentifierFromString(attr.Type.String())
		result.attributes = append(result.attributes, *NewGXKeyValuePair(id, values))
	}
	*g = result
	return nil
}

// Sign signs the CSR using the provided ECDSA private key and hash algorithm.
//
// Parameters:
//
//	key: Private key used for signing.
//	hashAlgorithm: Hash algorithm used to compute the signature.
func (g *GXPkcs10) Sign(key *ecdsa.PrivateKey, hashAlgorithm enums.HashAlgorithm) error {
	if key == nil || key.Curve == nil || g.publicKey == nil || !g.publicKey.Equal(&key.PublicKey) {
		return errors.New("CSR public key does not match signing key")
	}
	if (key.Curve.Params().BitSize == 256 && hashAlgorithm != enums.HashAlgorithmSha256WithEcdsa) ||
		(key.Curve.Params().BitSize == 384 && hashAlgorithm != enums.HashAlgorithmSha384WithEcdsa) {
		return errors.New("invalid hash algorithm for CSR signing key")
	}
	if _, err := PrivateKeyScheme(key); err != nil {
		return err
	}
	var template x509.CertificateRequest
	if len(g.rawData) != 0 {
		original, err := x509.ParseCertificateRequest(g.rawData)
		if err != nil {
			return err
		}
		template = *original
		template.SignatureAlgorithm = x509.UnknownSignatureAlgorithm
		template.ExtraExtensions = original.Extensions
	} else {
		subject, err := x509RawName(g.subject)
		if err != nil {
			return err
		}
		template.RawSubject = subject
	}
	data, err := x509.CreateCertificateRequest(rand.Reader, &template, key)
	if err != nil {
		return err
	}
	return g.init(data)
}

// NewGXPkcs10 creates a GXPkcs10 object from raw DER bytes.
//
// Parameters:
//
//	data: DER-encoded CSR.
//
// Returns:
//
//	A parsed PKCS#10 request.
func NewGXPkcs10(data []byte) (*GXPkcs10, error) {
	cert := GXPkcs10{}
	err := cert.init(data)
	return &cert, err
}

// Pkcs10FromHexString parses a PKCS#10 CSR from a hex-encoded string.
//
// Parameters:
//
//	data: Hex string representing the DER-encoded CSR.
//
// Returns:
//
//	A parsed PKCS#10 request.
func Pkcs10FromHexString(data string) (*GXPkcs10, error) {
	cert := GXPkcs10{}
	err := cert.init(HexToBytes(data))
	return &cert, err
}

// Pkcs10FromPem parses a PKCS#10 CSR from a PEM string.
//
// Parameters:
//
//	data: PEM-encoded CSR data.
func Pkcs10FromPem(data string) (*GXPkcs10, error) {
	block, _ := pem.Decode([]byte(data))
	if block == nil || (block.Type != "CERTIFICATE REQUEST" && block.Type != "NEW CERTIFICATE REQUEST") {
		return nil, errors.New("invalid request PEM")
	}
	return NewGXPkcs10(block.Bytes)
}

// Pkcs10FromDer parses a PKCS#10 CSR from a Base64-encoded DER string.
//
// Parameters:
//
//	der: Base64-encoded DER data.
func Pkcs10FromDer(der string) (*GXPkcs10, error) {
	der = strings.ReplaceAll(der, "\r\n", "")
	der = strings.ReplaceAll(der, "\n", "")
	key, err := base64.StdEncoding.DecodeString(der)
	if err != nil {
		return nil, err
	}
	cert := GXPkcs10{}
	err = cert.init(key)
	return &cert, err
}

// String returns a human-readable string representation of the PKCS#10 CSR.
func (g *GXPkcs10) String() string {
	var bb strings.Builder
	bb.WriteString("PKCS #10 certificate request:\n")
	bb.WriteString("Version: ")
	bb.WriteString(g.version.String())
	bb.WriteString("\n")

	bb.WriteString("Subject: ")
	bb.WriteString(g.subject)
	bb.WriteString("\n")

	bb.WriteString("Algorithm: ")
	bb.WriteString(g.algorithm.String())
	bb.WriteString("\n")
	bb.WriteString("Public Key: ")
	bb.WriteString(PublicKeyToHex(g.publicKey))
	bb.WriteString("\n")
	bb.WriteString("Signature algorithm: ")
	bb.WriteString(g.signatureAlgorithm.String())
	bb.WriteString("\n")
	if g.signatureParameters != nil {
		bb.WriteString("Signature parameters: ")
		fmt.Fprint(&bb, g.signatureParameters)
		bb.WriteString("\n")
	}
	bb.WriteString("Signature: ")
	bb.WriteString(buffer.ToHex(g.signature, false))
	bb.WriteString("\n")
	return bb.String()
}

// Pkcs10CreateCertificateSigningRequest creates a new PKCS#10 CSR for the given key pair and subject.
//
// Parameters:
//
//	kp: Public/private key pair (public key is used inside the CSR).
//	subject: Distinguished name string (must include "CN=").
//
// Returns:
//
//	A signed PKCS#10 request.
func Pkcs10CreateCertificateSigningRequest(kp *GXKeyValuePair[*ecdsa.PublicKey, *ecdsa.PrivateKey], subject string) (*GXPkcs10, error) {
	if kp == nil || kp.Key == nil || kp.Key.Curve == nil || kp.Value == nil || kp.Value.Curve == nil {
		return nil, errors.New("missing CSR key pair")
	}
	if !strings.Contains(subject, "CN=") {
		return nil, errors.New("subject")
	}
	pkc10 := GXPkcs10{}
	pkc10.algorithm = enums.X9ObjectIdentifierIdECPublicKey
	pkc10.publicKey = kp.Key
	pkc10.subject = subject
	var alg enums.HashAlgorithm
	s, err := PublicKeyScheme(kp.Key)
	if err != nil {
		return nil, err
	}
	if s == enums.EccP256 {
		alg = enums.HashAlgorithmSha256WithEcdsa
	} else {
		alg = enums.HashAlgorithmSha384WithEcdsa
	}
	err = pkc10.Sign(kp.Value, alg)
	if err != nil {
		return nil, err
	}
	return &pkc10, nil
}

// GetCertificate requests signed certificates from the Gurux certificate server.
//
// Parameters:
//
//	address: Certificate server URL.
//	certifications: List of certificate signing requests with key usage options.
//
// Returns:
//
//	Signed X.509 certificates corresponding to the provided requests.
func (g *GXPkcs10) GetCertificate(address string, certifications []GXCertificateRequest) ([]GXx509Certificate, error) {
	var usage strings.Builder
	for _, it := range certifications {
		if usage.Len() != 0 {
			usage.WriteString(", ")
		}
		usage.WriteString("{\"KeyUsage\":")

		var keyUsageValue int
		switch it.CertificateType {
		case enums.CertificateTypeDigitalSignature:
			keyUsageValue = int(enums.KeyUsageDigitalSignature)
		case enums.CertificateTypeKeyAgreement:
			keyUsageValue = int(enums.KeyUsageKeyAgreement)
		case enums.CertificateTypeTLS:
			keyUsageValue = int(enums.KeyUsageDigitalSignature) | int(enums.KeyUsageKeyAgreement)
		default:
			return nil, fmt.Errorf("invalid certificate type")
		}
		fmt.Fprint(&usage, keyUsageValue)

		if it.ExtendedKeyUsage != enums.ExtendedKeyUsageNone {
			usage.WriteString(", \"ExtendedKeyUsage\":")
			fmt.Fprint(&usage, int(it.ExtendedKeyUsage))
		}
		usage.WriteString(", \"CSR\":\"")
		csr := it.Certificate.ToDer()
		usage.WriteString(csr)
		usage.WriteString("\"}")
	}

	requestBody := "{\"Certificates\":[" + usage.String() + "]}"

	req, err := http.NewRequest("POST", address, strings.NewReader(requestBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("server returned status code %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	str := string(body)
	pos := strings.Index(str, "[")
	if pos == -1 {
		return nil, fmt.Errorf("certificates are missing")
	}

	str = str[pos+2:]
	pos = strings.Index(str, "]")
	if pos == -1 {
		return nil, fmt.Errorf("certificates are missing")
	}

	str = str[:pos-1]
	parts := strings.FieldsFunc(str, func(r rune) bool {
		return r == '"' || r == ','
	})

	var certs []GXx509Certificate
	for i, certStr := range parts {
		if i >= len(certifications) {
			break
		}
		x509, err := X509CertificateFromDer(certStr)
		if err != nil {
			return nil, fmt.Errorf("failed to parse certificate: %w", err)
		}
		if !helpers.Compare(PublicKeyToBytes(certifications[i].Certificate.PublicKey()), PublicKeyToBytes(x509.PublicKey)) {
			return nil, fmt.Errorf("certificate signing request generated wrong public key")
		}
		certs = append(certs, *x509)
	}
	return certs, nil
}

// Load reads a PKCS#10 CSR from a PEM-formatted file.
//
// Parameters:
//
//	path: File path to the PEM (.csr) file.
//
// Returns:
//
//	A parsed PKCS#10 request.
func (g *GXPkcs10) Load(path string) (*GXPkcs10, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Pkcs10FromPem(string(data))
}

// Save writes the PKCS#10 CSR to a PEM file.
//
// Parameters:
//
//	path: File path to write.
func (g *GXPkcs10) Save(path string) error {
	ret, err := g.ToPem()
	if err != nil {
		return err
	}
	return os.WriteFile(path, []byte(ret), 0644)
}

// ToPem returns the CSR as a PEM-formatted string.
//
// Returns:
//
//	The PEM encoded CSR.
func (g *GXPkcs10) ToPem() (string, error) {
	data, err := g.Encoded()
	if err != nil {
		return "", err
	}
	// Preserve the single-line Base64 used by the Gurux CSR API.
	return "-----BEGIN CERTIFICATE REQUEST-----\n" + base64.StdEncoding.EncodeToString(data) +
		"\n-----END CERTIFICATE REQUEST-----\n", nil
}

// ToDer returns the CSR in Base64-encoded DER format.
//
// Returns:
//
//	Base64-encoded DER string.
func (g *GXPkcs10) ToDer() string {
	if g.rawData != nil {
		return base64.StdEncoding.EncodeToString([]byte(g.rawData))
	}
	ret, err := g.Encoded()
	if err != nil {
		return ""
	}
	return base64.StdEncoding.EncodeToString(ret)
}
