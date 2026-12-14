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
	"github.com/Gurux/gxdlms-go/types"
)

// GXDLMSZigBeeNetworkControl represents the COSEM ZigBeeNetworkControl interface.
type GXDLMSZigBeeNetworkControl struct {
	GXDLMSObject
	// EnableDisableJoining controls permission for new devices to join.
	EnableDisableJoining bool
	// JoinTimeout gives the joining permission duration in seconds.
	JoinTimeout uint16
	// ActiveDevices contains authorized device diagnostics.
	ActiveDevices []*GXDLMSZigBeeActiveDevice
}

// Base returns the embedded object metadata.
func (g *GXDLMSZigBeeNetworkControl) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// GetAttributeCount returns the number of COSEM attributes.
func (g *GXDLMSZigBeeNetworkControl) GetAttributeCount() int {
	return 4
}

// GetMaxSupportedVersion returns the highest implemented class version.
func (g *GXDLMSZigBeeNetworkControl) GetMaxSupportedVersion() int {
	return 0
}

// GetMethodCount returns the methods available in the selected version.
func (g *GXDLMSZigBeeNetworkControl) GetMethodCount() int {
	return 11
}

// GetMethodNames returns localized method labels.
func (g *GXDLMSZigBeeNetworkControl) GetMethodNames() []string {
	return cosemNames(&g.GXDLMSObject, "CosemRegisterDevice", "CosemUnregisterDevice", "CosemUnregisterAllDevices", "CosemBackupPan", "CosemRestorePan", "CosemIdentifyDevice", "CosemRemoveMirror", "CosemUpdateNetworkKey", "CosemUpdateLinkKey", "CosemCreatePan", "CosemRemovePan")
}

// GetNames returns localized attribute labels.
func (g *GXDLMSZigBeeNetworkControl) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemEnableDisableJoining", "CosemJoinTimeout", "CosemActiveDevices")
}

// GetAttributeIndexToRead returns attributes that remain readable.
func (g *GXDLMSZigBeeNetworkControl) GetAttributeIndexToRead(all bool) []int {
	var ret []int
	for i := 1; i <= g.GetAttributeCount(); i++ {
		if all || (i == 1 && g.LogicalName() == "") || (i != 1 && g.CanRead(i)) {
			ret = append(ret, i)
		}
	}
	return ret
}

// GetValues returns the current typed attribute values.
func (g *GXDLMSZigBeeNetworkControl) GetValues() []any {
	return []any{g.LogicalName(), g.EnableDisableJoining, g.JoinTimeout, g.ActiveDevices}
}

// GetDataType returns the protocol data type of an attribute.
func (g *GXDLMSZigBeeNetworkControl) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1:
		return enums.DataTypeOctetString, nil
	case 2:
		return enums.DataTypeBoolean, nil
	case 3:
		return enums.DataTypeUint16, nil
	case 4:
		return enums.DataTypeArray, nil
	}
	return 0, dlmserrors.ErrInvalidAttributeIndex
}

// GetValue returns an attribute, encoding the complete active-device AXDR array.
func (g *GXDLMSZigBeeNetworkControl) GetValue(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		return g.EnableDisableJoining, nil
	case 3:
		return g.JoinTimeout, nil
	case 4:
		v, err := g.deviceValues()
		if err != nil {
			return nil, err
		}
		return cosemEncode(s, enums.DataTypeArray, v)
	}
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, dlmserrors.ErrInvalidAttributeIndex
}

// SetValue validates and updates a protocol attribute.
func (g *GXDLMSZigBeeNetworkControl) SetValue(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	switch e.Index {
	case 1:
		return cosemSetLogicalName(&g.GXDLMSObject, e)
	case 2:
		v, ok := e.Value.(bool)
		if !ok {
			e.Error = enums.ErrorCodeUnmatchedType
			return enums.ErrorCodeUnmatchedType
		}
		g.EnableDisableJoining = v
	case 3:
		v, err := cosemUint(e.Value, 16)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.JoinTimeout = uint16(v)
	case 4:
		if err := g.decodeDevices(e.Value); err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return dlmserrors.ErrInvalidAttributeIndex
	}
	return nil
}

// Invoke executes supported server actions and reports protocol errors.
func (g *GXDLMSZigBeeNetworkControl) Invoke(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// Load loads the reference-compatible XML elements.
func (g *GXDLMSZigBeeNetworkControl) Load(r *GXXmlReader) error {
	v, err := r.ReadElementContentAsBool("EnableDisableJoining", false)
	if err != nil {
		return err
	}
	n, err := r.ReadElementContentAsUInt16("JoinTimeout", 0)
	if err != nil {
		return err
	}
	devices, err := r.ReadElementContentAsObject("ActiveDevices", types.GXArray{}, nil, 0)
	if err != nil {
		return err
	}
	if err = g.decodeDevices(devices); err != nil {
		return err
	}
	g.EnableDisableJoining = v
	g.JoinTimeout = n
	return nil
}

// Save writes the standard XML fields and typed device array.
func (g *GXDLMSZigBeeNetworkControl) Save(w *GXXmlWriter) error {
	v, err := g.deviceValues()
	if err != nil {
		return err
	}
	if err = w.WriteElementString("EnableDisableJoining", g.EnableDisableJoining); err != nil {
		return err
	}
	if err = w.WriteElementString("JoinTimeout", g.JoinTimeout); err != nil {
		return err
	}
	return w.WriteElementObject("ActiveDevices", v, enums.DataTypeArray, enums.DataTypeArray)
}

// PostLoad completes loading; this class has no object references.
func (g *GXDLMSZigBeeNetworkControl) PostLoad(r *GXXmlReader) error {
	return nil
}

// NewGXDLMSZigBeeNetworkControl creates a network-control object with joining disabled.
func NewGXDLMSZigBeeNetworkControl(ln string, sn int16) (*GXDLMSZigBeeNetworkControl, error) {
	if ln == "" {
		ln = "0.0.30.3.0.255"
	}
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSZigBeeNetworkControl{GXDLMSObject: GXDLMSObject{objectType: enums.ObjectTypeZigBeeNetworkControl, logicalName: ln, ShortName: sn}, JoinTimeout: 60, ActiveDevices: []*GXDLMSZigBeeActiveDevice{}}, nil
}

func (g *GXDLMSZigBeeNetworkControl) deviceValues() (types.GXArray, error) {
	ret := types.GXArray{}
	for _, d := range g.ActiveDevices {
		if d == nil {
			return nil, enums.ErrorCodeUnmatchedType
		}
		v, err := d.ToStructure()
		if err != nil {
			return nil, err
		}
		ret = append(ret, v)
	}
	return ret, nil
}
func (g *GXDLMSZigBeeNetworkControl) decodeDevices(value any) error {
	if value == nil {
		g.ActiveDevices = nil
		return nil
	}
	rows, err := cosemArray(value)
	if err != nil {
		return err
	}
	ret := make([]*GXDLMSZigBeeActiveDevice, 0, len(rows))
	for _, row := range rows {
		d, err := GXDLMSZigBeeActiveDeviceFromStructure(row)
		if err != nil {
			return err
		}
		ret = append(ret, d)
	}
	g.ActiveDevices = ret
	return nil
}

// RegisterDevice encodes authorization using a link key or installation code.
func (g *GXDLMSZigBeeNetworkControl) RegisterDevice(c IGXDLMSClient, ieeeAddress []byte, keyType uint8, key []byte, deviceType uint8) ([][]byte, error) {
	if len(ieeeAddress) != 8 || len(key) > 16 {
		return nil, enums.ErrorCodeUnmatchedType
	}
	v, err := cosemEncode(nil, enums.DataTypeStructure, types.GXStructure{ieeeAddress, types.GXEnum{Value: keyType}, key, types.GXEnum{Value: deviceType}})
	if err != nil {
		return nil, err
	}
	return c.Method(g, 1, v, enums.DataTypeStructure)
}

// RestorePan encodes a PAN identifier and backed-up device keys.
func (g *GXDLMSZigBeeNetworkControl) RestorePan(c IGXDLMSClient, extendedPanID []byte, devices []*GXDLMSZigBeeBackupDevice) ([][]byte, error) {
	if len(extendedPanID) != 8 {
		return nil, enums.ErrorCodeUnmatchedType
	}
	rows := types.GXArray{}
	for _, d := range devices {
		if d == nil || len(d.MacAddress) != 8 || len(d.HashedTrustCenterLinkKey) != 16 {
			return nil, enums.ErrorCodeUnmatchedType
		}
		rows = append(rows, types.GXStructure{d.MacAddress, d.HashedTrustCenterLinkKey})
	}
	v, err := cosemEncode(nil, enums.DataTypeStructure, types.GXStructure{extendedPanID, rows})
	if err != nil {
		return nil, err
	}
	return c.Method(g, 5, v, enums.DataTypeStructure)
}

// RemoveMirror requests removal using the companion-specific mirror controls.
func (g *GXDLMSZigBeeNetworkControl) RemoveMirror(c IGXDLMSClient, macAddress []byte, mirrorControl *types.GXBitString) ([][]byte, error) {
	if len(macAddress) != 8 || mirrorControl == nil {
		return nil, enums.ErrorCodeUnmatchedType
	}
	v, err := cosemEncode(nil, enums.DataTypeStructure, types.GXStructure{macAddress, mirrorControl})
	if err != nil {
		return nil, err
	}
	return c.Method(g, 7, v, enums.DataTypeStructure)
}

// UnregisterDevice requests the action for an eight-octet device IEEE address.
func (g *GXDLMSZigBeeNetworkControl) UnregisterDevice(c IGXDLMSClient, data []byte) ([][]byte, error) {
	if len(data) != 8 {
		return nil, enums.ErrorCodeUnmatchedType
	}
	return c.Method(g, 2, data, enums.DataTypeOctetString)
}

// UnregisterAllDevices encodes the PAN management action.
func (g *GXDLMSZigBeeNetworkControl) UnregisterAllDevices(c IGXDLMSClient) ([][]byte, error) {
	return c.Method(g, 3, int8(0), enums.DataTypeInt8)
}

// BackupPan encodes the PAN management action.
func (g *GXDLMSZigBeeNetworkControl) BackupPan(c IGXDLMSClient) ([][]byte, error) {
	return c.Method(g, 4, int8(0), enums.DataTypeInt8)
}

// IdentifyDevice requests the action for an eight-octet device IEEE address.
func (g *GXDLMSZigBeeNetworkControl) IdentifyDevice(c IGXDLMSClient, data []byte) ([][]byte, error) {
	if len(data) != 8 {
		return nil, enums.ErrorCodeUnmatchedType
	}
	return c.Method(g, 6, data, enums.DataTypeOctetString)
}

// UpdateNetworkKey encodes the PAN management action.
func (g *GXDLMSZigBeeNetworkControl) UpdateNetworkKey(c IGXDLMSClient) ([][]byte, error) {
	return c.Method(g, 8, int8(0), enums.DataTypeInt8)
}

// UpdateLinkKey requests the action for an eight-octet device IEEE address.
func (g *GXDLMSZigBeeNetworkControl) UpdateLinkKey(c IGXDLMSClient, data []byte) ([][]byte, error) {
	if len(data) != 8 {
		return nil, enums.ErrorCodeUnmatchedType
	}
	return c.Method(g, 9, data, enums.DataTypeOctetString)
}

// CreatePan encodes the PAN management action.
func (g *GXDLMSZigBeeNetworkControl) CreatePan(c IGXDLMSClient) ([][]byte, error) {
	return c.Method(g, 10, int8(0), enums.DataTypeInt8)
}

// RemovePan encodes the PAN management action.
func (g *GXDLMSZigBeeNetworkControl) RemovePan(c IGXDLMSClient) ([][]byte, error) {
	return c.Method(g, 11, int8(0), enums.DataTypeInt8)
}
