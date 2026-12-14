package objects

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
	"errors"

	"github.com/Gurux/gxdlms-go/enums"
)

// GXDLMSIp4SetupIpOption describes an IPv4 option.
type GXDLMSIp4SetupIpOption struct {
	type_ enums.IP4SetupIPOptionType

	Length uint8

	Data []byte
}

// Type returns the type.
func (g *GXDLMSIp4SetupIpOption) Type() enums.IP4SetupIPOptionType {
	return g.type_
}

// SetType sets type.
func (g *GXDLMSIp4SetupIpOption) SetType(value enums.IP4SetupIPOptionType) error {
	switch value {
	case enums.IP4SetupIPOptionTypeSecurity:
	case enums.IP4SetupIPOptionTypeLooseSourceAndRecordRoute:
	case enums.IP4SetupIPOptionTypeStrictSourceAndRecordRoute:
	case enums.IP4SetupIPOptionTypeRecordRoute:
	case enums.IP4SetupIPOptionTypeInternetTimestamp:
	default:
		return errors.New("invalid Ip4 setup IP option type")
	}
	g.type_ = value
	return nil
}
