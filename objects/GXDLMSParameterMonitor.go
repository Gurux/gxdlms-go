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
	"errors"
	"reflect"
	"time"

	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
)

// GXDLMSParameterMonitor represents the corresponding COSEM account or register interface.
type GXDLMSParameterMonitor struct {
	// ParameterListName is COSEM attribute 5 (version 1 and later).
	ParameterListName []byte
	// HashAlgorithmId is COSEM attribute 6 (version 1 and later).
	HashAlgorithmId types.GXEnum
	// ParameterValueDigest is COSEM attribute 7 (version 1 and later).
	ParameterValueDigest []byte
	// ParameterValues is COSEM attribute 8 (version 1 and later).
	ParameterValues types.GXStructure
	GXDLMSObject
	// Changed parameter.
	ChangedParameter *GXDLMSTarget

	// CaptureTime capture time.
	CaptureTime time.Time

	// Parameters changed Parameter
	Parameters []GXDLMSTarget
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSParameterMonitor) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// Invoke returns the invokes method.
//
// Parameters:
//
//	settings: DLMS settings.
//	e: Invoke parameters.
func (g *GXDLMSParameterMonitor) Invoke(conf *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	if e.Index != 1 && e.Index != 2 {
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, nil
	}
	target, err := registerAccountTarget(conf, e.Parameters, false)
	if err != nil {
		e.Error = enums.ErrorCodeUnmatchedType
		return nil, err
	}
	for i, it := range g.Parameters {
		if it.Target.Base().ObjectType() == target.Target.Base().ObjectType() && it.Target.Base().LogicalName() == target.Target.Base().LogicalName() && it.AttributeIndex == target.AttributeIndex {
			if e.Index == 2 {
				g.Parameters = append(g.Parameters[:i], g.Parameters[i+1:]...)
			}
			return nil, nil
		}
	}
	if e.Index == 1 {
		g.Parameters = append(g.Parameters, target)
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
func (g *GXDLMSParameterMonitor) GetAttributeIndexToRead(all bool) []int {
	var attributes []int
	// LN is static and read only once.
	if all || g.LogicalName() == "" {
		attributes = append(attributes, 1)
	}
	// ChangedParameter
	if all || g.CanRead(2) {
		attributes = append(attributes, 2)
	}
	// CaptureTime
	if all || g.CanRead(3) {
		attributes = append(attributes, 3)
	}
	// Parameters
	if all || g.CanRead(4) {
		attributes = append(attributes, 4)
	}
	for i := 5; i <= g.GetAttributeCount(); i++ {
		if all || g.CanRead(i) {
			attributes = append(attributes, i)
		}
	}
	return attributes
}

// GetNames returns the names of attribute indexes.
func (g *GXDLMSParameterMonitor) GetNames() []string {
	result := cosemNames(g.Base(), "LogicalNameTxt", "CosemAccountRegisterChangedParameter", "CosemAccountRegisterCaptureTime", "CosemAccountRegisterParameters")
	if g.Version >= 1 {
		result = append(result, "Parameter list name", "Hash algorithm id", "Parameter value digest", "Parameter values")
	}
	return result
}

// GetMethodNames returns the names of method indexes.
func (g *GXDLMSParameterMonitor) GetMethodNames() []string {
	return cosemNames(g.Base(), "CosemAccountRegisterAddparameter", "CosemAccountRegisterDeleteparameter")
}

// GetAttributeCount returns the amount of attributes.
//
// Returns:
//
//	Count of attributes.
func (g *GXDLMSParameterMonitor) GetAttributeCount() int {
	if g.Version >= 1 {
		return 8
	}
	return 4
}

// GetMethodCount returns the amount of methods.
func (g *GXDLMSParameterMonitor) GetMethodCount() int {
	return 2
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
func (g *GXDLMSParameterMonitor) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	if g.Version >= 1 {
		switch e.Index {
		case 5:
			return g.ParameterListName, nil
		case 6:
			return g.HashAlgorithmId, nil
		case 7:
			return g.ParameterValueDigest, nil
		case 8:
			return g.ParameterValues, nil
		}
	}
	var err error
	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		{
			data := types.NewGXByteBuffer()
			err = data.SetUint8(uint8(enums.DataTypeStructure))
			if err != nil {
				return nil, err
			}
			err = data.SetUint8(4)
			if err != nil {
				return nil, err
			}
			if g.ChangedParameter == nil || g.ChangedParameter.Target == nil {
				err = internal.SetData(settings, data, enums.DataTypeUint16, 0)
				if err != nil {
					return nil, err
				}
				ln := []byte{0, 0, 0, 0, 0, 0}
				err = internal.SetData(settings, data, enums.DataTypeOctetString, ln)
				if err != nil {
					return nil, err
				}
				err = internal.SetData(settings, data, enums.DataTypeInt8, 1)
				if err != nil {
					return nil, err
				}
				err = internal.SetData(settings, data, enums.DataTypeNone, nil)
				if err != nil {
					return nil, err
				}
			} else {
				err = internal.SetData(settings, data, enums.DataTypeUint16, uint16(g.ChangedParameter.Target.Base().ObjectType()))
				if err != nil {
					return nil, err
				}
				ln, err := helpers.LogicalNameToBytes(g.ChangedParameter.Target.Base().LogicalName())
				if err != nil {
					return nil, err
				}

				err = internal.SetData(settings, data, enums.DataTypeOctetString, ln)
				if err != nil {
					return nil, err
				}
				err = internal.SetData(settings, data, enums.DataTypeInt8, int8(g.ChangedParameter.AttributeIndex))
				if err != nil {
					return nil, err
				}
				dt, err := internal.GetDLMSDataType(reflect.TypeOf(g.ChangedParameter.Value))
				if err != nil {
					return nil, err
				}
				err = internal.SetData(settings, data, dt, g.ChangedParameter.Value)
				if err != nil {
					return nil, err
				}
			}
			return data.Array(), nil
		}
	case 3:
		return g.CaptureTime, nil
	case 4:
		{
			data := types.NewGXByteBuffer()
			err = data.SetUint8(uint8(enums.DataTypeArray))
			if err != nil {
				return nil, err
			}
			if g.Parameters == nil {
				err = data.SetUint8(0)
				if err != nil {
					return nil, err
				}
			} else {
				err = types.SetObjectCount(len(g.Parameters), data)
				if err != nil {
					return nil, err
				}
				for _, it := range g.Parameters {
					err = data.SetUint8(uint8(enums.DataTypeStructure))
					if err != nil {
						return nil, err
					}
					err = data.SetUint8(uint8(3))
					if err != nil {
						return nil, err
					}
					err = internal.SetData(settings, data, enums.DataTypeUint16, uint16(it.Target.Base().ObjectType()))
					if err != nil {
						return nil, err
					}
					ln, err := helpers.LogicalNameToBytes(it.Target.Base().LogicalName())
					if err != nil {
						return nil, err
					}
					err = internal.SetData(settings, data, enums.DataTypeOctetString, ln)
					if err != nil {
						return nil, err
					}
					err = internal.SetData(settings, data, enums.DataTypeInt8, int8(it.AttributeIndex))
					if err != nil {
						return nil, err
					}
				}
			}
			return data.Array(), nil
		}
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
	}
	return nil, nil
}

// SetValue returns the set value of given attribute.
// When raw parameter us not used example register multiplies value by scalar.
//
// Parameters:
//
//	settings: DLMS settings.
//	e: Set parameters.
func (g *GXDLMSParameterMonitor) SetValue(conf *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	if g.Version >= 1 {
		switch e.Index {
		case 5:
			value, ok := e.Value.([]byte)
			if !ok {
				e.Error = enums.ErrorCodeUnmatchedType
				return nil
			}
			g.ParameterListName = value
			return nil
		case 6:
			value, ok := e.Value.(types.GXEnum)
			if !ok {
				e.Error = enums.ErrorCodeUnmatchedType
				return nil
			}
			g.HashAlgorithmId = value
			return nil
		case 7:
			value, ok := e.Value.([]byte)
			if !ok {
				e.Error = enums.ErrorCodeUnmatchedType
				return nil
			}
			g.ParameterValueDigest = value
			return nil
		case 8:
			value, ok := e.Value.(types.GXStructure)
			if !ok {
				e.Error = enums.ErrorCodeUnmatchedType
				return nil
			}
			g.ParameterValues = value
			return nil
		}
	}
	err := g.setAccountRegisterValue(conf, e)
	if err != nil && e.Error == enums.ErrorCodeOk {
		e.Error = enums.ErrorCodeUnmatchedType
	}
	return err
}
func (g *GXDLMSParameterMonitor) setAccountRegisterValue(conf *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	switch e.Index {
	case 1:
		return cosemSetLogicalName(g.Base(), e)
	case 2:
		if e.Value == nil {
			g.ChangedParameter = &GXDLMSTarget{}
			return nil
		}
		v, err := registerAccountTarget(conf, e.Value, true)
		if err != nil {
			return err
		}
		g.ChangedParameter = &v
	case 3:
		v, err := registerAccountDate(conf, e.Value)
		if err != nil {
			return err
		}
		g.CaptureTime = v.Value
	case 4:
		rows, err := cosemArray(e.Value)
		if err != nil {
			return err
		}
		items := make([]GXDLMSTarget, 0, len(rows))
		for _, row := range rows {
			v, err := registerAccountTarget(conf, row, false)
			if err != nil {
				return err
			}
			items = append(items, v)
		}
		g.Parameters = items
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
func (g *GXDLMSParameterMonitor) Load(reader *GXXmlReader) error {
	var err error
	g.ChangedParameter = &GXDLMSTarget{}
	if ret, err := reader.IsStartElementNamed("ChangedParameter", true); ret && err == nil {
		ret, err := reader.ReadElementContentAsInt("Type", 0)
		if err != nil {
			return err
		}
		ot := enums.ObjectType(ret)
		ln, err := reader.ReadElementContentAsString("LN", "")
		if err != nil {
			return err
		}
		if reader.Objects != nil {
			g.ChangedParameter.Target = reader.Objects.FindByLN(ot, ln)
		}
		if g.ChangedParameter.Target == nil {
			g.ChangedParameter.Target, err = CreateObject(ot, ln, 0)
			if err != nil {
				return err
			}
		}
		g.ChangedParameter.AttributeIndex, err = reader.ReadElementContentAsUInt8("Index", 0)
		if err != nil {
			return err
		}
		g.ChangedParameter.Value, err = reader.ReadElementContentAsObject("Value", nil, nil, 0)
		if err != nil {
			return err
		}
		if err := reader.ReadEndElement("ChangedParameter"); err != nil {
			return err
		}
	}
	ret, err := reader.ReadElementContentAsGXDateTime("Time")
	if err != nil {
		return err
	}
	g.CaptureTime = ret.Value
	g.Parameters = g.Parameters[:0]
	if ret, err := reader.IsStartElementNamed("Parameters", true); ret && err == nil {
		for {
			ret, err = reader.IsStartElementNamed("Item", true)
			if err != nil {
				return err
			}
			if !ret {
				break
			}
			obj := GXDLMSTarget{}
			ret, err := reader.ReadElementContentAsInt("Type", 0)
			if err != nil {
				return err
			}
			ot := enums.ObjectType(ret)
			ln, err := reader.ReadElementContentAsString("LN", "")
			if err != nil {
				return err
			}
			obj.Target = reader.Objects.FindByLN(ot, ln)
			if obj.Target == nil {
				obj.Target, err = CreateObject(ot, ln, 0)
				if err != nil {
					return err
				}
			}
			obj.AttributeIndex, err = reader.ReadElementContentAsUInt8("Index", 0)
			if err != nil {
				return err
			}
			g.Parameters = append(g.Parameters, obj)
		}
		if err := reader.ReadEndElement("Parameters"); err != nil {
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
func (g *GXDLMSParameterMonitor) Save(writer *GXXmlWriter) error {
	if err := writer.WriteStartElement("ChangedParameter"); err != nil {
		return err
	}
	if g.ChangedParameter != nil && g.ChangedParameter.Target != nil {
		err := writer.WriteElementString("Type", int(g.ChangedParameter.Target.Base().ObjectType()))
		if err != nil {
			return err
		}
		err = writer.WriteElementString("LN", g.ChangedParameter.Target.Base().LogicalName())
		if err != nil {
			return err
		}
		err = writer.WriteElementString("Index", g.ChangedParameter.AttributeIndex)
		if err != nil {
			return err
		}
		err = writer.WriteElementObject("Value", g.ChangedParameter.Value, enums.DataTypeNone, enums.DataTypeNone)
		if err != nil {
			return err
		}
	}
	if err := writer.WriteEndElement(); err != nil {
		return err
	}
	err := writer.WriteElementString("Time", *types.NewGXDateTimeFromTime(g.CaptureTime))
	if err != nil {
		return err
	}
	if err := writer.WriteStartElement("Parameters"); err != nil {
		return err
	}
	if len(g.Parameters) != 0 {
		for _, it := range g.Parameters {
			if err := writer.WriteStartElement("Item"); err != nil {
				return err
			}
			err = writer.WriteElementString("Type", int(it.Target.Base().ObjectType()))
			if err != nil {
				return err
			}
			err = writer.WriteElementString("LN", it.Target.Base().LogicalName())
			if err != nil {
				return err
			}
			err = writer.WriteElementString("Index", it.AttributeIndex)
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
	return err
}

// PostLoad returns the handle actions after Load.
//
// Parameters:
//
//	reader: XML reader.
func (g *GXDLMSParameterMonitor) PostLoad(reader *GXXmlReader) error {
	if reader.Objects != nil {
		resolve := func(target *GXDLMSTarget) {
			if target != nil && target.Target != nil {
				if loaded := reader.Objects.FindByLN(target.Target.Base().ObjectType(), target.Target.Base().LogicalName()); loaded != nil {
					target.Target = loaded
				}
			}
		}
		resolve(g.ChangedParameter)
		for i := range g.Parameters {
			resolve(&g.Parameters[i])
		}
	}
	return nil
}

// GetValues returns an array containing the object's current attribute values.
func (g *GXDLMSParameterMonitor) GetValues() []any {
	result := []any{g.LogicalName(), g.ChangedParameter, g.CaptureTime, g.Parameters}
	if g.Version >= 1 {
		result = append(result, g.ParameterListName, g.HashAlgorithmId, g.ParameterValueDigest, g.ParameterValues)
	}
	return result
}

// Insert returns the inserts a new entry in the table.
func (g *GXDLMSParameterMonitor) Insert(client IGXDLMSClient, entry *GXDLMSTarget) ([][]uint8, error) {
	bb := types.NewGXByteBuffer()
	err := bb.SetUint8(enums.DataTypeStructure)
	if err != nil {
		return nil, err
	}
	err = bb.SetUint8(3)
	if err != nil {
		return nil, err
	}
	err = internal.SetData(nil, bb, enums.DataTypeUint16, entry.Target.Base().ObjectType())
	if err != nil {
		return nil, err
	}
	ln, err := helpers.LogicalNameToBytes(entry.Target.Base().LogicalName())
	if err != nil {
		return nil, err
	}
	err = internal.SetData(nil, bb, enums.DataTypeOctetString, ln)
	if err != nil {
		return nil, err
	}
	err = internal.SetData(nil, bb, enums.DataTypeInt8, entry.AttributeIndex)
	if err != nil {
		return nil, err
	}
	return client.Method(g, 1, bb.Array(), enums.DataTypeArray)
}

// Delete returns the deletes an entry from the table.
func (g *GXDLMSParameterMonitor) Delete(client IGXDLMSClient, entry *GXDLMSTarget) ([][]uint8, error) {
	bb := types.NewGXByteBuffer()
	err := bb.SetUint8(enums.DataTypeStructure)
	if err != nil {
		return nil, err
	}
	err = bb.SetUint8(3)
	if err != nil {
		return nil, err
	}
	err = internal.SetData(nil, bb, enums.DataTypeUint16, entry.Target.Base().ObjectType())
	if err != nil {
		return nil, err
	}
	ln, err := helpers.LogicalNameToBytes(entry.Target.Base().LogicalName())
	if err != nil {
		return nil, err
	}
	err = internal.SetData(nil, bb, enums.DataTypeOctetString, ln)
	if err != nil {
		return nil, err
	}
	err = internal.SetData(nil, bb, enums.DataTypeInt8, entry.AttributeIndex)
	if err != nil {
		return nil, err
	}
	return client.Method(g, 2, bb.Array(), enums.DataTypeArray)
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
func (g *GXDLMSParameterMonitor) GetDataType(index int) (enums.DataType, error) {
	if g.Version >= 1 {
		switch index {
		case 5:
			return enums.DataTypeOctetString, nil
		case 6:
			return enums.DataTypeEnum, nil
		case 7:
			return enums.DataTypeOctetString, nil
		case 8:
			return enums.DataTypeStructure, nil
		}
	}
	var ret enums.DataType
	var err error
	switch index {
	case 1:
		ret = enums.DataTypeOctetString
	case 2:
		ret = enums.DataTypeStructure
	case 3:
		ret = enums.DataTypeOctetString
	case 4:
		ret = enums.DataTypeArray
	default:
		err = errors.New("getDataType failed. Invalid attribute index")
	}
	return ret, err
}

// NewGXDLMSParameterMonitor creates a new Parameter Monitor object instance.
//
// The function validates `ln` before creating the object.
// `ln` is the Logical Name and `sn` is the Short Name of the object.
func NewGXDLMSParameterMonitor(ln string, sn int16) (*GXDLMSParameterMonitor, error) {
	err := ValidateLogicalName(ln)
	if err != nil {
		return nil, err
	}
	return &GXDLMSParameterMonitor{
		GXDLMSObject: GXDLMSObject{
			objectType:  enums.ObjectTypeParameterMonitor,
			logicalName: ln,
			ShortName:   sn,
		},
		ChangedParameter: &GXDLMSTarget{}, Parameters: []GXDLMSTarget{},
	}, nil
}

// GetMaxSupportedVersion returns the supported COSEM class version.
func (g *GXDLMSParameterMonitor) GetMaxSupportedVersion() int { return 1 }
