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

package objects

import (
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/types"
)

// GXDLMSZigBeeActiveDevice holds the fourteen-field active-device diagnostic structure.
type GXDLMSZigBeeActiveDevice struct {
	// MacAddress contains the eight-octet device MAC address.
	MacAddress []byte
	// Status holds eight authorization and activity bits.
	Status *types.GXBitString
	// MaxRssi is the maximum received signal strength during the previous day.
	MaxRssi int8
	// AverageRssi is the average received signal strength during the previous day.
	AverageRssi int8
	// MinRssi is the minimum received signal strength during the previous day.
	MinRssi int8
	// MaxLqi is the maximum link quality during the previous day.
	MaxLqi uint8
	// AverageLqi is the average link quality during the previous day.
	AverageLqi uint8
	// MinLqi is the minimum link quality during the previous day.
	MinLqi uint8
	// LastCommunication is the timestamp of the last device communication.
	LastCommunication *types.GXDateTime
	// NumberOfHops is the routing hop count.
	NumberOfHops uint8
	// TransmissionFailures counts failed transmissions.
	TransmissionFailures uint8
	// TransmissionSuccesses counts successful transmissions.
	TransmissionSuccesses uint8
	// ApplicationVersion identifies the ZigBee application revision.
	ApplicationVersion uint8
	// StackVersion identifies the ZigBee stack revision.
	StackVersion uint8
}

// NewGXDLMSZigBeeActiveDevice creates a device with standard zero diagnostics.
func NewGXDLMSZigBeeActiveDevice() *GXDLMSZigBeeActiveDevice {
	bits, _ := types.NewGXBitStringFromString("00000000")
	return &GXDLMSZigBeeActiveDevice{MacAddress: make([]byte, 8), Status: bits, LastCommunication: &types.GXDateTime{}}
}

// ToStructure returns the normative active_device field sequence, validating its fixed-size fields.
func (d *GXDLMSZigBeeActiveDevice) ToStructure() (types.GXStructure, error) {
	if len(d.MacAddress) != 8 || d.Status == nil || d.Status.Length() != 8 || d.LastCommunication == nil {
		return nil, enums.ErrorCodeUnmatchedType
	}
	dt, err := cosemEncode(nil, enums.DataTypeOctetString, *d.LastCommunication)
	if err != nil {
		return nil, err
	}
	if len(dt) != 14 {
		return nil, enums.ErrorCodeUnmatchedType
	}
	return types.GXStructure{d.MacAddress, d.Status, d.MaxRssi, d.AverageRssi, d.MinRssi, d.MaxLqi, d.AverageLqi, d.MinLqi, dt[2:], d.NumberOfHops, d.TransmissionFailures, d.TransmissionSuccesses, d.ApplicationVersion, d.StackVersion}, nil
}

// GXDLMSZigBeeActiveDeviceFromStructure validates and decodes fourteen active-device fields.
func GXDLMSZigBeeActiveDeviceFromStructure(value any) (*GXDLMSZigBeeActiveDevice, error) {
	f, err := cosemArray(value)
	if err != nil {
		return nil, err
	}
	if len(f) != 14 {
		return nil, enums.ErrorCodeUnmatchedType
	}
	d := NewGXDLMSZigBeeActiveDevice()
	mac, ok := f[0].([]byte)
	if !ok || len(mac) != 8 {
		return nil, enums.ErrorCodeUnmatchedType
	}
	d.MacAddress = append([]byte(nil), mac...)
	switch v := f[1].(type) {
	case *types.GXBitString:
		if v == nil {
			return nil, enums.ErrorCodeUnmatchedType
		}
		d.Status, err = types.NewGXBitString(v.Value(), v.PadBits())
	case types.GXBitString:
		d.Status, err = types.NewGXBitString(v.Value(), v.PadBits())
	case string:
		d.Status, err = types.NewGXBitStringFromString(v)
	default:
		return nil, enums.ErrorCodeUnmatchedType
	}
	if err != nil {
		return nil, err
	}
	if d.Status.Length() != 8 {
		return nil, enums.ErrorCodeUnmatchedType
	}
	signed := []*int8{&d.MaxRssi, &d.AverageRssi, &d.MinRssi}
	for i, p := range signed {
		n, err := cosemInt(f[i+2], 8)
		if err != nil {
			return nil, err
		}
		*p = int8(n)
	}
	unsigned := []*uint8{&d.MaxLqi, &d.AverageLqi, &d.MinLqi, &d.NumberOfHops, &d.TransmissionFailures, &d.TransmissionSuccesses, &d.ApplicationVersion, &d.StackVersion}
	indices := []int{5, 6, 7, 9, 10, 11, 12, 13}
	for i, p := range unsigned {
		n, err := cosemUint(f[indices[i]], 8)
		if err != nil {
			return nil, err
		}
		*p = uint8(n)
	}
	dt, ok := f[8].([]byte)
	if !ok || len(dt) != 12 {
		return nil, enums.ErrorCodeUnmatchedType
	}
	v, err := internal.ChangeTypeFromByteArray(nil, dt, enums.DataTypeDateTime)
	if err != nil {
		return nil, err
	}
	switch t := v.(type) {
	case *types.GXDateTime:
		d.LastCommunication = t
	case types.GXDateTime:
		d.LastCommunication = &t
	default:
		return nil, enums.ErrorCodeUnmatchedType
	}
	return d, nil
}

// GXDLMSZigBeeBackupDevice holds a device identity and hashed trust-center key for PAN restoration.
type GXDLMSZigBeeBackupDevice struct {
	// MacAddress is the eight-octet IEEE device address.
	MacAddress []byte
	// HashedTrustCenterLinkKey contains the sixteen-octet hashed trust-center link key.
	HashedTrustCenterLinkKey []byte
}

// NewGXDLMSZigBeeBackupDevice creates an empty backup record with fixed-size buffers.
func NewGXDLMSZigBeeBackupDevice() *GXDLMSZigBeeBackupDevice {
	return &GXDLMSZigBeeBackupDevice{MacAddress: make([]byte, 8), HashedTrustCenterLinkKey: make([]byte, 16)}
}
