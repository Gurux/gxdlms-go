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
	"reflect"

	"github.com/Gurux/gxdlms-go/dlmserrors"
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
)

// GXDLMSData represents the corresponding COSEM account or register interface.
type GXDLMSData struct {
	GXDLMSObject
	// Value value of COSEM Data object.
	Value any
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSData) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// GetAttributeIndexToRead returns the returns collection of attributes to read.all: All items are returned even if they are read already.
//
//	Returns:
//	    Collection of attributes to read.
func (g *GXDLMSData) GetAttributeIndexToRead(all bool) []int {
	var attributes []int
	// LN is static and read only once.
	if all || g.LogicalName() == "" {
		attributes = append(attributes, 1)
	}
	// Value
	if all || g.CanRead(2) {
		attributes = append(attributes, 2)
	}
	return attributes
}

// GetNames returns the returns names of attribute indexes.
//
//	Returns:
func (g *GXDLMSData) GetNames() []string {
	return cosemNames(g.Base(), "LogicalNameTxt", "CosemAccountRegisterValue")
}

// GetMethodNames returns no method labels because Data exposes no actions.
func (g *GXDLMSData) GetMethodNames() []string {
	return cosemNames(g.Base())
}

// GetAttributeCount returns the returns amount of attributes.
//
//	Returns:
//	    Count of attributes.
func (g *GXDLMSData) GetAttributeCount() int {
	return 2
}

// GetMethodCount returns the returns amount of methods.
//
//	Returns:
func (g *GXDLMSData) GetMethodCount() int {
	return 0
}

// GetValue returns the returns value of given attribute.
// settings: DLMS settings.
// e: Get parameters.
//
//	Returns:
//	    Value of the attribute index.
func (g *GXDLMSData) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	var ret any
	var err error
	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		ret = g.Value
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
	}
	return ret, err
}

// SetValue updates the logical name or dynamic value for the requested attribute.
// e: Set parameters.
func (g *GXDLMSData) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	var err error
	switch e.Index {
	case 1:
		ln, err := helpers.ToLogicalName(e.Value)
		if err != nil {
			e.Error = enums.ErrorCodeReadWriteDenied
		}
		return g.SetLogicalName(ln)
	case 2:
		dt, err := g.GetDataType(2)
		if err != nil {
			e.Error = enums.ErrorCodeReadWriteDenied
			break
		}
		if !e.User && e.Value != nil && (dt == enums.DataTypeNone || dt == enums.DataTypeDateTime || dt == enums.DataTypeString) {
			dt2, err := internal.GetDLMSDataType(reflect.TypeOf(e.Value))
			if err != nil {
				e.Error = enums.ErrorCodeReadWriteDenied
				break
			}
			if dt != dt2 {
				g.SetDataType(2, dt2)
			}
		}
		dt = g.GetUIDataType(2)
		if dt == enums.DataTypeDateTime {
			switch e.Value.(type) {
			case uint32, uint64, int32, int64:
				e.Value = types.GXDateTimeFromUnixTime(e.Value.(int64)).Value.Unix()
			default:
			}
		}
		g.Value = e.Value
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
	}
	return err
}

// GetValues returns the returns attributes as an array.
//
//	Returns:
//	    Collection of COSEM object values.
func (g *GXDLMSData) GetValues() []any {
	return []any{g.LogicalName(), g.Value}
}

// GetDataType returns the returns device data type of selected attribute index.index: Attribute index of the object.
//
//	Returns:
//	    Device data type of the object.
func (g *GXDLMSData) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1:
		// Logical name.
		return enums.DataTypeOctetString, nil
	case 2:
		dt, err := g.GXDLMSObject.GetDataType(index)
		if err == nil && dt == enums.DataTypeNone && g.Value != nil {
			dt, err = internal.GetDLMSDataType(reflect.TypeOf(g.Value))
			if err != nil {
				return enums.DataTypeNone, err
			}
			if dt == enums.DataTypeString {
				dt = enums.DataTypeNone
			}
		}
		return dt, err
	default:
		return enums.DataTypeNone, dlmserrors.ErrInvalidAttributeIndex
	}
}

// GetUIDataType returns UI data type of selected index.
// index: Attribute index of the object.
//
//	Returns:
//	    UseUI data type of the object.
func (g *GXDLMSData) GetUIDataType(index int) enums.DataType {
	return g.Base().GetUIDataType(index)
}

// NewGXDLMSData creates a new data object instance.
//
// The function validates `ln` before creating the object.
// `ln` is the Logical Name and `sn` is the Short Name of the object.
func NewGXDLMSData(ln string, sn int16) (*GXDLMSData, error) {
	err := ValidateLogicalName(ln)
	if err != nil {
		return nil, err
	}
	return &GXDLMSData{
		GXDLMSObject: GXDLMSObject{
			objectType:  enums.ObjectTypeData,
			logicalName: ln,
			ShortName:   sn,
		},
	}, nil
}

// Load returns the load object content from XML.
// reader: XML reader.
func (g *GXDLMSData) Load(reader *GXXmlReader) error {
	var err error
	g.Value, err = reader.ReadElementContentAsObject("Value", nil, g, 2)
	return err
}

// Save returns the save object content to XML.writer: XML writer.
func (g *GXDLMSData) Save(writer *GXXmlWriter) error {
	dt, err := g.GetDataType(2)
	if err != nil {
		return err
	}
	return writer.WriteElementObject("Value", g.Value, dt, g.GetUIDataType(2))
}

// Invoke executes supported server actions and reports protocol errors.
func (g *GXDLMSData) Invoke(conf *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// PostLoad resolves references after XML loading.
func (g *GXDLMSData) PostLoad(reader *GXXmlReader) error {
	return nil
}

// GetMaxSupportedVersion returns the supported COSEM class version.
func (g *GXDLMSData) GetMaxSupportedVersion() int { return 0 }
