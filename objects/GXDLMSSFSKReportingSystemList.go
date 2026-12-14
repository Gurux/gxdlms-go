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

// GXDLMSSFSKReportingSystemList contains registered reporting systems.
type GXDLMSSFSKReportingSystemList struct {
	GXDLMSObject
	ReportingSystemList [][]byte
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSSFSKReportingSystemList) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// Invoke executes the reference server action or reports denied access.
func (g *GXDLMSSFSKReportingSystemList) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// GetAttributeIndexToRead selects attributes using the reference read rules.
func (g *GXDLMSSFSKReportingSystemList) GetAttributeIndexToRead(all bool) []int {
	var a []int
	if all || g.LogicalName() == "" {
		a = append(a, 1)
	}
	if all || g.CanRead(2) {
		a = append(a, 2)
	}
	return a
}

// GetNames returns localized attribute labels with English fallback.
func (g *GXDLMSSFSKReportingSystemList) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemPlcLegacyReportingSystemList")
}

// GetMethodNames returns localized method labels with English fallback.
func (g *GXDLMSSFSKReportingSystemList) GetMethodNames() []string { return []string{} }

// GetAttributeCount returns the number of attributes in class version zero.
func (g *GXDLMSSFSKReportingSystemList) GetAttributeCount() int { return 2 }

// GetMethodCount returns the number of actions in class version zero.
func (g *GXDLMSSFSKReportingSystemList) GetMethodCount() int { return 0 }

// GetDataType returns the attribute wire type or ErrInvalidAttributeIndex.
func (g *GXDLMSSFSKReportingSystemList) GetDataType(index int) (enums.DataType, error) {
	if index == 1 {
		return enums.DataTypeOctetString, nil
	}
	if index == 2 {
		return enums.DataTypeArray, nil
	}
	return 0, dlmserrors.ErrInvalidAttributeIndex
}

// GetValue reads a scalar or a complete A-XDR composite value.
func (g *GXDLMSSFSKReportingSystemList) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	dt, _ := g.GetDataType(int(e.Index))
	e.ByteArray = dt == enums.DataTypeArray || dt == enums.DataTypeStructure

	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		data := types.NewGXByteBuffer()
		_ = data.SetUint8(uint8(enums.DataTypeArray))
		_ = types.SetObjectCount(len(g.ReportingSystemList), data)
		for _, it := range g.ReportingSystemList {
			if err := internal.SetData(settings, data, enums.DataTypeOctetString, it); err != nil {
				return nil, err
			}
		}
		return data.Array(), nil
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, nil
	}
}

func (g *GXDLMSSFSKReportingSystemList) setLegacyValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	switch e.Index {
	case 1:
		return cosemSetLogicalName(&g.GXDLMSObject, e)
	case 2:
		rows, err := cosemArray(e.Value)
		if err != nil {
			return err
		}
		next := make([][]byte, 0, len(rows))
		for _, row := range rows {
			v, err := cosemBytes(row)
			if err != nil {
				return err
			}
			next = append(next, v)
		}
		g.ReportingSystemList = next
		return nil
	}
	return dlmserrors.ErrInvalidAttributeIndex
}

// Load loads the reference XML fields and returns parsing errors.
func (g *GXDLMSSFSKReportingSystemList) Load(reader *GXXmlReader) error {
	g.ReportingSystemList = g.ReportingSystemList[:0]
	ok, err := reader.IsStartElementNamed("ReportingSystems", true)
	if err != nil {
		return err
	}
	if ok {
		for {
			ok, err = reader.IsStartElementNamed("Item", false)
			if err != nil {
				return err
			}
			if !ok {
				break
			}
			v, err := reader.ReadElementContentAsString("Item", "")
			if err != nil {
				return err
			}
			decoded, err := plcHex(v)
			if err != nil {
				return err
			}
			g.ReportingSystemList = append(g.ReportingSystemList, decoded)
		}
		if err := reader.ReadEndElement("ReportingSystems"); err != nil {
			return err
		}
	}
	return nil
}

// Save writes the reference XML fields and returns writer errors.
func (g *GXDLMSSFSKReportingSystemList) Save(writer *GXXmlWriter) error {
	if err := writer.WriteStartElement("ReportingSystems"); err != nil {
		return err
	}
	for _, it := range g.ReportingSystemList {
		if err := writer.WriteElementString("Item", types.ToHex(it, false)); err != nil {
			return err
		}
	}
	if err := writer.WriteEndElement(); err != nil {
		return err
	}
	return nil
}

// PostLoad completes loading this self-contained object.
func (g *GXDLMSSFSKReportingSystemList) PostLoad(reader *GXXmlReader) error { return nil }

// GetValues returns the current typed attributes in protocol order.
func (g *GXDLMSSFSKReportingSystemList) GetValues() []any {
	return []any{g.LogicalName(), g.ReportingSystemList}
}

// NewGXDLMSSFSKReportingSystemList creates a new S-FSK reporting system list object instance.
//
// The function validates `ln` before creating the object.
// `ln` is the Logical Name and `sn` is the Short Name of the object.
func NewGXDLMSSFSKReportingSystemList(ln string, sn int16) (*GXDLMSSFSKReportingSystemList, error) {
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSSFSKReportingSystemList{
		GXDLMSObject: GXDLMSObject{
			objectType:  enums.ObjectTypeSFSKReportingSystemList,
			logicalName: ln,
			ShortName:   sn},
		ReportingSystemList: make([][]byte, 0)}, nil
}

// SetValue validates the complete decoded value before replacing an attribute.
// Unsupported indexes set ReadWriteDenied; malformed values set UnmatchedType.
func (g *GXDLMSSFSKReportingSystemList) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	if e.Index < 1 || int(e.Index) > g.GetAttributeCount() {
		e.Error = enums.ErrorCodeReadWriteDenied
		return dlmserrors.ErrInvalidAttributeIndex
	}
	next := *g
	if err := next.setLegacyValue(settings, e); err != nil {
		e.Error = enums.ErrorCodeUnmatchedType
		return err
	}
	*g = next
	return nil
}

// GetMaxSupportedVersion returns the sole supported class version.
func (g *GXDLMSSFSKReportingSystemList) GetMaxSupportedVersion() int { return 0 }
