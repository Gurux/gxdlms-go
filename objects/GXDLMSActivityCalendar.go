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

// GXDLMSActivityCalendar models the COSEM scheduling or network interface.
type GXDLMSActivityCalendar struct {
	GXDLMSObject
	// CalendarNameActive stores the calendar name active protocol value.
	CalendarNameActive string

	// SeasonProfileActive stores the season profile active protocol value.
	SeasonProfileActive []GXDLMSSeasonProfile

	// WeekProfileTableActive stores the week profile table active protocol value.
	WeekProfileTableActive []GXDLMSWeekProfile

	// DayProfileTableActive stores the day profile table active protocol value.
	DayProfileTableActive []GXDLMSDayProfile

	// CalendarNamePassive stores the calendar name passive protocol value.
	CalendarNamePassive string

	// SeasonProfilePassive stores the season profile passive protocol value.
	SeasonProfilePassive []GXDLMSSeasonProfile

	// WeekProfileTablePassive stores the week profile table passive protocol value.
	WeekProfileTablePassive []GXDLMSWeekProfile

	// DayProfileTablePassive stores the day profile table passive protocol value.
	DayProfileTablePassive []GXDLMSDayProfile

	// Time activate Passive Calendar Time.
	Time types.GXDateTime
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSActivityCalendar) Base() *GXDLMSObject {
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
func (g *GXDLMSActivityCalendar) GetAttributeIndexToRead(all bool) []int {
	var attributes []int
	// LN is static and read only once.
	if all || g.LogicalName() == "" {
		attributes = append(attributes, 1)
	}
	// CalendarNameActive
	if all || g.CanRead(2) {
		attributes = append(attributes, 2)
	}
	// SeasonProfileActive
	if all || g.CanRead(3) {
		attributes = append(attributes, 3)
	}
	// WeekProfileTableActive
	if all || g.CanRead(4) {
		attributes = append(attributes, 4)
	}
	// DayProfileTableActive
	if all || g.CanRead(5) {
		attributes = append(attributes, 5)
	}
	// CalendarNamePassive
	if all || g.CanRead(6) {
		attributes = append(attributes, 6)
	}
	// SeasonProfilePassive
	if all || g.CanRead(7) {
		attributes = append(attributes, 7)
	}
	// WeekProfileTablePassive
	if all || g.CanRead(8) {
		attributes = append(attributes, 8)
	}
	// DayProfileTablePassive
	if all || g.CanRead(9) {
		attributes = append(attributes, 9)
	}
	// Time.
	if all || g.CanRead(10) {
		attributes = append(attributes, 10)
	}
	return attributes
}

// GetNames returns the names of attribute indexes.
func (g *GXDLMSActivityCalendar) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "AuditActivityCalendarAttributeLogicalName", "AuditActivityCalendarAttributeActivecalendarname", "AuditActivityCalendarAttributeActiveseasonprofile", "AuditActivityCalendarAttributeActiveweekprofiletable", "AuditActivityCalendarAttributeActivedayprofiletable", "AuditActivityCalendarAttributePassivecalendarname", "AuditActivityCalendarAttributePassiveseasonprofile", "AuditActivityCalendarAttributePassiveweekprofiletable", "AuditActivityCalendarAttributePassivedayprofiletable", "AuditActivityCalendarAttributeTime")
}

// GetMethodNames returns the names of method indexes.
func (g *GXDLMSActivityCalendar) GetMethodNames() []string {
	return cosemNames(&g.GXDLMSObject, "AuditActivityCalendarMethodActivatepassivecalendar")
}

// GetAttributeCount returns the amount of attributes.
//
// Returns:
//
//	Count of attributes.
func (g *GXDLMSActivityCalendar) GetAttributeCount() int {
	return 10
}

// GetMethodCount returns the amount of methods.
func (g *GXDLMSActivityCalendar) GetMethodCount() int {
	return 1
}

func (g *GXDLMSActivityCalendar) isSec(settings *settings.GXDLMSSettings) bool {
	return settings != nil && settings.Standard == enums.StandardSaudiArabia
}

// GetSeasonProfile returns the get season profile bytes.
//
// Parameters:
//
//	settings: DLMS settings.
//	target: Season profile array.
//	useOctetString: Is date time send as octet string.
func (g *GXDLMSActivityCalendar) GetSeasonProfile(settings *settings.GXDLMSSettings, target []GXDLMSSeasonProfile, useOctetString bool) (any, error) {
	data := types.NewGXByteBuffer()
	err := data.SetUint8(uint8(enums.DataTypeArray))
	if err != nil {
		return nil, err
	}
	if target == nil {
		err = types.SetObjectCount(0, data)
		if err != nil {
			return nil, err
		}
	} else {
		cnt := len(target)
		err = types.SetObjectCount(cnt, data)
		if err != nil {
			return nil, err
		}
		for _, it := range target {
			err = data.SetUint8(uint8(enums.DataTypeStructure))
			if err != nil {
				return nil, err
			}
			err = data.SetUint8(3)
			if err != nil {
				return nil, err
			}
			err = internal.SetData(settings, data, enums.DataTypeOctetString, it.Name)
			if err != nil {
				return nil, err
			}
			if useOctetString {
				err = internal.SetData(settings, data, enums.DataTypeOctetString, it.Start)
			} else {
				err = internal.SetData(settings, data, enums.DataTypeDateTime, it.Start)
			}
			if err != nil {
				return nil, err
			}
			err = internal.SetData(settings, data, enums.DataTypeOctetString, it.WeekName)
			if err != nil {
				return nil, err
			}
		}
	}
	return data.Array(), nil
}

// GetWeekProfileTable encodes weekly day-profile references in normative order.
func (g *GXDLMSActivityCalendar) GetWeekProfileTable(settings *settings.GXDLMSSettings, target []GXDLMSWeekProfile) ([]byte, error) {
	data := types.NewGXByteBuffer()
	err := data.SetUint8(uint8(enums.DataTypeArray))
	if err != nil {
		return nil, err
	}
	cnt := len(target)
	err = types.SetObjectCount(cnt, data)
	if err != nil {
		return nil, err
	}
	for _, it := range target {
		err = data.SetUint8(uint8(enums.DataTypeStructure))
		if err != nil {
			return nil, err
		}
		err = data.SetUint8(8)
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, data, enums.DataTypeOctetString, it.Name)
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, data, enums.DataTypeUint8, it.Monday)
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, data, enums.DataTypeUint8, it.Tuesday)
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, data, enums.DataTypeUint8, it.Wednesday)
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, data, enums.DataTypeUint8, it.Thursday)
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, data, enums.DataTypeUint8, it.Friday)
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, data, enums.DataTypeUint8, it.Saturday)
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, data, enums.DataTypeUint8, it.Sunday)
		if err != nil {
			return nil, err
		}
	}
	return data.Array(), nil
}

// GetDayProfileTable encodes nested day actions with typed time and script-selector fields.
func (g *GXDLMSActivityCalendar) GetDayProfileTable(settings *settings.GXDLMSSettings, target []GXDLMSDayProfile) ([]byte, error) {
	data := types.NewGXByteBuffer()
	err := data.SetUint8(uint8(enums.DataTypeArray))
	if err != nil {
		return nil, err
	}
	cnt := len(target)
	//Add count
	err = types.SetObjectCount(cnt, data)
	if err != nil {
		return nil, err
	}
	for _, it := range target {
		err = data.SetUint8(uint8(enums.DataTypeStructure))
		if err != nil {
			return nil, err
		}
		err = data.SetUint8(2)
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, data, enums.DataTypeUint8, it.DayID)
		if err != nil {
			return nil, err
		}
		err = data.SetUint8(uint8(enums.DataTypeArray))
		if err != nil {
			return nil, err
		}
		err = types.SetObjectCount(len(it.DaySchedules), data)
		if err != nil {
			return nil, err
		}
		for _, action := range it.DaySchedules {
			err = data.SetUint8(uint8(enums.DataTypeStructure))
			if err != nil {
				return nil, err
			}
			err = data.SetUint8(3)
			if err != nil {
				return nil, err
			}
			ln, err := helpers.LogicalNameToBytes(action.ScriptLogicalName)
			if err != nil {
				return nil, err
			}
			err = internal.SetData(settings, data, enums.DataTypeOctetString, action.StartTime)
			if err != nil {
				return nil, err
			}
			err = internal.SetData(settings, data, enums.DataTypeOctetString, ln)
			if err != nil {
				return nil, err
			}
			err = internal.SetData(settings, data, enums.DataTypeUint16, action.ScriptSelector)
			if err != nil {
				return nil, err
			}
		}
	}
	return data.Array(), nil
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
func (g *GXDLMSActivityCalendar) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	if e.Index == 1 {
		return helpers.LogicalNameToBytes(g.LogicalName())
	}
	if e.Index == 2 {
		if g.isSec(settings) {
			return types.HexToBytes(g.CalendarNameActive), nil
		}
		return []byte(g.CalendarNameActive), nil
	}
	if e.Index == 3 {
		e.ByteArray = true
		useOctetString := settings == nil || settings.Standard != enums.StandardSaudiArabia
		return g.GetSeasonProfile(settings, g.SeasonProfileActive, useOctetString)
	}
	if e.Index == 4 {
		e.ByteArray = true
		return g.GetWeekProfileTable(settings, g.WeekProfileTableActive)
	}
	if e.Index == 5 {
		e.ByteArray = true
		return g.GetDayProfileTable(settings, g.DayProfileTableActive)
	}
	if e.Index == 6 {
		if g.isSec(settings) {
			return types.HexToBytes(g.CalendarNamePassive), nil
		}
		return []byte(g.CalendarNamePassive), nil
	}
	if e.Index == 7 {
		e.ByteArray = true
		useOctetString := settings == nil || settings.Standard != enums.StandardSaudiArabia
		return g.GetSeasonProfile(settings, g.SeasonProfilePassive, useOctetString)
	}
	if e.Index == 8 {
		e.ByteArray = true
		return g.GetWeekProfileTable(settings, g.WeekProfileTablePassive)
	}
	if e.Index == 9 {
		e.ByteArray = true
		return g.GetDayProfileTable(settings, g.DayProfileTablePassive)
	}
	if e.Index == 10 {
		return g.Time, nil
	}
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// SetSeasonProfile validates season names, start dates, and week references.
func (g *GXDLMSActivityCalendar) SetSeasonProfile(settings *settings.GXDLMSSettings, value any) ([]GXDLMSSeasonProfile, error) {
	rows, err := cosemArray(value)
	if err != nil {
		return nil, err
	}
	items := make([]GXDLMSSeasonProfile, 0, len(rows))
	for _, row := range rows {
		a, err := cosemStructure(row, 3)
		if err != nil {
			return nil, err
		}
		name, err := cosemBytes(a[0])
		if err != nil {
			return nil, err
		}
		dt, err := calendarDateTime(settings, a[1])
		if err != nil {
			return nil, err
		}
		week, err := cosemBytes(a[2])
		if err != nil {
			return nil, err
		}
		items = append(items, GXDLMSSeasonProfile{Name: name, Start: dt, WeekName: week})
	}
	return items, nil
}

// SetWeekProfileTable validates weekly day-profile references.
func (g *GXDLMSActivityCalendar) SetWeekProfileTable(settings *settings.GXDLMSSettings, value any) ([]GXDLMSWeekProfile, error) {
	return lpwanDecode[[]GXDLMSWeekProfile](value)
}

// SetDayProfileTable validates nested day action structures before returning new records.
func (g *GXDLMSActivityCalendar) SetDayProfileTable(settings *settings.GXDLMSSettings, value any) ([]GXDLMSDayProfile, error) {
	rows, err := cosemArray(value)
	if err != nil {
		return nil, err
	}
	items := make([]GXDLMSDayProfile, 0, len(rows))
	for _, row := range rows {
		a, err := cosemStructure(row, 2)
		if err != nil {
			return nil, err
		}
		id, err := cosemUint(a[0], 8)
		if err != nil {
			return nil, err
		}
		actions, err := cosemArray(a[1])
		if err != nil {
			return nil, err
		}
		day := GXDLMSDayProfile{DayID: uint8(id)}
		for _, action := range actions {
			f, err := cosemStructure(action, 3)
			if err != nil {
				return nil, err
			}
			v, err := internal.Convert(f[0], enums.DataTypeTime)
			if err != nil {
				return nil, err
			}
			tm, ok := v.(types.GXTime)
			if !ok {
				return nil, errLPWANInvalidValue
			}
			ln, err := helpers.ToLogicalName(f[1])
			if err != nil {
				return nil, err
			}
			selector, err := cosemUint(f[2], 16)
			if err != nil {
				return nil, err
			}
			day.DaySchedules = append(day.DaySchedules, GXDLMSDayProfileAction{StartTime: tm, ScriptLogicalName: ln, ScriptSelector: uint16(selector)})
		}
		items = append(items, day)
	}
	return items, nil
}

// SetValue returns the set value of given attribute.
// When raw parameter us not used example register multiplies value by scalar.
//
// Parameters:
//
//	settings: DLMS settings.
//	e: Set parameters.
func (g *GXDLMSActivityCalendar) setValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	var err error
	switch e.Index {
	case 1:
		ln, err := helpers.ToLogicalName(e.Value)
		if err != nil {
			e.Error = enums.ErrorCodeReadWriteDenied
		}
		return g.SetLogicalName(ln)
	case 2:
		if v, ok := e.Value.([]byte); ok {
			if g.isSec(settings) || !types.IsAsciiString(v) {
				g.CalendarNameActive = types.ToHex(v, false)
			} else {
				g.CalendarNameActive = string(v)
			}
		} else {
			g.CalendarNameActive = e.Value.(string)
		}
	case 3:
		g.SeasonProfileActive, err = g.SetSeasonProfile(settings, e.Value)
	case 4:
		g.WeekProfileTableActive, err = g.SetWeekProfileTable(settings, e.Value)
	case 5:
		g.DayProfileTableActive, err = g.SetDayProfileTable(settings, e.Value)
	case 6:
		if v, ok := e.Value.([]byte); ok {
			if g.isSec(settings) || !types.IsAsciiString(v) {
				g.CalendarNamePassive = types.ToHex(v, false)
			} else {
				g.CalendarNamePassive = string(v)
			}
		} else {
			g.CalendarNamePassive = e.Value.(string)
		}
	case 7:
		g.SeasonProfilePassive, err = g.SetSeasonProfile(settings, e.Value)
	case 8:
		g.WeekProfileTablePassive, err = g.SetWeekProfileTable(settings, e.Value)
	case 9:
		g.DayProfileTablePassive, err = g.SetDayProfileTable(settings, e.Value)
	case 10:
		if v, ok := e.Value.([]byte); ok {
			ret, err := internal.ChangeTypeFromByteArray(settings, v, enums.DataTypeDateTime)
			if err != nil {
				return err
			}
			g.Time = ret.(types.GXDateTime)
		} else if v, ok := e.Value.(types.GXDateTime); ok {
			g.Time = v
		}
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
	}
	return err
}

// Invoke returns the invokes method.
//
// Parameters:
//
//	settings: DLMS settings.
//	e: Invoke parameters.
func (g *GXDLMSActivityCalendar) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	if e.Index != 1 {
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, nil
	}
	if _, err := cosemInt(e.Parameters, 64); err != nil {
		e.Error = enums.ErrorCodeUnmatchedType
		return nil, err
	}
	n, _ := cosemInt(e.Parameters, 64)
	if n != 0 {
		e.Error = enums.ErrorCodeUnmatchedType
		return nil, errLPWANInvalidValue
	}
	seasons := append([]GXDLMSSeasonProfile(nil), g.SeasonProfilePassive...)
	for i := range seasons {
		seasons[i].Name = append([]byte(nil), seasons[i].Name...)
		seasons[i].WeekName = append([]byte(nil), seasons[i].WeekName...)
	}
	weeks := append([]GXDLMSWeekProfile(nil), g.WeekProfileTablePassive...)
	for i := range weeks {
		weeks[i].Name = append([]byte(nil), weeks[i].Name...)
	}
	days := append([]GXDLMSDayProfile(nil), g.DayProfileTablePassive...)
	for i := range days {
		days[i].DaySchedules = append([]GXDLMSDayProfileAction(nil), days[i].DaySchedules...)
	}
	g.CalendarNameActive = g.CalendarNamePassive
	g.SeasonProfileActive = seasons
	g.WeekProfileTableActive = weeks
	g.DayProfileTableActive = days
	return nil, nil
}

// LoadSeasonProfile restores season names, start dates, and week references from XML.
func (g *GXDLMSActivityCalendar) LoadSeasonProfile(reader *GXXmlReader, name string) ([]GXDLMSSeasonProfile, error) {
	var err error
	list := []GXDLMSSeasonProfile{}
	if ret, err := reader.IsStartElementNamed(name, true); ret && err == nil {
		for {
			ret, err = reader.IsStartElementNamed("Item", true)
			if err != nil {
				return nil, err
			}
			if !ret {
				break
			}
			it := GXDLMSSeasonProfile{}
			ret, err := reader.ReadElementContentAsString("Name", "")
			if err != nil {
				return nil, err
			}
			it.Name = types.HexToBytes(ret)
			it.Start, err = reader.ReadElementContentAsDateTime("Start", nil)
			if err != nil {
				return nil, err
			}
			ret, err = reader.ReadElementContentAsString("WeekName", "")
			if err != nil {
				return nil, err
			}
			it.WeekName = types.HexToBytes(ret)
			list = append(list, it)
		}
		if err := reader.ReadEndElement(name); err != nil {
			return nil, err
		}
	}
	return list, err
}

// LoadWeekProfileTable restores week names and weekday profile references from XML.
func (g *GXDLMSActivityCalendar) LoadWeekProfileTable(reader *GXXmlReader, name string) ([]GXDLMSWeekProfile, error) {
	var err error
	list := []GXDLMSWeekProfile{}
	if ret, err := reader.IsStartElementNamed(name, true); ret && err == nil {
		for {
			ret, err = reader.IsStartElementNamed("Item", true)
			if err != nil {
				return nil, err
			}
			if !ret {
				break
			}
			it := GXDLMSWeekProfile{}
			ret1, err := reader.ReadElementContentAsString("Name", "")
			if err != nil {
				return nil, err
			}
			it.Name = types.HexToBytes(ret1)
			ret, err := reader.ReadElementContentAsInt("Monday", 0)
			if err != nil {
				return nil, err
			}
			it.Monday = uint8(ret)
			ret, err = reader.ReadElementContentAsInt("Tuesday", 0)
			if err != nil {
				return nil, err
			}
			it.Tuesday = uint8(ret)
			ret, err = reader.ReadElementContentAsInt("Wednesday", 0)
			if err != nil {
				return nil, err
			}
			it.Wednesday = uint8(ret)
			ret, err = reader.ReadElementContentAsInt("Thursday", 0)
			if err != nil {
				return nil, err
			}
			it.Thursday = uint8(ret)
			ret, err = reader.ReadElementContentAsInt("Friday", 0)
			if err != nil {
				return nil, err
			}
			it.Friday = uint8(ret)
			ret, err = reader.ReadElementContentAsInt("Saturday", 0)
			if err != nil {
				return nil, err
			}
			it.Saturday = uint8(ret)
			ret, err = reader.ReadElementContentAsInt("Sunday", 0)
			if err != nil {
				return nil, err
			}
			it.Sunday = uint8(ret)
			list = append(list, it)
		}
		if err := reader.ReadEndElement(name); err != nil {
			return nil, err
		}
	}
	return list, err
}

// LoadDayProfileTable restores populated day actions from XML without losing value records.
func (g *GXDLMSActivityCalendar) LoadDayProfileTable(reader *GXXmlReader, name string) ([]GXDLMSDayProfile, error) {
	list := []GXDLMSDayProfile{}
	if ret, err := reader.IsStartElementNamed(name, true); ret && err == nil {
		for {
			ret, err = reader.IsStartElementNamed("Item", true)
			if err != nil {
				return nil, err
			}
			if !ret {
				break
			}

			it := GXDLMSDayProfile{}
			ret, err := reader.ReadElementContentAsInt("DayId", 0)
			if err != nil {
				return nil, err
			}
			it.DayID = uint8(ret)
			var actions []GXDLMSDayProfileAction
			if ret, err := reader.IsStartElementNamed("Actions", true); ret && err == nil {
				for {
					ret, err = reader.IsStartElementNamed("Action", true)
					if err != nil {
						return nil, err
					}
					if !ret {
						break
					}
					d := GXDLMSDayProfileAction{}
					d.StartTime, err = reader.ReadElementContentAsTime("Start")
					if err != nil {
						return nil, err
					}
					d.ScriptLogicalName, err = reader.ReadElementContentAsString("LN", "")
					if err != nil {
						return nil, err
					}
					ret, err := reader.ReadElementContentAsInt("Selector", 0)
					if err != nil {
						return nil, err
					}
					d.ScriptSelector = uint16(ret)
					actions = append(actions, d)
				}
				if err := reader.ReadEndElement("Actions"); err != nil {
					return nil, err
				}
			}
			it.DaySchedules = actions
			list = append(list, it)
		}
		if err := reader.ReadEndElement(name); err != nil {
			return nil, err
		}
	}
	return list, nil
}

// Load returns the load object content from XML.
//
// Parameters:
//
//	reader: XML reader.
func (g *GXDLMSActivityCalendar) Load(reader *GXXmlReader) error {
	var err error
	g.CalendarNameActive, err = reader.ReadElementContentAsString("CalendarNameActive", "")
	if err != nil {
		return err
	}
	g.SeasonProfileActive, err = g.LoadSeasonProfile(reader, "SeasonProfileActive")
	if err != nil {
		return err
	}
	g.WeekProfileTableActive, err = g.LoadWeekProfileTable(reader, "WeekProfileTableActive")
	if err != nil {
		return err
	}
	g.DayProfileTableActive, err = g.LoadDayProfileTable(reader, "DayProfileTableActive")
	if err != nil {
		return err
	}
	g.CalendarNamePassive, err = reader.ReadElementContentAsString("CalendarNamePassive", "")
	if err != nil {
		return err
	}
	g.SeasonProfilePassive, err = g.LoadSeasonProfile(reader, "SeasonProfilePassive")
	if err != nil {
		return err
	}
	g.WeekProfileTablePassive, err = g.LoadWeekProfileTable(reader, "WeekProfileTablePassive")
	if err != nil {
		return err
	}
	g.DayProfileTablePassive, err = g.LoadDayProfileTable(reader, "DayProfileTablePassive")
	if err != nil {
		return err
	}
	g.Time, err = reader.ReadElementContentAsGXDateTime("Time")
	return err
}

// SaveSeasonProfile writes season names, start dates, and week references to XML.
func (g *GXDLMSActivityCalendar) SaveSeasonProfile(writer *GXXmlWriter, list []GXDLMSSeasonProfile, name string) error {
	var err error
	if list != nil {
		if err := writer.WriteStartElement(name); err != nil {
			return err
		}
		for _, it := range list {
			if err := writer.WriteStartElement("Item"); err != nil {
				return err
			}
			err = writer.WriteElementString("Name", types.ToHex(it.Name, false))
			if err != nil {
				return err
			}
			if err := writer.WriteElementString("Start", it.Start); err != nil {
				return err
			}
			err = writer.WriteElementString("WeekName", types.ToHex(it.WeekName, false))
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

// SaveWeekProfileTable writes week names and weekday profile references to XML.
func (g *GXDLMSActivityCalendar) SaveWeekProfileTable(writer *GXXmlWriter, list []GXDLMSWeekProfile, name string) error {
	var err error
	if list != nil {
		if err := writer.WriteStartElement(name); err != nil {
			return err
		}
		for _, it := range list {
			if err := writer.WriteStartElement("Item"); err != nil {
				return err
			}
			err = writer.WriteElementString("Name", types.ToHex(it.Name, false))
			if err != nil {
				return err
			}
			err = writer.WriteElementString("Monday", it.Monday)
			if err != nil {
				return err
			}
			err = writer.WriteElementString("Tuesday", it.Tuesday)
			if err != nil {
				return err
			}
			err = writer.WriteElementString("Wednesday", it.Wednesday)
			if err != nil {
				return err
			}
			err = writer.WriteElementString("Thursday", it.Thursday)
			if err != nil {
				return err
			}
			err = writer.WriteElementString("Friday", it.Friday)
			if err != nil {
				return err
			}
			err = writer.WriteElementString("Saturday", it.Saturday)
			if err != nil {
				return err
			}
			err = writer.WriteElementString("Sunday", it.Sunday)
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

// SaveDayProfileTable writes nested day actions and script references to XML.
func (g *GXDLMSActivityCalendar) SaveDayProfileTable(writer *GXXmlWriter, list []GXDLMSDayProfile, name string) error {
	var err error
	if list != nil {
		if err := writer.WriteStartElement(name); err != nil {
			return err
		}
		for _, it := range list {
			if err := writer.WriteStartElement("Item"); err != nil {
				return err
			}
			err = writer.WriteElementString("DayId", it.DayID)
			if err != nil {
				return err
			}
			if err := writer.WriteStartElement("Actions"); err != nil {
				return err
			}
			for _, d := range it.DaySchedules {
				if err := writer.WriteStartElement("Action"); err != nil {
					return err
				}
				if err := writer.WriteElementString("Start", d.StartTime); err != nil {
					return err
				}
				if err := writer.WriteElementString("LN", d.ScriptLogicalName); err != nil {
					return err
				}
				if err := writer.WriteElementString("Selector", d.ScriptSelector); err != nil {
					return err
				}
				if err := writer.WriteEndElement(); err != nil {
					return err
				}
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

// Save returns the save object content to XML.
//
// Parameters:
//
//	writer: XML writer.
func (g *GXDLMSActivityCalendar) Save(writer *GXXmlWriter) error {
	err := writer.WriteElementString("CalendarNameActive", g.CalendarNameActive)
	if err != nil {
		return err
	}
	if err := g.SaveSeasonProfile(writer, g.SeasonProfileActive, "SeasonProfileActive"); err != nil {
		return err
	}
	if err := g.SaveWeekProfileTable(writer, g.WeekProfileTableActive, "WeekProfileTableActive"); err != nil {
		return err
	}
	if err := g.SaveDayProfileTable(writer, g.DayProfileTableActive, "DayProfileTableActive"); err != nil {
		return err
	}
	err = writer.WriteElementString("CalendarNamePassive", g.CalendarNamePassive)
	if err != nil {
		return err
	}
	if err := g.SaveSeasonProfile(writer, g.SeasonProfilePassive, "SeasonProfilePassive"); err != nil {
		return err
	}
	if err := g.SaveWeekProfileTable(writer, g.WeekProfileTablePassive, "WeekProfileTablePassive"); err != nil {
		return err
	}
	if err := g.SaveDayProfileTable(writer, g.DayProfileTablePassive, "DayProfileTablePassive"); err != nil {
		return err
	}
	err = writer.WriteElementString("Time", g.Time)
	if err != nil {
		return err
	}
	return err
}

// PostLoad returns the handle actions after Load.
//
// Parameters:
//
//	reader: XML reader.
func (g *GXDLMSActivityCalendar) PostLoad(reader *GXXmlReader) error {
	return nil
}

// GetValues returns an array containing the object's current attribute values.
func (g *GXDLMSActivityCalendar) GetValues() []any {
	return []any{g.LogicalName(), g.CalendarNameActive, g.SeasonProfileActive, g.WeekProfileTableActive, g.DayProfileTableActive, g.CalendarNamePassive, g.SeasonProfilePassive, g.WeekProfileTablePassive, g.DayProfileTablePassive, g.Time}
}

// ActivatePassiveCalendar returns the this method copies all passive parameter to the active parameter.
//
// Parameters:
//
//	client: DLMS client.
//
// Returns:
//
//	Action bytes.
func (g *GXDLMSActivityCalendar) ActivatePassiveCalendar(client IGXDLMSClient) ([][]byte, error) {
	return client.Method(g, 1, int8(0), enums.DataTypeInt8)
}

// GetUIDataType returns the UI data type of selected index.
//
// Parameters:
//
//	index: Attribute index of the object.
//
// Returns:
//
//	UI data type of the object.
func (g *GXDLMSActivityCalendar) GetUIDataType(index int) enums.DataType {
	if index == 2 || index == 6 {
		return enums.DataTypeString
	}
	if index == 10 {
		return enums.DataTypeDateTime
	}
	return g.Base().GetUIDataType(index)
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
func (g *GXDLMSActivityCalendar) GetDataType(index int) (enums.DataType, error) {
	var ret enums.DataType
	switch index {
	case 1:
		ret = enums.DataTypeOctetString
	case 2:
		ret = enums.DataTypeOctetString
	case 3:
		ret = enums.DataTypeArray
	case 4:
		ret = enums.DataTypeArray
	case 5:
		ret = enums.DataTypeArray
	case 6:
		ret = enums.DataTypeOctetString
	case 7:
		ret = enums.DataTypeArray
	case 8:
		ret = enums.DataTypeArray
	case 9:
		ret = enums.DataTypeArray
	case 10:
		if g.isSec(nil) {
			ret = enums.DataTypeDateTime
		} else {
			ret = enums.DataTypeOctetString
		}
	default:
		return enums.DataTypeNone, dlmserrors.ErrInvalidAttributeIndex
	}
	return ret, nil
}

// NewGXDLMSActivityCalendar creates a new activity calendar object instance.
//
// `ln` is the Logical Name and `sn` is the Short Name of the object.
// The function validates `ln` before creating the object and
// an error is returned if the logical name is invalid per COSEM rules.
func NewGXDLMSActivityCalendar(ln string, sn int16) (*GXDLMSActivityCalendar, error) {
	err := ValidateLogicalName(ln)
	if err != nil {
		return nil, err
	}
	return &GXDLMSActivityCalendar{
		GXDLMSObject: GXDLMSObject{
			objectType:  enums.ObjectTypeActivityCalendar,
			logicalName: ln,
			ShortName:   sn,
		},
	}, nil
}

// calendarDateTime converts decoded date values without discarding session UTC rules.
func calendarDateTime(s *settings.GXDLMSSettings, value any) (types.GXDateTime, error) {
	if b, ok := value.([]byte); ok {
		v, err := internal.ChangeTypeFromByteArray(s, b, enums.DataTypeDateTime)
		if err != nil {
			return types.GXDateTime{}, err
		}
		value = v
	}
	dt, err := lpwanDecode[*types.GXDateTime](value)
	if err != nil {
		return types.GXDateTime{}, err
	}
	return *dt, nil
}

// SetValue validates complete calendar attributes before replacing active or passive state.
func (g *GXDLMSActivityCalendar) SetValue(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) (retErr error) {
	defer func() {
		if retErr != nil && e.Error == 0 {
			e.Error = enums.ErrorCodeUnmatchedType
		}
	}()
	if e.Index == 1 {
		return cosemSetLogicalName(&g.GXDLMSObject, e)
	}
	if e.Index == 10 {
		dt, err := calendarDateTime(s, e.Value)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.Time = dt
		return nil
	}
	if e.Index == 2 || e.Index == 6 {
		switch e.Value.(type) {
		case string, []byte:
		default:
			e.Error = enums.ErrorCodeUnmatchedType
			return errLPWANInvalidValue
		}
	}
	if e.Index < 2 || e.Index > 10 {
		e.Error = enums.ErrorCodeReadWriteDenied
		return dlmserrors.ErrInvalidAttributeIndex
	}
	next := *g
	err := next.setValue(s, e)
	if err != nil {
		e.Error = enums.ErrorCodeUnmatchedType
		return err
	}
	*g = next
	return nil
}

// GetMaxSupportedVersion returns the highest implemented interface version.
func (g *GXDLMSActivityCalendar) GetMaxSupportedVersion() int { return 0 }
