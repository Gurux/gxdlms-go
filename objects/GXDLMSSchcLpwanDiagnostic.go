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

// GXDLMSSchcLpwanDiagnostic models the SchcLpwanDiagnostic COSEM interface.
type GXDLMSSchcLpwanDiagnostic struct {
	GXDLMSObject
	// PacketsTxCounter is the number of nonfragmented SCHC packets transmitted by the device.
	PacketsTxCounter uint32
	// PacketsRxCounter is the number of nonfragmented SCHC packets received by the device.
	PacketsRxCounter uint32
	// FragmentsTxCounter is the number of SCHC fragments transmitted by the device.
	FragmentsTxCounter uint32
	// FragmentsRxCounter is the number of SCHC fragments received by the device.
	FragmentsRxCounter uint32
	// AckTxCounter is the number of SCHC acknowledgement frames transmitted by the device.
	AckTxCounter uint32
	// AckRxCounter is the number of SCHC acknowledgement frames received by the device.
	AckRxCounter uint32
}

// Base returns the common COSEM identity and access metadata.
func (g *GXDLMSSchcLpwanDiagnostic) Base() *GXDLMSObject { return &g.GXDLMSObject }

// GetValues returns attributes in their normative order.
func (g *GXDLMSSchcLpwanDiagnostic) GetValues() []any {
	return []any{g.LogicalName(), g.PacketsTxCounter, g.PacketsRxCounter, g.FragmentsTxCounter, g.FragmentsRxCounter, g.AckTxCounter, g.AckRxCounter}
}

// GetNames returns localized attribute names.
func (g *GXDLMSSchcLpwanDiagnostic) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemPacketsTxCounter", "CosemPacketsRxCounter", "CosemFragmentsTxCounter", "CosemFragmentsRxCounter", "CosemAckTxCounter", "CosemAckRxCounter")
}

// GetMethodNames returns localized action names.
func (g *GXDLMSSchcLpwanDiagnostic) GetMethodNames() []string {
	return cosemNames(&g.GXDLMSObject, "ResetLabel")
}

// GetAttributeCount returns the supported attribute count.
func (g *GXDLMSSchcLpwanDiagnostic) GetAttributeCount() int { return 7 }

// GetMethodCount returns the supported action count.
func (g *GXDLMSSchcLpwanDiagnostic) GetMethodCount() int { return 1 }

// GetMaxSupportedVersion returns the highest implemented interface version.
func (g *GXDLMSSchcLpwanDiagnostic) GetMaxSupportedVersion() int { return 0 }

// GetAttributeIndexToRead returns readable attributes that need refreshing.
func (g *GXDLMSSchcLpwanDiagnostic) GetAttributeIndexToRead(all bool) []int {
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
func (g *GXDLMSSchcLpwanDiagnostic) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1:
		return enums.DataTypeOctetString, nil
	case 2:
		return enums.DataTypeUint32, nil
	case 3:
		return enums.DataTypeUint32, nil
	case 4:
		return enums.DataTypeUint32, nil
	case 5:
		return enums.DataTypeUint32, nil
	case 6:
		return enums.DataTypeUint32, nil
	case 7:
		return enums.DataTypeUint32, nil
	}
	return enums.DataTypeNone, dlmserrors.ErrInvalidAttributeIndex
}

// nativeValue returns a value with nested wire types retained.
func (g *GXDLMSSchcLpwanDiagnostic) nativeValue(index int) (any, error) {
	switch index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		return lpwanNative(g.PacketsTxCounter)
	case 3:
		return lpwanNative(g.PacketsRxCounter)
	case 4:
		return lpwanNative(g.FragmentsTxCounter)
	case 5:
		return lpwanNative(g.FragmentsRxCounter)
	case 6:
		return lpwanNative(g.AckTxCounter)
	case 7:
		return lpwanNative(g.AckRxCounter)
	}
	return nil, dlmserrors.ErrInvalidAttributeIndex
}

// GetValue reads an attribute, encoding complex values as complete A-XDR.
func (g *GXDLMSSchcLpwanDiagnostic) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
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
func (g *GXDLMSSchcLpwanDiagnostic) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	var err error
	switch e.Index {
	case 1:
		var ln string
		ln, err = helpers.ToLogicalName(e.Value)
		if err == nil {
			err = g.SetLogicalName(ln)
		}
	case 2:
		var v uint32
		v, err = lpwanDecode[uint32](e.Value)
		if err == nil {
			g.PacketsTxCounter = v
		}
	case 3:
		var v uint32
		v, err = lpwanDecode[uint32](e.Value)
		if err == nil {
			g.PacketsRxCounter = v
		}
	case 4:
		var v uint32
		v, err = lpwanDecode[uint32](e.Value)
		if err == nil {
			g.FragmentsTxCounter = v
		}
	case 5:
		var v uint32
		v, err = lpwanDecode[uint32](e.Value)
		if err == nil {
			g.FragmentsRxCounter = v
		}
	case 6:
		var v uint32
		v, err = lpwanDecode[uint32](e.Value)
		if err == nil {
			g.AckTxCounter = v
		}
	case 7:
		var v uint32
		v, err = lpwanDecode[uint32](e.Value)
		if err == nil {
			g.AckRxCounter = v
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
func (g *GXDLMSSchcLpwanDiagnostic) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	if e.Index != 1 || !lpwanResetParameter(e.Parameters) {
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, nil
	}
	g.PacketsTxCounter = 0
	g.PacketsRxCounter = 0
	g.FragmentsTxCounter = 0
	g.FragmentsRxCounter = 0
	g.AckTxCounter = 0
	g.AckRxCounter = 0
	return nil, nil
}

// Load restores C#-compatible XML attributes and propagates validation errors.
func (g *GXDLMSSchcLpwanDiagnostic) Load(reader *GXXmlReader) error {
	{
		def, err := g.nativeValue(2)
		if err != nil {
			return err
		}
		v, err := reader.ReadElementContentAsObject("PacketsTxCounter", def, nil, 0)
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
		v, err := reader.ReadElementContentAsObject("PacketsRxCounter", def, nil, 0)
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
		v, err := reader.ReadElementContentAsObject("FragmentsTxCounter", def, nil, 0)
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
		v, err := reader.ReadElementContentAsObject("FragmentsRxCounter", def, nil, 0)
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
		v, err := reader.ReadElementContentAsObject("AckTxCounter", def, nil, 0)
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
		v, err := reader.ReadElementContentAsObject("AckRxCounter", def, nil, 0)
		if err != nil {
			return err
		}
		e := &internal.ValueEventArgs{Index: 7, Value: v}
		if err = g.SetValue(nil, e); err != nil {
			return err
		}
	}
	return nil
}

// Save writes C#-compatible typed XML attributes.
func (g *GXDLMSSchcLpwanDiagnostic) Save(writer *GXXmlWriter) error {
	{
		v, err := g.nativeValue(2)
		if err != nil {
			return err
		}
		dt, err := g.GetDataType(2)
		if err != nil {
			return err
		}
		err = lpwanWriteXML(writer, "PacketsTxCounter", v, dt, dt)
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
		err = lpwanWriteXML(writer, "PacketsRxCounter", v, dt, dt)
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
		err = lpwanWriteXML(writer, "FragmentsTxCounter", v, dt, dt)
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
		err = lpwanWriteXML(writer, "FragmentsRxCounter", v, dt, dt)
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
		err = lpwanWriteXML(writer, "AckTxCounter", v, dt, dt)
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
		err = lpwanWriteXML(writer, "AckRxCounter", v, dt, dt)
		if err != nil {
			return err
		}
	}
	return nil
}

// PostLoad completes loading; this interface has no object references to resolve.
func (g *GXDLMSSchcLpwanDiagnostic) PostLoad(reader *GXXmlReader) error { return nil }

// Reset builds action request frames for the caller to send.
func (g *GXDLMSSchcLpwanDiagnostic) Reset(client IGXDLMSClient) ([][]byte, error) {
	return client.Method(g, 1, int8(0), enums.DataTypeInt8)
}

// NewGXDLMSSchcLpwanDiagnostic constructs the interface with validated identity and standard defaults.
func NewGXDLMSSchcLpwanDiagnostic(ln string, sn int16) (*GXDLMSSchcLpwanDiagnostic, error) {
	if ln == "" {
		ln = "0.0.25.13.0.255"
	}
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSSchcLpwanDiagnostic{GXDLMSObject: GXDLMSObject{objectType: enums.ObjectTypeSchcLpwanDiagnostic, logicalName: ln, ShortName: sn}}, nil
}
