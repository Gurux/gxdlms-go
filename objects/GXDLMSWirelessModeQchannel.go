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
	"github.com/Gurux/gxdlms-go/dlmserrors"
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/settings"
)

// GXDLMSWirelessModeQchannel represents the COSEM WirelessModeQchannel interface.
type GXDLMSWirelessModeQchannel struct {
	GXDLMSObject
	// AddressState reports whether an address has been assigned after power-up.
	AddressState enums.AddressState
	// DeviceAddress is the assigned network address.
	DeviceAddress []byte
	// AddressMask is the group address used for short-form addressing.
	AddressMask []byte
}

// Base returns the embedded object metadata.
func (g *GXDLMSWirelessModeQchannel) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// GetAttributeCount returns the number of COSEM attributes.
func (g *GXDLMSWirelessModeQchannel) GetAttributeCount() int {
	return 4
}

// GetMaxSupportedVersion returns the highest implemented class version.
func (g *GXDLMSWirelessModeQchannel) GetMaxSupportedVersion() int {
	return 1
}

// GetMethodCount returns the methods available in the selected version.
func (g *GXDLMSWirelessModeQchannel) GetMethodCount() int {
	return 0
}

// GetMethodNames returns localized method labels.
func (g *GXDLMSWirelessModeQchannel) GetMethodNames() []string {
	return nil
}

// GetNames returns localized attribute labels.
func (g *GXDLMSWirelessModeQchannel) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemAddressState", "CosemDeviceAddress", "CosemAddressMask")
}

// GetAttributeIndexToRead returns attributes that remain readable.
func (g *GXDLMSWirelessModeQchannel) GetAttributeIndexToRead(all bool) []int {
	var ret []int
	for i := 1; i <= g.GetAttributeCount(); i++ {
		if all || (i == 1 && g.LogicalName() == "") || (i != 1 && g.CanRead(i)) {
			ret = append(ret, i)
		}
	}
	return ret
}

// GetValues returns the current typed attribute values.
func (g *GXDLMSWirelessModeQchannel) GetValues() []any {
	return []any{g.LogicalName(), g.AddressState, g.DeviceAddress, g.AddressMask}
}

// GetDataType returns the AXDR type or an invalid-index error.
func (g *GXDLMSWirelessModeQchannel) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1, 3, 4:
		return enums.DataTypeOctetString, nil
	case 2:
		return enums.DataTypeEnum, nil
	}
	return 0, dlmserrors.ErrInvalidAttributeIndex
}

// GetValue returns an attribute in its protocol representation.
func (g *GXDLMSWirelessModeQchannel) GetValue(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		return uint8(g.AddressState), nil
	case 3:
		return g.DeviceAddress, nil
	case 4:
		return g.AddressMask, nil
	}
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, dlmserrors.ErrInvalidAttributeIndex
}

// SetValue updates a validated attribute without unchecked type assertions.
func (g *GXDLMSWirelessModeQchannel) SetValue(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	switch e.Index {
	case 1:
		return cosemSetLogicalName(&g.GXDLMSObject, e)
	case 2:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.AddressState = enums.AddressState(v)
	case 3, 4:
		v, ok := e.Value.([]byte)
		if !ok && e.Value != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return enums.ErrorCodeUnmatchedType
		}
		if e.Index == 3 {
			g.DeviceAddress = append([]byte(nil), v...)
		} else {
			g.AddressMask = append([]byte(nil), v...)
		}
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return dlmserrors.ErrInvalidAttributeIndex
	}
	return nil
}

// Invoke executes supported server actions and reports protocol errors.
func (g *GXDLMSWirelessModeQchannel) Invoke(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// Load loads the reference-compatible XML elements.
func (g *GXDLMSWirelessModeQchannel) Load(r *GXXmlReader) error {
	v, err := r.ReadElementContentAsUInt8("AddressState", 0)
	if err != nil {
		return err
	}
	g.AddressState = enums.AddressState(v)
	return nil
}

// Save writes the reference-compatible XML elements.
func (g *GXDLMSWirelessModeQchannel) Save(w *GXXmlWriter) error {
	return w.WriteElementString("AddressState", uint8(g.AddressState))
}

// PostLoad completes loading; this class has no object references.
func (g *GXDLMSWirelessModeQchannel) PostLoad(r *GXXmlReader) error {
	return nil
}

// NewGXDLMSWirelessModeQchannel creates an object, validating its logical name. Empty names select the standard default.
func NewGXDLMSWirelessModeQchannel(ln string, sn int16) (*GXDLMSWirelessModeQchannel, error) {
	if ln == "" {
		ln = "0.0.0.0.0.0"
	}
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	g := &GXDLMSWirelessModeQchannel{GXDLMSObject: GXDLMSObject{objectType: enums.ObjectTypeWirelessModeQchannel, logicalName: ln, ShortName: sn, Version: 1}}
	return g, nil
}
