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
package dlms

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/binary"
	"fmt"
	"math/big"
	"strings"

	"github.com/Gurux/gxdlms-go/internal"

	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/secure"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
)

// protectionEnvelope retains the encoded header because both the signature and
// general-ciphering authentication bind its length octets as well as its values.
type protectionEnvelope struct {
	command                                                        enums.Command
	transaction, originator, recipient, dateTime, otherInformation []byte
	header, content, signature, keyData                            []byte
	scheme                                                         byte
}

func parseProtectionEnvelope(packet []byte) (*protectionEnvelope, error) {
	data := types.NewGXByteBufferWithData(packet)
	command, err := data.Uint8()
	if err != nil {
		return nil, err
	}
	e := &protectionEnvelope{command: enums.Command(command)}
	if e.command != enums.CommandGeneralCiphering && e.command != enums.CommandGeneralSigning {
		return nil, fmt.Errorf("not an asymmetric protection envelope")
	}
	read := func() ([]byte, error) {
		length, err := types.GetObjectCount(data)
		if err != nil {
			return nil, err
		}
		if length < 0 || length > data.Available() {
			return nil, fmt.Errorf("truncated protection field")
		}
		v := make([]byte, length)
		return v, data.Get(v)
	}
	fields := []*[]byte{&e.transaction, &e.originator, &e.recipient, &e.dateTime, &e.otherInformation}
	for _, field := range fields {
		value, err := read()
		if err != nil {
			return nil, err
		}
		*field = value
	}
	if len(e.transaction) > 8 || len(e.originator) != 8 || len(e.recipient) != 8 || (len(e.dateTime) != 0 && len(e.dateTime) != 12) {
		return nil, fmt.Errorf("invalid protection header")
	}
	e.header = append([]byte(nil), packet[1:data.Position()]...)
	if e.command == enums.CommandGeneralCiphering {
		present, err := data.Uint8()
		if err != nil {
			return nil, err
		}
		if present > 1 {
			return nil, fmt.Errorf("invalid key-info presence")
		}
		if present == 1 {
			choice, err := data.Uint8()
			if err != nil {
				return nil, err
			}
			if choice != 2 {
				return nil, fmt.Errorf("unsupported key-info choice: %d", choice)
			}
			length, err := types.GetObjectCount(data)
			if err != nil || length != 1 {
				return nil, fmt.Errorf("invalid key-parameters length")
			}
			e.scheme, err = data.Uint8()
			if err != nil {
				return nil, err
			}
			if e.scheme != 1 && e.scheme != 2 {
				return nil, fmt.Errorf("unsupported key agreement scheme")
			}
			e.keyData, err = read()
			if err != nil {
				return nil, err
			}
		}
	}
	e.content, err = read()
	if err != nil {
		return nil, err
	}
	if len(e.content) == 0 {
		return nil, fmt.Errorf("empty protected content")
	}
	if e.command == enums.CommandGeneralSigning {
		e.signature, err = read()
		if err != nil {
			return nil, err
		}
		if len(e.signature) != 64 && len(e.signature) != 96 {
			return nil, fmt.Errorf("invalid signature length")
		}
	}
	if data.Available() != 0 {
		return nil, fmt.Errorf("extra protection envelope data")
	}
	return e, nil
}

// verifyProtectionSignature verifies the DLMS raw r||s signature rather than an
// ASN.1 signature. The curve determines the suite-specific message digest.
func verifyProtectionSignature(key *ecdsa.PublicKey, signature, message []byte) bool {
	if key == nil || key.Curve == nil {
		return false
	}
	width := (key.Curve.Params().BitSize + 7) / 8
	if len(signature) != 2*width {
		return false
	}
	var digest []byte
	switch width {
	case 32:
		sum := sha256.Sum256(message)
		digest = sum[:]
	case 48:
		sum := sha512.Sum384(message)
		digest = sum[:]
	default:
		return false
	}
	return ecdsa.Verify(key, digest, new(big.Int).SetBytes(signature[:width]), new(big.Int).SetBytes(signature[width:]))
}

// DecryptPDU authenticates and decrypts a protected PDU using the translator's
// configured keys or callbacks. Signature and authentication failures return an
// error and never expose plaintext. It does not update a connection counter.
func (g *GXDLMSTranslator) DecryptPDU(packet []byte) ([]byte, error) {
	if len(packet) == 0 {
		return nil, fmt.Errorf("empty protected PDU")
	}
	conf := settings.NewGXDLMSSettingsWithParams(false, true, enums.InterfaceTypePDU, nil)
	g.GetCiphering(conf, true)
	if g.OnCrypto != nil {
		if value := conf.Crypt(enums.CertificateTypeDigitalSignature, packet, false, enums.CryptoKeyTypeBlockCipher); value != nil {
			return append([]byte(nil), value...), nil
		}
	}
	if enums.Command(packet[0]) != enums.CommandGeneralSigning && enums.Command(packet[0]) != enums.CommandGeneralCiphering {
		key := g.blockCipherKey
		if enums.Command(packet[0]) == enums.CommandGeneralDedCiphering && len(g.dedicatedKey) > 0 {
			key = g.dedicatedKey
		}
		p := settings.NewAesGcmParameter3(conf, g.serverSystemTitle, key, g.authenticationKey)
		if len(p.SystemTitle()) == 0 {
			if err := p.SetSystemTitle(g.systemTitle); err != nil {
				return nil, err
			}
		}
		return secure.Decrypt(p, types.NewGXByteBufferWithData(packet))
	}
	e, err := parseProtectionEnvelope(packet)
	if err != nil {
		return nil, err
	}
	if len(g.serverSystemTitle) > 0 && !bytes.Equal(g.serverSystemTitle, e.originator) {
		return nil, fmt.Errorf("originator system title mismatch")
	}
	if len(g.systemTitle) > 0 && !bytes.Equal(g.systemTitle, e.recipient) {
		return nil, fmt.Errorf("recipient system title mismatch")
	}
	if e.command == enums.CommandGeneralSigning {
		key, ok := conf.GetKey(enums.CertificateTypeDigitalSignature, e.originator, false).(*ecdsa.PublicKey)
		if !ok || key == nil {
			return nil, fmt.Errorf("missing signing public key")
		}
		message := append(append([]byte(nil), e.header...), e.content...)
		if !verifyProtectionSignature(key, e.signature, message) {
			return nil, fmt.Errorf("invalid general-signing signature")
		}
		expected := enums.SecuritySuite1
		if len(e.signature) == 96 {
			expected = enums.SecuritySuite2
		}
		if expected != g.SecuritySuite {
			return nil, fmt.Errorf("signing security suite mismatch")
		}
		if !IsCiphered(e.content[0]) {
			return append([]byte(nil), e.content...), nil
		}
		p := settings.NewAesGcmParameter3(conf, e.originator, g.blockCipherKey, g.authenticationKey)
		return secure.Decrypt(p, types.NewGXByteBufferWithData(e.content))
	}
	key := g.blockCipherKey
	if e.scheme != 0 {
		private, ok := conf.GetKey(enums.CertificateTypeKeyAgreement, e.recipient, true).(*ecdsa.PrivateKey)
		if !ok || private == nil {
			return nil, fmt.Errorf("missing agreement private key")
		}
		var public *ecdsa.PublicKey
		width := 32
		curve := elliptic.P256()
		if g.SecuritySuite == enums.SecuritySuite2 {
			width = 48
			curve = elliptic.P384()
		}
		if e.scheme == 1 {
			if len(e.keyData) != width*4 {
				return nil, fmt.Errorf("invalid ephemeral key data")
			}
			peer, ok := conf.GetKey(enums.CertificateTypeDigitalSignature, e.originator, false).(*ecdsa.PublicKey)
			if !ok || peer == nil {
				return nil, fmt.Errorf("missing ephemeral signing key")
			}
			signed := append([]byte{e.scheme}, e.keyData[:width*2]...)
			if !verifyProtectionSignature(peer, e.keyData[width*2:], signed) {
				return nil, fmt.Errorf("invalid ephemeral public key signature")
			}
			point := append([]byte{4}, e.keyData[:width*2]...)
			public, err = ecdsa.ParseUncompressedPublicKey(curve, point)
			if err != nil {
				return nil, fmt.Errorf("invalid ephemeral public key: %w", err)
			}

		} else {
			if len(e.keyData) != 0 {
				return nil, fmt.Errorf("unexpected static key data")
			}
			public, ok = conf.GetKey(enums.CertificateTypeKeyAgreement, e.originator, false).(*ecdsa.PublicKey)
			if !ok || public == nil {
				return nil, fmt.Errorf("missing agreement public key")
			}
		}
		local, err := private.ECDH()
		if err != nil {
			return nil, err
		}
		peer, err := public.ECDH()
		if err != nil {
			return nil, err
		}
		secret, err := local.ECDH(peer)
		if err != nil {
			return nil, err
		}
		algorithm := byte(0)
		if g.SecuritySuite == enums.SecuritySuite2 {
			algorithm = 1
		}
		context := append([]byte{0, 0, 0, 1}, secret...)
		context = append(context, 0x60, 0x85, 0x74, 5, 8, 3, algorithm)
		context = append(context, e.originator...)
		if e.scheme == 2 {
			context = append(context, byte(len(e.transaction)))
			context = append(context, e.transaction...)
		}
		context = append(context, e.recipient...)
		switch g.SecuritySuite {
		case enums.SecuritySuite1:
			sum := sha256.Sum256(context)
			key = append([]byte(nil), sum[:16]...)
		case enums.SecuritySuite2:
			sum := sha512.Sum384(context)
			key = append([]byte(nil), sum[:32]...)
		default:
			return nil, fmt.Errorf("key agreement requires security suite 1 or 2")
		}
	}
	return decryptGeneralContent(e.content, e.header, e.originator, key, g.authenticationKey, g.SecuritySuite)
}

// decryptGeneralContent authenticates the general header in addition to the
// security control and authentication key, as required by general-ciphering.
func decryptGeneralContent(content, header, title, key, authentication []byte, suite enums.SecuritySuite) ([]byte, error) {
	if len(content) < 5 || len(title) != 8 {
		return nil, fmt.Errorf("invalid protected content")
	}
	control := content[0]
	if control&0x0f != byte(suite) || control&0xc0 != 0 {
		return nil, fmt.Errorf("security control mismatch")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	nonce := append(append([]byte(nil), title...), content[1:5]...)
	body := content[5:]
	aad := append([]byte{control}, authentication...)
	aad = append(aad, header...)
	gcm, err := cipher.NewGCMWithTagSize(block, 12)
	if err != nil {
		return nil, err
	}
	switch enums.Security(control & 0x30) {
	case enums.SecurityAuthenticationEncryption:
		return gcm.Open(nil, nonce, body, aad)
	case enums.SecurityAuthentication:
		if len(body) < 12 {
			return nil, fmt.Errorf("missing authentication tag")
		}
		plain := body[:len(body)-12]
		aad = append(aad, plain...)
		if _, err = gcm.Open(nil, nonce, body[len(body)-12:], aad); err != nil {
			return nil, err
		}
		return append([]byte(nil), plain...), nil
	case enums.SecurityEncryption:
		counter := make([]byte, 16)
		copy(counter, nonce)
		binary.BigEndian.PutUint32(counter[12:], 2)
		plain := make([]byte, len(body))
		cipher.NewCTR(block, counter).XORKeyStream(plain, body)
		return plain, nil
	default:
		return nil, fmt.Errorf("missing content security")
	}
}

// appendAsymmetricComment exposes plaintext only after native verification.
func (g *GXDLMSTranslator) appendAsymmetricComment(ctx *pduToXMLContext) error {
	if !g.Comments {
		return nil
	}
	configured := g.OnKeys != nil || g.OnCrypto != nil
	if ctx.cmd == enums.CommandGeneralSigning {
		configured = configured || (g.SigningKeyPair != nil && g.SigningKeyPair.Key != nil)
	} else {
		configured = configured || (g.KeyAgreementKeyPair != nil && g.KeyAgreementKeyPair.Value != nil)
	}
	if !configured {
		return nil
	}
	plain, err := g.DecryptPDU(ctx.value.Array())
	if err != nil {
		return err
	}
	x := settings.NewGXDLMSTranslatorStructure(g.outputType, true, g.Hex, g.ShowStringAsHex, false, g.tags)
	rendered, err := g.pduToXml(x, types.NewGXByteBufferWithData(plain), true, true, true, nil)
	if err != nil {
		return err
	}
	ctx.xml.AppendComment("Decrypt data: " + types.ToHex(plain, true) + "\r\n" + strings.ReplaceAll(rendered, "--", "- -"))
	return nil
}

// signingToXML validates the complete envelope before emitting its fields.
func (g *GXDLMSTranslator) signingToXML(ctx *pduToXMLContext) error {
	e, err := parseProtectionEnvelope(ctx.value.Array())
	if err != nil {
		return err
	}
	if err = g.appendAsymmetricComment(ctx); err != nil {
		return err
	}
	x := ctx.xml
	x.AppendStartTag(int(ctx.cmd), "", "", false)
	for _, field := range []struct {
		tag   internal.TranslatorTags
		value []byte
	}{{internal.TranslatorTagsTransactionId, e.transaction}, {internal.TranslatorTagsOriginatorSystemTitle, e.originator}, {internal.TranslatorTagsRecipientSystemTitle, e.recipient}, {internal.TranslatorTagsDateTime, e.dateTime}, {internal.TranslatorTagsOtherInformation, e.otherInformation}, {internal.TranslatorTagsContent, e.content}, {internal.TranslatorTagsSignature, e.signature}} {
		x.AppendLineFromTag(int(field.tag), "", types.ToHex(field.value, false))
	}
	x.AppendEndTag(int(ctx.cmd), false)
	return ctx.value.SetPosition(ctx.value.Size())
}

// EncryptPDU applies the configured symmetric protection to one clear PDU.
// The invocation counter belongs to the translator and is copied into the
// packet; callers advance it when translating successive independent messages.
func (g *GXDLMSTranslator) EncryptPDU(plain []byte) ([]byte, error) {
	if len(plain) == 0 {
		return nil, fmt.Errorf("empty PDU")
	}
	if g.Security == enums.SecurityNone {
		return append([]byte(nil), plain...), nil
	}
	command := enums.Command(plain[0])
	tag, err := getGloMessage(command)
	if err != nil {
		return nil, err
	}
	key := g.blockCipherKey
	if g.UseGeneralProtection {
		tag = byte(enums.CommandGeneralGloCiphering)
	}
	if len(g.dedicatedKey) > 0 {
		key = g.dedicatedKey
		if g.UseGeneralProtection {
			tag = byte(enums.CommandGeneralDedCiphering)
		} else {
			tag, err = getDedMessage(command)
			if err != nil {
				return nil, err
			}
		}
	}
	conf := settings.NewGXDLMSSettingsWithParams(false, true, enums.InterfaceTypePDU, nil)
	g.GetCiphering(conf, true)
	if g.OnCrypto != nil {
		if result := conf.Crypt(enums.CertificateTypeDigitalSignature, plain, true, enums.CryptoKeyTypeBlockCipher); result != nil {
			return result, nil
		}
	}
	parameter := settings.NewAesGcmParameter(tag, conf, g.Security, g.SecuritySuite, uint64(g.InvocationCounter), g.systemTitle, key, g.authenticationKey)
	return secure.Encrypt(parameter, plain)
}
