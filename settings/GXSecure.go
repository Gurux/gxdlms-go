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
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdsa"
	"crypto/md5"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/binary"
	"errors"
	"fmt"
	"io"

	"github.com/Gurux/gxcommon-go"
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal/log"
	"github.com/Gurux/gxdlms-go/types"
)

// AesEncrypt encrypts data with AES.
func AesEncrypt(data []byte, secret []byte) ([]byte, error) {
	return ecbCrypt(data, secret, true)
}

// AesDecrypt decrypts data with AES.
func AesDecrypt(data []byte, secret []byte) ([]byte, error) {
	return ecbCrypt(data, secret, false)
}

func ecbCrypt(data []byte, secret []byte, encrypt bool) ([]byte, error) {
	if len(data)%aes.BlockSize != 0 {
		return nil, fmt.Errorf("invalid AES-ECB input length %d", len(data))
	}
	if len(secret) == 0 {
		return nil, errors.New("secret is empty")
	}
	key := make([]byte, 16)
	copy(key, secret)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	out := make([]byte, len(data))
	for i := 0; i < len(data); i += aes.BlockSize {
		if encrypt {
			block.Encrypt(out[i:i+aes.BlockSize], data[i:i+aes.BlockSize])
		} else {
			block.Decrypt(out[i:i+aes.BlockSize], data[i:i+aes.BlockSize])
		}
	}
	return out, nil
}

// Secure computes the authentication response for a challenge.
func Secure(conf *GXDLMSSettings, cipher GXICipher, ic uint32, data []byte, secret []byte) ([]byte, error) {
	if conf == nil {
		return nil, errors.New("settings is nil")
	}
	switch conf.Authentication {
	case enums.AuthenticationHigh:
		return AesEncrypt(data, secret)
	case enums.AuthenticationHighMD5:
		h := md5.Sum(appendBytes(data, secret))
		return h[:], nil
	case enums.AuthenticationHighSHA1:
		h := sha1.Sum(appendBytes(data, secret))
		return h[:], nil
	case enums.AuthenticationHighSHA256:
		h := sha256.Sum256(appendBytes(secret, data))
		return h[:], nil
	case enums.AuthenticationHighGMAC:
		if cipher == nil {
			return nil, errors.New("cipher is nil")
		}
		p := NewAesGcmParameter(0, conf, enums.SecurityAuthentication, cipher.SecuritySuite(), uint64(ic), secret, cipher.BlockCipherKey(), cipher.AuthenticationKey())
		p.Type = CountTypeTag
		tag, err := EncryptAesGcm(p, data)
		if err != nil {
			return nil, err
		}
		out := types.NewGXByteBuffer()
		_ = out.SetUint8(byte(enums.SecurityAuthentication) | byte(cipher.SecuritySuite()))
		_ = out.SetUint32(ic)
		_ = out.Set(tag)
		return out.Array(), nil
	case enums.AuthenticationHighECDSA:
		if cipher == nil {
			return nil, errors.New("cipher is nil")
		}
		kp := cipher.SigningKeyPair()
		if kp.Value == nil {
			return nil, errors.New("signing key is not set")
		}
		sig, err := types.NewGXEcdsaFromPrivateKey(kp.Value)
		if err != nil {
			return nil, err
		}
		return sig.Sign(secret)
	default:
		return data, nil
	}
}

func appendBytes(a []byte, b []byte) []byte {
	out := make([]byte, 0, len(a)+len(b))
	out = append(out, a...)
	out = append(out, b...)
	return out
}

// GenerateChallenge generates an authentication challenge.
func GenerateChallenge(authentication enums.Authentication, size byte) []byte {
	randReader := rand.Reader
	length := int(size)
	if size == 0 || (size == 16 && authentication == enums.AuthenticationHighECDSA) {
		if authentication == enums.AuthenticationHighECDSA {
			length = 32 + pseudoRand(randReader, 32)
		} else {
			length = 8 + pseudoRand(randReader, 57)
		}
	}
	ret := make([]byte, length)
	for i := range ret {
		ret[i] = byte(pseudoRand(randReader, 0x7A))
	}
	return ret
}

func pseudoRand(r io.Reader, max int) int {
	if max <= 1 {
		return 0
	}
	b := make([]byte, 1)
	_, _ = io.ReadFull(r, b)
	return int(b[0]) % max
}

// GenerateKDF derives key material for the selected security suite.
func GenerateKDF(securitySuite enums.SecuritySuite, z []byte, otherInfo []byte) ([]byte, error) {
	bb := types.NewGXByteBuffer()
	err := bb.SetUint32(1)
	if err != nil {
		return nil, err
	}
	err = bb.Set(z)
	if err != nil {
		return nil, err
	}
	err = bb.Set(otherInfo)
	if err != nil {
		return nil, err
	}
	switch securitySuite {
	case enums.SecuritySuite1:
		h := sha256.Sum256(bb.Array())
		return h[:], nil
	case enums.SecuritySuite2:
		h := sha512.Sum384(bb.Array())
		return h[:], nil
	default:
		return nil, fmt.Errorf("invalid security suite: %v", securitySuite)
	}
}

// GenerateKDFWithInfo derives key material using the supplied context.
func GenerateKDFWithInfo(securitySuite enums.SecuritySuite, z []byte, algorithmID enums.AlgorithmID, partyUInfo []byte, partyVInfo []byte, suppPubInfo []byte, suppPrivInfo []byte) ([]byte, error) {
	bb := types.NewGXByteBuffer()
	_ = bb.Set([]byte{0x60, 0x85, 0x74, 0x05, 0x08, 0x03, byte(algorithmID)})
	_ = bb.Set(partyUInfo)
	_ = bb.Set(partyVInfo)
	if len(suppPubInfo) != 0 {
		_ = bb.Set(suppPubInfo)
	}
	if len(suppPrivInfo) != 0 {
		_ = bb.Set(suppPrivInfo)
	}
	return GenerateKDF(securitySuite, z, bb.Array())
}

func securityControl(param *AesGcmParameter) byte {
	sc := byte(param.Security()) | byte(param.SecuritySuite)
	if param.Broadcast {
		sc |= 0x40
	}
	if param.Compression {
		sc |= 0x80
	}
	return sc
}

func invocationCounterBytes(counter uint64) []byte {
	b := make([]byte, 4)
	binary.BigEndian.PutUint32(b, uint32(counter))
	return b
}

func nonceFrom(param *AesGcmParameter) ([]byte, error) {
	if param.InvocationCounter > 0xffffffff {
		return nil, errors.New("invocation counter exhausted")
	}
	if len(param.SystemTitle()) != 8 {
		return nil, errors.New("invalid system title length")
	}
	nonce := make([]byte, 12)
	copy(nonce, param.SystemTitle())
	binary.BigEndian.PutUint32(nonce[8:], uint32(param.InvocationCounter))
	return nonce, nil
}

func buildAAD(sc byte, authKey []byte, data []byte, sec enums.Security) []byte {
	aad := make([]byte, 0, 1+len(authKey)+len(data))
	aad = append(aad, sc)
	aad = append(aad, authKey...)
	if sec == enums.SecurityAuthentication {
		aad = append(aad, data...)
	}
	return aad
}

// EncryptAesGcm protects a message using AES-GCM.
func EncryptAesGcm(param *AesGcmParameter, plainText []byte) ([]byte, error) {
	if param == nil {
		return nil, errors.New("param is nil")
	}
	sc := securityControl(param)
	param.CountTag = nil

	block, err := aes.NewCipher(param.BlockCipherKey())
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCMWithTagSize(block, 12)
	if err != nil {
		return nil, err
	}
	nonce, err := nonceFrom(param)
	if err != nil {
		return nil, err
	}
	aad := buildAAD(sc, param.AuthenticationKey(), plainText, param.Security())

	out := types.NewGXByteBuffer()
	if param.Type == CountTypePacket {
		_ = out.SetUint8(sc)
		_ = out.Set(invocationCounterBytes(param.InvocationCounter))
	}

	switch param.Security() {
	case enums.SecurityAuthentication:
		tag := gcm.Seal(nil, nonce, nil, aad)
		param.CountTag = tag
		if param.Type == CountTypePacket || (param.Type&CountTypeData) != 0 {
			_ = out.Set(plainText)
		}
		if param.Type == CountTypePacket || (param.Type&CountTypeTag) != 0 {
			_ = out.Set(tag)
		}
	case enums.SecurityEncryption:
		counter := make([]byte, 16)
		copy(counter, nonce)
		binary.BigEndian.PutUint32(counter[12:], 2)
		encrypted := make([]byte, len(plainText))
		cipher.NewCTR(block, counter).XORKeyStream(encrypted, plainText)
		if param.Type == CountTypePacket || param.Type&CountTypeData != 0 {
			_ = out.Set(encrypted)
		}
	case enums.SecurityAuthenticationEncryption:
		full := gcm.Seal(nil, nonce, plainText, aad)
		ct := full[:len(full)-12]
		tag := full[len(full)-12:]
		param.CountTag = tag
		if param.Type == CountTypePacket {
			_ = out.Set(ct)
			_ = out.Set(tag)
		} else {
			if (param.Type & CountTypeData) != 0 {
				_ = out.Set(ct)
			}
			if (param.Type & CountTypeTag) != 0 {
				_ = out.Set(tag)
			}
		}
	case enums.SecurityNone:
		_ = out.Set(plainText)
	default:
		return nil, fmt.Errorf("invalid security: %v", param.Security())
	}
	if param.Type == CountTypePacket {
		tmp2 := types.NewGXByteBufferWithCapacity(10 + out.Size())
		if err := tmp2.SetUint8(param.tag); err != nil {
			return nil, err
		}
		if param.tag == uint8(enums.CommandGeneralGloCiphering) ||
			param.tag == uint8(enums.CommandGeneralDedCiphering) ||
			param.tag == uint8(enums.CommandDataNotification) {
			if !param.IgnoreSystemTitle {
				if err := types.SetObjectCount(len(param.SystemTitle()), tmp2); err != nil {
					return nil, err
				}
				if err := tmp2.Set(param.SystemTitle()); err != nil {
					return nil, err
				}
			} else {
				if err := tmp2.SetUint8(0); err != nil {
					return nil, err
				}
			}
		}
		err = types.SetObjectCount(out.Size(), tmp2)
		if err != nil {
			return nil, err
		}
		err = tmp2.Set(out.Array())
		if err != nil {
			return nil, err
		}
		return tmp2.Array(), nil
	}
	return out.Array(), nil
}

// DecryptAesGcm processes a message protected with AES-GCM.
func DecryptAesGcm(p *AesGcmParameter, data *types.GXByteBuffer) ([]byte, error) {
	if p != nil && p.SecuritySuite <= enums.SecuritySuite2 && data != nil {
		tag, err := data.Uint8At(data.Position())
		if p.Type != CountTypePacket || (err == nil && tag != byte(enums.CommandGeneralCiphering) && tag != byte(enums.CommandGeneralSigning)) {
			return decryptSuite0(p, data)
		}
	}
	if data == nil || data.Size() < 2 {
		return nil, errors.New("data is nil or empty")
	}
	if p == nil {
		return nil, errors.New("param is nil")
	}
	ch, err := data.Uint8()
	if err != nil {
		return nil, err
	}
	cmd := enums.Command(ch)
	switch cmd {
	case enums.CommandGeneralGloCiphering,
		enums.CommandGeneralDedCiphering:
		count, err := types.GetObjectCount(data)
		if err != nil {
			return nil, err
		}
		if count != 0 {
			if count > data.Available() {
				return nil, errors.New("not enough data")
			}
			systemTitle := make([]byte, count)
			if err = data.Get(systemTitle); err != nil {
				return nil, err
			}
			if err = p.SetSystemTitle(systemTitle); err != nil {
				return nil, err
			}
		}
	case
		enums.CommandGeneralCiphering,
		enums.CommandGloInitiateRequest,
		enums.CommandGloInitiateResponse,
		enums.CommandGloReadRequest,
		enums.CommandGloReadResponse,
		enums.CommandGloWriteRequest,
		enums.CommandGloWriteResponse,
		enums.CommandGloGetRequest,
		enums.CommandGloGetResponse,
		enums.CommandGloSetRequest,
		enums.CommandGloSetResponse,
		enums.CommandGloMethodRequest,
		enums.CommandGloMethodResponse,
		enums.CommandGloEventNotification,
		enums.CommandDedInitiateRequest,
		enums.CommandDedInitiateResponse,
		enums.CommandDedReadRequest,
		enums.CommandDedReadResponse,
		enums.CommandDedWriteRequest,
		enums.CommandDedWriteResponse,
		enums.CommandDedGetRequest,
		enums.CommandDedGetResponse,
		enums.CommandDedSetRequest,
		enums.CommandDedSetResponse,
		enums.CommandDedMethodRequest,
		enums.CommandDedMethodResponse,
		enums.CommandDedEventNotification,
		enums.CommandGloConfirmedServiceError,
		enums.CommandDedConfirmedServiceError,
		enums.CommandGeneralSigning:
		break
	default:
		return nil, fmt.Errorf("invalid ciphered command: %v", cmd)
	}
	var tmp []byte
	value := 0
	var kp *types.GXKeyValuePair[*ecdsa.PublicKey, *ecdsa.PrivateKey]
	var key *ecdsa.PrivateKey
	var pub *ecdsa.PublicKey
	var transactionId *types.GXByteBuffer
	if cmd == enums.CommandGeneralCiphering || cmd == enums.CommandGeneralSigning {
		transactionId = types.NewGXByteBuffer()
		len_, err := types.GetObjectCount(data)
		if err != nil {
			return nil, err
		}
		if len_ != 0 {
			err = types.SetObjectCount(len_, transactionId)
			if err != nil {
				return nil, err
			}
			if err := transactionId.SetByteBufferByCount(data, len_); err != nil {
				return nil, err
			}
			p.TransactionId, err = transactionId.Uint64At(1)
			if err != nil {
				return nil, err
			}
		} else {
			p.TransactionId = 0
		}
		len_, err = types.GetObjectCount(data)
		if err != nil {
			return nil, err
		}
		if len_ != 0 {
			tmp = make([]byte, len_)
			if err = data.Get(tmp); err != nil {
				return nil, err
			}
			if err := p.SetSystemTitle(tmp); err != nil {
				return nil, err
			}
		}
		if len(p.SystemTitle()) != 8 {
			if p.Xml == nil {
				return nil, gxcommon.ErrInvalidArgumentError("Invalid sender system title.")
			} else {
				p.Xml.AppendComment("Invalid sender system title.")
			}
		}
		len_, err = types.GetObjectCount(data)
		if err != nil {
			return nil, err
		}
		tmp = make([]byte, len_)
		if err = data.Get(tmp); err != nil {
			return nil, err
		}
		if err := p.SetRecipientSystemTitle(tmp); err != nil {
			return nil, err
		}
		// Get date time.
		len_, err = types.GetObjectCount(data)
		if err != nil {
			return nil, err
		}
		if len_ != 0 {
			tmp = make([]byte, len_)
			if err = data.Get(tmp); err != nil {
				return nil, err
			}
			p.DateTime = tmp
		}
		// other-information
		len_, err = types.GetObjectCount(data)
		if err != nil {
			return nil, err
		}
		if len_ != 0 {
			tmp = make([]byte, len_)
			if err := data.Get(tmp); err != nil {
				return nil, err
			}
			p.OtherInformation = tmp
		}
		if cmd == enums.CommandGeneralCiphering {
			// KeyInfo OPTIONAL
			if _, err := data.Uint8(); err != nil {
				return nil, err
			}
			// AgreedKey CHOICE tag.
			if _, err := data.Uint8(); err != nil {
				return nil, err
			}
			// key-parameters
			if _, err := data.Uint8(); err != nil {
				return nil, err
			}
			value, err = types.GetObjectCount(data)
			if err != nil {
				return nil, err
			}
			p.KeyParameters = value
			if value == int(enums.KeyAgreementSchemeOnePassDiffieHellman) {
				//Update security because server needs it and client when push message is received.
				if err := p.Settings.Cipher.SetSigning(enums.SigningOnePassDiffieHellman); err != nil {
					return nil, err
				}
				// key-ciphered-data
				len_, err = types.GetObjectCount(data)
				if err != nil {
					return nil, err
				}
				bb := types.NewGXByteBuffer()
				if err := bb.SetByteBufferByCount(data, len_); err != nil {
					return nil, err
				}
				if p.Xml != nil {
					p.KeyCipheredData = bb.Array()
				}
				kp = p.Settings.Cipher.KeyAgreementKeyPair()
				if kp.Key == nil {
					v := p.Settings.GetKey(
						enums.CertificateTypeKeyAgreement,
						p.SystemTitle(),
						false,
					)
					if v != nil {
						var ok bool
						pub, ok = v.(*ecdsa.PublicKey)
						if !ok {
							return nil, errors.New("invalid public key type")
						}
					}
					if pub != nil {
						pk := p.Settings.Cipher.KeyAgreementKeyPair().Value
						if err := p.Settings.Cipher.SetKeyAgreementKeyPair(types.NewGXKeyValuePair(pub, pk)); err != nil {
							return nil, err
						}
					}
				}
				if kp.Value == nil {
					v := p.Settings.GetKey(
						enums.CertificateTypeKeyAgreement,
						p.RecipientSystemTitle(),
						true,
					)
					if v != nil {
						var ok bool
						key, ok = v.(*ecdsa.PrivateKey)
						if !ok {
							return nil, errors.New("invalid private key type")
						}
					} else {
						key = nil
					}
					if key != nil {
						if err := p.Settings.Cipher.SetKeyAgreementKeyPair(types.NewGXKeyValuePair(p.Settings.Cipher.KeyAgreementKeyPair().Key, key)); err != nil {
							return nil, err
						}
					}
				}
				if kp.Key != nil {
					//Get Ephemeral public key.
					keySize := len_ / 2
					v, err := bb.SubArray(0, keySize)
					if err != nil {
						return nil, err
					}
					pub, err = types.PublicKeyFromRawBytes(v)
					if err != nil {
						return nil, err
					}
					kp = types.NewGXKeyValuePair(pub, kp.Value)
				}
			} else if value == int(enums.KeyAgreementSchemeStaticUnifiedModel) {
				//Update security because server needs it and client when push message is received.
				if err := p.Settings.Cipher.SetSigning(enums.SigningStaticUnifiedModel); err != nil {
					return nil, err
				}
				len_, err = types.GetObjectCount(data)
				if err != nil {
					return nil, err
				}
				if len_ != 0 {
					return nil, gxcommon.ErrInvalidArgumentError("Invalid key parameters")
				}
				kp = p.Settings.Cipher.KeyAgreementKeyPair()
				if kp.Key == nil {
					v := p.Settings.GetKey(
						enums.CertificateTypeKeyAgreement,
						p.SystemTitle(),
						false,
					)
					if v != nil {
						var ok bool
						pub, ok = v.(*ecdsa.PublicKey)
						if !ok {
							return nil, errors.New("invalid public key type")
						}
					}
				} else {
					pub = p.Settings.Cipher.KeyAgreementKeyPair().Key
				}
				if kp.Value == nil {
					v := p.Settings.GetKey(
						enums.CertificateTypeKeyAgreement,
						p.RecipientSystemTitle(),
						true,
					)
					if v != nil {
						var ok bool
						key, ok = v.(*ecdsa.PrivateKey)
						if !ok {
							return nil, errors.New("invalid private key type")
						}
					} else {
						key = nil
					}

				} else {
					key = p.Settings.Cipher.KeyAgreementKeyPair().Value
				}
				if kp.Key == nil || kp.Value == nil {
					kp = types.NewGXKeyValuePair(pub, key)
					if err := p.Settings.Cipher.SetKeyAgreementKeyPair(kp); err != nil {
						return nil, err
					}
				}
			}
		} else {
			kp = p.Settings.Cipher.SigningKeyPair()
			if kp.Key == nil || kp.Value == nil {
				if kp.Key == nil {
					key := p.Settings.Cipher.SigningKeyPair().Value
					v := p.Settings.GetKey(
						enums.CertificateTypeDigitalSignature,
						p.SystemTitle(),
						false,
					)
					if v != nil {
						var ok bool
						pub, ok = v.(*ecdsa.PublicKey)
						if !ok {
							return nil, errors.New("invalid public key type")
						}
					} else {
						pub = nil
					}
					kp = types.NewGXKeyValuePair(pub, key)
					if err := p.Settings.Cipher.SetSigningKeyPair(kp); err != nil {
						return nil, err
					}
				}
				if kp.Value == nil {
					pub := p.Settings.Cipher.SigningKeyPair().Key
					v := p.Settings.GetKey(
						enums.CertificateTypeDigitalSignature,
						p.RecipientSystemTitle(),
						true,
					)
					if v != nil {
						var ok bool
						key, ok = v.(*ecdsa.PrivateKey)
						if !ok {
							return nil, errors.New("invalid private key type")
						}
					} else {
						key = nil
					}
					kp = types.NewGXKeyValuePair(pub, key)
					if err := p.Settings.Cipher.SetSigningKeyPair(kp); err != nil {
						return nil, err
					}
				}
			}
		}
	}
	//contentStart := data.Position()
	//Content length is not add for the signed data.
	len_, err := types.GetObjectCount(data)
	if err != nil {
		return nil, err
	}
	if len_ > data.Available() {
		return nil, errors.New("not enought data")
	}
	p.CipheredContent, err = data.SubArray(data.Position(), len_)
	if err != nil {
		return nil, err
	}

	if cmd == enums.CommandGeneralSigning {
		_, err = data.Uint8()
		if err != nil {
			return nil, err
		}
		/*TODO:
		if !dlms.IsCiphered(ch) {
			data.SetPosition(data.Position() - 1)
			if p.Settings.isServer {
				if (p.Settings.Cipher.SecurityPolicy & (SecurityPolicy.EncryptedRequest | SecurityPolicy.AuthenticatedRequest)) != 0 {
					return nil, NewGXDLMSExceptionResponse(ExceptionStateError.ServiceNotAllowed,
						ExceptionServiceError.DecipheringError, 0)
				}
			}
			return data.Remaining()
		}
		*/
		len_, err = types.GetObjectCount(data)
		if err != nil {
			return nil, err
		}
		if len_ > data.Available() {
			return nil, errors.New("not enought data")
		}
	}
	sc, err := data.Uint8()
	if err != nil {
		return nil, err
	}
	p.SecuritySuite = enums.SecuritySuite(sc & 0x3)
	if p.Xml == nil && p.SecuritySuite != p.Settings.Cipher.SecuritySuite() {
		//If client try to connect with wrong security suite version.
		return nil, errors.New("service not allowed: wrong security suite version")

	}
	if err := p.SetSecurity(enums.Security(sc & 0x30)); err != nil {
		return nil, err
	}
	if (sc & 0x80) != 0 {
		log.DebugPrintln("Compression is used.")
		p.Compression = true
	}
	if (sc & 0x40) != 0 {
		log.DebugPrintln("Broacast is used.")

		p.Broadcast = true
		if err := p.SetBlockCipherKey(p.Settings.Cipher.BroadcastBlockCipherKey()); err != nil {
			return nil, err
		}
	}
	if (sc & 0x20) != 0 {
		log.DebugPrintln("Encryption is applied.")
	}
	if (sc & 0x10) != 0 {
		log.DebugPrintln("Authentication is applied.")
	}
	if value != 0 && p.Xml != nil && kp.Key == nil {
		return p.CipheredContent, nil
	}
	if cmd == enums.CommandGeneralSigning && p.Security() != enums.SecurityNone {
		if p.Xml == nil || (kp.Value != nil && kp.Key != nil) {
			if kp.Value != nil {
				log.DebugPrintln("Private signing key: " + types.PrivateKeyToHex(kp.Value))
			}
			if kp.Key != nil {
				log.DebugPrintln("Public signing key: " + types.PublicKeyToHex(kp.Key))
			}
		}
	} else if value == int(enums.KeyAgreementSchemeOnePassDiffieHellman) {
		c, err := types.NewGXEcdsaFromPrivateKey(kp.Value)
		if err != nil {
			return nil, err
		}
		//Get Ephemeral signing key and verify it.
		z, err := c.GenerateSecret(kp.Key)
		if err != nil {
			return nil, err
		}
		log.DebugPrintln("Private agreement key: " + types.PrivateKeyToHex(kp.Value))
		log.DebugPrintln("Public ephemeral key: " + types.PublicKeyToHex(kp.Key))
		log.DebugPrintln("Shared secret:" + types.ToHex(z, true))
		kdf := types.NewGXByteBuffer()
		algorithmId := enums.AlgorithmIDAesGcm128
		if p.SecuritySuite == enums.SecuritySuite2 {
			algorithmId = enums.AlgorithmIDAesGcm256
		}
		v, err := GenerateKDFWithInfo(p.SecuritySuite, z,
			algorithmId,
			p.SystemTitle(),
			p.RecipientSystemTitle(),
			nil, nil)
		if err != nil {
			return nil, err
		}
		if err := kdf.Set(v); err != nil {
			return nil, err
		}
		log.DebugPrintln("KDF:" + kdf.String())
		v, err = kdf.SubArray(0, 16)
		if err := p.SetBlockCipherKey(v); err != nil {
			return nil, err
		}
		if err != nil {
			return nil, err
		}
	} else if value == int(enums.KeyAgreementSchemeStaticUnifiedModel) {
		c, err := types.NewGXEcdsaFromPrivateKey(kp.Value)
		if err != nil {
			return nil, err
		}
		z, err := c.GenerateSecret(kp.Key)
		if err != nil {
			return nil, err
		}
		log.DebugPrintln("Private agreement key: " + types.PrivateKeyToHex(kp.Value))
		log.DebugPrintln("Public agreement key: " + types.PublicKeyToHex(kp.Key))
		log.DebugPrintln("Shared secret:" + types.ToHex(z, true))
		kdf := types.NewGXByteBuffer()
		algorithmId := enums.AlgorithmIDAesGcm128
		if p.SecuritySuite == enums.SecuritySuite2 {
			algorithmId = enums.AlgorithmIDAesGcm256
		}
		v, err := GenerateKDFWithInfo(p.SecuritySuite, z,
			algorithmId,
			p.SystemTitle(),
			transactionId.Array(),
			p.RecipientSystemTitle(),
			nil)
		if err != nil {
			return nil, err
		}
		if err := kdf.Set(v); err != nil {
			return nil, err
		}
		log.DebugPrintln("KDF: " + kdf.String())
		log.DebugPrintln("Authentication key: " + types.ToHex(p.AuthenticationKey(), true))
		v, err = kdf.SubArray(0, 16)
		if err != nil {
			return nil, err
		}
		if err := p.SetBlockCipherKey(v); err != nil {
			return nil, err
		}
	}
	if p.Xml == nil && value != 0 && kp.Key == nil {
		return nil, gxcommon.ErrArgumentOutOfRangeError("Invalid Key-id value.")
	}
	var invocationCounter uint32
	if p.Security() != enums.SecurityNone {
		invocationCounter, err = data.Uint32()
		if err != nil {
			return nil, err
		}
	}
	// TODO: Validate the received invocation counter.

	p.InvocationCounter = uint64(invocationCounter)

	if p.AuthenticationKey() == nil || p.BlockCipherKey() == nil {
		/*TODO:
		if p.Settings.CryptoNotifier() == nil || p.Settings.CryptoNotifier.keys == nil {
			return nil, Newerrors.New("Failed to get the block cipher key.")
		}
		*/
		args := &GXCryptoKeyParameter{InvocationCounter: invocationCounter, SystemTitle: p.SystemTitle(), SecuritySuite: p.SecuritySuite}
		if p.BlockCipherKey() == nil {
			args.KeyType |= enums.CryptoKeyTypeBlockCipher
		}
		if p.AuthenticationKey() == nil {
			args.KeyType |= enums.CryptoKeyTypeAuthentication
		}
		//TODO: p.Settings.KeysHandler(p.Settings.CryptoNotifier, args)
		if p.BlockCipherKey() == nil {
			if args.BlockCipherKey == nil || (len(args.BlockCipherKey) != 16 && len(args.BlockCipherKey) != 32) {
				return nil, gxcommon.ErrInvalidArgumentError("Invalid Block cipher key.")
			}
			if err := p.SetBlockCipherKey(args.BlockCipherKey); err != nil {
				return nil, err
			}
		}
		if p.AuthenticationKey() == nil {
			if args.AuthenticationKey == nil || (len(args.AuthenticationKey) != 16 && len(args.AuthenticationKey) != 32) {
				return nil, gxcommon.ErrInvalidArgumentError("Invalid authentication key.")
			}
			if err := p.SetAuthenticationKey(args.AuthenticationKey); err != nil {
				return nil, err
			}
		}
	}
	log.DebugPrintln("Decrypt settings: " + p.String())
	log.DebugPrintln("Encrypted: " + data.RemainingHexString(true))
	tag := make([]byte, 12)
	var encryptedData []byte
	var length int
	if p.Security() == enums.SecurityAuthentication {
		length = len_ - 12 - 5
		encryptedData = make([]byte, length)
		if err := data.Get(encryptedData); err != nil {
			return nil, err
		}
		if err := data.Get(tag); err != nil {
			return nil, err
		}
		// Check tag.
		if _, err := EncryptAesGcm(p, encryptedData); err != nil {
			return nil, err
		}
		/*TODO:
		if !TagsEquals(tag, p.CountTag) {
			if p.Xml == nil {
				return nil, gxcommon.ErrInvalidArgumentError("Decrypt failed. Invalid authentication tag.")
			} else {
				p.Xml.AppendComment("Decrypt failed. Invalid authentication tag.")
			}
		}
		*/
		return encryptedData, nil
	}
	var decrypted []byte
	//Data might be without ciphering in GeneralSigning.
	if p.Security() != enums.SecurityNone {
		/*TODO:
		gmac := NewGXGMac(p.AuthenticationKey(),
			p.BlockCipherKey(),
			p.SystemTitle(),
			invocationCounter)
		tmp2 := make([]byte, len_-5)
		data.Get(tmp2)
		tag2 := byte(p.Security()) | byte(p.SecuritySuite)
		if p.Broadcast {
			tag2 |= 0x40
		}
		if p.Compression {
			tag2 |= 0x80
		}
		decrypted = Decrypt(tmp2, tag2, p.Xml)
		log.DebugPrintln("Decrypted: " + types.ToHex(decrypted, true))
		*/
	} else {
		length = len_
		decrypted := make([]byte, length)
		if err := data.Get(decrypted); err != nil {
			return nil, err
		}
	}
	if cmd == enums.CommandGeneralSigning {
		//Content length is not add for the signed data.
		signedData := types.NewGXByteBuffer()
		//TODO: signedData.SetByteBufferByCount(data.Data, 1, contentStart-1)
		if err := signedData.Set(p.CipheredContent); err != nil {
			return nil, err
		}
		len_, err := types.GetObjectCount(data)
		if err != nil {
			return nil, err
		}
		if len_ != 64 && len_ != 96 {
			return nil, gxcommon.ErrArgumentOutOfRangeError("Invalid signing.")
		}
		p.Signature = make([]byte, len_)
		if err := data.Get(p.Signature); err != nil {
			return nil, err
		}
		log.DebugPrintln("Verifying signature for sender:" + types.ToHex(p.SystemTitle(), true))
		if p.Xml == nil {
			if kp.Key == nil {
				return nil, errors.New("public key is not set")
			}
			/*TODO:
			if !bytes.Equal(kp.Key.SystemTitle(), p.SystemTitle()) {
				return nil, errors.New(string.Format("Invalid certificate. Expected certificate is for {0} and actual is for {1}",
					types.ToHex(p.SystemTitle(), false),
					types.ToHex(kp.Key.SystemTitle(), false)))
			}
			*/
			c, err := types.NewGXEcdsaFromPublicKey(kp.Key)
			if err != nil {
				return nil, err
			}
			log.DebugPrintln("Verifying signature: " + signedData.String())
			ok, err := c.Verify(p.Signature, signedData.Array())
			if err != nil {
				return nil, err
			}
			if !ok {
				return nil, errors.New("invalid signature")
			}
		} else {
			if kp.Key == nil && kp.Value == nil {
				p.Xml.AppendComment("Failed to verify signed data. Public key is not set.")
			} else {
				var c *types.GXEcdsa
				/*
					if kp.Key != nil && bytes.Equal(kp.Key.SystemTitle(), p.SystemTitle()) {
						c, err = types.NewGXEcdsaFromPublicKey(kp.Key)
						if err != nil {
							p.Xml.AppendComment("Failed to verify signed data. Error: " + err.Error())
						}
					} else {
						c, err = types.NewGXEcdsaFromPrivateKey(kp.Value)
						if err != nil {
							p.Xml.AppendComment("Failed to verify signed data. Error: " + err.Error())
						}
					}
				*/
				log.DebugPrintln("Verifying signature:" + signedData.String())
				ok, err := c.Verify(p.Signature, signedData.Array())
				if err != nil {
					p.Xml.AppendComment("Failed to verify signed data. Error: " + err.Error())
				} else if !ok {
					p.Xml.AppendComment("Failed to verify signed data. Invalid signature.")
				}
			}
		}
	}
	return decrypted, nil
}

// GetEphemeralPublicKeyData gets ephemeral public key data.
func GetEphemeralPublicKeyData(keyID int, ephemeralKey *ecdsa.PublicKey) ([]byte, error) {
	if ephemeralKey == nil {
		return nil, errors.New("ephemeral key is nil")
	}
	raw := types.PublicKeyToBytes(ephemeralKey)
	if len(raw) == 0 {
		return nil, errors.New("ephemeral key raw value is empty")
	}
	raw[0] = byte(keyID)
	return raw, nil
}

// GetEphemeralPublicKeySignature gets ephemeral public key signature.
func GetEphemeralPublicKeySignature(keyID int, ephemeralKey *ecdsa.PublicKey, signKey *ecdsa.PrivateKey) ([]byte, error) {
	epk, err := GetEphemeralPublicKeyData(keyID, ephemeralKey)
	if err != nil {
		return nil, err
	}
	signer, err := types.NewGXEcdsaFromPrivateKey(signKey)
	if err != nil {
		return nil, err
	}
	return signer.Sign(epk)
}

// ValidateEphemeralPublicKeySignature validates ephemeral public key signature.
func ValidateEphemeralPublicKeySignature(data []byte, sign []byte, publicSigningKey *ecdsa.PublicKey) (bool, error) {
	verifier, err := types.NewGXEcdsaFromPublicKey(publicSigningKey)
	if err != nil {
		return false, err
	}
	return verifier.Verify(sign, data)
}
