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
	"bytes"
	"strings"

	"github.com/Gurux/gxdlms-go/dlmserrors"
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
)

// GXDLMSRegisterActivation represents the corresponding COSEM account or register interface.
type GXDLMSRegisterActivation struct {
	GXDLMSObject
	// RegisterAssignment assignment list.
	RegisterAssignment []GXDLMSObjectDefinition
	// MaskList mask list.
	MaskList []types.GXKeyValuePair[[]byte, []byte]
	// ActiveMask active mask.
	ActiveMask []byte
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSRegisterActivation) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

func (g *GXDLMSRegisterActivation) getMaskIndex(maskName []byte) int {
	index := 0
	for _, v := range g.MaskList {
		if bytes.Equal(v.Key, maskName) {
			return index
		}
		index++
	}
	return -1
}

// Invoke returns the invokes method.
//
// Parameters:
//
//	settings: DLMS settings.
//	e: Invoke parameters.
func (g *GXDLMSRegisterActivation) Invoke(conf *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	switch e.Index {
	case 1:
		copy := *g
		args := &internal.ValueEventArgs{Index: 2, Value: types.GXArray{e.Parameters}}
		if err := copy.SetValue(conf, args); err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return nil, err
		}
		g.RegisterAssignment = append(g.RegisterAssignment, copy.RegisterAssignment[0])
	case 2:
		copy := *g
		args := &internal.ValueEventArgs{Index: 3, Value: types.GXArray{e.Parameters}}
		if err := copy.SetValue(conf, args); err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return nil, err
		}
		item := copy.MaskList[0]
		index := g.getMaskIndex(item.Key)
		if index < 0 {
			g.MaskList = append(g.MaskList, item)
		} else {
			g.MaskList[index] = item
		}
	case 3:
		mask, err := cosemBytes(e.Parameters)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return nil, err
		}
		index := g.getMaskIndex(mask)
		if index >= 0 {
			g.MaskList = append(g.MaskList[:index], g.MaskList[index+1:]...)
		}
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
	}
	return nil, nil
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
func (g *GXDLMSRegisterActivation) GetAttributeIndexToRead(all bool) []int {
	var attributes []int
	// LN is static and read only once.
	if all || g.LogicalName() == "" {
		attributes = append(attributes, 1)
	}
	// RegisterAssignment
	if all || !g.IsRead(2) {
		attributes = append(attributes, 2)
	}
	// MaskList
	if all || !g.IsRead(3) {
		attributes = append(attributes, 3)
	}
	// ActiveMask
	if all || !g.IsRead(4) {
		attributes = append(attributes, 4)
	}
	return attributes
}

// GetNames returns the names of attribute indexes.
func (g *GXDLMSRegisterActivation) GetNames() []string {
	return cosemNames(g.Base(), "LogicalNameTxt", "CosemAccountRegisterRegisterAssignment", "CosemAccountRegisterMaskList", "CosemAccountRegisterActiveMask")
}

// GetMethodNames returns the names of method indexes.
func (g *GXDLMSRegisterActivation) GetMethodNames() []string {
	return cosemNames(g.Base(), "CosemAccountRegisterAddregister", "CosemAccountRegisterAddmask", "CosemAccountRegisterDeletemask")
}

// GetAttributeCount returns the amount of attributes.
//
// Returns:
//
//	Count of attributes.
func (g *GXDLMSRegisterActivation) GetAttributeCount() int {
	return 4
}

// GetMethodCount returns the amount of methods.
func (g *GXDLMSRegisterActivation) GetMethodCount() int {
	return 3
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
func (g *GXDLMSRegisterActivation) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	var err error
	if e.Index == 1 {
		return helpers.LogicalNameToBytes(g.LogicalName())
	}
	if e.Index == 2 {
		data := types.NewGXByteBuffer()
		err = data.SetUint8(uint8(enums.DataTypeArray))
		if err != nil {
			return nil, err
		}
		if g.RegisterAssignment == nil {
			err = data.SetUint8(0)
			if err != nil {
				return nil, err
			}
		} else {
			if err := types.SetObjectCount(len(g.RegisterAssignment), data); err != nil {
				return nil, err
			}
			for _, it := range g.RegisterAssignment {
				err = data.SetUint8(uint8(enums.DataTypeStructure))
				if err != nil {
					return nil, err
				}
				err = data.SetUint8(2)
				if err != nil {
					return nil, err
				}
				err = internal.SetData(settings, data, enums.DataTypeUint16, uint16(it.ObjectType()))
				if err != nil {
					return nil, err
				}
				ln, err := helpers.LogicalNameToBytes(it.LogicalName)
				if err != nil {
					return nil, err
				}
				err = internal.SetData(settings, data, enums.DataTypeOctetString, ln)
				if err != nil {
					return nil, err
				}
			}
		}
		return data.Array(), nil
	}
	if e.Index == 3 {
		data := types.NewGXByteBuffer()
		err = data.SetUint8(uint8(enums.DataTypeArray))
		if err != nil {
			return nil, err
		}
		if g.MaskList == nil {
			err = data.SetUint8(0)
			if err != nil {
				return nil, err
			}
		} else {
			err = types.SetObjectCount(len(g.MaskList), data)
			if err != nil {
				return nil, err
			}
			for _, it := range g.MaskList {
				err = data.SetUint8(uint8(enums.DataTypeStructure))
				if err != nil {
					return nil, err
				}
				err = data.SetUint8(2)
				if err != nil {
					return nil, err
				}
				err = internal.SetData(settings, data, enums.DataTypeOctetString, it.Key)
				if err != nil {
					return nil, err
				}
				err = data.SetUint8(uint8(enums.DataTypeArray))
				if err != nil {
					return nil, err
				}
				if err := types.SetObjectCount(len(it.Value), data); err != nil {
					return nil, err
				}
				for _, b := range it.Value {
					err = internal.SetData(settings, data, enums.DataTypeUint8, b)
					if err != nil {
						return nil, err
					}
				}
			}
		}
		return data.Array(), nil
	}
	if e.Index == 4 {
		return g.ActiveMask, nil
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
func (g *GXDLMSRegisterActivation) SetValue(conf *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	err := g.setAccountRegisterValue(conf, e)
	if err != nil && e.Error == enums.ErrorCodeOk {
		e.Error = enums.ErrorCodeUnmatchedType
	}
	return err
}
func (g *GXDLMSRegisterActivation) setAccountRegisterValue(conf *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	switch e.Index {
	case 1:
		return cosemSetLogicalName(g.Base(), e)
	case 2:
		rows, err := cosemArray(e.Value)
		if err != nil {
			return err
		}
		items := make([]GXDLMSObjectDefinition, 0, len(rows))
		for _, row := range rows {
			f, err := cosemStructure(row, 2)
			if err != nil {
				return err
			}
			id, err := cosemUint(f[0], 16)
			if err != nil {
				return err
			}
			ln, err := helpers.ToLogicalName(f[1])
			if err != nil {
				return err
			}
			items = append(items, GXDLMSObjectDefinition{objectType: enums.ObjectType(id), LogicalName: ln})
		}
		g.RegisterAssignment = items
	case 3:
		rows, err := cosemArray(e.Value)
		if err != nil {
			return err
		}
		items := make([]types.GXKeyValuePair[[]byte, []byte], 0, len(rows))
		for _, row := range rows {
			f, err := cosemStructure(row, 2)
			if err != nil {
				return err
			}
			mask, err := cosemBytes(f[0])
			if err != nil {
				return err
			}
			indices, err := cosemArray(f[1])
			if err != nil {
				return err
			}
			list := make([]byte, len(indices))
			for i, v := range indices {
				n, err := cosemUint(v, 8)
				if err != nil {
					return err
				}
				list[i] = byte(n)
			}
			items = append(items, types.GXKeyValuePair[[]byte, []byte]{Key: mask, Value: list})
		}
		g.MaskList = items
	case 4:
		v, err := cosemBytes(e.Value)
		if err != nil {
			return err
		}
		g.ActiveMask = v
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return enums.ErrorCodeReadWriteDenied
	}
	return nil
}

// Load returns the load object content from XML.
//
// Parameters:
//
//	reader: XML reader.
func (g *GXDLMSRegisterActivation) Load(reader *GXXmlReader) error {
	list := []GXDLMSObjectDefinition{}
	if ret, err := reader.IsStartElementNamed("RegisterAssignment", true); ret && err == nil {
		for {
			ret, err = reader.IsStartElementNamed("Item", true)
			if err != nil {
				return err
			}
			if !ret {
				break
			}
			it := GXDLMSObjectDefinition{}
			ret, err := reader.ReadElementContentAsInt("ObjectType", 0)
			if err != nil {
				return err
			}
			it.objectType = enums.ObjectType(ret)
			if err != nil {
				return err
			}
			it.LogicalName, err = reader.ReadElementContentAsString("LN", "")
			if err != nil {
				return err
			}
			list = append(list, it)
		}
		if err := reader.ReadEndElement("RegisterAssignment"); err != nil {
			return err
		}
	}
	g.RegisterAssignment = list
	g.MaskList = g.MaskList[:0]
	if ret, err := reader.IsStartElementNamed("MaskList", true); ret && err == nil {
		for {
			ret, err = reader.IsStartElementNamed("Item", true)
			if err != nil {
				return err
			}
			if !ret {
				break
			}
			ret, err := reader.ReadElementContentAsString("Mask", "")
			if err != nil {
				return err
			}
			mask := types.HexToBytes(ret)
			ret, err = reader.ReadElementContentAsString("Index", "")
			if err != nil {
				return err
			}
			i := types.HexToBytes(ret)
			g.MaskList = append(g.MaskList, *types.NewGXKeyValuePair(mask, i))
		}
		if err := reader.ReadEndElement("MaskList"); err != nil {
			return err
		}
	}
	ret, err := reader.ReadElementContentAsString("ActiveMask", "")
	if err != nil {
		return err
	}
	g.ActiveMask = types.HexToBytes(ret)
	return err
}

// Save returns the save object content to XML.
//
// Parameters:
//
//	writer: XML writer.
func (g *GXDLMSRegisterActivation) Save(writer *GXXmlWriter) error {
	var err error
	if err := writer.WriteStartElement("RegisterAssignment"); err != nil {
		return err
	}
	if g.RegisterAssignment != nil {
		for _, it := range g.RegisterAssignment {
			if err := writer.WriteStartElement("Item"); err != nil {
				return err
			}
			err = writer.WriteElementString("ObjectType", int(it.ObjectType()))
			if err != nil {
				return err
			}
			err = writer.WriteElementString("LN", it.LogicalName)
			if err != nil {
				return err
			}
			if err := writer.WriteEndElement(); err != nil {
				return err
			}
		}
	}
	if err := writer.WriteEndElement(); err != nil {
		return err
	}
	if err := writer.WriteStartElement("MaskList"); err != nil {
		return err
	}
	if g.MaskList != nil {
		for _, v := range g.MaskList {
			if err := writer.WriteStartElement("Item"); err != nil {
				return err
			}
			err = writer.WriteElementString("Mask", types.ToHex(v.Key, false))
			if err != nil {
				return err
			}
			ret := types.ToHex(v.Value, false)
			err = writer.WriteElementString("Index", strings.ReplaceAll(ret, " ", ";"))
			if err != nil {
				return err
			}
			if err := writer.WriteEndElement(); err != nil {
				return err
			}
		}
	}
	if err := writer.WriteEndElement(); err != nil {
		return err
	}
	if g.ActiveMask != nil {
		err = writer.WriteElementString("ActiveMask", types.ToHex(g.ActiveMask, false))
		if err != nil {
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
func (g *GXDLMSRegisterActivation) PostLoad(reader *GXXmlReader) error {
	return nil
}

// GetValues returns an array containing the object's current attribute values.
func (g *GXDLMSRegisterActivation) GetValues() []any {
	return []any{g.LogicalName(), g.RegisterAssignment, g.MaskList, g.ActiveMask}
}

// AddRegister returns the add new register.
//
// Parameters:
//
//	client: DLMS client.
//	script: Register to add.
//
// Returns:
//
//	Action bytes.
func (g *GXDLMSRegisterActivation) AddRegister(client IGXDLMSClient, target IGXDLMSBase) ([][]uint8, error) {
	bb := types.NewGXByteBuffer()
	err := bb.SetUint8(byte(enums.DataTypeStructure))
	if err != nil {
		return nil, err
	}
	err = bb.SetUint8(2)
	if err != nil {
		return nil, err
	}
	err = internal.SetData(nil, bb, enums.DataTypeUint16, target.Base().ObjectType())
	if err != nil {
		return nil, err
	}
	ln, err := helpers.LogicalNameToBytes(target.Base().LogicalName())
	if err != nil {
		return nil, err
	}

	err = internal.SetData(nil, bb, enums.DataTypeOctetString, ln)
	if err != nil {
		return nil, err
	}
	return client.Method(g, 1, bb.Array(), enums.DataTypeArray)
}

// AddMask returns the add new register activation mask.
//
// Parameters:
//
//	client: DLMS client.
//	name: Register activation mask name.
//	indexes: Register activation indexes.
//
// Returns:
//
//	Action bytes.
func (g *GXDLMSRegisterActivation) AddMask(client IGXDLMSClient, name []byte, indexes []byte) ([][]uint8, error) {
	bb := types.NewGXByteBuffer()
	err := bb.SetUint8(enums.DataTypeStructure)
	if err != nil {
		return nil, err
	}
	err = bb.SetUint8(2)
	if err != nil {
		return nil, err
	}
	err = internal.SetData(nil, bb, enums.DataTypeOctetString, name)
	if err != nil {
		return nil, err
	}
	err = bb.SetUint8(enums.DataTypeArray)
	if err != nil {
		return nil, err
	}
	err = types.SetObjectCount(len(indexes), bb)
	if err != nil {
		return nil, err
	}
	for _, it := range indexes {
		err = internal.SetData(nil, bb, enums.DataTypeUint8, it)
		if err != nil {
			return nil, err
		}
	}
	return client.Method(g, 2, bb.Array(), enums.DataTypeArray)
}

// RemoveMask returns the remove register activation mask.
//
// Parameters:
//
//	client: DLMS client.
//	name: Register activation mask name.
//
// Returns:
//
//	Action bytes.
func (g *GXDLMSRegisterActivation) RemoveMask(client IGXDLMSClient, name []byte) ([][]uint8, error) {
	return client.Method(g, 3, name, enums.DataTypeOctetString)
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
func (g *GXDLMSRegisterActivation) GetDataType(index int) (enums.DataType, error) {
	var ret enums.DataType
	switch index {
	case 1:
		ret = enums.DataTypeOctetString
	case 2:
		ret = enums.DataTypeArray
	case 3:
		ret = enums.DataTypeArray
	case 4:
		ret = enums.DataTypeOctetString
	default:
		return 0, dlmserrors.ErrInvalidAttributeIndex
	}
	return ret, nil
}

// NewGXDLMSRegisterActivation creates a new register activation object instance.
//
// The function validates `ln` before creating the object.
// `ln` is the Logical Name and `sn` is the Short Name of the object.
func NewGXDLMSRegisterActivation(ln string, sn int16) (*GXDLMSRegisterActivation, error) {
	err := ValidateLogicalName(ln)
	if err != nil {
		return nil, err
	}
	return &GXDLMSRegisterActivation{
		GXDLMSObject: GXDLMSObject{
			objectType:  enums.ObjectTypeRegisterActivation,
			logicalName: ln,
			ShortName:   sn,
		},
		MaskList: []types.GXKeyValuePair[[]byte, []byte]{},
	}, nil
}

// GetMaxSupportedVersion returns the supported COSEM class version.
func (g *GXDLMSRegisterActivation) GetMaxSupportedVersion() int { return 0 }
