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

// GXDLMSLoRaWanDiagnostic models the LoRaWanDiagnostic COSEM interface.
type GXDLMSLoRaWanDiagnostic struct {
	GXDLMSObject
	// InternalErrorCode is the vendor-defined fault-condition code reported by the modem.
	InternalErrorCode uint8
	// OutFramesUnconfirmedCounter is the number of unconfirmed frames sent by the device.
	OutFramesUnconfirmedCounter uint32
	// OutFramesConfirmedCounter is the number of confirmed frames sent by the device.
	OutFramesConfirmedCounter uint32
	// InFramesUnconfirmedCounter is the number of unconfirmed frames received by the device.
	InFramesUnconfirmedCounter uint32
	// InFramesConfirmedCounter is the number of confirmed frames received by the device.
	InFramesConfirmedCounter uint32
	// InMACCommandCounter is the number of MAC commands received from the network.
	InMACCommandCounter uint32
	// InMACAnswerErrorCounter is the number of MAC answers sent with an error indication.
	InMACAnswerErrorCounter uint32
	// InMACIgnoredCounter is the number of received MAC commands ignored by the device.
	InMACIgnoredCounter uint32
	// PacketErrorRate is the packet error rate in percent computed over the last five downlinks.
	PacketErrorRate int8
	// MeanRSSIRX1 is the mean received signal strength in dBm over the last five RX1 downlinks.
	MeanRSSIRX1 int8
	// MeanSNRRX1 is the mean signal-to-noise ratio in dB over the last five RX1 downlinks.
	MeanSNRRX1 int8
	// MeanRSSIRX2 is the mean received signal strength in dBm over the last five RX2 downlinks.
	MeanRSSIRX2 int8
	// MeanSNRRX2 is the mean signal-to-noise ratio in dB over the last five RX2 downlinks.
	MeanSNRRX2 int8
}

// Base returns the common COSEM identity and access metadata.
func (g *GXDLMSLoRaWanDiagnostic) Base() *GXDLMSObject { return &g.GXDLMSObject }

// GetValues returns attributes in their normative order.
func (g *GXDLMSLoRaWanDiagnostic) GetValues() []any {
	return []any{g.LogicalName(), g.InternalErrorCode, g.OutFramesUnconfirmedCounter, g.OutFramesConfirmedCounter, g.InFramesUnconfirmedCounter, g.InFramesConfirmedCounter, g.InMACCommandCounter, g.InMACAnswerErrorCounter, g.InMACIgnoredCounter, g.PacketErrorRate, g.MeanRSSIRX1, g.MeanSNRRX1, g.MeanRSSIRX2, g.MeanSNRRX2}
}

// GetNames returns localized attribute names.
func (g *GXDLMSLoRaWanDiagnostic) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemInternalErrorCode", "CosemOutFramesUnconfirmedCounter", "CosemOutFramesConfirmedCounter", "CosemInFramesUnconfirmedCounter", "CosemInFramesConfirmedCounter", "CosemInMacCommandCounter", "CosemInMacAnswerErrorCounter", "CosemInMacIgnoredCounter", "CosemPacketErrorRate", "CosemMeanRssiRx1", "CosemMeanSnrRx1", "CosemMeanRssiRx2", "CosemMeanSnrRx2")
}

// GetMethodNames returns localized action names.
func (g *GXDLMSLoRaWanDiagnostic) GetMethodNames() []string {
	return cosemNames(&g.GXDLMSObject, "ResetLabel")
}

// GetAttributeCount returns the supported attribute count.
func (g *GXDLMSLoRaWanDiagnostic) GetAttributeCount() int { return 14 }

// GetMethodCount returns the supported action count.
func (g *GXDLMSLoRaWanDiagnostic) GetMethodCount() int { return 1 }

// GetMaxSupportedVersion returns the highest implemented interface version.
func (g *GXDLMSLoRaWanDiagnostic) GetMaxSupportedVersion() int { return 0 }

// GetAttributeIndexToRead returns readable attributes that need refreshing.
func (g *GXDLMSLoRaWanDiagnostic) GetAttributeIndexToRead(all bool) []int {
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
func (g *GXDLMSLoRaWanDiagnostic) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1:
		return enums.DataTypeOctetString, nil
	case 2:
		return enums.DataTypeEnum, nil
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
	case 8:
		return enums.DataTypeUint32, nil
	case 9:
		return enums.DataTypeUint32, nil
	case 10:
		return enums.DataTypeInt8, nil
	case 11:
		return enums.DataTypeInt8, nil
	case 12:
		return enums.DataTypeInt8, nil
	case 13:
		return enums.DataTypeInt8, nil
	case 14:
		return enums.DataTypeInt8, nil
	}
	return enums.DataTypeNone, dlmserrors.ErrInvalidAttributeIndex
}

// nativeValue returns a value with nested wire types retained.
func (g *GXDLMSLoRaWanDiagnostic) nativeValue(index int) (any, error) {
	switch index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		return lpwanNative(g.InternalErrorCode)
	case 3:
		return lpwanNative(g.OutFramesUnconfirmedCounter)
	case 4:
		return lpwanNative(g.OutFramesConfirmedCounter)
	case 5:
		return lpwanNative(g.InFramesUnconfirmedCounter)
	case 6:
		return lpwanNative(g.InFramesConfirmedCounter)
	case 7:
		return lpwanNative(g.InMACCommandCounter)
	case 8:
		return lpwanNative(g.InMACAnswerErrorCounter)
	case 9:
		return lpwanNative(g.InMACIgnoredCounter)
	case 10:
		return lpwanNative(g.PacketErrorRate)
	case 11:
		return lpwanNative(g.MeanRSSIRX1)
	case 12:
		return lpwanNative(g.MeanSNRRX1)
	case 13:
		return lpwanNative(g.MeanRSSIRX2)
	case 14:
		return lpwanNative(g.MeanSNRRX2)
	}
	return nil, dlmserrors.ErrInvalidAttributeIndex
}

// GetValue reads an attribute, encoding complex values as complete A-XDR.
func (g *GXDLMSLoRaWanDiagnostic) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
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
func (g *GXDLMSLoRaWanDiagnostic) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	var err error
	switch e.Index {
	case 1:
		var ln string
		ln, err = helpers.ToLogicalName(e.Value)
		if err == nil {
			err = g.SetLogicalName(ln)
		}
	case 2:
		var v uint8
		v, err = lpwanDecode[uint8](e.Value)
		if err == nil {
			g.InternalErrorCode = v
		}
	case 3:
		var v uint32
		v, err = lpwanDecode[uint32](e.Value)
		if err == nil {
			g.OutFramesUnconfirmedCounter = v
		}
	case 4:
		var v uint32
		v, err = lpwanDecode[uint32](e.Value)
		if err == nil {
			g.OutFramesConfirmedCounter = v
		}
	case 5:
		var v uint32
		v, err = lpwanDecode[uint32](e.Value)
		if err == nil {
			g.InFramesUnconfirmedCounter = v
		}
	case 6:
		var v uint32
		v, err = lpwanDecode[uint32](e.Value)
		if err == nil {
			g.InFramesConfirmedCounter = v
		}
	case 7:
		var v uint32
		v, err = lpwanDecode[uint32](e.Value)
		if err == nil {
			g.InMACCommandCounter = v
		}
	case 8:
		var v uint32
		v, err = lpwanDecode[uint32](e.Value)
		if err == nil {
			g.InMACAnswerErrorCounter = v
		}
	case 9:
		var v uint32
		v, err = lpwanDecode[uint32](e.Value)
		if err == nil {
			g.InMACIgnoredCounter = v
		}
	case 10:
		var v int8
		v, err = lpwanDecode[int8](e.Value)
		if err == nil {
			g.PacketErrorRate = v
		}
	case 11:
		var v int8
		v, err = lpwanDecode[int8](e.Value)
		if err == nil {
			g.MeanRSSIRX1 = v
		}
	case 12:
		var v int8
		v, err = lpwanDecode[int8](e.Value)
		if err == nil {
			g.MeanSNRRX1 = v
		}
	case 13:
		var v int8
		v, err = lpwanDecode[int8](e.Value)
		if err == nil {
			g.MeanRSSIRX2 = v
		}
	case 14:
		var v int8
		v, err = lpwanDecode[int8](e.Value)
		if err == nil {
			g.MeanSNRRX2 = v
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
func (g *GXDLMSLoRaWanDiagnostic) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	if e.Index != 1 || !lpwanResetParameter(e.Parameters) {
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, nil
	}
	g.OutFramesUnconfirmedCounter = 0
	g.OutFramesConfirmedCounter = 0
	g.InFramesUnconfirmedCounter = 0
	g.InFramesConfirmedCounter = 0
	g.InMACCommandCounter = 0
	g.InMACAnswerErrorCounter = 0
	g.InMACIgnoredCounter = 0
	return nil, nil
}

// Load restores C#-compatible XML attributes and propagates validation errors.
func (g *GXDLMSLoRaWanDiagnostic) Load(reader *GXXmlReader) error {
	{
		def, err := g.nativeValue(2)
		if err != nil {
			return err
		}
		v, err := reader.ReadElementContentAsObject("InternalErrorCode", def, nil, 0)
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
		v, err := reader.ReadElementContentAsObject("OutFramesUnconfirmedCounter", def, nil, 0)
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
		v, err := reader.ReadElementContentAsObject("OutFramesConfirmedCounter", def, nil, 0)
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
		v, err := reader.ReadElementContentAsObject("InFramesUnconfirmedCounter", def, nil, 0)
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
		v, err := reader.ReadElementContentAsObject("InFramesConfirmedCounter", def, nil, 0)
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
		v, err := reader.ReadElementContentAsObject("InMacCommandCounter", def, nil, 0)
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
		v, err := reader.ReadElementContentAsObject("InMacAnswerErrorCounter", def, nil, 0)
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
		v, err := reader.ReadElementContentAsObject("InMacIgnoredCounter", def, nil, 0)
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
		v, err := reader.ReadElementContentAsObject("PacketErrorRate", def, nil, 0)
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
		v, err := reader.ReadElementContentAsObject("MeanRssiRx1", def, nil, 0)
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
		v, err := reader.ReadElementContentAsObject("MeanSnrRx1", def, nil, 0)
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
		v, err := reader.ReadElementContentAsObject("MeanRssiRx2", def, nil, 0)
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
		v, err := reader.ReadElementContentAsObject("MeanSnrRx2", def, nil, 0)
		if err != nil {
			return err
		}
		e := &internal.ValueEventArgs{Index: 14, Value: v}
		if err = g.SetValue(nil, e); err != nil {
			return err
		}
	}
	return nil
}

// Save writes C#-compatible typed XML attributes.
func (g *GXDLMSLoRaWanDiagnostic) Save(writer *GXXmlWriter) error {
	{
		v, err := g.nativeValue(2)
		if err != nil {
			return err
		}
		dt, err := g.GetDataType(2)
		if err != nil {
			return err
		}
		err = lpwanWriteXML(writer, "InternalErrorCode", v, dt, dt)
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
		err = lpwanWriteXML(writer, "OutFramesUnconfirmedCounter", v, dt, dt)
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
		err = lpwanWriteXML(writer, "OutFramesConfirmedCounter", v, dt, dt)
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
		err = lpwanWriteXML(writer, "InFramesUnconfirmedCounter", v, dt, dt)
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
		err = lpwanWriteXML(writer, "InFramesConfirmedCounter", v, dt, dt)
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
		err = lpwanWriteXML(writer, "InMacCommandCounter", v, dt, dt)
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
		err = lpwanWriteXML(writer, "InMacAnswerErrorCounter", v, dt, dt)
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
		err = lpwanWriteXML(writer, "InMacIgnoredCounter", v, dt, dt)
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
		err = lpwanWriteXML(writer, "PacketErrorRate", v, dt, dt)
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
		err = lpwanWriteXML(writer, "MeanRssiRx1", v, dt, dt)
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
		err = lpwanWriteXML(writer, "MeanSnrRx1", v, dt, dt)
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
		err = lpwanWriteXML(writer, "MeanRssiRx2", v, dt, dt)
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
		err = lpwanWriteXML(writer, "MeanSnrRx2", v, dt, dt)
		if err != nil {
			return err
		}
	}
	return nil
}

// PostLoad completes loading; this interface has no object references to resolve.
func (g *GXDLMSLoRaWanDiagnostic) PostLoad(reader *GXXmlReader) error { return nil }

// Reset builds action request frames for the caller to send.
func (g *GXDLMSLoRaWanDiagnostic) Reset(client IGXDLMSClient) ([][]byte, error) {
	return client.Method(g, 1, int8(0), enums.DataTypeInt8)
}

// NewGXDLMSLoRaWanDiagnostic constructs the interface with validated identity and standard defaults.
func NewGXDLMSLoRaWanDiagnostic(ln string, sn int16) (*GXDLMSLoRaWanDiagnostic, error) {
	if ln == "" {
		ln = "0.0.25.15.0.255"
	}
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSLoRaWanDiagnostic{GXDLMSObject: GXDLMSObject{objectType: enums.ObjectTypeLoRaWanDiagnostic, logicalName: ln, ShortName: sn}}, nil
}
