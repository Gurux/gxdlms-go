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

// GXDLMSIec61334432LlcSetup represents the COSEM Iec61334432LlcSetup interface class.
type GXDLMSIec61334432LlcSetup struct {
	GXDLMSObject
	// MaxFrameLength specifies maximum LLC frame length, in bytes.
	MaxFrameLength uint16
	// ReplyStatusList specifies L-SAP reply buffers containing unread reply data and their pending L-SDU lengths.
	ReplyStatusList []GXDLMSLlcReplyStatus
}

// Base returns the common COSEM object state.
func (g *GXDLMSIec61334432LlcSetup) Base() *GXDLMSObject { return &g.GXDLMSObject }

// GetMaxSupportedVersion returns the highest implemented class version.
func (g *GXDLMSIec61334432LlcSetup) GetMaxSupportedVersion() int { return 1 }

// GetAttributeCount returns the attribute count for the selected version.
func (g *GXDLMSIec61334432LlcSetup) GetAttributeCount() int {
	if g.Version == 0 {
		return 2
	}
	return 3
}

// GetMethodCount returns the number of supported actions.
func (g *GXDLMSIec61334432LlcSetup) GetMethodCount() int { return 0 }

// GetAttributeIndexToRead selects readable attributes, optionally including all attributes.
func (g *GXDLMSIec61334432LlcSetup) GetAttributeIndexToRead(all bool) []int {
	var ret []int
	for i := 1; i <= g.GetAttributeCount(); i++ {
		if all || (i == 1 && g.LogicalName() == "") || (i > 1 && g.CanRead(i)) {
			ret = append(ret, i)
		}
	}
	return ret
}

// GetNames returns localized attribute names.
func (g *GXDLMSIec61334432LlcSetup) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemPlcMaxFrameLength", "CosemPlcReplyStatusList")[:g.GetAttributeCount()]
}

// GetMethodNames returns localized action names.
func (g *GXDLMSIec61334432LlcSetup) GetMethodNames() []string { return []string{} }

// GetValues returns the current typed attribute values.
func (g *GXDLMSIec61334432LlcSetup) GetValues() []any {
	return []any{g.LogicalName(), g.MaxFrameLength, g.ReplyStatusList}[:g.GetAttributeCount()]
}

// GetDataType returns the A-XDR type or ErrInvalidAttributeIndex.
func (g *GXDLMSIec61334432LlcSetup) GetDataType(index int) (enums.DataType, error) {
	if index < 1 || index > g.GetAttributeCount() {
		return 0, dlmserrors.ErrInvalidAttributeIndex
	}
	switch index {
	case 1:
		return enums.DataTypeOctetString, nil
	case 2:
		return enums.DataTypeUint16, nil
	case 3:
		return enums.DataTypeArray, nil
	}
	return 0, dlmserrors.ErrInvalidAttributeIndex
}

// encodeReplyStatusList writes the version-specific typed table layout.
func (g *GXDLMSIec61334432LlcSetup) encodeReplyStatusList(s *settings.GXDLMSSettings, entries []GXDLMSLlcReplyStatus) ([]byte, error) {
	rows := make([][]any, 0, len(entries))
	for _, entry := range entries {
		row := []any{entry.LSapSelector, entry.LengthOfWaitingLSdu}
		rows = append(rows, row)
	}
	dts := []enums.DataType{enums.DataTypeUint8, enums.DataTypeUint8}
	return plcRows(s, rows, dts)
}

// GetValue reads an attribute, encoding composite values with their A-XDR tags.
func (g *GXDLMSIec61334432LlcSetup) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	if e.Index < 1 || int(e.Index) > g.GetAttributeCount() {
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, dlmserrors.ErrInvalidAttributeIndex
	}
	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		return g.MaxFrameLength, nil
	case 3:
		e.ByteArray = true
		return g.encodeReplyStatusList(settings, g.ReplyStatusList)
	}
	return nil, dlmserrors.ErrInvalidAttributeIndex
}

// SetValue updates a typed attribute after validating its complete value.
func (g *GXDLMSIec61334432LlcSetup) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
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
		v, err := cosemUint(e.Value, 16)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MaxFrameLength = uint16(v)
		return nil
	case 3:
		rows, err := cosemArray(e.Value)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		next := make([]GXDLMSLlcReplyStatus, 0, len(rows))
		for _, raw := range rows {
			row, err := cosemArray(raw)
			if err != nil || len(row) != 2 {
				e.Error = enums.ErrorCodeUnmatchedType
				return fmt.Errorf("invalid PLC table row")
			}
			var entry GXDLMSLlcReplyStatus
			v0, err := cosemUint(row[0], 8)
			if err != nil {
				e.Error = enums.ErrorCodeUnmatchedType
				return err
			}
			entry.LSapSelector = uint8(v0)
			v1, err := cosemUint(row[1], 8)
			if err != nil {
				e.Error = enums.ErrorCodeUnmatchedType
				return err
			}
			entry.LengthOfWaitingLSdu = uint8(v1)
			next = append(next, entry)
		}
		g.ReplyStatusList = next
		return nil
	}
	return dlmserrors.ErrInvalidAttributeIndex
}

// Load loads the reference-compatible XML fields.
func (g *GXDLMSIec61334432LlcSetup) Load(reader *GXXmlReader) error {
	{
		v, err := reader.ReadElementContentAsULong("MaxFrameLength", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<16-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MaxFrameLength = uint16(v)
	}
	if g.Version > 0 {
		g.ReplyStatusList = make([]GXDLMSLlcReplyStatus, 0)
		if ok, err := reader.IsStartElementNamed("ReplyStatusList", true); err != nil {
			return err
		} else if ok {
			for {
				ok, err := reader.IsStartElementNamed("Item", true)
				if err != nil {
					return err
				}
				if !ok {
					break
				}
				var entry GXDLMSLlcReplyStatus
				{
					v, err := reader.ReadElementContentAsULong("LSapSelector", 0)
					if err != nil {
						return err
					}
					if v > uint64(1<<8-1) {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.LSapSelector = uint8(v)
				}
				{
					v, err := reader.ReadElementContentAsULong("LengthOfWaitingLSdu", 0)
					if err != nil {
						return err
					}
					if v > uint64(1<<8-1) {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.LengthOfWaitingLSdu = uint8(v)
				}
				if err := reader.ReadEndElement("Item"); err != nil {
					return err
				}
				g.ReplyStatusList = append(g.ReplyStatusList, entry)
			}
			if err := reader.ReadEndElement("ReplyStatusList"); err != nil {
				return err
			}
		}
	}
	return nil
}

// Save saves the reference-compatible XML fields.
func (g *GXDLMSIec61334432LlcSetup) Save(writer *GXXmlWriter) error {
	{
		if err := writer.WriteElementString("MaxFrameLength", g.MaxFrameLength); err != nil {
			return err
		}
	}
	if g.Version > 0 {
		if err := writer.WriteStartElement("ReplyStatusList"); err != nil {
			return err
		}
		for _, entry := range g.ReplyStatusList {
			if err := writer.WriteStartElement("Item"); err != nil {
				return err
			}
			if err := writer.WriteElementString("LSapSelector", entry.LSapSelector); err != nil {
				return err
			}
			if err := writer.WriteElementString("LengthOfWaitingLSdu", entry.LengthOfWaitingLSdu); err != nil {
				return err
			}
			if err := writer.WriteEndElement(); err != nil {
				return err
			}
		}
		if err := writer.WriteEndElement(); err != nil {
			return err
		}
	}
	return nil
}

// PostLoad finishes loading this self-contained object.
func (g *GXDLMSIec61334432LlcSetup) PostLoad(reader *GXXmlReader) error { return nil }

// Invoke executes a supported action or reports the COSEM access error.
func (g *GXDLMSIec61334432LlcSetup) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// NewGXDLMSIec61334432LlcSetup creates the reference defaults; an empty logical name selects 0.0.26.5.0.255.
// A malformed logical name returns a validation error.
func NewGXDLMSIec61334432LlcSetup(ln string, sn int16) (*GXDLMSIec61334432LlcSetup, error) {
	if ln == "" {
		ln = "0.0.26.5.0.255"
	}
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSIec61334432LlcSetup{GXDLMSObject: GXDLMSObject{objectType: enums.ObjectTypeIec61334_4_32LlcSetup, logicalName: ln, ShortName: sn, Version: 1}, MaxFrameLength: 134, ReplyStatusList: []GXDLMSLlcReplyStatus{}}, nil
}
