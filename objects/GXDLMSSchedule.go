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

// GXDLMSSchedule models the COSEM scheduling or network interface.
type GXDLMSSchedule struct {
	GXDLMSObject
	// Entries specifies the scripts to be executed at given times.
	Entries []GXScheduleEntry
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSSchedule) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

func (g *GXDLMSSchedule) removeEntry(index uint16) {
	items := g.Entries[:0]
	for _, it := range g.Entries {
		if it.Index != index {
			items = append(items, it)
		}
	}
	g.Entries = items
}

// Invoke returns the invokes method.
//
// Parameters:
//
//	settings: DLMS settings.
//	e: Invoke parameters.
func (g *GXDLMSSchedule) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	switch e.Index {
	case 1:
		a, err := cosemStructure(e.Parameters, 4)
		if err != nil {
			return nil, err
		}
		var bounds [4]uint64
		for i, v := range a {
			bounds[i], err = cosemUint(v, 16)
			if err != nil {
				return nil, err
			}
		}
		for i := range g.Entries {
			n := uint64(g.Entries[i].Index)
			if n != 0 && n >= bounds[0] && n <= bounds[1] {
				g.Entries[i].Enable = false
			}
			if n != 0 && n >= bounds[2] && n <= bounds[3] {
				g.Entries[i].Enable = true
			}
		}
	case 2:
		a, err := cosemStructure(e.Parameters, 10)
		if err != nil {
			return nil, err
		}
		entry, err := g.createEntry(settings, types.GXStructure(a))
		if err != nil {
			return nil, err
		}
		g.removeEntry(entry.Index)
		g.Entries = append(g.Entries, *entry)
	case 3:
		a, err := cosemStructure(e.Parameters, 2)
		if err != nil {
			return nil, err
		}
		from, err := cosemUint(a[0], 16)
		if err != nil {
			return nil, err
		}
		to, err := cosemUint(a[1], 16)
		if err != nil {
			return nil, err
		}
		items := g.Entries[:0]
		for _, it := range g.Entries {
			n := uint64(it.Index)
			if n < from || n > to {
				items = append(items, it)
			}
		}
		g.Entries = items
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
func (g *GXDLMSSchedule) GetAttributeIndexToRead(all bool) []int {
	var attributes []int
	// LN is static and read only once.
	if all || g.LogicalName() == "" {
		attributes = append(attributes, 1)
	}
	// Entries
	if all || g.CanRead(2) {
		attributes = append(attributes, 2)
	}
	return attributes
}

// GetNames returns the names of attribute indexes.
func (g *GXDLMSSchedule) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "AuditScheduleAttributeLogicalName", "AuditScheduleAttributeEntries")
}

// GetMethodNames returns the names of method indexes.
func (g *GXDLMSSchedule) GetMethodNames() []string {
	return cosemNames(&g.GXDLMSObject, "AuditScheduleMethodEnabledisable", "AuditScheduleMethodInsert", "AuditScheduleMethodDelete")
}

// GetAttributeCount returns the amount of attributes.
//
// Returns:
//
//	Count of attributes.
func (g *GXDLMSSchedule) GetAttributeCount() int {
	return 2
}

// GetMethodCount returns the amount of methods.
func (g *GXDLMSSchedule) GetMethodCount() int {
	return 3
}

func (g *GXDLMSSchedule) addEntry(settings *settings.GXDLMSSettings,
	it *GXScheduleEntry,
	data *types.GXByteBuffer) error {
	err := data.SetUint8(uint8(enums.DataTypeStructure))
	if err != nil {
		return err
	}
	err = data.SetUint8(10)
	if err != nil {
		return err
	}
	err = data.SetUint8(uint8(enums.DataTypeUint16))
	if err != nil {
		return err
	}
	err = data.SetUint16(it.Index)
	if err != nil {
		return err
	}
	err = data.SetUint8(uint8(enums.DataTypeBoolean))
	if err != nil {
		return err
	}
	v := uint8(0)
	if it.Enable {
		v = 1
	}
	err = data.SetUint8(v)
	if err != nil {
		return err
	}
	err = data.SetUint8(uint8(enums.DataTypeOctetString))
	if err != nil {
		return err
	}
	err = data.SetUint8(6)
	if err != nil {
		return err
	}
	if it.Script == nil {
		err = data.Set([]byte{0, 0, 0, 0, 0, 0})
		if err != nil {
			return err
		}
	} else {
		ret, err := helpers.LogicalNameToBytes(it.Script.Base().LogicalName())
		if err != nil {
			return err
		}
		err = data.Set(ret)
		if err != nil {
			return err
		}
	}
	err = data.SetUint8(uint8(enums.DataTypeUint16))
	if err != nil {
		return err
	}
	err = data.SetUint16(it.ScriptSelector)
	if err != nil {
		return err
	}
	err = internal.SetData(settings, data, enums.DataTypeOctetString, it.SwitchTime)
	if err != nil {
		return err
	}
	err = data.SetUint8(uint8(enums.DataTypeUint16))
	if err != nil {
		return err
	}
	err = data.SetUint16(it.ValidityWindow)
	if err != nil {
		return err
	}
	ret, err := types.NewGXBitStringFromInteger(int(it.ExecWeekdays), 7)
	if err != nil {
		return err
	}
	err = internal.SetData(settings, data, enums.DataTypeBitString, ret)
	if err != nil {
		return err
	}
	err = internal.SetData(settings, data, enums.DataTypeBitString, it.ExecSpecDays)
	if err != nil {
		return err
	}
	err = internal.SetData(settings, data, enums.DataTypeOctetString, it.BeginDate)
	if err != nil {
		return err
	}
	err = internal.SetData(settings, data, enums.DataTypeOctetString, it.EndDate)
	return err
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
func (g *GXDLMSSchedule) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	if e.Index == 1 {
		return helpers.LogicalNameToBytes(g.LogicalName())
	}
	if e.Index == 2 {
		data := types.NewGXByteBuffer()
		err := data.SetUint8(uint8(enums.DataTypeArray))
		if err != nil {
			return nil, err
		}
		if err := types.SetObjectCount(len(g.Entries), data); err != nil {
			return nil, err
		}
		for _, it := range g.Entries {
			if err := g.addEntry(settings, &it, data); err != nil {
				return nil, err
			}
		}
		return data.Array(), nil
	}
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// createEntry returns the create a new entry.
func (g *GXDLMSSchedule) createEntry(settings *settings.GXDLMSSettings, it types.GXStructure) (*GXScheduleEntry, error) {
	var item GXScheduleEntry
	if len(it) != 10 {
		return nil, errLPWANInvalidValue
	}
	n, err := cosemUint(it[0], 16)
	if err != nil {
		return nil, err
	}
	item.Index = uint16(n)
	enabled, err := lpwanDecode[bool](it[1])
	if err != nil {
		return nil, err
	}
	item.Enable = enabled
	ln, err := helpers.ToLogicalName(it[2])
	if err != nil {
		return nil, err
	}
	if settings != nil {
		item.Script, _ = getObjectCollection(settings.Objects).FindByLN(enums.ObjectTypeScriptTable, ln).(*GXDLMSScriptTable)
	}
	if item.Script == nil {
		item.Script, err = NewGXDLMSScriptTable(ln, 0)
		if err != nil {
			return nil, err
		}
	}
	n, err = cosemUint(it[3], 16)
	if err != nil {
		return nil, err
	}
	item.ScriptSelector = uint16(n)
	v, err := internal.Convert(it[4], enums.DataTypeTime)
	if err != nil {
		return nil, err
	}
	item.SwitchTime = v.(types.GXTime)
	n, err = cosemUint(it[5], 16)
	if err != nil {
		return nil, err
	}
	item.ValidityWindow = uint16(n)
	bits, err := lpwanDecode[*types.GXBitString](it[6])
	if err != nil {
		return nil, err
	}
	item.ExecWeekdays = enums.Weekdays(bits.ToInteger())
	spec, err := lpwanDecode[*types.GXBitString](it[7])
	if err != nil {
		return nil, err
	}
	item.ExecSpecDays = spec.String()
	v, err = internal.Convert(it[8], enums.DataTypeDate)
	if err != nil {
		return nil, err
	}
	item.BeginDate = v.(types.GXDate)
	v, err = internal.Convert(it[9], enums.DataTypeDate)
	if err != nil {
		return nil, err
	}
	item.EndDate = v.(types.GXDate)
	return &item, nil
}

// SetValue returns the set value of given attribute.
// When raw parameter us not used example register multiplies value by scalar.
//
// Parameters:
//
//	settings: DLMS settings.
//	e: Set parameters.
func (g *GXDLMSSchedule) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (retErr error) {
	defer func() {
		if retErr != nil && e.Error == 0 {
			e.Error = enums.ErrorCodeUnmatchedType
		}
	}()
	if e.Index == 1 {
		return cosemSetLogicalName(&g.GXDLMSObject, e)
	}
	if e.Index != 2 {
		e.Error = enums.ErrorCodeReadWriteDenied
		return dlmserrors.ErrInvalidAttributeIndex
	}
	rows, err := cosemArray(e.Value)
	if err != nil {
		return err
	}
	items := make([]GXScheduleEntry, 0, len(rows))
	for _, row := range rows {
		a, err := cosemStructure(row, 10)
		if err != nil {
			return err
		}
		item, err := g.createEntry(settings, types.GXStructure(a))
		if err != nil {
			return err
		}
		items = append(items, *item)
	}
	g.Entries = items
	return nil
}

// Load returns the load object content from XML.
//
// Parameters:
//
//	reader: XML reader.
func (g *GXDLMSSchedule) Load(reader *GXXmlReader) error {
	var err error
	g.Entries = g.Entries[:0]
	if ret, err := reader.IsStartElementNamed("Entries", true); ret && err == nil {
		for {
			ret, err = reader.IsStartElementNamed("Item", true)
			if err != nil {
				return err
			}
			if !ret {
				break
			}
			it := GXScheduleEntry{}
			it.Index, err = reader.ReadElementContentAsUInt16("Index", 0)
			if err != nil {
				return err
			}
			it.Enable, err = reader.ReadElementContentAsBool("Enable", true)
			if err != nil {
				return err
			}
			ln, err := reader.ReadElementContentAsString("LogicalName", "")
			if err != nil {
				return err
			}
			if ln != "" {
				it.Script, err = NewGXDLMSScriptTable(ln, 0)
				if err != nil {
					return err
				}
			}
			it.ScriptSelector, err = reader.ReadElementContentAsUInt16("ScriptSelector", 0)
			if err != nil {
				return err
			}
			it.SwitchTime, err = reader.ReadElementContentAsTime("SwitchTime")
			if err != nil {
				return err
			}
			it.ValidityWindow, err = reader.ReadElementContentAsUInt16("ValidityWindow", 0)
			if err != nil {
				return err
			}
			ret, err := reader.ReadElementContentAsInt("ExecWeekdays", 0)
			if err != nil {
				return err
			}
			it.ExecWeekdays = enums.Weekdays(ret)
			it.ExecSpecDays, err = reader.ReadElementContentAsString("ExecSpecDays", "")
			if err != nil {
				return err
			}
			it.BeginDate, err = reader.ReadElementContentAsGXDate("BeginDate")
			if err != nil {
				return err
			}
			it.EndDate, err = reader.ReadElementContentAsGXDate("EndDate")
			if err != nil {
				return err
			}
			g.Entries = append(g.Entries, it)
		}
		if err := reader.ReadEndElement("Entries"); err != nil {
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
func (g *GXDLMSSchedule) Save(writer *GXXmlWriter) error {
	var err error
	if g.Entries != nil {
		if err := writer.WriteStartElement("Entries"); err != nil {
			return err
		}
		for _, it := range g.Entries {
			if err := writer.WriteStartElement("Item"); err != nil {
				return err
			}
			err = writer.WriteElementString("Index", it.Index)
			if err != nil {
				return err
			}
			err = writer.WriteElementString("Enable", it.Enable)
			if err != nil {
				return err
			}
			if it.Script != nil {
				err = writer.WriteElementString("LogicalName", it.Script.Base().LogicalName())
				if err != nil {
					return err
				}
			}
			err = writer.WriteElementString("ScriptSelector", it.ScriptSelector)
			if err != nil {
				return err
			}
			err = writer.WriteElementString("SwitchTime", it.SwitchTime)
			if err != nil {
				return err
			}
			err = writer.WriteElementString("ValidityWindow", it.ValidityWindow)
			if err != nil {
				return err
			}
			err = writer.WriteElementString("ExecWeekdays", int(it.ExecWeekdays))
			if err != nil {
				return err
			}
			err = writer.WriteElementString("ExecSpecDays", it.ExecSpecDays)
			if err != nil {
				return err
			}
			err = writer.WriteElementString("BeginDate", it.BeginDate)
			if err != nil {
				return err
			}
			err = writer.WriteElementString("EndDate", it.EndDate)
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
func (g *GXDLMSSchedule) PostLoad(reader *GXXmlReader) error {
	// Upload entries Value after load.
	if g.Entries != nil {
		for _, it := range g.Entries {
			target := reader.Objects.FindByLN(enums.ObjectTypeScriptTable, it.Script.Base().LogicalName())
			if target != nil && target != it.Script {
				it.Script = target.(*GXDLMSScriptTable)
			}
		}
	}
	return nil
}

// GetValues returns an array containing the object's current attribute values.
func (g *GXDLMSSchedule) GetValues() []any {
	return []any{g.LogicalName(), g.Entries}
}

// Insert returns the add entry to entries list.
//
// Parameters:
//
//	client: DLMS client.
//	entry: Schedule entry.
//
// Returns:
//
//	Action bytes.
func (g *GXDLMSSchedule) Insert(client IGXDLMSClient, entry *GXScheduleEntry) ([][]uint8, error) {
	data := types.NewGXByteBuffer()
	if err := g.addEntry(client.Settings(), entry, data); err != nil {
		return nil, err
	}
	return client.Method(g, 2, data.Array(), enums.DataTypeStructure)
}

// Delete returns the remove entry from entries list.
//
// Parameters:
//
//	client: DLMS client.
//	entry: Schedule entry.
//
// Returns:
//
//	Action bytes.
func (g *GXDLMSSchedule) Delete(client IGXDLMSClient, entry *GXScheduleEntry) ([][]uint8, error) {
	data := types.NewGXByteBuffer()
	err := data.SetUint8(uint8(enums.DataTypeStructure))
	if err != nil {
		return nil, err
	}
	err = data.SetUint8(2)
	if err != nil {
		return nil, err
	}
	//firstIndex
	err = internal.SetData(nil, data, enums.DataTypeUint16, entry.Index)
	if err != nil {
		return nil, err
	}
	//lastIndex
	err = internal.SetData(nil, data, enums.DataTypeUint16, entry.Index)
	if err != nil {
		return nil, err
	}
	return client.Method(g, 3, data.Array(), enums.DataTypeStructure)
}

// Enable returns the enable entry from entries list.
//
// Parameters:
//
//	client: DLMS client.
//	entry: Schedule entries.
//
// Returns:
//
//	Action bytes.
func (g *GXDLMSSchedule) Enable(client IGXDLMSClient, entry *GXScheduleEntry) ([][]uint8, error) {
	data := types.NewGXByteBuffer()
	err := data.SetUint8(uint8(enums.DataTypeStructure))
	if err != nil {
		return nil, err
	}
	err = data.SetUint8(4)
	if err != nil {
		return nil, err
	}
	//firstIndex
	err = internal.SetData(nil, data, enums.DataTypeUint16, 0)
	if err != nil {
		return nil, err
	}
	err = internal.SetData(nil, data, enums.DataTypeUint16, 0)
	if err != nil {
		return nil, err
	}
	err = internal.SetData(nil, data, enums.DataTypeUint16, entry.Index)
	if err != nil {
		return nil, err
	}
	//lastIndex
	err = internal.SetData(nil, data, enums.DataTypeUint16, entry.Index)
	if err != nil {
		return nil, err
	}
	return client.Method(g, 1, data.Array(), enums.DataTypeStructure)
}

// Disable returns the disable entry from entries list.
//
// Parameters:
//
//	client: DLMS client.
//	entry: Schedule entries.
//
// Returns:
//
//	Action bytes.
func (g *GXDLMSSchedule) Disable(client IGXDLMSClient, entry *GXScheduleEntry) ([][]uint8, error) {
	data := types.NewGXByteBuffer()
	err := data.SetUint8(uint8(enums.DataTypeStructure))
	if err != nil {
		return nil, err
	}
	err = data.SetUint8(4)
	if err != nil {
		return nil, err
	}
	err = internal.SetData(nil, data, enums.DataTypeUint16, entry.Index)
	if err != nil {
		return nil, err
	}
	err = internal.SetData(nil, data, enums.DataTypeUint16, entry.Index)
	if err != nil {
		return nil, err
	}
	err = internal.SetData(nil, data, enums.DataTypeUint16, 0)
	if err != nil {
		return nil, err
	}
	err = internal.SetData(nil, data, enums.DataTypeUint16, 0)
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
func (g *GXDLMSSchedule) GetDataType(index int) (enums.DataType, error) {
	if index == 1 {
		return enums.DataTypeOctetString, nil
	}
	if index == 2 {
		return enums.DataTypeArray, nil
	}
	return 0, dlmserrors.ErrInvalidAttributeIndex
}

// NewGXDLMSSchedule creates a new schedule object instance.
//
// The function validates `ln` before creating the object.
// `ln` is the Logical Name and `sn` is the Short Name of the object.
func NewGXDLMSSchedule(ln string, sn int16) (*GXDLMSSchedule, error) {
	err := ValidateLogicalName(ln)
	if err != nil {
		return nil, err
	}
	return &GXDLMSSchedule{
		GXDLMSObject: GXDLMSObject{
			objectType:  enums.ObjectTypeSchedule,
			logicalName: ln,
			ShortName:   sn,
		},
	}, nil
}

// GetMaxSupportedVersion returns the highest implemented interface version.
func (g *GXDLMSSchedule) GetMaxSupportedVersion() int { return 0 }
