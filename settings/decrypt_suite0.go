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
//  1. GNU General Public License, version 2 only (GPL-2.0-only).
//     See the LICENSE file included with this distribution.
//
//  2. A commercial license granted by Gurux Ltd under a separate written
//     agreement. Use under this option requires a valid commercial license
//     and is governed by the terms of that agreement.
//
// If you have not obtained a commercial license from Gurux Ltd,
// use of this software is governed by GPL-2.0-only.
//
// Commercial licensing: https://www.gurux.fi/
//
// SPDX-License-Identifier: GPL-2.0-only OR LicenseRef-Gurux-Commercial
// --------------------------------------------------------------------------
package settings

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/binary"
	"errors"

	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/types"
)

// decryptSuite0 handles symmetric AES-GCM protection for suites 0, 1 and 2.
// It authenticates before exposing plaintext or advancing replay state.
func decryptSuite0(p *AesGcmParameter, data *types.GXByteBuffer) ([]byte, error) {
	if data == nil {
		return nil, errors.New("missing ciphered data")
	}
	var body []byte
	sc := securityControl(p)
	if p.Type == CountTypePacket {
		tag, err := data.Uint8()
		if err != nil {
			return nil, err
		}
		if tag == 0xdb || tag == 0xdc {
			n, err := types.GetObjectCount(data)
			if err != nil || n != 8 {
				return nil, errors.New("invalid system title")
			}
			title := make([]byte, n)
			if err = data.Get(title); err != nil {
				return nil, err
			}
			if p.Settings != nil && p.Settings.IsServer() && len(p.SystemTitle()) != 0 && !bytes.Equal(title, p.SystemTitle()) {
				return nil, errors.New("unexpected originator title")
			}
			if err := p.SetSystemTitle(title); err != nil {
				return nil, err
			}
		}
		length, err := types.GetObjectCount(data)
		if err != nil || length != data.Available() || length < 5 {
			return nil, errors.New("invalid ciphered length")
		}
		sc, err = data.Uint8()
		if err != nil {
			return nil, err
		}
		if sc&0x0f != byte(p.SecuritySuite) || sc&0x0f > 2 || sc&0x40 != 0 {
			return nil, errors.New("unsupported security suite or flags")
		}
		p.Compression = sc&0x80 != 0
		if err := p.SetSecurity(enums.Security(sc & 0x30)); err != nil {
			return nil, err
		}
		if p.Settings != nil && p.Settings.IsServer() {
			policy := p.Settings.Cipher.SecurityPolicy()
			if (policy&enums.SecurityPolicyAuthenticated != 0 || policy&enums.SecurityPolicyAuthenticatedRequest != 0) && sc&0x10 == 0 || (policy&enums.SecurityPolicyEncrypted != 0 || policy&enums.SecurityPolicyEncryptedRequest != 0) && sc&0x20 == 0 {
				return nil, errors.New("security policy mismatch")
			}
		}
		ic, err := data.Uint32()
		if err != nil {
			return nil, err
		}
		p.InvocationCounter = uint64(ic)
	}
	body = make([]byte, data.Available())
	if err := data.Get(body); err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(p.BlockCipherKey())
	if err != nil {
		return nil, err
	}
	nonce, err := nonceFrom(p)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCMWithTagSize(block, 12)
	if err != nil {
		return nil, err
	}
	var plain []byte
	switch p.Security() {
	case enums.SecurityAuthentication:
		if len(body) < 12 {
			return nil, errors.New("missing authentication tag")
		}
		plain = body[:len(body)-12]
		if _, err = gcm.Open(nil, nonce, body[len(body)-12:], buildAAD(sc, p.AuthenticationKey(), plain, p.Security())); err != nil {
			return nil, err
		}
	case enums.SecurityAuthenticationEncryption:
		plain, err = gcm.Open(nil, nonce, body, buildAAD(sc, p.AuthenticationKey(), nil, p.Security()))
		if err != nil {
			return nil, err
		}
	case enums.SecurityEncryption:
		counter := make([]byte, 16)
		copy(counter, nonce)
		binary.BigEndian.PutUint32(counter[12:], 2)
		plain = make([]byte, len(body))
		cipher.NewCTR(block, counter).XORKeyStream(plain, body)
	default:
		return nil, errors.New("invalid security control")
	}
	if p.Type == CountTypePacket && p.Settings != nil && p.Settings.IsServer() {
		if p.InvocationCounter >= 0xffffffff {
			return nil, errors.New("invocation counter exhausted")
		}
		if p.InvocationCounter < p.Settings.ExpectedInvocationCounter() {
			return nil, errors.New("invocation counter replay")
		}
		p.Settings.SetExpectedInvocationCounter(p.InvocationCounter + 1)
	}
	return plain, nil
}
