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

// GXDLMSRegisterMonitor represents the corresponding COSEM account or register interface.
type GXDLMSRegisterMonitor struct {
	GXDLMSObject
	// Thresholds stores the Thresholds protocol attribute.
	Thresholds []any

	// MonitoredValue stores the MonitoredValue protocol attribute.
	MonitoredValue GXDLMSMonitoredValue

	// Actions stores the Actions protocol attribute.
	Actions []GXDLMSActionSet
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSRegisterMonitor) Base() *GXDLMSObject {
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
func (g *GXDLMSRegisterMonitor) GetAttributeIndexToRead(all bool) []int {
	var attributes []int
	// LN is static and read only once.
	if all || g.LogicalName() == "" {
		attributes = append(attributes, 1)
	}
	// Thresholds
	if all || !g.IsRead(2) {
		attributes = append(attributes, 2)
	}
	// MonitoredValue
	if all || !g.IsRead(3) {
		attributes = append(attributes, 3)
	}
	// Actions
	if all || !g.IsRead(4) {
		attributes = append(attributes, 4)
	}
	return attributes
}

// GetNames returns the names of attribute indexes.
func (g *GXDLMSRegisterMonitor) GetNames() []string {
	return cosemNames(g.Base(), "LogicalNameTxt", "CosemAccountRegisterThresholds", "CosemAccountRegisterMonitoredValue", "CosemAccountRegisterActions")
}

// GetMethodNames returns the names of method indexes.
func (g *GXDLMSRegisterMonitor) GetMethodNames() []string {
	return cosemNames(g.Base())
}

// GetAttributeCount returns the amount of attributes.
//
// Returns:
//
//	Count of attributes.
func (g *GXDLMSRegisterMonitor) GetAttributeCount() int {
	return 4
}

// GetMethodCount returns the amount of methods.
func (g *GXDLMSRegisterMonitor) GetMethodCount() int {
	return 0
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
func (g *GXDLMSRegisterMonitor) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	var err error
	if e.Index == 1 {
		return helpers.LogicalNameToBytes(g.LogicalName())
	}
	if e.Index == 2 {
		return g.Thresholds, nil
	}
	if e.Index == 3 {
		data := types.NewGXByteBuffer()
		err = data.SetUint8(byte(enums.DataTypeStructure))
		if err != nil {
			return nil, err
		}
		err = data.SetUint8(3)
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, data, enums.DataTypeUint16, uint16(g.MonitoredValue.ObjectType))
		if err != nil {
			return nil, err
		}
		ln, err := helpers.LogicalNameToBytes(g.MonitoredValue.LogicalName)
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, data, enums.DataTypeOctetString, ln)
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, data, enums.DataTypeInt8, g.MonitoredValue.AttributeIndex)
		if err != nil {
			return nil, err
		}
		return data.Array(), nil
	}
	if e.Index == 4 {
		data := types.NewGXByteBuffer()
		err = data.SetUint8(byte(enums.DataTypeArray))
		if err != nil {
			return nil, err
		}
		if g.Actions == nil {
			err = data.SetUint8(0)
			if err != nil {
				return nil, err
			}
		} else {
			if err := types.SetObjectCount(len(g.Actions), data); err != nil {
				return nil, err
			}
			for _, it := range g.Actions {
				err = data.SetUint8(byte(enums.DataTypeStructure))
				if err != nil {
					return nil, err
				}
				err = data.SetUint8(2)
				if err != nil {
					return nil, err
				}
				err = data.SetUint8(byte(enums.DataTypeStructure))
				if err != nil {
					return nil, err
				}
				err = data.SetUint8(2)
				if err != nil {
					return nil, err
				}
				ln, err := helpers.LogicalNameToBytes(it.ActionUp.LogicalName)
				if err != nil {
					return nil, err
				}
				err = internal.SetData(settings, data, enums.DataTypeOctetString, ln)
				if err != nil {
					return nil, err
				}
				err = internal.SetData(settings, data, enums.DataTypeUint16, it.ActionUp.ScriptSelector)
				if err != nil {
					return nil, err
				}
				err = data.SetUint8(byte(enums.DataTypeStructure))
				if err != nil {
					return nil, err
				}
				err = data.SetUint8(2)
				if err != nil {
					return nil, err
				}
				ln, err = helpers.LogicalNameToBytes(it.ActionDown.LogicalName)
				if err != nil {
					return nil, err
				}
				err = internal.SetData(settings, data, enums.DataTypeOctetString, ln)
				if err != nil {
					return nil, err
				}
				err = internal.SetData(settings, data, enums.DataTypeUint16, it.ActionDown.ScriptSelector)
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
func (g *GXDLMSRegisterMonitor) SetValue(conf *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	err := g.setAccountRegisterValue(conf, e)
	if err != nil && e.Error == enums.ErrorCodeOk {
		e.Error = enums.ErrorCodeUnmatchedType
	}
	return err
}
func (g *GXDLMSRegisterMonitor) setAccountRegisterValue(conf *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	switch e.Index {
	case 1:
		return cosemSetLogicalName(g.Base(), e)
	case 2:
		v, err := cosemArray(e.Value)
		if err != nil {
			return err
		}
		g.Thresholds = append([]any{}, v...)
	case 3:
		if e.Value == nil {
			g.MonitoredValue = GXDLMSMonitoredValue{}
			return nil
		}
		f, err := cosemStructure(e.Value, 3)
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
		index, err := cosemInt(f[2], 8)
		if err != nil {
			return err
		}
		g.MonitoredValue = GXDLMSMonitoredValue{ObjectType: enums.ObjectType(id), LogicalName: ln, AttributeIndex: int8(index)}
	case 4:
		rows, err := cosemArray(e.Value)
		if err != nil {
			return err
		}
		items := make([]GXDLMSActionSet, 0, len(rows))
		for _, row := range rows {
			f, err := cosemStructure(row, 2)
			if err != nil {
				return err
			}
			up, err := registerAccountAction(f[0])
			if err != nil {
				return err
			}
			down, err := registerAccountAction(f[1])
			if err != nil {
				return err
			}
			items = append(items, GXDLMSActionSet{ActionUp: up, ActionDown: down})
		}
		g.Actions = items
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
func (g *GXDLMSRegisterMonitor) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// Load returns the load object content from XML.
//
// Parameters:
//
//	reader: XML reader.
func (g *GXDLMSRegisterMonitor) Load(reader *GXXmlReader) error {
	var err error
	g.Thresholds = []any{}
	if ret, err := reader.IsStartElementNamed("Thresholds", true); ret && err == nil {
		for {
			ret, err = reader.IsStartElementNamed("Value", false)
			if err != nil {
				return err
			}
			if !ret {
				break
			}
			it, err := reader.ReadElementContentAsObject("Value", nil, nil, 0)
			if err != nil {
				return err
			}
			g.Thresholds = append(g.Thresholds, it)
		}
		if err := reader.ReadEndElement("Thresholds"); err != nil {
			return err
		}
	}
	if ret, err := reader.IsStartElementNamed("MonitoredValue", true); ret && err == nil {
		ret, err := reader.ReadElementContentAsInt("ObjectType", 0)
		if err != nil {
			return err
		}
		g.MonitoredValue.ObjectType = enums.ObjectType(ret)
		if err != nil {
			return err
		}
		g.MonitoredValue.LogicalName, err = reader.ReadElementContentAsString("LN", "0.0.0.0.0.0")
		if err != nil {
			return err
		}
		g.MonitoredValue.AttributeIndex, err = reader.ReadElementContentAsInt8("Index", 0)
		if err != nil {
			return err
		}
		if err := reader.ReadEndElement("MonitoredValue"); err != nil {
			return err
		}
	}
	g.Actions = g.Actions[:0]
	if ret, err := reader.IsStartElementNamed("Actions", true); ret && err == nil {
		for {
			ret, err = reader.IsStartElementNamed("Item", true)
			if err != nil {
				return err
			}
			if !ret {
				break
			}
			it := GXDLMSActionSet{}
			g.Actions = append(g.Actions, it)
			if ret, err := reader.IsStartElementNamed("Up", true); ret && err == nil {
				it.ActionUp.LogicalName, err = reader.ReadElementContentAsString("LN", "0.0.0.0.0.0")
				if err != nil {
					return err
				}
				if it.ActionUp.LogicalName == "" {
					it.ActionUp.LogicalName = "0.0.0.0.0.0"
				}
				it.ActionUp.ScriptSelector, err = reader.ReadElementContentAsUInt16("Selector", 0)
				if err != nil {
					return err
				}
				if err := reader.ReadEndElement("Up"); err != nil {
					return err
				}
			}
			if ret, err := reader.IsStartElementNamed("Down", true); ret && err == nil {
				it.ActionDown.LogicalName, err = reader.ReadElementContentAsString("LN", "0.0.0.0.0.0")
				if err != nil {
					return err
				}
				if it.ActionDown.LogicalName == "" {
					it.ActionDown.LogicalName = "0.0.0.0.0.0"
				}
				it.ActionDown.ScriptSelector, err = reader.ReadElementContentAsUInt16("Selector", 0)
				if err != nil {
					return err
				}
				if err := reader.ReadEndElement("Down"); err != nil {
					return err
				}
			}
		}
		if err := reader.ReadEndElement("Actions"); err != nil {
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
func (g *GXDLMSRegisterMonitor) Save(writer *GXXmlWriter) error {
	var err error
	if g.Thresholds != nil {
		if err := writer.WriteStartElement("Thresholds"); err != nil {
			return err
		}
		for _, it := range g.Thresholds {
			err = writer.WriteElementObject("Value", it, enums.DataTypeNone, enums.DataTypeNone)
			if err != nil {
				return err
			}
		}
		if err := writer.WriteEndElement(); err != nil {
			return err
		}
	}
	if err := writer.WriteStartElement("MonitoredValue"); err != nil {
		return err
	}
	err = writer.WriteElementString("ObjectType", int(g.MonitoredValue.ObjectType))
	if err != nil {
		return err
	}
	err = writer.WriteElementString("LN", g.MonitoredValue.LogicalName)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("Index", g.MonitoredValue.AttributeIndex)
	if err != nil {
		return err
	}
	if err := writer.WriteEndElement(); err != nil {
		return err
	}
	if g.Actions != nil {
		if err := writer.WriteStartElement("Actions"); err != nil {
			return err
		}
		for _, it := range g.Actions {
			if err := writer.WriteStartElement("Item"); err != nil {
				return err
			}
			if err := writer.WriteStartElement("Up"); err != nil {
				return err
			}
			err = writer.WriteElementString("LN", it.ActionUp.LogicalName)
			if err != nil {
				return err
			}
			err = writer.WriteElementString("Selector", it.ActionUp.ScriptSelector)
			if err != nil {
				return err
			}
			if err := writer.WriteEndElement(); err != nil {
				return err
			}
			if err := writer.WriteStartElement("Down"); err != nil {
				return err
			}
			err = writer.WriteElementString("LN", it.ActionDown.LogicalName)
			if err != nil {
				return err
			}
			err = writer.WriteElementString("Selector", it.ActionDown.ScriptSelector)
			if err != nil {
				return err
			}
			if err := writer.WriteEndElement(); err != nil {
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
func (g *GXDLMSRegisterMonitor) PostLoad(reader *GXXmlReader) error {
	return nil
}

// GetValues returns an array containing the object's current attribute values.
func (g *GXDLMSRegisterMonitor) GetValues() []any {
	return []any{g.LogicalName(), g.Thresholds, g.MonitoredValue, g.Actions}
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
func (g *GXDLMSRegisterMonitor) GetDataType(index int) (enums.DataType, error) {
	if index == 1 {
		return enums.DataTypeOctetString, nil
	}
	if index == 2 {
		return enums.DataTypeArray, nil
	}
	if index == 3 {
		return enums.DataTypeArray, nil
	}
	if index == 4 {
		return enums.DataTypeArray, nil
	}
	return 0, dlmserrors.ErrInvalidAttributeIndex
}

// NewGXDLMSRegisterMonitor creates a new register monitor object instance.
//
// The function validates `ln` before creating the object.
// `ln` is the Logical Name and `sn` is the Short Name of the object.
func NewGXDLMSRegisterMonitor(ln string, sn int16) (*GXDLMSRegisterMonitor, error) {
	err := ValidateLogicalName(ln)
	if err != nil {
		return nil, err
	}
	return &GXDLMSRegisterMonitor{
		GXDLMSObject: GXDLMSObject{
			objectType:  enums.ObjectTypeRegisterMonitor,
			logicalName: ln,
			ShortName:   sn,
		},
		Thresholds: []any{}, Actions: []GXDLMSActionSet{},
	}, nil
}

// GetMaxSupportedVersion returns the supported COSEM class version.
func (g *GXDLMSRegisterMonitor) GetMaxSupportedVersion() int { return 0 }
