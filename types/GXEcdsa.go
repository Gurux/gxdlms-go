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
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"fmt"

	"math/big"
	"strings"

	"github.com/Gurux/gxdlms-go/enums"
)

// GXEcdsa provides helpers for ECDSA signing, verification, and key agreement.
type GXEcdsa struct {
	// Public key.
	publicKey *ecdsa.PublicKey

	// Private key.
	privateKey *ecdsa.PrivateKey
}

// NewGXEcdsaFromPublicKey creates an ECDSA helper from an existing public key.
//
// The returned object can be used to verify signatures.
func NewGXEcdsaFromPublicKey(key *ecdsa.PublicKey) (*GXEcdsa, error) {
	ret := GXEcdsa{}
	ret.publicKey = key
	return &ret, nil
}

// NewGXEcdsaFromPrivateKey creates an ECDSA helper from a private key.
//
// The returned object can be used to sign and verify data.
func NewGXEcdsaFromPrivateKey(key *ecdsa.PrivateKey) (*GXEcdsa, error) {
	ret := GXEcdsa{}
	ret.privateKey = key
	return &ret, nil
}

// PublicKeyFromECDSAPrivate extracts the public key from an ECDSA private key.
func PublicKeyFromECDSAPrivate(priv *ecdsa.PrivateKey) (*ecdsa.PublicKey, error) {
	if priv == nil || gxWidth(priv.Curve) == 0 {
		return nil, errors.New("invalid key")
	}
	key, err := ecdsa.ParseRawPrivateKey(priv.Curve, PrivateKeyToBytes(priv))
	if err != nil {
		return nil, err
	}
	return &key.PublicKey, nil
}

// Sign computes an ECDSA signature over the provided data using the private key.
//
// The signature is returned as raw bytes in the form (r || s).
//
// Parameters:
//
//	data: Data to sign.
//
// Returns:
//
//	Signature bytes or an error.
func (g *GXEcdsa) Sign(data []byte) ([]byte, error) {
	if g.privateKey == nil {
		return nil, fmt.Errorf("invalid private key")
	}
	if gxWidth(g.privateKey.Curve) == 0 {
		return nil, errors.New("invalid curve")
	}
	var digest []byte
	switch g.privateKey.Curve.Params().BitSize {
	case 256:
		sum := sha256.Sum256(data)
		digest = sum[:]
	case 384:
		sum := sha512.Sum384(data)
		digest = sum[:]
	default:
		return nil, errors.New("unsupported ECC scheme")
	}
	return gxSign(g.privateKey, digest)
}

// GenerateSecret computes a shared secret using ECDH between the private key and the provided public key.
//
// Parameters:
//
//	publicKey: Public key to use in the key agreement.
//
// Returns:
//
//	Shared secret bytes or an error.
func (g *GXEcdsa) GenerateSecret(publicKey *ecdsa.PublicKey) ([]byte, error) {
	if g.privateKey == nil {
		return nil, errors.New("invalid private key")
	}
	if publicKey == nil {
		return nil, errors.New("invalid public key")
	}
	w := gxWidth(g.privateKey.Curve)
	if w == 0 || w != gxWidth(publicKey.Curve) {
		return nil, errors.New("curve mismatch")
	}
	own, err := g.privateKey.ECDH()
	if err != nil {
		return nil, err
	}
	peer, err := publicKey.ECDH()
	if err != nil {
		return nil, err
	}
	return own.ECDH(peer)
}

// GXEcdsaGenerateKeyPair generates a new ECDSA public/private key pair for the given curve scheme.
//
// Returns:
//
//	The generated public and private keys (wrapped in a key/value pair) or an error.
func GXEcdsaGenerateKeyPair(scheme enums.Ecc) (*GXKeyValuePair[*ecdsa.PublicKey, *ecdsa.PrivateKey], error) {

	var curve elliptic.Curve
	switch scheme {
	case enums.EccP256:
		curve = elliptic.P256()
	case enums.EccP384:
		curve = elliptic.P384()
	}
	w := gxWidth(curve)
	if w == 0 {
		return nil, errors.New("unsupported curve")
	}
	pk, err := ecdsa.GenerateKey(curve, rand.Reader)
	if err != nil {
		return nil, err
	}
	return NewGXKeyValuePair(&pk.PublicKey, pk), nil
}

// Verify checks whether the given signature is valid for the provided data.
//
// Parameters:
//
//	signature: Signature bytes in (r || s) form.
//	data: Data that was signed.
//
// Returns:
//
//	True if the signature is valid; otherwise false.
func (g *GXEcdsa) Verify(signature []byte, data []byte) (bool, error) {
	if g.publicKey == nil {
		if g.privateKey == nil {
			return false, fmt.Errorf("invalid private key")
		}
		var err error
		g.publicKey, err = PublicKeyFromECDSAPrivate(g.privateKey)
		if err != nil {
			return false, err
		}
	}
	var digest []byte
	var size int
	sc, err := PublicKeyScheme(g.publicKey)
	if err != nil {
		return false, err
	}
	switch sc {
	case enums.EccP256:
		sum := sha256.Sum256(data)
		//Convert array to slice ([]byte).
		digest = sum[:]
		size = 32
	case enums.EccP384:
		sum := sha512.Sum384(data)
		//Convert array to slice ([]byte).
		digest = sum[:]
		size = 48
	default:
		return false, errors.New("unsupported ECC scheme")
	}
	if len(signature) != 2*size {
		return false, errors.New("invalid plain ECDSA signature length")
	}
	return VerifyDLMSHash(g.publicKey.X, g.publicKey.Y, digest, signature), nil
}

// PublicKeyScheme returns the public key scheme.
func PublicKeyScheme(key *ecdsa.PublicKey) (enums.Ecc, error) {
	switch key.Curve.Params().BitSize {
	case 256:
		return enums.EccP256, nil
	case 384:
		return enums.EccP384, nil
	default:
		return enums.EccP256, errors.New("unsupported ECC scheme")
	}
}

// PrivateKeyScheme returns the private key scheme.
func PrivateKeyScheme(key *ecdsa.PrivateKey) (enums.Ecc, error) {
	switch key.Curve.Params().BitSize {
	case 256:
		return enums.EccP256, nil
	case 384:
		return enums.EccP384, nil
	default:
		return enums.EccP256, errors.New("unsupported ECC scheme")
	}
}

// PrivateKeyFromRawBytes parses a private key from raw bytes.
func PrivateKeyFromRawBytes(raw []byte) (*ecdsa.PrivateKey, error) {
	var curve elliptic.Curve
	switch 8 * len(raw) {
	case 256:
		curve = elliptic.P256()
	case 384:
		curve = elliptic.P384()
	default:
		return nil, errors.New("unsupported ECC scheme")
	}
	return ecdsa.ParseRawPrivateKey(curve, raw)
}

// PublicKeyFromRawBytes parses a public key from raw bytes.
func PublicKeyFromRawBytes(raw []byte) (*ecdsa.PublicKey, error) {
	var curve elliptic.Curve
	switch len(raw) {
	case 65, 64:
		//Compression tag is not send in DLMS messages and size is 64.
		curve = elliptic.P256()
	case 97, 96:
		//Compression tag is not send in DLMS messages and size is 96.
		curve = elliptic.P384()
	default:
		return nil, errors.New("unsupported ECC scheme")
	}
	w := gxWidth(curve)
	if len(raw) == 2*w+1 {
		if raw[0] != 4 {
			return nil, errors.New("invalid point prefix")
		}
		raw = raw[1:]
	}
	q := &verificationPoint{new(big.Int).SetBytes(raw[:w]), new(big.Int).SetBytes(raw[w:])}
	if !validPoint(w, q) {
		return nil, errors.New("invalid EC point")
	}
	return &ecdsa.PublicKey{Curve: curve, X: q.x, Y: q.y}, nil
}

// PrivateKeyToBytes encodes the private key as bytes.
func PrivateKeyToBytes(priv *ecdsa.PrivateKey) []byte {
	if priv == nil {
		return nil
	}
	w := gxWidth(priv.Curve)
	if w == 0 || priv.D == nil || priv.D.Sign() <= 0 || priv.D.Cmp(priv.Curve.Params().N) >= 0 {
		return nil
	}
	return priv.D.FillBytes(make([]byte, w))
}

// PublicKeyToBytes returns the fixed-width X coordinate of the public key.
func PublicKeyToBytes(pub *ecdsa.PublicKey) []byte {
	if pub == nil {
		return nil
	}
	w := gxWidth(pub.Curve)
	if !validPoint(w, &verificationPoint{pub.X, pub.Y}) {
		return nil
	}
	return pub.X.FillBytes(make([]byte, w))
}

// PrivateKeyToHex encodes the private key as hex.
func PrivateKeyToHex(value *ecdsa.PrivateKey) string {
	return strings.ToUpper(hex.EncodeToString(PrivateKeyToBytes(value)))
}

// PublicKeyToHex encodes the public key's X coordinate as hex.
func PublicKeyToHex(value *ecdsa.PublicKey) string {
	return strings.ToUpper(hex.EncodeToString(PublicKeyToBytes(value)))
}

func gxWidth(curve elliptic.Curve) int {
	switch curve {
	case elliptic.P256():
		return 32
	case elliptic.P384():
		return 48
	}
	return 0
}

// gxSign encodes the two signature integers in DLMS wire format.
func gxSign(key *ecdsa.PrivateKey, digest []byte) ([]byte, error) {
	w := len(digest)
	if gxWidth(key.Curve) != w || PrivateKeyToBytes(key) == nil {
		return nil, errors.New("invalid signing key")
	}
	r, s, err := ecdsa.Sign(rand.Reader, key, digest)
	if err != nil {
		return nil, err
	}
	raw := make([]byte, 2*w)
	r.FillBytes(raw[:w])
	s.FillBytes(raw[w:])
	return raw, nil
}
