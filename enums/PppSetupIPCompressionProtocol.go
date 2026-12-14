package enums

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
// Gurux Device Framework is Open Source software; you can redistribute it
// and/or modify it under the terms of the GNU General Public License
// as published by the Free Software Foundation; version 2 of the License.
// Gurux Device Framework is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.
// See the GNU General Public License for more details.
//
// More information of Gurux products: https://www.gurux.org
//
// This code is licensed under the GNU General Public License v2.
// Full text may be retrieved at http://www.gnu.org/licenses/gpl-2.0.txt
//---------------------------------------------------------------------------

import (
	"fmt"
	"strings"

	"github.com/Gurux/gxcommon-go"
)

// PppSetupIPCompressionProtocol represents the ppp setup ipcompression protocol.
type PppSetupIPCompressionProtocol int

const (
	// PppSetupIPCompressionProtocolNone defines that the no IP Compression is used (default).
	PppSetupIPCompressionProtocolNone PppSetupIPCompressionProtocol = iota
	// PppSetupIPCompressionProtocolVanJacobson defines that the van Jacobson (RFC 1332).
	PppSetupIPCompressionProtocolVanJacobson PppSetupIPCompressionProtocol = 0x002d
	// PppSetupIPCompressionProtocolIPHeaderCompression defines that the IP Header Compression (RFC 2507, 3544).
	PppSetupIPCompressionProtocolIPHeaderCompression PppSetupIPCompressionProtocol = 0x0061
	// PppSetupIPCompressionProtocolRobustHeaderCompression defines that the robust Header Compression (RFC 3241).
	PppSetupIPCompressionProtocolRobustHeaderCompression PppSetupIPCompressionProtocol = 0x0003
)

// PppSetupIPCompressionProtocolParse converts the given string into a PppSetupIPCompressionProtocol value.
//
// It returns the corresponding PppSetupIPCompressionProtocol constant if the string matches
// a known level name, or an error if the input is invalid.
func PppSetupIPCompressionProtocolParse(value string) (PppSetupIPCompressionProtocol, error) {
	var ret PppSetupIPCompressionProtocol
	var err error
	switch {
	case strings.EqualFold(value, "None"):
		ret = PppSetupIPCompressionProtocolNone
	case strings.EqualFold(value, "VanJacobson"):
		ret = PppSetupIPCompressionProtocolVanJacobson
	case strings.EqualFold(value, "IPHeaderCompression"):
		ret = PppSetupIPCompressionProtocolIPHeaderCompression
	case strings.EqualFold(value, "RobustHeaderCompression"):
		ret = PppSetupIPCompressionProtocolRobustHeaderCompression
	default:
		err = fmt.Errorf("%w: %q", gxcommon.ErrUnknownEnum, value)
	}
	return ret, err
}

// String returns the canonical name of the PppSetupIPCompressionProtocol.
// It satisfies fmt.Stringer.
func (g PppSetupIPCompressionProtocol) String() string {
	var ret string
	switch g {
	case PppSetupIPCompressionProtocolNone:
		ret = "None"
	case PppSetupIPCompressionProtocolVanJacobson:
		ret = "VanJacobson"
	case PppSetupIPCompressionProtocolIPHeaderCompression:
		ret = "IPHeaderCompression"
	case PppSetupIPCompressionProtocolRobustHeaderCompression:
		ret = "RobustHeaderCompression"
	}
	return ret
}

// AllPppSetupIPCompressionProtocol returns a slice containing all defined PppSetupIPCompressionProtocol values.
func AllPppSetupIPCompressionProtocol() []PppSetupIPCompressionProtocol {
	return []PppSetupIPCompressionProtocol{
		PppSetupIPCompressionProtocolNone,
		PppSetupIPCompressionProtocolVanJacobson,
		PppSetupIPCompressionProtocolIPHeaderCompression,
		PppSetupIPCompressionProtocolRobustHeaderCompression,
	}
}
