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

// GXDLMSSapAssignment represents the corresponding COSEM account or register interface.
type GXDLMSSapAssignment struct {
	GXDLMSObject
	// SapAssignmentList stores the SapAssignmentList protocol attribute.
	SapAssignmentList []types.GXKeyValuePair[uint16, string]
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSSapAssignment) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// GetAttributeIndexToRead returns the collection of attributes to read.
// If attribute is static and already read or device is returned HW error it is not returned.
//
// Parameters:
//
//	all: All items are returned even if they are read already.
//
// Returns:
//
//	Collection of attributes to read.
func (g *GXDLMSSapAssignment) GetAttributeIndexToRead(all bool) []int {
	var attributes []int
	// LN is static and read only once.
	if all || g.LogicalName() == "" {
		attributes = append(attributes, 1)
	}
	// SapAssignmentList
	if all || !g.IsRead(2) {
		attributes = append(attributes, 2)
	}
	return attributes
}

// GetNames returns the names of attribute indexes.
func (g *GXDLMSSapAssignment) GetNames() []string {
	return cosemNames(g.Base(), "LogicalNameTxt", "CosemAccountRegisterSapAssignmentList")
}

// GetMethodNames returns the names of method indexes.
func (g *GXDLMSSapAssignment) GetMethodNames() []string {
	return cosemNames(g.Base(), "CosemAccountRegisterConnectlogicaldevice")
}

// GetAttributeCount returns the amount of attributes.
//
// Returns:
//
//	Count of attributes.
func (g *GXDLMSSapAssignment) GetAttributeCount() int {
	return 2
}

// GetMethodCount returns the amount of methods.
func (g *GXDLMSSapAssignment) GetMethodCount() int {
	return 1
}

// GetValue returns the value of given attribute.
// When raw parameter us not used example register multiplies value by scalar.
//
// Parameters:
//
//	settings: DLMS settings.
//	e: Get parameters.
//
// Returns:
//
//	Value of the attribute index.
func (g *GXDLMSSapAssignment) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	if e.Index == 1 {
		return helpers.LogicalNameToBytes(g.LogicalName())
	}
	if e.Index == 2 {
		cnt := 0
		if g.SapAssignmentList != nil {
			cnt = len(g.SapAssignmentList)
		}
		data := types.NewGXByteBuffer()
		err := data.SetUint8(uint8(enums.DataTypeArray))
		if err != nil {
			return nil, err
		}
		if err := types.SetObjectCount(cnt, data); err != nil {
			return nil, err
		}
		if cnt != 0 {
			for _, it := range g.SapAssignmentList {
				err = data.SetUint8(uint8(enums.DataTypeStructure))
				if err != nil {
					return nil, err
				}
				err = data.SetUint8(uint8(2))
				if err != nil {
					return nil, err
				}
				err = internal.SetData(settings, data, enums.DataTypeUint16, it.Key)
				if err != nil {
					return nil, err
				}
				err = internal.SetData(settings, data, enums.DataTypeOctetString, []byte(it.Value))
				if err != nil {
					return nil, err
				}
			}
		}
		return data.Array(), nil
	}
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// SetValue returns the set value of given attribute.
// When raw parameter us not used example register multiplies value by scalar.
//
// Parameters:
//
//	settings: DLMS settings.
//	e: Set parameters.
func (g *GXDLMSSapAssignment) SetValue(conf *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	err := g.setAccountRegisterValue(conf, e)
	if err != nil && e.Error == enums.ErrorCodeOk {
		e.Error = enums.ErrorCodeUnmatchedType
	}
	return err
}
func (g *GXDLMSSapAssignment) setAccountRegisterValue(conf *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	switch e.Index {
	case 1:
		return cosemSetLogicalName(g.Base(), e)
	case 2:
		rows, err := cosemArray(e.Value)
		if err != nil {
			return err
		}
		items := make([]types.GXKeyValuePair[uint16, string], 0, len(rows))
		for _, row := range rows {
			f, err := cosemStructure(row, 2)
			if err != nil {
				return err
			}
			id, err := cosemUint(f[0], 16)
			if err != nil {
				return err
			}
			var text string
			switch v := f[1].(type) {
			case string:
				text = v
			case []byte:
				text = string(v)
			default:
				return enums.ErrorCodeUnmatchedType
			}
			items = append(items, types.GXKeyValuePair[uint16, string]{Key: uint16(id), Value: text})
		}
		g.SapAssignmentList = items
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return enums.ErrorCodeReadWriteDenied
	}
	return nil
}

// Invoke returns the invokes method.
//
// Parameters:
//
//	settings: DLMS settings.
//	e: Invoke parameters.
func (g *GXDLMSSapAssignment) Invoke(conf *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	if e.Index != 1 {
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, nil
	}
	f, err := cosemStructure(e.Parameters, 2)
	if err != nil {
		e.Error = enums.ErrorCodeUnmatchedType
		return nil, err
	}
	id, err := cosemUint(f[0], 16)
	if err != nil {
		e.Error = enums.ErrorCodeUnmatchedType
		return nil, err
	}
	var text string
	switch v := f[1].(type) {
	case string:
		text = v
	case []byte:
		text = string(v)
	default:
		e.Error = enums.ErrorCodeUnmatchedType
		return nil, enums.ErrorCodeUnmatchedType
	}
	if id == 0 {
		for i, it := range g.SapAssignmentList {
			if it.Value == text {
				g.SapAssignmentList = append(g.SapAssignmentList[:i], g.SapAssignmentList[i+1:]...)
				break
			}
		}
	} else {
		g.SapAssignmentList = append(g.SapAssignmentList, types.GXKeyValuePair[uint16, string]{Key: uint16(id), Value: text})
	}
	return nil, nil
}

// Load returns the load object content from XML.
//
// Parameters:
//
//	reader: XML reader.
func (g *GXDLMSSapAssignment) Load(reader *GXXmlReader) error {
	var sap uint16
	var err error
	var ldn string
	g.SapAssignmentList = g.SapAssignmentList[:0]
	if ret, err := reader.IsStartElementNamed("SapAssignmentList", true); ret && err == nil {
		for {
			ret, err = reader.IsStartElementNamed("Item", true)
			if err != nil {
				return err
			}
			if !ret {
				break
			}
			sap, err = reader.ReadElementContentAsUInt16("SAP", 0)
			if err != nil {
				return err
			}
			ldn, err = reader.ReadElementContentAsString("LDN", "")
			if err != nil {
				return err
			}
			g.SapAssignmentList = append(g.SapAssignmentList, *types.NewGXKeyValuePair(sap, ldn))
		}
		if err := reader.ReadEndElement("SapAssignmentList"); err != nil {
			return err
		}
	}
	return err
}

// Save returns the save object content to XML.
//
// Parameters:
//
//	writer: XML writer.
func (g *GXDLMSSapAssignment) Save(writer *GXXmlWriter) error {
	var err error
	if g.SapAssignmentList != nil {
		if err := writer.WriteStartElement("SapAssignmentList"); err != nil {
			return err
		}
		for _, v := range g.SapAssignmentList {
			if err := writer.WriteStartElement("Item"); err != nil {
				return err
			}
			err = writer.WriteElementString("SAP", v.Key)
			if err != nil {
				return err
			}
			err = writer.WriteElementString("LDN", v.Value)
			if err != nil {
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
	return err
}

// PostLoad returns the handle actions after Load.
//
// Parameters:
//
//	reader: XML reader.
func (g *GXDLMSSapAssignment) PostLoad(reader *GXXmlReader) error {
	return nil
}

// GetValues returns the an array containing the COSEM object's attribute values.
func (g *GXDLMSSapAssignment) GetValues() []any {
	return []any{g.LogicalName(), g.SapAssignmentList}
}

// AddSap returns the add new SAP item.
//
// Parameters:
//
//	client: DLMS client.
//	id: SAP ID.
//	name: Logical device name.
//
// Returns:
//
//	Generated bytes sent to the meter.
func (g *GXDLMSSapAssignment) AddSap(client IGXDLMSClient, id uint16, name string) ([][]uint8, error) {
	data := types.NewGXByteBuffer()
	err := data.SetUint8(uint8(enums.DataTypeStructure))
	if err != nil {
		return nil, err
	}
	err = data.SetUint8(2)
	if err != nil {
		return nil, err
	}
	err = internal.SetData(nil, data, enums.DataTypeUint16, id)
	if err != nil {
		return nil, err
	}
	err = internal.SetData(nil, data, enums.DataTypeOctetString, []byte(name))
	if err != nil {
		return nil, err
	}
	return client.Method(g, 1, data.Array(), enums.DataTypeStructure)
}

// RemoveSap returns the remove SAP item.
//
// Parameters:
//
//	client: DLMS client.
//	name: Logical device name.
//
// Returns:
//
//	Generated bytes sent to the meter.
func (g *GXDLMSSapAssignment) RemoveSap(client IGXDLMSClient, name string) ([][]uint8, error) {
	data := types.NewGXByteBuffer()
	err := data.SetUint8(uint8(enums.DataTypeStructure))
	if err != nil {
		return nil, err
	}
	err = data.SetUint8(2)
	if err != nil {
		return nil, err
	}
	err = internal.SetData(nil, data, enums.DataTypeUint16, 0)
	if err != nil {
		return nil, err
	}
	err = internal.SetData(nil, data, enums.DataTypeOctetString, []byte(name))
	if err != nil {
		return nil, err
	}
	return client.Method(g, 1, data.Array(), enums.DataTypeStructure)
}

// GetDataType returns the device data type of selected attribute index.
//
// Parameters:
//
//	index: Attribute index of the object.
//
// Returns:
//
//	Device data type of the object.
func (g *GXDLMSSapAssignment) GetDataType(index int) (enums.DataType, error) {
	if index == 1 {
		return enums.DataTypeOctetString, nil
	}
	if index == 2 {
		return enums.DataTypeArray, nil
	}
	return 0, dlmserrors.ErrInvalidAttributeIndex
}

// NewGXDLMSSapAssignment creates a new Sap assignment object instance.
//
// The function validates `ln` before creating the object.
// `ln` is the Logical Name and `sn` is the Short Name of the object.
func NewGXDLMSSapAssignment(ln string, sn int16) (*GXDLMSSapAssignment, error) {
	err := ValidateLogicalName(ln)
	if err != nil {
		return nil, err
	}
	return &GXDLMSSapAssignment{
		GXDLMSObject: GXDLMSObject{
			objectType:  enums.ObjectTypeSapAssignment,
			logicalName: ln,
			ShortName:   sn,
		},
		SapAssignmentList: []types.GXKeyValuePair[uint16, string]{},
	}, nil
}

// GetMaxSupportedVersion returns the supported COSEM class version.
func (g *GXDLMSSapAssignment) GetMaxSupportedVersion() int { return 0 }
