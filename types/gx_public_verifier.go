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
	"crypto/sha256"
	"crypto/sha512"

	"math/big"
)

type verificationPoint struct{ x, y *big.Int }

func validPoint(w int, q *verificationPoint) bool {
	if q == nil || q.x == nil || q.y == nil {
		return false
	}
	switch w {
	case 32:
		return elliptic.P256().IsOnCurve(q.x, q.y)
	case 48:
		return elliptic.P384().IsOnCurve(q.x, q.y)
	}
	return false
}

// VerifyDLMSHash verifies a DLMS fixed-width r || s signature.
func VerifyDLMSHash(x, y *big.Int, digest, signature []byte) bool {
	w := len(digest)
	if len(signature) != w*2 || !validPoint(w, &verificationPoint{x, y}) {
		return false
	}
	c := elliptic.P256()
	if w == 48 {
		c = elliptic.P384()
	}
	return ecdsa.Verify(&ecdsa.PublicKey{Curve: c, X: x, Y: y}, digest, new(big.Int).SetBytes(signature[:w]), new(big.Int).SetBytes(signature[w:]))
}

func verifyDLMSData(q *verificationPoint, width int, data, signature []byte) bool {
	if width == 32 {
		digest := sha256.Sum256(data)
		return VerifyDLMSHash(q.x, q.y, digest[:], signature)
	}
	if width == 48 {
		digest := sha512.Sum384(data)
		return VerifyDLMSHash(q.x, q.y, digest[:], signature)
	}
	return false
}
