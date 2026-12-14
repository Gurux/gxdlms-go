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

// GXDLMSLimiter represents the corresponding COSEM account or register interface.
type GXDLMSLimiter struct {
	GXDLMSObject
	// MonitoredValue defines an attribute of an object to be monitored.
	MonitoredValue IGXDLMSBase

	// MonitoredAttributeIndex attribute index of monitored value.
	MonitoredAttributeIndex int8

	// ThresholdActive provides the active threshold value to which the attribute monitored is compared.
	ThresholdActive any

	// ThresholdNormal provides the threshold value to which the attribute monitored
	// is compared when in normal operation.
	ThresholdNormal any

	// ThresholdEmergency provides the threshold value to which the attribute monitored
	// is compared when an emergency profile is active.
	ThresholdEmergency any

	// MinOverThresholdDuration defines minimal over threshold duration in seconds required
	// to execute the over threshold action.
	MinOverThresholdDuration uint32

	// MinUnderThresholdDuration defines minimal under threshold duration in seconds required to
	// execute the under threshold action.
	MinUnderThresholdDuration uint32

	// EmergencyProfile stores the EmergencyProfile protocol attribute.
	EmergencyProfile GXDLMSEmergencyProfile

	// EmergencyProfileGroupIDs stores the EmergencyProfileGroupIDs protocol attribute.
	EmergencyProfileGroupIDs []uint16

	// EmergencyProfileActive is Emergency Profile active.
	EmergencyProfileActive bool

	// ActionOverThreshold defines the scripts to be executed when the monitored value
	// crosses the threshold for minimal duration time.
	ActionOverThreshold GXDLMSActionItem

	// ActionUnderThreshold defines the scripts to be executed when the monitored value
	// crosses the threshold for minimal duration time.
	ActionUnderThreshold GXDLMSActionItem
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSLimiter) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// Invoke returns the invokes method.
//
// Parameters:
//
//	settings: DLMS settings.
//	e: Invoke parameters.
func (g *GXDLMSLimiter) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	e.Error = enums.ErrorCodeReadWriteDenied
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
func (g *GXDLMSLimiter) GetAttributeIndexToRead(all bool) []int {
	var attributes []int
	// LN is static and read only once.
	if all || g.LogicalName() == "" {
		attributes = append(attributes, 1)
	}
	// MonitoredValue
	if all || g.CanRead(2) {
		attributes = append(attributes, 2)
	}
	// ThresholdActive
	if all || g.CanRead(3) {
		attributes = append(attributes, 3)
	}
	// ThresholdNormal
	if all || g.CanRead(4) {
		attributes = append(attributes, 4)
	}
	// ThresholdEmergency
	if all || g.CanRead(5) {
		attributes = append(attributes, 5)
	}
	// MinOverThresholdDuration
	if all || g.CanRead(6) {
		attributes = append(attributes, 6)
	}
	// MinUnderThresholdDuration
	if all || g.CanRead(7) {
		attributes = append(attributes, 7)
	}
	// EmergencyProfile
	if all || g.CanRead(8) {
		attributes = append(attributes, 8)
	}
	// EmergencyProfileGroup
	if all || g.CanRead(9) {
		attributes = append(attributes, 9)
	}
	// EmergencyProfileActive
	if all || g.CanRead(10) {
		attributes = append(attributes, 10)
	}
	// Actions
	if all || g.CanRead(11) {
		attributes = append(attributes, 11)
	}
	return attributes
}

// GetNames returns the names of attribute indexes.
func (g *GXDLMSLimiter) GetNames() []string {
	return cosemNames(g.Base(), "LogicalNameTxt", "CosemAccountRegisterMonitoredValue", "CosemAccountRegisterActiveThreshold", "CosemAccountRegisterNormalThreshold", "CosemAccountRegisterEmergencyThreshold", "CosemAccountRegisterThresholdDurationMinOver", "CosemAccountRegisterThresholdDurationMinUnder", "CosemAccountRegisterEmergencyProfile", "CosemAccountRegisterEmergencyProfileGroup", "CosemAccountRegisterEmergencyProfileActive", "CosemAccountRegisterActions")
}

// GetMethodNames returns the names of method indexes.
func (g *GXDLMSLimiter) GetMethodNames() []string {
	return cosemNames(g.Base())
}

// GetAttributeCount returns the amount of attributes.
//
// Returns:
//
//	Count of attributes.
func (g *GXDLMSLimiter) GetAttributeCount() int {
	return 11
}

// GetMethodCount returns the amount of methods.
func (g *GXDLMSLimiter) GetMethodCount() int {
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
func (g *GXDLMSLimiter) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	var err error
	var ret any
	switch e.Index {
	case 1:
		ret, err = helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		data := types.NewGXByteBuffer()
		err = data.SetUint8(uint8(enums.DataTypeStructure))
		if err != nil {
			return nil, err
		}
		err = data.SetUint8(3)
		if err != nil {
			return nil, err
		}
		if g.MonitoredValue == nil {
			err = internal.SetData(settings, data, enums.DataTypeUint16, 0)
			if err != nil {
				return nil, err
			}
			ln, err := helpers.LogicalNameToBytes("")
			if err != nil {
				return nil, err
			}
			err = internal.SetData(settings, data, enums.DataTypeOctetString, ln)
			if err != nil {
				return nil, err
			}
			err = internal.SetData(settings, data, enums.DataTypeInt8, 0)
			if err != nil {
				return nil, err
			}
		} else {
			err = internal.SetData(settings, data, enums.DataTypeUint16, uint16(g.MonitoredValue.Base().ObjectType()))
			if err != nil {
				return nil, err
			}
			ln, err := helpers.LogicalNameToBytes(g.MonitoredValue.Base().LogicalName())
			if err != nil {
				return nil, err
			}
			err = internal.SetData(settings, data, enums.DataTypeOctetString, ln)
			if err != nil {
				return nil, err
			}
			err = internal.SetData(settings, data, enums.DataTypeInt8, g.MonitoredAttributeIndex)
			if err != nil {
				return nil, err
			}
		}
		ret = data.Array()
	case 3:
		ret = g.ThresholdActive
	case 4:
		ret = g.ThresholdNormal
	case 5:
		ret = g.ThresholdEmergency
	case 6:
		ret = g.MinOverThresholdDuration
	case 7:
		ret = g.MinUnderThresholdDuration
	case 8:
		data := types.NewGXByteBuffer()
		err = data.SetUint8(uint8(enums.DataTypeStructure))
		if err != nil {
			return nil, err
		}
		err = data.SetUint8(3)
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, data, enums.DataTypeUint16, g.EmergencyProfile.ID)
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, data, enums.DataTypeOctetString, g.EmergencyProfile.ActivationTime)
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, data, enums.DataTypeUint32, g.EmergencyProfile.Duration)
		if err != nil {
			return nil, err
		}
		ret = data.Array()
	case 9:
		data := types.NewGXByteBuffer()
		err = data.SetUint8(uint8(enums.DataTypeArray))
		if err != nil {
			return nil, err
		}
		if g.EmergencyProfileGroupIDs == nil {
			err = data.SetUint8(0)
			if err != nil {
				return nil, err
			}
		} else {
			err = data.SetUint8(byte(len(g.EmergencyProfileGroupIDs)))
			if err != nil {
				return nil, err
			}
			for _, it := range g.EmergencyProfileGroupIDs {
				err = internal.SetData(settings, data, enums.DataTypeUint16, it)
				if err != nil {
					return nil, err
				}
			}
		}
		ret = data.Array()
	case 10:
		ret = g.EmergencyProfileActive
	case 11:
		data := types.NewGXByteBuffer()
		err = data.SetUint8(uint8(enums.DataTypeStructure))
		if err != nil {
			return nil, err
		}
		err = data.SetUint8(2)
		if err != nil {
			return nil, err
		}
		err = data.SetUint8(uint8(enums.DataTypeStructure))
		if err != nil {
			return nil, err
		}
		err = data.SetUint8(2)
		if err != nil {
			return nil, err
		}
		ln, err := helpers.LogicalNameToBytes(g.ActionOverThreshold.LogicalName)
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, data, enums.DataTypeOctetString, ln)
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, data, enums.DataTypeUint16, g.ActionOverThreshold.ScriptSelector)
		if err != nil {
			return nil, err
		}
		err = data.SetUint8(uint8(enums.DataTypeStructure))
		if err != nil {
			return nil, err
		}
		err = data.SetUint8(2)
		if err != nil {
			return nil, err
		}
		ln, err = helpers.LogicalNameToBytes(g.ActionUnderThreshold.LogicalName)
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, data, enums.DataTypeOctetString, ln)
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, data, enums.DataTypeUint16, g.ActionUnderThreshold.ScriptSelector)
		if err != nil {
			return nil, err
		}

		ret = data.Array()
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
	}
	return ret, err
}

// SetValue returns the set value of given attribute.
// When raw parameter us not used example register multiplies value by scalar.
//
// Parameters:
//
//	settings: DLMS settings.
//	e: Set parameters.
func (g *GXDLMSLimiter) SetValue(conf *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	err := g.setAccountRegisterValue(conf, e)
	if err != nil && e.Error == enums.ErrorCodeOk {
		e.Error = enums.ErrorCodeUnmatchedType
	}
	return err
}
func (g *GXDLMSLimiter) setAccountRegisterValue(conf *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	switch e.Index {
	case 1:
		return cosemSetLogicalName(g.Base(), e)
	case 2:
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
		var target IGXDLMSBase
		dt := enums.DataTypeNone
		if id != 0 {
			target, err = cosemResolveObject(conf, enums.ObjectType(id), ln)
			if err != nil {
				return err
			}
			if index != 0 {
				dt, err = target.GetDataType(int(index))
				if err != nil {
					return err
				}
			}
		}
		g.MonitoredValue = target
		g.MonitoredAttributeIndex = int8(index)
		if target != nil && index != 0 {
			for _, i := range []int{3, 4, 5} {
				g.SetDataType(i, dt)
			}
		}
	case 3:
		g.ThresholdActive = e.Value
	case 4:
		g.ThresholdNormal = e.Value
	case 5:
		g.ThresholdEmergency = e.Value
	case 8:
		f, err := cosemStructure(e.Value, 3)
		if err != nil {
			return err
		}
		id, err := cosemUint(f[0], 16)
		if err != nil {
			return err
		}
		dt, err := registerAccountDate(conf, f[1])
		if err != nil {
			return err
		}
		duration, err := cosemUint(f[2], 32)
		if err != nil {
			return err
		}
		g.EmergencyProfile = GXDLMSEmergencyProfile{ID: uint16(id), ActivationTime: dt, Duration: uint32(duration)}
	case 9:
		rows, err := cosemArray(e.Value)
		if err != nil {
			return err
		}
		ids := make([]uint16, len(rows))
		for i, row := range rows {
			n, err := cosemUint(row, 16)
			if err != nil {
				return err
			}
			ids[i] = uint16(n)
		}
		g.EmergencyProfileGroupIDs = ids
	case 10:
		v, ok := e.Value.(bool)
		if !ok {
			return enums.ErrorCodeUnmatchedType
		}
		g.EmergencyProfileActive = v
	case 11:
		f, err := cosemStructure(e.Value, 2)
		if err != nil {
			return err
		}
		over, err := registerAccountAction(f[0])
		if err != nil {
			return err
		}
		under, err := registerAccountAction(f[1])
		if err != nil {
			return err
		}
		g.ActionOverThreshold = over
		g.ActionUnderThreshold = under
	case 6:
		v, err := cosemUint(e.Value, 32)
		if err != nil {
			return err
		}
		g.MinOverThresholdDuration = uint32(v)
	case 7:
		v, err := cosemUint(e.Value, 32)
		if err != nil {
			return err
		}
		g.MinUnderThresholdDuration = uint32(v)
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
func (g *GXDLMSLimiter) Load(reader *GXXmlReader) error {
	b, err := reader.IsStartElementNamed("MonitoredValue", true)
	if err != nil {
		return err
	}
	if b {
		ret, err := reader.ReadElementContentAsInt("ObjectType", 0)
		if err != nil {
			return err
		}
		ot := enums.ObjectType(ret)
		ln, err := reader.ReadElementContentAsString("LN", "")
		if err != nil {
			return err
		}
		ret, err = reader.ReadElementContentAsInt("Index", 0)
		if err != nil {
			return err
		}
		g.MonitoredAttributeIndex = int8(ret)
		if ot != enums.ObjectTypeNone && ln != "" {
			g.MonitoredValue = reader.Objects.FindByLN(ot, ln)
			// If item is not serialized yet.
			if g.MonitoredValue == nil {
				g.MonitoredValue, err = CreateObject(ot, ln, 0)
				if err != nil {
					return err
				}
			}
		}
		if err := reader.ReadEndElement("MonitoredValue"); err != nil {
			return err
		}
	}
	g.ThresholdActive, err = reader.ReadElementContentAsObject("ThresholdActive", nil, g, 3)
	if err != nil {
		return err
	}
	g.ThresholdNormal, err = reader.ReadElementContentAsObject("ThresholdNormal", nil, g, 4)
	if err != nil {
		return err
	}
	g.ThresholdEmergency, err = reader.ReadElementContentAsObject("ThresholdEmergency", nil, g, 5)
	if err != nil {
		return err
	}
	ret2, err := reader.ReadElementContentAsLong("MinOverThresholdDuration", 0)
	if err != nil {
		return err
	}
	g.MinOverThresholdDuration = uint32(ret2)
	ret2, err = reader.ReadElementContentAsLong("MinUnderThresholdDuration", 0)
	if err != nil {
		return err
	}
	g.MinUnderThresholdDuration = uint32(ret2)
	b, err = reader.IsStartElementNamed("EmergencyProfile", true)
	if err != nil {
		return err
	}
	if b {
		ret, err := reader.ReadElementContentAsInt("ID", 0)
		if err != nil {
			return err
		}
		g.EmergencyProfile.ID = uint16(ret)
		g.EmergencyProfile.ActivationTime, err = reader.ReadElementContentAsDateTime("Time", nil)
		if err != nil {
			return err
		}
		ret, err = reader.ReadElementContentAsInt("Duration", 0)
		if err != nil {
			return err
		}
		g.EmergencyProfile.Duration = uint32(ret)
		if err := reader.ReadEndElement("EmergencyProfile"); err != nil {
			return err
		}
	}
	list := []uint16{}
	b, err = reader.IsStartElementNamed("EmergencyProfileGroupIDs", true)
	if err != nil {
		return err
	}
	if b {
		b, err = reader.IsStartElementNamed("Value", false)
		if err != nil {
			return err
		}
		for b {
			ret, err := reader.ReadElementContentAsInt("Value", 0)
			if err != nil {
				return err
			}
			list = append(list, uint16(ret))
		}
		if err := reader.ReadEndElement("EmergencyProfileGroupIDs"); err != nil {
			return err
		}
	}
	g.EmergencyProfileGroupIDs = list
	active, err := reader.ReadElementContentAsBool("Active", false)
	if err != nil {
		return err
	}
	g.EmergencyProfileActive = active
	b, err = reader.IsStartElementNamed("ActionOverThreshold", true)
	if err != nil {
		return err
	}
	if b {
		g.ActionOverThreshold.LogicalName, err = reader.ReadElementContentAsString("LN", "")
		if err != nil {
			return err
		}
		ret, err := reader.ReadElementContentAsInt("ScriptSelector", 0)
		if err != nil {
			return err
		}
		g.ActionOverThreshold.ScriptSelector = uint16(ret)
		if err := reader.ReadEndElement("ActionOverThreshold"); err != nil {
			return err
		}
	}
	b, err = reader.IsStartElementNamed("ActionUnderThreshold", true)
	if err != nil {
		return err
	}
	if b {
		g.ActionUnderThreshold.LogicalName, err = reader.ReadElementContentAsString("LN", "")
		if err != nil {
			return err
		}
		ret, err := reader.ReadElementContentAsInt("ScriptSelector", 0)
		if err != nil {
			return err
		}
		g.ActionUnderThreshold.ScriptSelector = uint16(ret)
		if err != nil {
			return err
		}
		if err := reader.ReadEndElement("ActionUnderThreshold"); err != nil {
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
func (g *GXDLMSLimiter) Save(writer *GXXmlWriter) error {
	var err error
	if err := writer.WriteStartElement("MonitoredValue"); err != nil {
		return err
	}
	if g.MonitoredValue != nil {
		err = writer.WriteElementString("ObjectType", int(g.MonitoredValue.Base().ObjectType()))
		if err != nil {
			return err
		}
		err = writer.WriteElementString("LN", g.MonitoredValue.Base().LogicalName())
		if err != nil {
			return err
		}
		err = writer.WriteElementString("Index", g.MonitoredAttributeIndex)
		if err != nil {
			return err
		}
	}
	if err := writer.WriteEndElement(); err != nil {
		return err
	}
	err = writer.WriteElementObject("ThresholdActive", g.ThresholdActive, enums.DataTypeNone, enums.DataTypeNone)
	if err != nil {
		return err
	}
	err = writer.WriteElementObject("ThresholdNormal", g.ThresholdNormal, enums.DataTypeNone, enums.DataTypeNone)
	if err != nil {
		return err
	}
	err = writer.WriteElementObject("ThresholdEmergency", g.ThresholdEmergency, enums.DataTypeNone, enums.DataTypeNone)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("MinOverThresholdDuration", g.MinOverThresholdDuration)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("MinUnderThresholdDuration", g.MinUnderThresholdDuration)
	if err != nil {
		return err
	}
	if err := writer.WriteStartElement("EmergencyProfile"); err != nil {
		return err
	}
	err = writer.WriteElementString("ID", g.EmergencyProfile.ID)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("Time", g.EmergencyProfile.ActivationTime)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("Duration", g.EmergencyProfile.Duration)
	if err != nil {
		return err
	}
	if err := writer.WriteEndElement(); err != nil {
		return err
	}
	if err := writer.WriteStartElement("EmergencyProfileGroupIDs"); err != nil {
		return err
	}
	if g.EmergencyProfileGroupIDs != nil {
		for _, it := range g.EmergencyProfileGroupIDs {
			err = writer.WriteElementString("Value", it)
			if err != nil {
				return err
			}
		}
	}
	if err := writer.WriteEndElement(); err != nil {
		return err
	}
	err = writer.WriteElementString("Active", g.EmergencyProfileActive)
	if err != nil {
		return err
	}
	if err := writer.WriteStartElement("ActionOverThreshold"); err != nil {
		return err
	}
	err = writer.WriteElementString("LN", g.ActionOverThreshold.LogicalName)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("ScriptSelector", g.ActionOverThreshold.ScriptSelector)
	if err != nil {
		return err
	}
	if err := writer.WriteEndElement(); err != nil {
		return err
	}
	if err := writer.WriteStartElement("ActionUnderThreshold"); err != nil {
		return err
	}
	err = writer.WriteElementString("LN", g.ActionUnderThreshold.LogicalName)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("ScriptSelector", g.ActionUnderThreshold.ScriptSelector)
	if err != nil {
		return err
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
func (g *GXDLMSLimiter) PostLoad(reader *GXXmlReader) error {
	// Upload Monitored Value after load.
	if g.MonitoredValue != nil && reader.Objects != nil {
		target := reader.Objects.FindByLN(g.MonitoredValue.Base().ObjectType(), g.MonitoredValue.Base().LogicalName())
		if target != nil && target != g.MonitoredValue {
			g.MonitoredValue = target
		}
	}
	return nil
}

// GetValues returns an array containing the object's current attribute values.
func (g *GXDLMSLimiter) GetValues() []any {
	return []any{g.LogicalName(), g.MonitoredValue, g.ThresholdActive, g.ThresholdNormal,
		g.ThresholdEmergency, g.MinOverThresholdDuration, g.MinUnderThresholdDuration,
		g.EmergencyProfile, g.EmergencyProfileGroupIDs, g.EmergencyProfileActive, []any{g.ActionOverThreshold, g.ActionUnderThreshold}}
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
func (g *GXDLMSLimiter) GetDataType(index int) (enums.DataType, error) {
	var ret enums.DataType
	switch index {
	case 1:
		ret = enums.DataTypeOctetString
	case 2:
		ret = enums.DataTypeStructure
	case 3:
		ret, _ = g.Base().GetDataType(index)
	case 4:
		ret, _ = g.Base().GetDataType(index)
	case 5:
		ret, _ = g.Base().GetDataType(index)
	case 6:
		ret = enums.DataTypeUint32
	case 7:
		ret = enums.DataTypeUint32
	case 8:
		ret = enums.DataTypeStructure
	case 9:
		ret = enums.DataTypeArray
	case 10:
		ret = enums.DataTypeBoolean
	case 11:
		ret = enums.DataTypeStructure
	default:
		return 0, dlmserrors.ErrInvalidAttributeIndex
	}
	return ret, nil
}

// NewGXDLMSLimiter creates a new limiter object instance.
//
// The function validates `ln` before creating the object.
// `ln` is the Logical Name and `sn` is the Short Name of the object.
func NewGXDLMSLimiter(ln string, sn int16) (*GXDLMSLimiter, error) {
	err := ValidateLogicalName(ln)
	if err != nil {
		return nil, err
	}
	return &GXDLMSLimiter{
		GXDLMSObject: GXDLMSObject{
			objectType:  enums.ObjectTypeLimiter,
			logicalName: ln,
			ShortName:   sn,
		},
	}, nil
}

// GetMaxSupportedVersion returns the supported COSEM class version.
func (g *GXDLMSLimiter) GetMaxSupportedVersion() int { return 0 }
