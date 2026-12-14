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

// GXDLMSLoRaWanSetup models the LoRaWanSetup COSEM interface.
type GXDLMSLoRaWanSetup struct {
	GXDLMSObject
	// Class is the device receive-window class reported by the network implementation.
	Class enums.LoRaWanClass
	// State is the current network joining state and prior-connection status.
	State enums.LoRaWanState
	// MaximumTransmitEIRPSetting is the read-only device transmission capability in dBm as reported by the modem.
	MaximumTransmitEIRPSetting int8
	// AdaptiveDataRateMode specifies whether the network server may control device data rate and transmit power.
	AdaptiveDataRateMode bool
	// RegionalParameters is the regulatory region selecting default radio channels, power and duty-cycle constraints.
	RegionalParameters enums.LoRaWanRegion
	// DeviceOperation join request counts and elapsed times used to diagnose connection problems.
	DeviceOperation GXLoRaWanDeviceOperation
	// ModemVersions is the modem hardware, software, regional-parameter and protocol version identifiers.
	ModemVersions GXLoRaWanModemVersions
	// DeviceAddress is the 32-bit network-assigned device address, which is zero while not joined.
	DeviceAddress uint32
	// JoinStrategy is the vendor-defined code selecting the joining algorithm, timing and data rate.
	JoinStrategy uint8
	// MulticastParameters specifies up to four multicast groups and their scheduled receive windows.
	MulticastParameters []GXLoRaWanMulticastParameters
}

// Base returns the common COSEM identity and access metadata.
func (g *GXDLMSLoRaWanSetup) Base() *GXDLMSObject { return &g.GXDLMSObject }

// GetValues returns attributes in their normative order.
func (g *GXDLMSLoRaWanSetup) GetValues() []any {
	return []any{g.LogicalName(), g.Class, g.State, g.MaximumTransmitEIRPSetting, g.AdaptiveDataRateMode, g.RegionalParameters, g.DeviceOperation, g.ModemVersions, g.DeviceAddress, g.JoinStrategy, g.MulticastParameters}
}

// GetNames returns localized attribute names.
func (g *GXDLMSLoRaWanSetup) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemClass", "CosemState", "CosemMaximumTransmitEirpSetting", "CosemAdaptiveDataRateMode", "CosemRegionalParameters", "CosemDeviceOperation", "CosemModemVersions", "CosemDeviceAddress", "CosemJoinStrategy", "CosemMulticastParameters")
}

// GetMethodNames returns localized action names.
func (g *GXDLMSLoRaWanSetup) GetMethodNames() []string {
	return cosemNames(&g.GXDLMSObject, "CosemDisconnectFromNetwork", "CosemChangeClass", "CosemChangeRegion")
}

// GetAttributeCount returns the supported attribute count.
func (g *GXDLMSLoRaWanSetup) GetAttributeCount() int { return 11 }

// GetMethodCount returns the supported action count.
func (g *GXDLMSLoRaWanSetup) GetMethodCount() int { return 3 }

// GetMaxSupportedVersion returns the highest implemented interface version.
func (g *GXDLMSLoRaWanSetup) GetMaxSupportedVersion() int { return 0 }

// GetAttributeIndexToRead returns readable attributes that need refreshing.
func (g *GXDLMSLoRaWanSetup) GetAttributeIndexToRead(all bool) []int {
	var ret []int
	if all || g.LogicalName() == "" {
		ret = append(ret, 1)
	}
	for i := 2; i <= g.GetAttributeCount(); i++ {
		if all || g.CanRead(i) {
			ret = append(ret, i)
		}
	}
	return ret
}

// GetDataType returns the normative wire type or an invalid-index error.
func (g *GXDLMSLoRaWanSetup) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1:
		return enums.DataTypeOctetString, nil
	case 2:
		return enums.DataTypeEnum, nil
	case 3:
		return enums.DataTypeEnum, nil
	case 4:
		return enums.DataTypeInt8, nil
	case 5:
		return enums.DataTypeBoolean, nil
	case 6:
		return enums.DataTypeEnum, nil
	case 7:
		return enums.DataTypeStructure, nil
	case 8:
		return enums.DataTypeStructure, nil
	case 9:
		return enums.DataTypeUint32, nil
	case 10:
		return enums.DataTypeEnum, nil
	case 11:
		return enums.DataTypeArray, nil
	}
	return enums.DataTypeNone, dlmserrors.ErrInvalidAttributeIndex
}

// nativeValue returns a value with nested wire types retained.
func (g *GXDLMSLoRaWanSetup) nativeValue(index int) (any, error) {
	switch index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		return lpwanNative(g.Class)
	case 3:
		return lpwanNative(g.State)
	case 4:
		return lpwanNative(g.MaximumTransmitEIRPSetting)
	case 5:
		return lpwanNative(g.AdaptiveDataRateMode)
	case 6:
		return lpwanNative(g.RegionalParameters)
	case 7:
		return lpwanNative(g.DeviceOperation)
	case 8:
		return lpwanNative(g.ModemVersions)
	case 9:
		return lpwanNative(g.DeviceAddress)
	case 10:
		return lpwanNative(g.JoinStrategy)
	case 11:
		return lpwanNative(g.MulticastParameters)
	}
	return nil, dlmserrors.ErrInvalidAttributeIndex
}

// GetValue reads an attribute, encoding complex values as complete A-XDR.
func (g *GXDLMSLoRaWanSetup) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	dt, err := g.GetDataType(int(e.Index))
	if err != nil {
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, err
	}
	v, err := g.nativeValue(int(e.Index))
	if err != nil {
		e.Error = enums.ErrorCodeUnmatchedType
		return nil, err
	}
	if dt == enums.DataTypeArray || dt == enums.DataTypeStructure {
		e.ByteArray = true
		return lpwanEncode(settings, dt, v)
	}
	return v, nil
}

// SetValue validates and assigns an attribute without partial composite mutation.
func (g *GXDLMSLoRaWanSetup) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	var err error
	switch e.Index {
	case 1:
		var ln string
		ln, err = helpers.ToLogicalName(e.Value)
		if err == nil {
			err = g.SetLogicalName(ln)
		}
	case 2:
		var v enums.LoRaWanClass
		v, err = lpwanDecode[enums.LoRaWanClass](e.Value)
		if err == nil {
			g.Class = v
		}
	case 3:
		var v enums.LoRaWanState
		v, err = lpwanDecode[enums.LoRaWanState](e.Value)
		if err == nil {
			g.State = v
		}
	case 4:
		var v int8
		v, err = lpwanDecode[int8](e.Value)
		if err == nil {
			g.MaximumTransmitEIRPSetting = v
		}
	case 5:
		var v bool
		v, err = lpwanDecode[bool](e.Value)
		if err == nil {
			g.AdaptiveDataRateMode = v
		}
	case 6:
		var v enums.LoRaWanRegion
		v, err = lpwanDecode[enums.LoRaWanRegion](e.Value)
		if err == nil {
			g.RegionalParameters = v
		}
	case 7:
		var v GXLoRaWanDeviceOperation
		v, err = lpwanDecode[GXLoRaWanDeviceOperation](e.Value)
		if err == nil {
			g.DeviceOperation = v
		}
	case 8:
		var v GXLoRaWanModemVersions
		v, err = lpwanDecode[GXLoRaWanModemVersions](e.Value)
		if err == nil {
			g.ModemVersions = v
		}
	case 9:
		var v uint32
		v, err = lpwanDecode[uint32](e.Value)
		if err == nil {
			g.DeviceAddress = v
		}
	case 10:
		var v uint8
		v, err = lpwanDecode[uint8](e.Value)
		if err == nil {
			g.JoinStrategy = v
		}
	case 11:
		var v []GXLoRaWanMulticastParameters
		v, err = lpwanDecode[[]GXLoRaWanMulticastParameters](e.Value)
		if err == nil {
			g.MulticastParameters = v
		}
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return dlmserrors.ErrInvalidAttributeIndex
	}
	if err != nil {
		e.Error = enums.ErrorCodeUnmatchedType
	}
	return err
}

// Invoke executes supported local resets and denies device-dependent actions.
func (g *GXDLMSLoRaWanSetup) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// Load restores C#-compatible XML attributes and propagates validation errors.
func (g *GXDLMSLoRaWanSetup) Load(reader *GXXmlReader) error {
	{
		def, err := g.nativeValue(2)
		if err != nil {
			return err
		}
		v, err := reader.ReadElementContentAsObject("Class", def, nil, 0)
		if err != nil {
			return err
		}
		e := &internal.ValueEventArgs{Index: 2, Value: v}
		if err = g.SetValue(nil, e); err != nil {
			return err
		}
	}
	{
		def, err := g.nativeValue(3)
		if err != nil {
			return err
		}
		v, err := reader.ReadElementContentAsObject("State", def, nil, 0)
		if err != nil {
			return err
		}
		e := &internal.ValueEventArgs{Index: 3, Value: v}
		if err = g.SetValue(nil, e); err != nil {
			return err
		}
	}
	{
		def, err := g.nativeValue(4)
		if err != nil {
			return err
		}
		v, err := reader.ReadElementContentAsObject("MaximumTransmitEirpSetting", def, nil, 0)
		if err != nil {
			return err
		}
		e := &internal.ValueEventArgs{Index: 4, Value: v}
		if err = g.SetValue(nil, e); err != nil {
			return err
		}
	}
	{
		def, err := g.nativeValue(5)
		if err != nil {
			return err
		}
		v, err := reader.ReadElementContentAsObject("AdaptiveDataRateMode", def, nil, 0)
		if err != nil {
			return err
		}
		e := &internal.ValueEventArgs{Index: 5, Value: v}
		if err = g.SetValue(nil, e); err != nil {
			return err
		}
	}
	{
		def, err := g.nativeValue(6)
		if err != nil {
			return err
		}
		v, err := reader.ReadElementContentAsObject("RegionalParameters", def, nil, 0)
		if err != nil {
			return err
		}
		e := &internal.ValueEventArgs{Index: 6, Value: v}
		if err = g.SetValue(nil, e); err != nil {
			return err
		}
	}
	{
		def, err := g.nativeValue(7)
		if err != nil {
			return err
		}
		v, err := reader.ReadElementContentAsObject("DeviceOperation", def, nil, 0)
		if err != nil {
			return err
		}
		e := &internal.ValueEventArgs{Index: 7, Value: v}
		if err = g.SetValue(nil, e); err != nil {
			return err
		}
	}
	{
		def, err := g.nativeValue(8)
		if err != nil {
			return err
		}
		v, err := reader.ReadElementContentAsObject("ModemVersions", def, nil, 0)
		if err != nil {
			return err
		}
		e := &internal.ValueEventArgs{Index: 8, Value: v}
		if err = g.SetValue(nil, e); err != nil {
			return err
		}
	}
	{
		def, err := g.nativeValue(9)
		if err != nil {
			return err
		}
		v, err := reader.ReadElementContentAsObject("DeviceAddress", def, nil, 0)
		if err != nil {
			return err
		}
		e := &internal.ValueEventArgs{Index: 9, Value: v}
		if err = g.SetValue(nil, e); err != nil {
			return err
		}
	}
	{
		def, err := g.nativeValue(10)
		if err != nil {
			return err
		}
		v, err := reader.ReadElementContentAsObject("JoinStrategy", def, nil, 0)
		if err != nil {
			return err
		}
		e := &internal.ValueEventArgs{Index: 10, Value: v}
		if err = g.SetValue(nil, e); err != nil {
			return err
		}
	}
	{
		def, err := g.nativeValue(11)
		if err != nil {
			return err
		}
		v, err := reader.ReadElementContentAsObject("MulticastParameters", def, nil, 0)
		if err != nil {
			return err
		}
		e := &internal.ValueEventArgs{Index: 11, Value: v}
		if err = g.SetValue(nil, e); err != nil {
			return err
		}
	}
	return nil
}

// Save writes C#-compatible typed XML attributes.
func (g *GXDLMSLoRaWanSetup) Save(writer *GXXmlWriter) error {
	{
		v, err := g.nativeValue(2)
		if err != nil {
			return err
		}
		dt, err := g.GetDataType(2)
		if err != nil {
			return err
		}
		err = lpwanWriteXML(writer, "Class", v, dt, dt)
		if err != nil {
			return err
		}
	}
	{
		v, err := g.nativeValue(3)
		if err != nil {
			return err
		}
		dt, err := g.GetDataType(3)
		if err != nil {
			return err
		}
		err = lpwanWriteXML(writer, "State", v, dt, dt)
		if err != nil {
			return err
		}
	}
	{
		v, err := g.nativeValue(4)
		if err != nil {
			return err
		}
		dt, err := g.GetDataType(4)
		if err != nil {
			return err
		}
		err = lpwanWriteXML(writer, "MaximumTransmitEirpSetting", v, dt, dt)
		if err != nil {
			return err
		}
	}
	{
		v, err := g.nativeValue(5)
		if err != nil {
			return err
		}
		dt, err := g.GetDataType(5)
		if err != nil {
			return err
		}
		err = lpwanWriteXML(writer, "AdaptiveDataRateMode", v, dt, dt)
		if err != nil {
			return err
		}
	}
	{
		v, err := g.nativeValue(6)
		if err != nil {
			return err
		}
		dt, err := g.GetDataType(6)
		if err != nil {
			return err
		}
		err = lpwanWriteXML(writer, "RegionalParameters", v, dt, dt)
		if err != nil {
			return err
		}
	}
	{
		v, err := g.nativeValue(7)
		if err != nil {
			return err
		}
		dt, err := g.GetDataType(7)
		if err != nil {
			return err
		}
		err = lpwanWriteXML(writer, "DeviceOperation", v, dt, dt)
		if err != nil {
			return err
		}
	}
	{
		v, err := g.nativeValue(8)
		if err != nil {
			return err
		}
		dt, err := g.GetDataType(8)
		if err != nil {
			return err
		}
		err = lpwanWriteXML(writer, "ModemVersions", v, dt, dt)
		if err != nil {
			return err
		}
	}
	{
		v, err := g.nativeValue(9)
		if err != nil {
			return err
		}
		dt, err := g.GetDataType(9)
		if err != nil {
			return err
		}
		err = lpwanWriteXML(writer, "DeviceAddress", v, dt, dt)
		if err != nil {
			return err
		}
	}
	{
		v, err := g.nativeValue(10)
		if err != nil {
			return err
		}
		dt, err := g.GetDataType(10)
		if err != nil {
			return err
		}
		err = lpwanWriteXML(writer, "JoinStrategy", v, dt, dt)
		if err != nil {
			return err
		}
	}
	{
		v, err := g.nativeValue(11)
		if err != nil {
			return err
		}
		dt, err := g.GetDataType(11)
		if err != nil {
			return err
		}
		err = lpwanWriteXML(writer, "MulticastParameters", v, dt, dt)
		if err != nil {
			return err
		}
	}
	return nil
}

// PostLoad completes loading; this interface has no object references to resolve.
func (g *GXDLMSLoRaWanSetup) PostLoad(reader *GXXmlReader) error { return nil }

// DisconnectFromNetwork builds action request frames for the caller to send.
func (g *GXDLMSLoRaWanSetup) DisconnectFromNetwork(client IGXDLMSClient) ([][]byte, error) {
	return client.Method(g, 1, int8(0), enums.DataTypeInt8)
}

// ChangeClass builds action request frames for the caller to send.
func (g *GXDLMSLoRaWanSetup) ChangeClass(client IGXDLMSClient, value enums.LoRaWanClass) ([][]byte, error) {
	return client.Method(g, 2, uint8(value), enums.DataTypeEnum)
}

// ChangeRegion builds action request frames for the caller to send.
func (g *GXDLMSLoRaWanSetup) ChangeRegion(client IGXDLMSClient, value enums.LoRaWanRegion) ([][]byte, error) {
	return client.Method(g, 3, uint8(value), enums.DataTypeEnum)
}

// NewGXDLMSLoRaWanSetup constructs the interface with validated identity and standard defaults.
func NewGXDLMSLoRaWanSetup(ln string, sn int16) (*GXDLMSLoRaWanSetup, error) {
	if ln == "" {
		ln = "0.0.25.14.0.255"
	}
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSLoRaWanSetup{GXDLMSObject: GXDLMSObject{objectType: enums.ObjectTypeLoRaWanSetup, logicalName: ln, ShortName: sn}, DeviceOperation: GXLoRaWanDeviceOperation{}, ModemVersions: GXLoRaWanModemVersions{HardwareVersion: []byte{}, SoftwareVersion: []byte{}, RegionalParametersVersion: []byte{}, ProtocolVersion: []byte{}}, MulticastParameters: []GXLoRaWanMulticastParameters{}}, nil
}
