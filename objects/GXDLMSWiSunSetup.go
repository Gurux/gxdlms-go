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

// GXDLMSWiSunSetup models the WiSunSetup COSEM interface.
type GXDLMSWiSunSetup struct {
	GXDLMSObject
	// NetworkName is the ASCII name of the Wi-SUN network to join, limited to 32 octets.
	NetworkName []byte
	// RoutingMethod specifies whether packets use layer 2 or layer 3 routing; layer 3 is the default.
	RoutingMethod enums.WiSunRoutingMethod
	// PANID is the PAN identifier learned from the border router; 65535 is reserved for broadcast.
	PANID uint16
	// DiscoveryMinimumInterval is the network discovery minimum timeout in seconds.
	DiscoveryMinimumInterval uint8
	// DiscoveryMaximumInterval is the number of doublings of the discovery timeout, from 1 through 8.
	DiscoveryMaximumInterval uint8
	// DataMessageMinimumInterval is the minimum network broadcast timeout in seconds; the Wi-SUN default is 10.
	DataMessageMinimumInterval uint8
	// DataMessageMaximumInterval is the number of doublings of the minimum broadcast timeout; the Wi-SUN default is 3.
	DataMessageMaximumInterval uint8
	// DefaultDIOIntervalMinimum is the exponent defining the RPL DIO minimum interval as two to this power in milliseconds.
	DefaultDIOIntervalMinimum uint8
	// DefaultDIOIntervalDoublings is the number of doublings of the RPL DIO minimum interval, from 1 through 8.
	DefaultDIOIntervalDoublings uint8
	// ChannelPlan is the regulatory domain and operating class selecting the regional PHY settings.
	ChannelPlan GXWiSunChannelPlan
	// ChannelFunction is the fixed-channel or hopping algorithm used by the transmitting node.
	ChannelFunction enums.WiSunChannelFunction
	// ExcludedChannels is the mutually exclusive null, range-list or bit-mask exclusions from the hopping sequence.
	ExcludedChannels GXWiSunExcludedChannels
	// JoinState is the Wi-SUN join procedure state; applications exchange traffic only in the operational state.
	JoinState enums.WiSunJoinState
	// RegulatoryChannelExclusions is the permanent country-specific channel restrictions for the configured channel plan.
	RegulatoryChannelExclusions GXWiSunChannelExclusions
}

// Base returns the common COSEM identity and access metadata.
func (g *GXDLMSWiSunSetup) Base() *GXDLMSObject { return &g.GXDLMSObject }

// GetValues returns attributes in their normative order.
func (g *GXDLMSWiSunSetup) GetValues() []any {
	return []any{g.LogicalName(), g.NetworkName, g.RoutingMethod, g.PANID, g.DiscoveryMinimumInterval, g.DiscoveryMaximumInterval, g.DataMessageMinimumInterval, g.DataMessageMaximumInterval, g.DefaultDIOIntervalMinimum, g.DefaultDIOIntervalDoublings, g.ChannelPlan, g.ChannelFunction, g.ExcludedChannels, g.JoinState, g.RegulatoryChannelExclusions}
}

// GetNames returns localized attribute names.
func (g *GXDLMSWiSunSetup) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemNetworkName", "CosemRoutingMethod", "CosemPanId", "CosemDiscoveryMinimumInterval", "CosemDiscoveryMaximumInterval", "CosemDataMessageMinimumInterval", "CosemDataMessageMaximumInterval", "CosemDefaultDioIntervalMinimum", "CosemDefaultDioIntervalDoublings", "CosemChannelPlan", "CosemChannelFunction", "CosemExcludedChannels", "CosemJoinState", "CosemRegulatoryChannelExclusions")
}

// GetMethodNames returns localized action names.
func (g *GXDLMSWiSunSetup) GetMethodNames() []string {
	return cosemNames(&g.GXDLMSObject, "CosemResetJoinState")
}

// GetAttributeCount returns the supported attribute count.
func (g *GXDLMSWiSunSetup) GetAttributeCount() int { return 15 }

// GetMethodCount returns the supported action count.
func (g *GXDLMSWiSunSetup) GetMethodCount() int { return 1 }

// GetMaxSupportedVersion returns the highest implemented interface version.
func (g *GXDLMSWiSunSetup) GetMaxSupportedVersion() int { return 0 }

// GetAttributeIndexToRead returns readable attributes that need refreshing.
func (g *GXDLMSWiSunSetup) GetAttributeIndexToRead(all bool) []int {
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
func (g *GXDLMSWiSunSetup) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1:
		return enums.DataTypeOctetString, nil
	case 2:
		return enums.DataTypeOctetString, nil
	case 3:
		return enums.DataTypeEnum, nil
	case 4:
		return enums.DataTypeUint16, nil
	case 5:
		return enums.DataTypeUint8, nil
	case 6:
		return enums.DataTypeUint8, nil
	case 7:
		return enums.DataTypeUint8, nil
	case 8:
		return enums.DataTypeUint8, nil
	case 9:
		return enums.DataTypeUint8, nil
	case 10:
		return enums.DataTypeUint8, nil
	case 11:
		return enums.DataTypeStructure, nil
	case 12:
		return enums.DataTypeEnum, nil
	case 13:
		v, err := lpwanNative(g.ExcludedChannels)
		if err != nil {
			return enums.DataTypeNone, err
		}
		return lpwanType(v)
	case 14:
		return enums.DataTypeEnum, nil
	case 15:
		return enums.DataTypeStructure, nil
	}
	return enums.DataTypeNone, dlmserrors.ErrInvalidAttributeIndex
}

// nativeValue returns a value with nested wire types retained.
func (g *GXDLMSWiSunSetup) nativeValue(index int) (any, error) {
	switch index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		return lpwanNative(g.NetworkName)
	case 3:
		return lpwanNative(g.RoutingMethod)
	case 4:
		return lpwanNative(g.PANID)
	case 5:
		return lpwanNative(g.DiscoveryMinimumInterval)
	case 6:
		return lpwanNative(g.DiscoveryMaximumInterval)
	case 7:
		return lpwanNative(g.DataMessageMinimumInterval)
	case 8:
		return lpwanNative(g.DataMessageMaximumInterval)
	case 9:
		return lpwanNative(g.DefaultDIOIntervalMinimum)
	case 10:
		return lpwanNative(g.DefaultDIOIntervalDoublings)
	case 11:
		return lpwanNative(g.ChannelPlan)
	case 12:
		return lpwanNative(g.ChannelFunction)
	case 13:
		return lpwanNative(g.ExcludedChannels)
	case 14:
		return lpwanNative(g.JoinState)
	case 15:
		return lpwanNative(g.RegulatoryChannelExclusions)
	}
	return nil, dlmserrors.ErrInvalidAttributeIndex
}

// GetValue reads an attribute, encoding complex values as complete A-XDR.
func (g *GXDLMSWiSunSetup) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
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
func (g *GXDLMSWiSunSetup) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	var err error
	switch e.Index {
	case 1:
		var ln string
		ln, err = helpers.ToLogicalName(e.Value)
		if err == nil {
			err = g.SetLogicalName(ln)
		}
	case 2:
		var v []byte
		v, err = lpwanDecode[[]byte](e.Value)
		if err == nil {
			g.NetworkName = v
		}
	case 3:
		var v enums.WiSunRoutingMethod
		v, err = lpwanDecode[enums.WiSunRoutingMethod](e.Value)
		if err == nil {
			g.RoutingMethod = v
		}
	case 4:
		var v uint16
		v, err = lpwanDecode[uint16](e.Value)
		if err == nil {
			g.PANID = v
		}
	case 5:
		var v uint8
		v, err = lpwanDecode[uint8](e.Value)
		if err == nil {
			g.DiscoveryMinimumInterval = v
		}
	case 6:
		var v uint8
		v, err = lpwanDecode[uint8](e.Value)
		if err == nil {
			g.DiscoveryMaximumInterval = v
		}
	case 7:
		var v uint8
		v, err = lpwanDecode[uint8](e.Value)
		if err == nil {
			g.DataMessageMinimumInterval = v
		}
	case 8:
		var v uint8
		v, err = lpwanDecode[uint8](e.Value)
		if err == nil {
			g.DataMessageMaximumInterval = v
		}
	case 9:
		var v uint8
		v, err = lpwanDecode[uint8](e.Value)
		if err == nil {
			g.DefaultDIOIntervalMinimum = v
		}
	case 10:
		var v uint8
		v, err = lpwanDecode[uint8](e.Value)
		if err == nil {
			g.DefaultDIOIntervalDoublings = v
		}
	case 11:
		var v GXWiSunChannelPlan
		v, err = lpwanDecode[GXWiSunChannelPlan](e.Value)
		if err == nil {
			g.ChannelPlan = v
		}
	case 12:
		var v enums.WiSunChannelFunction
		v, err = lpwanDecode[enums.WiSunChannelFunction](e.Value)
		if err == nil {
			g.ChannelFunction = v
		}
	case 13:
		var v GXWiSunExcludedChannels
		v, err = lpwanDecode[GXWiSunExcludedChannels](e.Value)
		if err == nil {
			g.ExcludedChannels = v
		}
	case 14:
		var v enums.WiSunJoinState
		v, err = lpwanDecode[enums.WiSunJoinState](e.Value)
		if err == nil {
			g.JoinState = v
		}
	case 15:
		var v GXWiSunChannelExclusions
		v, err = lpwanDecode[GXWiSunChannelExclusions](e.Value)
		if err == nil {
			g.RegulatoryChannelExclusions = v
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
func (g *GXDLMSWiSunSetup) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	if e.Index != 1 || !lpwanResetParameter(e.Parameters) {
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, nil
	}
	g.JoinState = enums.WiSunJoinStateInitialization
	return nil, nil
}

// Load restores C#-compatible XML attributes and propagates validation errors.
func (g *GXDLMSWiSunSetup) Load(reader *GXXmlReader) error {
	{
		def, err := g.nativeValue(2)
		if err != nil {
			return err
		}
		v, err := reader.ReadElementContentAsObject("NetworkName", def, nil, 0)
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
		v, err := reader.ReadElementContentAsObject("RoutingMethod", def, nil, 0)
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
		v, err := reader.ReadElementContentAsObject("PanId", def, nil, 0)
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
		v, err := reader.ReadElementContentAsObject("DiscoveryMinimumInterval", def, nil, 0)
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
		v, err := reader.ReadElementContentAsObject("DiscoveryMaximumInterval", def, nil, 0)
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
		v, err := reader.ReadElementContentAsObject("DataMessageMinimumInterval", def, nil, 0)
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
		v, err := reader.ReadElementContentAsObject("DataMessageMaximumInterval", def, nil, 0)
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
		v, err := reader.ReadElementContentAsObject("DefaultDioIntervalMinimum", def, nil, 0)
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
		v, err := reader.ReadElementContentAsObject("DefaultDioIntervalDoublings", def, nil, 0)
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
		v, err := reader.ReadElementContentAsObject("ChannelPlan", def, nil, 0)
		if err != nil {
			return err
		}
		e := &internal.ValueEventArgs{Index: 11, Value: v}
		if err = g.SetValue(nil, e); err != nil {
			return err
		}
	}
	{
		def, err := g.nativeValue(12)
		if err != nil {
			return err
		}
		v, err := reader.ReadElementContentAsObject("ChannelFunction", def, nil, 0)
		if err != nil {
			return err
		}
		e := &internal.ValueEventArgs{Index: 12, Value: v}
		if err = g.SetValue(nil, e); err != nil {
			return err
		}
	}
	{
		def, err := g.nativeValue(13)
		if err != nil {
			return err
		}
		v, err := reader.ReadElementContentAsObject("ExcludedChannels", def, nil, 0)
		if err != nil {
			return err
		}
		e := &internal.ValueEventArgs{Index: 13, Value: v}
		if err = g.SetValue(nil, e); err != nil {
			return err
		}
	}
	{
		def, err := g.nativeValue(14)
		if err != nil {
			return err
		}
		v, err := reader.ReadElementContentAsObject("JoinState", def, nil, 0)
		if err != nil {
			return err
		}
		e := &internal.ValueEventArgs{Index: 14, Value: v}
		if err = g.SetValue(nil, e); err != nil {
			return err
		}
	}
	{
		def, err := g.nativeValue(15)
		if err != nil {
			return err
		}
		v, err := reader.ReadElementContentAsObject("RegulatoryChannelExclusions", def, nil, 0)
		if err != nil {
			return err
		}
		e := &internal.ValueEventArgs{Index: 15, Value: v}
		if err = g.SetValue(nil, e); err != nil {
			return err
		}
	}
	return nil
}

// Save writes C#-compatible typed XML attributes.
func (g *GXDLMSWiSunSetup) Save(writer *GXXmlWriter) error {
	{
		v, err := g.nativeValue(2)
		if err != nil {
			return err
		}
		dt, err := g.GetDataType(2)
		if err != nil {
			return err
		}
		err = lpwanWriteXML(writer, "NetworkName", v, dt, dt)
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
		err = lpwanWriteXML(writer, "RoutingMethod", v, dt, dt)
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
		err = lpwanWriteXML(writer, "PanId", v, dt, dt)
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
		err = lpwanWriteXML(writer, "DiscoveryMinimumInterval", v, dt, dt)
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
		err = lpwanWriteXML(writer, "DiscoveryMaximumInterval", v, dt, dt)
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
		err = lpwanWriteXML(writer, "DataMessageMinimumInterval", v, dt, dt)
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
		err = lpwanWriteXML(writer, "DataMessageMaximumInterval", v, dt, dt)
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
		err = lpwanWriteXML(writer, "DefaultDioIntervalMinimum", v, dt, dt)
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
		err = lpwanWriteXML(writer, "DefaultDioIntervalDoublings", v, dt, dt)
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
		err = lpwanWriteXML(writer, "ChannelPlan", v, dt, dt)
		if err != nil {
			return err
		}
	}
	{
		v, err := g.nativeValue(12)
		if err != nil {
			return err
		}
		dt, err := g.GetDataType(12)
		if err != nil {
			return err
		}
		err = lpwanWriteXML(writer, "ChannelFunction", v, dt, dt)
		if err != nil {
			return err
		}
	}
	{
		v, err := g.nativeValue(13)
		if err != nil {
			return err
		}
		dt, err := g.GetDataType(13)
		if err != nil {
			return err
		}
		err = lpwanWriteXML(writer, "ExcludedChannels", v, dt, dt)
		if err != nil {
			return err
		}
	}
	{
		v, err := g.nativeValue(14)
		if err != nil {
			return err
		}
		dt, err := g.GetDataType(14)
		if err != nil {
			return err
		}
		err = lpwanWriteXML(writer, "JoinState", v, dt, dt)
		if err != nil {
			return err
		}
	}
	{
		v, err := g.nativeValue(15)
		if err != nil {
			return err
		}
		dt, err := g.GetDataType(15)
		if err != nil {
			return err
		}
		err = lpwanWriteXML(writer, "RegulatoryChannelExclusions", v, dt, dt)
		if err != nil {
			return err
		}
	}
	return nil
}

// PostLoad completes loading; this interface has no object references to resolve.
func (g *GXDLMSWiSunSetup) PostLoad(reader *GXXmlReader) error { return nil }

// ResetJoinState builds action request frames for the caller to send.
func (g *GXDLMSWiSunSetup) ResetJoinState(client IGXDLMSClient) ([][]byte, error) {
	return client.Method(g, 1, int8(0), enums.DataTypeInt8)
}

// NewGXDLMSWiSunSetup constructs the interface with validated identity and standard defaults.
func NewGXDLMSWiSunSetup(ln string, sn int16) (*GXDLMSWiSunSetup, error) {
	if ln == "" {
		ln = "0.0.34.0.0.255"
	}
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSWiSunSetup{GXDLMSObject: GXDLMSObject{objectType: enums.ObjectTypeWiSunSetup, logicalName: ln, ShortName: sn}, NetworkName: []byte{}, RoutingMethod: enums.WiSunRoutingMethodLayer3, DataMessageMinimumInterval: 10, DataMessageMaximumInterval: 3, ChannelPlan: GXWiSunChannelPlan{}, ExcludedChannels: GXWiSunExcludedChannels{}, RegulatoryChannelExclusions: GXWiSunChannelExclusions{ExcludedChannels: lpwanEmptyBits()}}, nil
}
