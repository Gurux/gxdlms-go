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

// GXDLMSGSMCellInfo describes a GSM cell.
type GXDLMSGSMCellInfo struct {
	// Four byte cell ID.
	CellId uint32

	// Two byte location area code (LAC).
	LocationId uint16

	// Signal quality.
	SignalQuality uint8

	// Bit Error Rate.
	Ber uint8

	// Mobile Country Code.
	MobileCountryCode uint16

	// Mobile Network Code.
	MobileNetworkCode uint16

	// Absolute radio frequency channel number.
	ChannelNumber uint32
}
