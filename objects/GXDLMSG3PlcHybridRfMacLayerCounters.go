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
	"fmt"

	"github.com/Gurux/gxdlms-go/dlmserrors"
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/settings"
)

// GXDLMSG3PlcHybridRfMacLayerCounters represents the COSEM G3PlcHybridRfMacLayerCounters interface class.
type GXDLMSG3PlcHybridRfMacLayerCounters struct {
	GXDLMSObject
	// MacRetryCountRf specifies count of transmitted RF data packets acknowledged after exactly one retry.
	MacRetryCountRf uint32
	// MacMultipleRetryCountRf specifies count of transmitted RF data packets acknowledged after more than one retry.
	MacMultipleRetryCountRf uint32
	// MacTxFailCountRf specifies count of transmitted RF data packets that exhausted the frame retry limit.
	MacTxFailCountRf uint32
	// MacTxSuccessCountRf specifies count of RF data packets acknowledged after the initial transmission.
	MacTxSuccessCountRf uint32
	// MacFcsErrorCountRf specifies count of RF data packets discarded because their frame check sequence was incorrect.
	MacFcsErrorCountRf uint32
	// MacSecurityFailureCountRf specifies count of RF data packets for which incoming security processing did not succeed.
	MacSecurityFailureCountRf uint32
	// MacDuplicateFrameCountRf specifies count of RF data packets with a previously received sequence number.
	MacDuplicateFrameCountRf uint32
	// MacRxSuccessCountRf specifies count of RF data packets received correctly.
	MacRxSuccessCountRf uint32
}

// Base returns the common COSEM object state.
func (g *GXDLMSG3PlcHybridRfMacLayerCounters) Base() *GXDLMSObject { return &g.GXDLMSObject }

// GetMaxSupportedVersion returns the highest implemented class version.
func (g *GXDLMSG3PlcHybridRfMacLayerCounters) GetMaxSupportedVersion() int { return 0 }

// GetAttributeCount returns the attribute count for the selected version.
func (g *GXDLMSG3PlcHybridRfMacLayerCounters) GetAttributeCount() int { return 9 }

// GetMethodCount returns the number of supported actions.
func (g *GXDLMSG3PlcHybridRfMacLayerCounters) GetMethodCount() int { return 1 }

// GetAttributeIndexToRead selects readable attributes, optionally including all attributes.
func (g *GXDLMSG3PlcHybridRfMacLayerCounters) GetAttributeIndexToRead(all bool) []int {
	var ret []int
	for i := 1; i <= g.GetAttributeCount(); i++ {
		if all || (i == 1 && g.LogicalName() == "") || (i > 1 && g.CanRead(i)) {
			ret = append(ret, i)
		}
	}
	return ret
}

// GetNames returns localized attribute names.
func (g *GXDLMSG3PlcHybridRfMacLayerCounters) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemPlcMacRetryCountRf", "CosemPlcMacMultipleRetryCountRf", "CosemPlcMacTxFailCountRf", "CosemPlcMacTxSuccessCountRf", "CosemPlcMacFcsErrorCountRf", "CosemPlcMacSecurityFailureCountRf", "CosemPlcMacDuplicateFrameCountRf", "CosemPlcMacRxSuccessCountRf")[:g.GetAttributeCount()]
}

// GetMethodNames returns localized action names.
func (g *GXDLMSG3PlcHybridRfMacLayerCounters) GetMethodNames() []string {
	return cosemNames(&g.GXDLMSObject, "CosemPlcReset")
}

// GetValues returns the current typed attribute values.
func (g *GXDLMSG3PlcHybridRfMacLayerCounters) GetValues() []any {
	return []any{g.LogicalName(), g.MacRetryCountRf, g.MacMultipleRetryCountRf, g.MacTxFailCountRf, g.MacTxSuccessCountRf, g.MacFcsErrorCountRf, g.MacSecurityFailureCountRf, g.MacDuplicateFrameCountRf, g.MacRxSuccessCountRf}[:g.GetAttributeCount()]
}

// GetDataType returns the A-XDR type or ErrInvalidAttributeIndex.
func (g *GXDLMSG3PlcHybridRfMacLayerCounters) GetDataType(index int) (enums.DataType, error) {
	if index < 1 || index > g.GetAttributeCount() {
		return 0, dlmserrors.ErrInvalidAttributeIndex
	}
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
	case 8:
		return enums.DataTypeUint32, nil
	case 9:
		return enums.DataTypeUint32, nil
	}
	return 0, dlmserrors.ErrInvalidAttributeIndex
}

// GetValue reads an attribute, encoding composite values with their A-XDR tags.
func (g *GXDLMSG3PlcHybridRfMacLayerCounters) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	if e.Index < 1 || int(e.Index) > g.GetAttributeCount() {
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, dlmserrors.ErrInvalidAttributeIndex
	}
	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		return g.MacRetryCountRf, nil
	case 3:
		return g.MacMultipleRetryCountRf, nil
	case 4:
		return g.MacTxFailCountRf, nil
	case 5:
		return g.MacTxSuccessCountRf, nil
	case 6:
		return g.MacFcsErrorCountRf, nil
	case 7:
		return g.MacSecurityFailureCountRf, nil
	case 8:
		return g.MacDuplicateFrameCountRf, nil
	case 9:
		return g.MacRxSuccessCountRf, nil
	}
	return nil, dlmserrors.ErrInvalidAttributeIndex
}

// SetValue updates a typed attribute after validating its complete value.
func (g *GXDLMSG3PlcHybridRfMacLayerCounters) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	if e.Index < 1 || int(e.Index) > g.GetAttributeCount() {
		e.Error = enums.ErrorCodeReadWriteDenied
		return dlmserrors.ErrInvalidAttributeIndex
	}
	switch e.Index {
	case 1:
		ln, err := helpers.ToLogicalName(e.Value)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		return g.SetLogicalName(ln)
	case 2:
		v, err := cosemUint(e.Value, 32)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MacRetryCountRf = uint32(v)
		return nil
	case 3:
		v, err := cosemUint(e.Value, 32)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MacMultipleRetryCountRf = uint32(v)
		return nil
	case 4:
		v, err := cosemUint(e.Value, 32)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MacTxFailCountRf = uint32(v)
		return nil
	case 5:
		v, err := cosemUint(e.Value, 32)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MacTxSuccessCountRf = uint32(v)
		return nil
	case 6:
		v, err := cosemUint(e.Value, 32)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MacFcsErrorCountRf = uint32(v)
		return nil
	case 7:
		v, err := cosemUint(e.Value, 32)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MacSecurityFailureCountRf = uint32(v)
		return nil
	case 8:
		v, err := cosemUint(e.Value, 32)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MacDuplicateFrameCountRf = uint32(v)
		return nil
	case 9:
		v, err := cosemUint(e.Value, 32)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MacRxSuccessCountRf = uint32(v)
		return nil
	}
	return dlmserrors.ErrInvalidAttributeIndex
}

// Load loads the reference-compatible XML fields.
func (g *GXDLMSG3PlcHybridRfMacLayerCounters) Load(reader *GXXmlReader) error {
	{
		v, err := reader.ReadElementContentAsULong("MacRetryCountRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<32-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MacRetryCountRf = uint32(v)
	}
	{
		v, err := reader.ReadElementContentAsULong("MacMultipleRetryCountRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<32-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MacMultipleRetryCountRf = uint32(v)
	}
	{
		v, err := reader.ReadElementContentAsULong("MacTxFailCountRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<32-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MacTxFailCountRf = uint32(v)
	}
	{
		v, err := reader.ReadElementContentAsULong("MacTxSuccessCountRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<32-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MacTxSuccessCountRf = uint32(v)
	}
	{
		v, err := reader.ReadElementContentAsULong("MacFcsErrorCountRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<32-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MacFcsErrorCountRf = uint32(v)
	}
	{
		v, err := reader.ReadElementContentAsULong("MacSecurityFailureCountRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<32-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MacSecurityFailureCountRf = uint32(v)
	}
	{
		v, err := reader.ReadElementContentAsULong("MacDuplicateFrameCountRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<32-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MacDuplicateFrameCountRf = uint32(v)
	}
	{
		v, err := reader.ReadElementContentAsULong("MacRxSuccessCountRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<32-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MacRxSuccessCountRf = uint32(v)
	}
	return nil
}

// Save saves the reference-compatible XML fields.
func (g *GXDLMSG3PlcHybridRfMacLayerCounters) Save(writer *GXXmlWriter) error {
	{
		if err := writer.WriteElementString("MacRetryCountRf", g.MacRetryCountRf); err != nil {
			return err
		}
	}
	{
		if err := writer.WriteElementString("MacMultipleRetryCountRf", g.MacMultipleRetryCountRf); err != nil {
			return err
		}
	}
	{
		if err := writer.WriteElementString("MacTxFailCountRf", g.MacTxFailCountRf); err != nil {
			return err
		}
	}
	{
		if err := writer.WriteElementString("MacTxSuccessCountRf", g.MacTxSuccessCountRf); err != nil {
			return err
		}
	}
	{
		if err := writer.WriteElementString("MacFcsErrorCountRf", g.MacFcsErrorCountRf); err != nil {
			return err
		}
	}
	{
		if err := writer.WriteElementString("MacSecurityFailureCountRf", g.MacSecurityFailureCountRf); err != nil {
			return err
		}
	}
	{
		if err := writer.WriteElementString("MacDuplicateFrameCountRf", g.MacDuplicateFrameCountRf); err != nil {
			return err
		}
	}
	{
		if err := writer.WriteElementString("MacRxSuccessCountRf", g.MacRxSuccessCountRf); err != nil {
			return err
		}
	}
	return nil
}

// PostLoad finishes loading this self-contained object.
func (g *GXDLMSG3PlcHybridRfMacLayerCounters) PostLoad(reader *GXXmlReader) error { return nil }

// Reset builds the counter reset action request.
func (g *GXDLMSG3PlcHybridRfMacLayerCounters) Reset(client IGXDLMSClient) ([][]byte, error) {
	return client.Method(g, 1, int8(0), enums.DataTypeInt8)
}

// Invoke executes a supported action or reports the COSEM access error.
func (g *GXDLMSG3PlcHybridRfMacLayerCounters) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	if e.Index != 1 {
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, nil
	}
	v, err := cosemUint(e.Parameters, 8)
	if err != nil || v != 0 {
		e.Error = enums.ErrorCodeUnmatchedType
		return nil, nil
	}
	g.MacRetryCountRf = 0
	g.MacMultipleRetryCountRf = 0
	g.MacTxFailCountRf = 0
	g.MacTxSuccessCountRf = 0
	g.MacFcsErrorCountRf = 0
	g.MacSecurityFailureCountRf = 0
	g.MacDuplicateFrameCountRf = 0
	g.MacRxSuccessCountRf = 0
	return nil, nil
}

// NewGXDLMSG3PlcHybridRfMacLayerCounters creates the reference defaults; an empty logical name selects 0.0.29.3.0.255.
// A malformed logical name returns a validation error.
func NewGXDLMSG3PlcHybridRfMacLayerCounters(ln string, sn int16) (*GXDLMSG3PlcHybridRfMacLayerCounters, error) {
	if ln == "" {
		ln = "0.0.29.3.0.255"
	}
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSG3PlcHybridRfMacLayerCounters{GXDLMSObject: GXDLMSObject{objectType: enums.ObjectTypeG3PlcHybridRfMacLayerCounters, logicalName: ln, ShortName: sn, Version: 0}, MacRetryCountRf: 0, MacMultipleRetryCountRf: 0, MacTxFailCountRf: 0, MacTxSuccessCountRf: 0, MacFcsErrorCountRf: 0, MacSecurityFailureCountRf: 0, MacDuplicateFrameCountRf: 0, MacRxSuccessCountRf: 0}, nil
}
