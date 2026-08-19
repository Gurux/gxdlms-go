package settings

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

	"github.com/Gurux/gxdlms-go/enums"
)

// GXCryptoKeyParameter is used to get public or private key.
type GXCryptoKeyParameter struct {
	// Crypto key type.
	KeyType enums.CryptoKeyType

	// Is data encrypted or decrypted.
	Encrypt bool

	// Encrypted data.
	Encrypted []byte

	// Decrypted data.
	PlainText []byte

	// Used security suite.
	SecuritySuite enums.SecuritySuite

	// Used security policy.
	SecurityPolicy enums.SecurityPolicy

	// Used certificate type.
	CertificateType enums.CertificateType

	// System title.
	SystemTitle []byte

	// Recipient system title.
	RecipientSystemTitle []byte

	// Block cipher key.
	BlockCipherKey []byte

	// Authentication key.
	AuthenticationKey []byte

	// Frame counter. Invocation counter.
	InvocationCounter uint32

	// Transaction ID.
	TransactionId []byte

	// Private key used to encrypt the data.
	PrivateKey *ecdsa.PrivateKey

	// Public key used to decrypt the data.
	PublicKey *ecdsa.PublicKey
}
