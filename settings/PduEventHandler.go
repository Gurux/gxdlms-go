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
	"github.com/Gurux/gxdlms-go/compression"
)

// PduEventHandler is a function type called when PDU is decrypted.
// sender: Sender.
// data: Decrypted PDU.
type PduEventHandler func(conf *GXDLMSSettings, data []byte) error

// ObjectCreateEventHandler is a function type called when meter uses custom object and it needs to be created.
// type: Object type.
// version: Object Version.
type ObjectCreateEventHandler func(objType int, version byte) (interface{}, error)

// CustomPduEventHandler is a function type called when meter uses non DLMS standard PDU.
// e: PDU arguments.
type CustomPduEventHandler func(e *GXCustomPduArgs) error

// CompressionEventHandler is a callback invoked when a compression event occurs.
// The first argument is the source media and the second contains compression details.
type CompressionEventHandler func(e *compression.GXCompressionArgs) error

// GXCustomPduArgs represents custom PDU arguments.
type GXCustomPduArgs struct {
	// Data is the received PDU data.
	Data []byte

	// Value is the parsed value.
	Value []byte
}

// KeyEventHandler is a function type called to get public or private key.
type KeyEventHandler func(sender interface{}, args *GXCryptoKeyParameter) error

//CryptoEventHandler is called to encrypt or decrypt the data using external Hardware Security Module.
type CryptoEventHandler func(sender interface{}, args *GXCryptoKeyParameter) error
