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

// GXDLMSMplDiagnostic models the MplDiagnostic COSEM interface.
type GXDLMSMplDiagnostic struct {
	GXDLMSObject
	// ProactiveForwarding is the MPL PROACTIVE_FORWARDING flag defined by RFC 7774.
	ProactiveForwarding bool
	// Z is the reserved MPL field, transmitted as zero and ignored by receiving clients.
	Z uint8
	// TimeUnit is the timer unit in milliseconds; zero and 255 are reserved.
	TimeUnit uint8
	// SeedEntryLifetime SEED_SET_ENTRY_LIFETIME divided by the configured timer unit.
	SeedEntryLifetime uint16
	// DataMessageK is the redundancy constant for the MPL data-message Trickle timer.
	DataMessageK uint8
	// DataMessageMinimumInterval is the MPL data-message minimum interval divided by the configured timer unit.
	DataMessageMinimumInterval uint16
	// DataMessageMaximumInterval is the number of doublings of the MPL data-message minimum interval.
	DataMessageMaximumInterval uint8
	// DataMessageTimerExpirations is the maximum number of expirations of the MPL data-message timer.
	DataMessageTimerExpirations uint16
	// ControlMessageK is the redundancy constant for the MPL control-message Trickle timer.
	ControlMessageK uint8
	// ControlMessageMinimumInterval is the MPL control-message minimum interval divided by the timer unit.
	ControlMessageMinimumInterval uint16
	// ControlMessageMaximumInterval is the number of doublings of the MPL control-message minimum interval.
	ControlMessageMaximumInterval uint8
	// ControlMessageTimerExpirations is the maximum number of expirations of the MPL control-message timer.
	ControlMessageTimerExpirations uint16
}

// Base returns the common COSEM identity and access metadata.
func (g *GXDLMSMplDiagnostic) Base() *GXDLMSObject { return &g.GXDLMSObject }

// GetValues returns attributes in their normative order.
func (g *GXDLMSMplDiagnostic) GetValues() []any {
	return []any{g.LogicalName(), g.ProactiveForwarding, g.Z, g.TimeUnit, g.SeedEntryLifetime, g.DataMessageK, g.DataMessageMinimumInterval, g.DataMessageMaximumInterval, g.DataMessageTimerExpirations, g.ControlMessageK, g.ControlMessageMinimumInterval, g.ControlMessageMaximumInterval, g.ControlMessageTimerExpirations}
}

// GetNames returns localized attribute names.
func (g *GXDLMSMplDiagnostic) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemProactiveForwarding", "CosemZ", "CosemTimeUnit", "CosemSeedEntryLifetime", "CosemDataMessageK", "CosemDataMessageMinimumInterval", "CosemDataMessageMaximumInterval", "CosemDataMessageTimerExpirations", "CosemControlMessageK", "CosemControlMessageMinimumInterval", "CosemControlMessageMaximumInterval", "CosemControlMessageTimerExpirations")
}

// GetMethodNames returns localized action names.
func (g *GXDLMSMplDiagnostic) GetMethodNames() []string {
	return cosemNames(&g.GXDLMSObject, "ResetLabel")
}

// GetAttributeCount returns the supported attribute count.
func (g *GXDLMSMplDiagnostic) GetAttributeCount() int { return 13 }

// GetMethodCount returns the supported action count.
func (g *GXDLMSMplDiagnostic) GetMethodCount() int { return 1 }

// GetMaxSupportedVersion returns the highest implemented interface version.
func (g *GXDLMSMplDiagnostic) GetMaxSupportedVersion() int { return 0 }

// GetAttributeIndexToRead returns readable attributes that need refreshing.
func (g *GXDLMSMplDiagnostic) GetAttributeIndexToRead(all bool) []int {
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
func (g *GXDLMSMplDiagnostic) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1:
		return enums.DataTypeOctetString, nil
	case 2:
		return enums.DataTypeBoolean, nil
	case 3:
		return enums.DataTypeUint8, nil
	case 4:
		return enums.DataTypeUint8, nil
	case 5:
		return enums.DataTypeUint16, nil
	case 6:
		return enums.DataTypeUint8, nil
	case 7:
		return enums.DataTypeUint16, nil
	case 8:
		return enums.DataTypeUint8, nil
	case 9:
		return enums.DataTypeUint16, nil
	case 10:
		return enums.DataTypeUint8, nil
	case 11:
		return enums.DataTypeUint16, nil
	case 12:
		return enums.DataTypeUint8, nil
	case 13:
		return enums.DataTypeUint16, nil
	}
	return enums.DataTypeNone, dlmserrors.ErrInvalidAttributeIndex
}

// nativeValue returns a value with nested wire types retained.
func (g *GXDLMSMplDiagnostic) nativeValue(index int) (any, error) {
	switch index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		return lpwanNative(g.ProactiveForwarding)
	case 3:
		return lpwanNative(g.Z)
	case 4:
		return lpwanNative(g.TimeUnit)
	case 5:
		return lpwanNative(g.SeedEntryLifetime)
	case 6:
		return lpwanNative(g.DataMessageK)
	case 7:
		return lpwanNative(g.DataMessageMinimumInterval)
	case 8:
		return lpwanNative(g.DataMessageMaximumInterval)
	case 9:
		return lpwanNative(g.DataMessageTimerExpirations)
	case 10:
		return lpwanNative(g.ControlMessageK)
	case 11:
		return lpwanNative(g.ControlMessageMinimumInterval)
	case 12:
		return lpwanNative(g.ControlMessageMaximumInterval)
	case 13:
		return lpwanNative(g.ControlMessageTimerExpirations)
	}
	return nil, dlmserrors.ErrInvalidAttributeIndex
}

// GetValue reads an attribute, encoding complex values as complete A-XDR.
func (g *GXDLMSMplDiagnostic) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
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
func (g *GXDLMSMplDiagnostic) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	var err error
	switch e.Index {
	case 1:
		var ln string
		ln, err = helpers.ToLogicalName(e.Value)
		if err == nil {
			err = g.SetLogicalName(ln)
		}
	case 2:
		var v bool
		v, err = lpwanDecode[bool](e.Value)
		if err == nil {
			g.ProactiveForwarding = v
		}
	case 3:
		var v uint8
		v, err = lpwanDecode[uint8](e.Value)
		if err == nil {
			g.Z = v
		}
	case 4:
		var v uint8
		v, err = lpwanDecode[uint8](e.Value)
		if err == nil {
			g.TimeUnit = v
		}
	case 5:
		var v uint16
		v, err = lpwanDecode[uint16](e.Value)
		if err == nil {
			g.SeedEntryLifetime = v
		}
	case 6:
		var v uint8
		v, err = lpwanDecode[uint8](e.Value)
		if err == nil {
			g.DataMessageK = v
		}
	case 7:
		var v uint16
		v, err = lpwanDecode[uint16](e.Value)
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
		var v uint16
		v, err = lpwanDecode[uint16](e.Value)
		if err == nil {
			g.DataMessageTimerExpirations = v
		}
	case 10:
		var v uint8
		v, err = lpwanDecode[uint8](e.Value)
		if err == nil {
			g.ControlMessageK = v
		}
	case 11:
		var v uint16
		v, err = lpwanDecode[uint16](e.Value)
		if err == nil {
			g.ControlMessageMinimumInterval = v
		}
	case 12:
		var v uint8
		v, err = lpwanDecode[uint8](e.Value)
		if err == nil {
			g.ControlMessageMaximumInterval = v
		}
	case 13:
		var v uint16
		v, err = lpwanDecode[uint16](e.Value)
		if err == nil {
			g.ControlMessageTimerExpirations = v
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
func (g *GXDLMSMplDiagnostic) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	if e.Index != 1 || !lpwanResetParameter(e.Parameters) {
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, nil
	}
	g.ProactiveForwarding = false
	g.Z = 0
	g.TimeUnit = 0
	g.SeedEntryLifetime = 0
	g.DataMessageK = 0
	g.DataMessageMinimumInterval = 0
	g.DataMessageMaximumInterval = 0
	g.DataMessageTimerExpirations = 0
	g.ControlMessageK = 0
	g.ControlMessageMinimumInterval = 0
	g.ControlMessageMaximumInterval = 0
	g.ControlMessageTimerExpirations = 0
	return nil, nil
}

// Load restores C#-compatible XML attributes and propagates validation errors.
func (g *GXDLMSMplDiagnostic) Load(reader *GXXmlReader) error {
	{
		def, err := g.nativeValue(2)
		if err != nil {
			return err
		}
		v, err := reader.ReadElementContentAsObject("ProactiveForwarding", def, nil, 0)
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
		v, err := reader.ReadElementContentAsObject("Z", def, nil, 0)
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
		v, err := reader.ReadElementContentAsObject("TimeUnit", def, nil, 0)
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
		v, err := reader.ReadElementContentAsObject("SeedEntryLifetime", def, nil, 0)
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
		v, err := reader.ReadElementContentAsObject("DataMessageK", def, nil, 0)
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
		v, err := reader.ReadElementContentAsObject("DataMessageTimerExpirations", def, nil, 0)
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
		v, err := reader.ReadElementContentAsObject("ControlMessageK", def, nil, 0)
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
		v, err := reader.ReadElementContentAsObject("ControlMessageMinimumInterval", def, nil, 0)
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
		v, err := reader.ReadElementContentAsObject("ControlMessageMaximumInterval", def, nil, 0)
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
		v, err := reader.ReadElementContentAsObject("ControlMessageTimerExpirations", def, nil, 0)
		if err != nil {
			return err
		}
		e := &internal.ValueEventArgs{Index: 13, Value: v}
		if err = g.SetValue(nil, e); err != nil {
			return err
		}
	}
	return nil
}

// Save writes C#-compatible typed XML attributes.
func (g *GXDLMSMplDiagnostic) Save(writer *GXXmlWriter) error {
	{
		v, err := g.nativeValue(2)
		if err != nil {
			return err
		}
		dt, err := g.GetDataType(2)
		if err != nil {
			return err
		}
		err = lpwanWriteXML(writer, "ProactiveForwarding", v, dt, dt)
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
		err = lpwanWriteXML(writer, "Z", v, dt, dt)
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
		err = lpwanWriteXML(writer, "TimeUnit", v, dt, dt)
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
		err = lpwanWriteXML(writer, "SeedEntryLifetime", v, dt, dt)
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
		err = lpwanWriteXML(writer, "DataMessageK", v, dt, dt)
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
		err = lpwanWriteXML(writer, "DataMessageTimerExpirations", v, dt, dt)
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
		err = lpwanWriteXML(writer, "ControlMessageK", v, dt, dt)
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
		err = lpwanWriteXML(writer, "ControlMessageMinimumInterval", v, dt, dt)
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
		err = lpwanWriteXML(writer, "ControlMessageMaximumInterval", v, dt, dt)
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
		err = lpwanWriteXML(writer, "ControlMessageTimerExpirations", v, dt, dt)
		if err != nil {
			return err
		}
	}
	return nil
}

// PostLoad completes loading; this interface has no object references to resolve.
func (g *GXDLMSMplDiagnostic) PostLoad(reader *GXXmlReader) error { return nil }

// Reset builds action request frames for the caller to send.
func (g *GXDLMSMplDiagnostic) Reset(client IGXDLMSClient) ([][]byte, error) {
	return client.Method(g, 1, int8(0), enums.DataTypeInt8)
}

// NewGXDLMSMplDiagnostic constructs the interface with validated identity and standard defaults.
func NewGXDLMSMplDiagnostic(ln string, sn int16) (*GXDLMSMplDiagnostic, error) {
	if ln == "" {
		ln = "0.0.34.3.0.255"
	}
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSMplDiagnostic{GXDLMSObject: GXDLMSObject{objectType: enums.ObjectTypeMplDiagnostic, logicalName: ln, ShortName: sn}}, nil
}
