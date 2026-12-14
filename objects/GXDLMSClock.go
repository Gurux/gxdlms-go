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
	"time"

	"github.com/Gurux/gxdlms-go/dlmserrors"
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
)

// GXDLMSClock models the device date-time, timezone, and adjustment methods.
type GXDLMSClock struct {
	GXDLMSObject
	// Time of COSEM Clock object.
	Time types.GXDateTime

	// TimeZone of COSEM Clock object.
	TimeZone int16

	// Status of COSEM Clock object.
	Status enums.ClockStatus

	// Begin stores the begin protocol value.
	Begin types.GXDateTime

	// End stores the end protocol value.
	End types.GXDateTime

	// Deviation stores the deviation protocol value.
	Deviation int8

	// Enabled is summer time enabled.
	Enabled bool

	// ClockBase clock base of COSEM Clock object.
	ClockBase enums.ClockBase
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSClock) Base() *GXDLMSObject {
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
func (g *GXDLMSClock) GetAttributeIndexToRead(all bool) []int {
	var attributes []int
	// LN is static and read only once.
	if all || g.LogicalName() == "" {
		attributes = append(attributes, 1)
	}
	// Time
	if all || g.CanRead(2) {
		attributes = append(attributes, 2)
	}
	// TimeZone
	if all || !g.CanRead(3) {
		attributes = append(attributes, 3)
	}
	// Status
	if all || g.CanRead(4) {
		attributes = append(attributes, 4)
	}
	// Begin
	if all || !g.CanRead(5) {
		attributes = append(attributes, 5)
	}
	// End
	if all || !g.CanRead(6) {
		attributes = append(attributes, 6)
	}
	// Deviation
	if all || !g.CanRead(7) {
		attributes = append(attributes, 7)
	}
	// Enabled
	if all || !g.CanRead(8) {
		attributes = append(attributes, 8)
	}
	// ClockBase
	if all || !g.CanRead(9) {
		attributes = append(attributes, 9)
	}
	return attributes
}

// GetNames returns the names of attribute indexes.
func (g *GXDLMSClock) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "AuditClockAttributeLogicalName", "AuditClockAttributeTime", "AuditClockAttributeTimeZone", "AuditClockAttributeStatus", "AuditClockAttributeBegin", "AuditClockAttributeEnd", "AuditClockAttributeDeviation", "AuditClockAttributeEnabled", "AuditClockAttributeClockBase")
}

// GetMethodNames returns the names of method indexes.
func (g *GXDLMSClock) GetMethodNames() []string {
	return cosemNames(&g.GXDLMSObject, "AuditClockMethodAdjusttoquarter", "AuditClockMethodAdjusttomeasuringperiod", "AuditClockMethodAdjusttominute", "AuditClockMethodAdjusttopresettime", "AuditClockMethodPresetadjustingtime", "AuditClockMethodShifttime")
}

// GetAttributeCount returns the amount of attributes.
//
// Returns:
//
//	Count of attributes.
func (g *GXDLMSClock) GetAttributeCount() int {
	return 9
}

// GetMethodCount returns the amount of methods.
func (g *GXDLMSClock) GetMethodCount() int {
	return 6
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
func (g *GXDLMSClock) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	var ret any
	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		ret = g.Time
	case 3:
		ret = g.TimeZone
	case 4:
		ret = uint8(g.Status)
	case 5:
		ret = g.Begin
	case 6:
		ret = g.End
	case 7:
		ret = g.Deviation
	case 8:
		ret = g.Enabled
	case 9:
		ret = uint8(g.ClockBase)
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
	}
	return ret, nil
}

// SetValue returns the set value of given attribute.
// When raw parameter us not used example register multiplies value by scalar.
//
// Parameters:
//
//	settings: DLMS settings.
//	e: Set parameters.
func (g *GXDLMSClock) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (retErr error) {
	defer func() {
		if retErr != nil && e.Error == 0 {
			e.Error = enums.ErrorCodeUnmatchedType
		}
	}()
	if e.Index == 1 {
		return cosemSetLogicalName(&g.GXDLMSObject, e)
	}
	var err error
	switch e.Index {
	case 2, 5, 6:
		var dt *types.GXDateTime
		if e.Value == nil {
			dt = &types.GXDateTime{}
		} else {
			value := e.Value
			if b, ok := value.([]byte); ok {
				value, err = internal.ChangeTypeFromByteArray(settings, b, enums.DataTypeDateTime)
			}
			if err == nil {
				dt, err = lpwanDecode[*types.GXDateTime](value)
			}
		}
		if err == nil {
			switch e.Index {
			case 2:
				g.Time = *dt
			case 5:
				g.Begin = *dt
			case 6:
				g.End = *dt
			}
		}
	case 3:
		var n int64
		n, err = cosemInt(e.Value, 16)
		if err == nil {
			g.TimeZone = int16(n)
		}
	case 4, 9:
		var n uint64
		n, err = cosemUint(e.Value, 8)
		if err == nil {
			if e.Index == 4 {
				g.Status = enums.ClockStatus(n)
			} else {
				g.ClockBase = enums.ClockBase(n)
			}
		}
	case 7:
		var n int64
		n, err = cosemInt(e.Value, 8)
		if err == nil {
			g.Deviation = int8(n)
		}
	case 8:
		var b bool
		b, err = lpwanDecode[bool](e.Value)
		if err == nil {
			g.Enabled = b
			if settings != nil && settings.IsServer() {
				if b {
					g.Status |= enums.ClockStatusDaylightSavingActive
				} else {
					g.Status &^= enums.ClockStatusDaylightSavingActive
				}
			}
		}
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return dlmserrors.ErrInvalidAttributeIndex
	}
	if err != nil {
		e.Error = enums.ErrorCodeUnmatchedType
	}
	return err
}

// Load returns the load object content from XML.
//
// Parameters:
//
//	reader: XML reader.
func (g *GXDLMSClock) Load(reader *GXXmlReader) error {
	var err error
	var val int
	g.Time, err = reader.ReadElementContentAsGXDateTime("Time")
	if err != nil {
		return err
	}
	val, err = reader.ReadElementContentAsInt("TimeZone", 0)
	if err != nil {
		return err
	}
	g.TimeZone = int16(val)
	val, err = reader.ReadElementContentAsInt("Status", 0)
	if err != nil {
		return err
	}
	g.Status = enums.ClockStatus(val)
	g.Begin, err = reader.ReadElementContentAsGXDateTime("Begin")
	if err != nil {
		return err
	}
	g.End, err = reader.ReadElementContentAsGXDateTime("End")
	if err != nil {
		return err
	}
	val, err = reader.ReadElementContentAsInt("Deviation", 0)
	if err != nil {
		return err
	}
	g.Deviation = int8(val)
	g.Enabled, err = reader.ReadElementContentAsBool("Enabled", false)
	if err != nil {
		return err
	}
	val, err = reader.ReadElementContentAsInt("ClockBase", 0)
	if err != nil {
		return err
	}
	g.ClockBase = enums.ClockBase(val)
	return err
}

// Save returns the save object content to XML.
//
// Parameters:
//
//	writer: XML writer.
func (g *GXDLMSClock) Save(writer *GXXmlWriter) error {
	err := writer.WriteElementStringGXDateTime("Time", &g.Time)
	if err != nil {
		return err
	}
	err = writer.WriteElementStringInt("TimeZone", int(g.TimeZone))
	if err != nil {
		return err
	}
	err = writer.WriteElementStringInt("Status", int(g.Status))
	if err != nil {
		return err
	}
	err = writer.WriteElementStringGXDateTime("Begin", &g.Begin)
	if err != nil {
		return err
	}
	err = writer.WriteElementStringGXDateTime("End", &g.End)
	if err != nil {
		return err
	}
	err = writer.WriteElementStringInt("Deviation", int(g.Deviation))
	if err != nil {
		return err
	}
	err = writer.WriteElementStringBool("Enabled", g.Enabled)
	if err != nil {
		return err
	}
	return writer.WriteElementStringInt("ClockBase", int(g.ClockBase))
}

// Invoke executes supported server actions.
func (g *GXDLMSClock) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	tm := g.Time.Value
	switch e.Index {
	case 1:
		minutes := tm.Minute()
		rounded := 0
		switch {
		case minutes < 8:
			rounded = 0
		case minutes < 23:
			rounded = 15
		case minutes < 38:
			rounded = 30
		case minutes < 53:
			rounded = 45
		default:
			tm = tm.Add(time.Hour)
		}
		tm = tm.Add(time.Duration(rounded-tm.Minute()) * time.Minute)
		tm = tm.Add(-time.Duration(tm.Second())*time.Second - time.Duration(tm.Nanosecond()))
	case 3:
		if tm.Second() > 30 {
			tm = tm.Add(time.Minute)
		}
		tm = tm.Add(-time.Duration(tm.Second())*time.Second - time.Duration(tm.Nanosecond()))
	case 5:
		a, err := cosemStructure(e.Parameters, 3)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return nil, err
		}
		var dates [3]*types.GXDateTime
		for i, v := range a {
			if b, ok := v.([]byte); ok {
				v, err = internal.ChangeTypeFromByteArray(settings, b, enums.DataTypeDateTime)
				if err != nil {
					return nil, err
				}
			}
			dates[i], err = lpwanDecode[*types.GXDateTime](v)
			if err != nil {
				e.Error = enums.ErrorCodeUnmatchedType
				return nil, err
			}
		}
		tm = dates[0].Value
	case 6:
		n, err := cosemInt(e.Parameters, 32)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return nil, err
		}
		tm = tm.Add(time.Duration(n) * time.Second)
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, nil
	}
	g.Time.Value = tm
	return nil, nil
}

// PostLoad resolves loaded object references.
func (g *GXDLMSClock) PostLoad(reader *GXXmlReader) error {
	return nil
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
func (g *GXDLMSClock) GetUIDataType(index int) enums.DataType {
	if index == 2 || index == 5 || index == 6 {
		return enums.DataTypeDateTime
	}
	return enums.DataTypeNone
}

// GetValues returns an array containing the object's current attribute values.
func (g *GXDLMSClock) GetValues() []any {
	return []any{g.LogicalName(), g.Time, g.TimeZone, g.Status, g.Begin, g.End, g.Deviation, g.Enabled, g.ClockBase}
}

// AdjustToQuarter returns the sets the meter's time to the nearest (+/-) quarter of an hour value (*:00, *:15, *:30, *:45).
func (g *GXDLMSClock) AdjustToQuarter(client IGXDLMSClient) ([][]byte, error) {
	return client.Method(g, 1, int8(0), enums.DataTypeInt8)
}

// AdjustToMeasuringPeriod returns the sets the meter's time to the nearest (+/-) starting point of a measuring period.
func (g *GXDLMSClock) AdjustToMeasuringPeriod(client IGXDLMSClient) ([][]byte, error) {
	return client.Method(g, 2, int8(0), enums.DataTypeInt8)
}

// AdjustToMinute returns the sets the meter's time to the nearest minute.
// If second_counter lower 30 s, so second_counter is set to 0.
// If second_counter higher 30 s, so second_counter is set to 0, and
// minute_counter and all depending clock values are incremented if necessary.
func (g *GXDLMSClock) AdjustToMinute(client IGXDLMSClient) ([][]byte, error) {
	return client.Method(g, 3, int8(0), enums.DataTypeInt8)
}

// AdjustToPresetTime returns the this Method is used in conjunction with the preset_adjusting_time
// Method. If the meter's time lies between validity_interval_start and
// validity_interval_end, then time is set to preset_time.
func (g *GXDLMSClock) AdjustToPresetTime(client IGXDLMSClient) ([][]byte, error) {
	return client.Method(g, 4, int8(0), enums.DataTypeInt8)
}

// PresetAdjustingTime returns the presets the time to a new value (preset_time) and defines a validity_interval within which the new time can be activated.
func (g *GXDLMSClock) PresetAdjustingTime(client IGXDLMSClient, presetTime *time.Time, validityIntervalStart *time.Time, validityIntervalEnd *time.Time) ([][]byte, error) {
	var err error
	var buff types.GXByteBuffer
	err = buff.Add(uint8(enums.DataTypeStructure))
	if err != nil {
		return nil, err
	}
	err = buff.Add(uint8(3))
	if err != nil {
		return nil, err
	}
	err = internal.SetData(client.Settings(), &buff, enums.DataTypeOctetString, types.NewGXDateTimeFromTime(*presetTime))
	if err != nil {
		return nil, err
	}
	err = internal.SetData(client.Settings(), &buff, enums.DataTypeOctetString, types.NewGXDateTimeFromTime(*validityIntervalStart))
	if err != nil {
		return nil, err
	}
	err = internal.SetData(client.Settings(), &buff, enums.DataTypeOctetString, types.NewGXDateTimeFromTime(*validityIntervalEnd))
	if err != nil {
		return nil, err
	}
	return client.Method(g, 5, buff.Array(), enums.DataTypeArray)
}

// ShiftTime returns the shifts the time by n (-900 &lt;= n &lt;= 900) s.
func (g *GXDLMSClock) ShiftTime(client IGXDLMSClient, time int) ([][]byte, error) {
	if time < -900 || time > 900 {
		return nil, errors.New("invalid shift time")
	}
	return client.Method(g, 6, int16(time), enums.DataTypeInt16)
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
func (g *GXDLMSClock) GetDataType(index int) (enums.DataType, error) {
	if index == 1 {
		return enums.DataTypeOctetString, nil
	}
	if index == 2 {
		return enums.DataTypeOctetString, nil
	}
	if index == 3 {
		return enums.DataTypeInt16, nil
	}
	if index == 4 {
		return enums.DataTypeUint8, nil
	}
	if index == 5 {
		return enums.DataTypeOctetString, nil
	}
	if index == 6 {
		return enums.DataTypeOctetString, nil
	}
	if index == 7 {
		return enums.DataTypeInt8, nil
	}
	if index == 8 {
		return enums.DataTypeBoolean, nil
	}
	if index == 9 {
		return enums.DataTypeEnum, nil
	}
	return enums.DataTypeNone, dlmserrors.ErrInvalidAttributeIndex
}

// NewGXDLMSClock creates a new clock object instance.
//
// The function validates `ln` before creating the object.
// `ln` is the Logical Name and `sn` is the Short Name of the object.
func NewGXDLMSClock(ln string, sn int16) (*GXDLMSClock, error) {
	err := ValidateLogicalName(ln)
	if err != nil {
		return nil, err
	}
	return &GXDLMSClock{
		GXDLMSObject: GXDLMSObject{
			objectType:  enums.ObjectTypeClock,
			logicalName: ln,
			ShortName:   sn,
		},
	}, nil
}

// GetMaxSupportedVersion returns the highest implemented interface version.
func (g *GXDLMSClock) GetMaxSupportedVersion() int { return 0 }
