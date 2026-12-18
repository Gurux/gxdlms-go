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

// Package gxaes implements the AES blocks and 96-bit GCM profile used by DLMS.
package gxaes

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/binary"
	"errors"
)

// BlockSize is the number of octets in a single AES block.
const BlockSize = aes.BlockSize

// Cipher uses the DLMS 96-bit GCM tag and the protocol's 32-bit counter.
type Cipher struct{ cipher.Block }

// NewCipher initializes AES with a 16-, 24- or 32-byte key.
// It returns an error for an unsupported key length.
func NewCipher(key []byte) (*Cipher, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return &Cipher{block}, nil
}

// Counter XORs src into dst using the 16-byte initial counter iv.
// Only the low 32 bits increment. The caller must prevent counter reuse and
// provide at least len(src) writable bytes. Exact in-place operation is allowed.
func (c *Cipher) Counter(dst, src, iv []byte) {
	var counter, block [16]byte
	copy(counter[:], iv)
	for len(src) > 0 {
		c.Encrypt(block[:], counter[:])
		n := min(16, len(src))
		for i := 0; i < n; i++ {
			dst[i] = src[i] ^ block[i]
		}
		dst, src = dst[n:], src[n:]
		binary.BigEndian.PutUint32(counter[12:], binary.BigEndian.Uint32(counter[12:])+1)
	}
}

// Seal returns ciphertext followed by the 12-byte DLMS authentication tag.
// The nonce must be 12 bytes and unique for this key. The aad is not encrypted.
func (c *Cipher) Seal(nonce, plain, aad []byte) []byte {
	gcm, err := cipher.NewGCMWithTagSize(c.Block, 12)
	if err != nil {
		panic(err)
	}
	return gcm.Seal(nil, nonce, plain, aad)
}

// Open verifies packet and aad using the 12-byte nonce and trailing tag.
// It returns newly allocated plaintext or an error without unauthenticated output.
func (c *Cipher) Open(nonce, packet, aad []byte) ([]byte, error) {
	if len(nonce) != 12 || len(packet) < 12 {
		return nil, errors.New("invalid DLMS GCM packet")
	}
	gcm, err := cipher.NewGCMWithTagSize(c.Block, 12)
	if err != nil {
		return nil, err
	}
	return gcm.Open(nil, nonce, packet, aad)
}
