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
	"fmt"
	"time"

	"github.com/Gurux/gxdlms-go/dlmserrors"
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
)

// GXDLMSInterval defines one packed tariff interval.
type GXDLMSInterval struct {
	// StartHour is the hour at which the interval starts (0 through 23).
	StartHour uint8
	// IntervalTariff selects tariff band zero through three.
	IntervalTariff uint8
	// UseInterval enables the interval.
	UseInterval bool
}

// GXBandDescriptor defines a season and its five intervals per day category.
// Fixed arrays keep the zero value usable and preserve the normative count.
type GXBandDescriptor struct {
	// DayOfMonth is the activation day.
	DayOfMonth uint8
	// Month is the activation month.
	Month uint8
	// WorkingDayIntervals applies to working days.
	WorkingDayIntervals [5]GXDLMSInterval
	// SaturdayIntervals applies to Saturdays.
	SaturdayIntervals [5]GXDLMSInterval
	// HolidayIntervals applies to holidays.
	HolidayIntervals [5]GXDLMSInterval
}

// GXTariffPlan contains the Italian tariff program's seasonal schedules.
type GXTariffPlan struct {
	// DefaultTariffBand is used outside enabled intervals.
	DefaultTariffBand uint8
	// WinterSeason configures winter activation and daily intervals.
	WinterSeason GXBandDescriptor
	// SummerSeason configures summer activation and daily intervals.
	SummerSeason GXBandDescriptor
	// WeeklyActivation is the 16-bit recurring holiday mask as a bit string.
	WeeklyActivation string
	// SpecialDays identifies special day entries.
	SpecialDays []uint16
}

// GXDLMSTariffPlan represents the Italian extension class 8192.
type GXDLMSTariffPlan struct {
	GXDLMSObject
	// CalendarName names the tariff program.
	CalendarName string
	// Enabled determines whether the tariff plan is active.
	Enabled bool
	// Plan contains the seasonal tariff-switching program.
	Plan GXTariffPlan
	// ActivationTime is nil when no activation date and time is configured.
	ActivationTime *types.GXDateTime
}

// NewGXDLMSTariffPlan validates ln and creates an empty, disabled tariff plan.
func NewGXDLMSTariffPlan(ln string, sn int16) (*GXDLMSTariffPlan, error) {
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSTariffPlan{
		GXDLMSObject: GXDLMSObject{objectType: enums.ObjectTypeTariffPlan, logicalName: ln, ShortName: sn},
		Plan:         GXTariffPlan{WeeklyActivation: "0000000000000000"},
	}, nil
}

// Base returns the common object metadata.
func (g *GXDLMSTariffPlan) Base() *GXDLMSObject { return &g.GXDLMSObject }

// GetValues returns tariff attributes in protocol order.
func (g *GXDLMSTariffPlan) GetValues() []any {
	return []any{g.LogicalName(), g.CalendarName, g.Enabled, g.Plan, g.ActivationTime}
}

// GetAttributeCount returns the five tariff attributes.
func (g *GXDLMSTariffPlan) GetAttributeCount() int { return 5 }

// GetMethodCount returns zero; tariff plans have no actions.
func (g *GXDLMSTariffPlan) GetMethodCount() int { return 0 }

// GetMaxSupportedVersion returns the implemented class version.
func (g *GXDLMSTariffPlan) GetMaxSupportedVersion() int { return 0 }

// GetAttributeIndexToRead selects readable attributes or every attribute.
func (g *GXDLMSTariffPlan) GetAttributeIndexToRead(all bool) []int { return cosemReadIndices(g, all) }

// GetNames returns localized tariff attribute labels.
func (g *GXDLMSTariffPlan) GetNames() []string {
	return cosemNames(g.Base(), "LogicalNameTxt", "CosemCalendarName", "CosemEnabled", "CosemPlan", "CosemActivationTime")
}

// GetMethodNames returns an empty list because this class has no actions.
func (g *GXDLMSTariffPlan) GetMethodNames() []string { return []string{} }

// GetDataType returns the protocol data type or ErrInvalidAttributeIndex.
func (g *GXDLMSTariffPlan) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1, 2:
		return enums.DataTypeOctetString, nil
	case 3:
		return enums.DataTypeBoolean, nil
	case 4, 5:
		return enums.DataTypeStructure, nil
	}
	return enums.DataTypeNone, dlmserrors.ErrInvalidAttributeIndex
}

func tariffIntervalValues(intervals [5]GXDLMSInterval) (types.GXArray, error) {
	ret := make(types.GXArray, 0, 5)
	for _, v := range intervals {
		if v.StartHour > 23 || v.IntervalTariff > 3 {
			return nil, fmt.Errorf("invalid tariff interval: hour %d band %d", v.StartHour, v.IntervalTariff)
		}
		packed := v.StartHour | v.IntervalTariff<<5
		if v.UseInterval {
			packed |= 0x80
		}
		ret = append(ret, packed)
	}
	return ret, nil
}
func tariffSeasonValue(season GXBandDescriptor) (types.GXStructure, error) {
	working, err := tariffIntervalValues(season.WorkingDayIntervals)
	if err != nil {
		return nil, err
	}
	saturday, err := tariffIntervalValues(season.SaturdayIntervals)
	if err != nil {
		return nil, err
	}
	holiday, err := tariffIntervalValues(season.HolidayIntervals)
	if err != nil {
		return nil, err
	}
	return types.GXStructure{season.DayOfMonth, season.Month, working, saturday, holiday}, nil
}
func tariffPlanValue(plan GXTariffPlan) (types.GXStructure, error) {
	winter, err := tariffSeasonValue(plan.WinterSeason)
	if err != nil {
		return nil, err
	}
	summer, err := tariffSeasonValue(plan.SummerSeason)
	if err != nil {
		return nil, err
	}
	bits, err := types.NewGXBitStringFromString(plan.WeeklyActivation)
	if err != nil {
		return nil, err
	}
	days := make(types.GXArray, 0, len(plan.SpecialDays))
	for _, d := range plan.SpecialDays {
		days = append(days, d)
	}
	return types.GXStructure{plan.DefaultTariffBand, types.GXArray{winter, summer}, *bits, days}, nil
}

// GetValue returns scalar attributes or complete encoded tariff structures.
func (g *GXDLMSTariffPlan) GetValue(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		ascii := []byte{}
		for _, c := range g.CalendarName {
			if c > 127 {
				ascii = append(ascii, '?')
			} else {
				ascii = append(ascii, byte(c))
			}
		}
		return ascii, nil
	case 3:
		return g.Enabled, nil
	case 4:
		v, err := tariffPlanValue(g.Plan)
		if err != nil {
			return nil, err
		}
		e.ByteArray = true
		return cosemEncode(s, enums.DataTypeStructure, v)
	case 5:
		dt := g.ActivationTime
		if dt == nil {
			dt = &types.GXDateTime{}
		}
		tm := types.NewGXTimeFromDateTime(dt)
		date := types.NewGXDateFromDateTime(dt)
		rawTime, err := cosemDateOctets(s, *tm)
		if err != nil {
			return nil, err
		}
		rawDate, err := cosemDateOctets(s, *date)
		if err != nil {
			return nil, err
		}
		e.ByteArray = true
		return cosemEncode(s, enums.DataTypeStructure, types.GXStructure{rawTime, rawDate})
	}
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

func tariffDecodeIntervals(value any) ([5]GXDLMSInterval, error) {
	var ret [5]GXDLMSInterval
	rows, err := cosemStructure(value, 5)
	if err != nil {
		return ret, err
	}
	for i, v := range rows {
		n, err := cosemUint(v, 8)
		if err != nil {
			return ret, err
		}
		hour := uint8(n) & 31
		if hour > 23 {
			return ret, fmt.Errorf("invalid tariff interval hour: %d", hour)
		}
		ret[i] = GXDLMSInterval{StartHour: hour, IntervalTariff: uint8(n>>5) & 3, UseInterval: n&128 != 0}
	}
	return ret, nil
}
func tariffDecodeSeason(value any) (GXBandDescriptor, error) {
	var ret GXBandDescriptor
	f, err := cosemStructure(value, 5)
	if err != nil {
		return ret, err
	}
	d, err := cosemUint(f[0], 8)
	if err != nil {
		return ret, err
	}
	m, err := cosemUint(f[1], 8)
	if err != nil {
		return ret, err
	}
	ret.DayOfMonth = uint8(d)
	ret.Month = uint8(m)
	ret.WorkingDayIntervals, err = tariffDecodeIntervals(f[2])
	if err != nil {
		return ret, err
	}
	ret.SaturdayIntervals, err = tariffDecodeIntervals(f[3])
	if err != nil {
		return ret, err
	}
	ret.HolidayIntervals, err = tariffDecodeIntervals(f[4])
	return ret, err
}
func tariffDecodePlan(value any) (GXTariffPlan, error) {
	var ret GXTariffPlan
	f, err := cosemStructure(value, 4)
	if err != nil {
		return ret, err
	}
	band, err := cosemUint(f[0], 8)
	if err != nil {
		return ret, err
	}
	ret.DefaultTariffBand = uint8(band)
	seasons, err := cosemStructure(f[1], 2)
	if err != nil {
		return ret, err
	}
	ret.WinterSeason, err = tariffDecodeSeason(seasons[0])
	if err != nil {
		return ret, err
	}
	ret.SummerSeason, err = tariffDecodeSeason(seasons[1])
	if err != nil {
		return ret, err
	}
	switch v := f[2].(type) {
	case string:
		if _, err := types.NewGXBitStringFromString(v); err != nil {
			return ret, err
		}
		ret.WeeklyActivation = v
	case types.GXBitString:
		ret.WeeklyActivation = v.String()
	case *types.GXBitString:
		if v != nil {
			ret.WeeklyActivation = v.String()
		}
	default:
		return ret, fmt.Errorf("invalid weekly activation type: %T", f[2])
	}
	days, err := cosemArray(f[3])
	if err != nil {
		return ret, err
	}
	ret.SpecialDays = make([]uint16, 0, len(days))
	for _, day := range days {
		n, err := cosemUint(day, 16)
		if err != nil {
			return ret, err
		}
		ret.SpecialDays = append(ret.SpecialDays, uint16(n))
	}
	return ret, nil
}

// SetValue validates full seasonal structures before replacing the plan.
func (g *GXDLMSTariffPlan) SetValue(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	var err error
	switch e.Index {
	case 1:
		return cosemSetLogicalName(g.Base(), e)
	case 2:
		switch v := e.Value.(type) {
		case nil:
			g.CalendarName = ""
		case string:
			g.CalendarName = v
		case []byte:
			ascii := true
			for _, c := range v {
				if c < 32 || c > 126 {
					ascii = false
					break
				}
			}
			if ascii {
				g.CalendarName = string(v)
			} else {
				g.CalendarName = types.ToHex(v, true)
			}
		default:
			err = fmt.Errorf("invalid calendar name type: %T", e.Value)
		}
	case 3:
		var v bool
		var ok bool
		v, ok = e.Value.(bool)
		if !ok {
			err = fmt.Errorf("invalid enabled type: %T", e.Value)
		} else {
			g.Enabled = v
		}
	case 4:
		var v GXTariffPlan
		v, err = tariffDecodePlan(e.Value)
		if err == nil {
			g.Plan = v
		}
	case 5:
		var v *types.GXDateTime
		v, err = tariffActivation(s, e.Value)
		if err == nil {
			g.ActivationTime = v
		}
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil
	}
	if err != nil {
		e.Error = enums.ErrorCodeUnmatchedType
	}
	return err
}
func tariffActivation(s *settings.GXDLMSSettings, value any) (*types.GXDateTime, error) {
	if value == nil {
		return nil, nil
	}
	if text, ok := value.(string); ok {
		v, err := internal.Convert(text, enums.DataTypeDateTime)
		if err != nil {
			return nil, err
		}
		dt := v.(types.GXDateTime)
		return &dt, nil
	}
	f, err := cosemStructure(value, 2)
	if err != nil {
		return nil, err
	}
	rawTime, err := cosemBytes(f[0])
	if err != nil {
		return nil, err
	}
	rawDate, err := cosemBytes(f[1])
	if err != nil {
		return nil, err
	}
	if len(rawTime) != 4 || len(rawDate) != 5 {
		return nil, fmt.Errorf("invalid tariff activation lengths: %d/%d", len(rawTime), len(rawDate))
	}
	tv, err := internal.ChangeTypeFromByteArray(s, rawTime, enums.DataTypeTime)
	if err != nil {
		return nil, err
	}
	dv, err := internal.ChangeTypeFromByteArray(s, rawDate, enums.DataTypeDate)
	if err != nil {
		return nil, err
	}
	tm := tv.(types.GXTime)
	date := dv.(types.GXDate)
	dt := date.GXDateTime
	dt.Value = time.Date(date.Value.Year(), date.Value.Month(), date.Value.Day(), tm.Value.Hour(), tm.Value.Minute(), tm.Value.Second(), tm.Value.Nanosecond(), date.Value.Location())
	dateMask := enums.DateTimeSkipsYear | enums.DateTimeSkipsMonth | enums.DateTimeSkipsDay | enums.DateTimeSkipsDayOfWeek
	timeMask := enums.DateTimeSkipsHour | enums.DateTimeSkipsMinute | enums.DateTimeSkipsSecond | enums.DateTimeSkipsMs
	dt.Skip = (date.Skip & dateMask) | (tm.Skip & timeMask) | enums.DateTimeSkipsDeviation
	return &dt, nil
}

// Invoke rejects method calls because tariff plans have no actions.
func (g *GXDLMSTariffPlan) Invoke(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// Save writes reference fields plus an optional typed Plan extension so the
// seasonal program survives Go XML round trips. Older reference XML omits Plan.
func (g *GXDLMSTariffPlan) Save(w *GXXmlWriter) error {
	if err := w.WriteElementString("Name", g.CalendarName); err != nil {
		return err
	}
	n := 0
	if g.Enabled {
		n = 1
	}
	if err := w.WriteElementStringInt("Enabled", n); err != nil {
		return err
	}
	v, err := tariffPlanValue(g.Plan)
	if err != nil {
		return err
	}
	if err := w.WriteElementObject("Plan", v, enums.DataTypeStructure, enums.DataTypeNone); err != nil {
		return err
	}
	if g.ActivationTime == nil {
		if err := w.WriteElementString("ActivationTime", ""); err != nil {
			return err
		}
	} else if err := w.WriteElementString("ActivationTime", *g.ActivationTime); err != nil {
		return err
	}
	return nil
}

// Load reads reference XML and the optional seasonal Plan extension.
func (g *GXDLMSTariffPlan) Load(r *GXXmlReader) error {
	name, err := r.ReadElementContentAsString("Name", "")
	if err != nil {
		return err
	}
	enabled, err := r.ReadElementContentAsString("Enabled", "0")
	if err != nil {
		return err
	}
	var active bool
	switch enabled {
	case "1", "true", "True":
		active = true
	case "0", "false", "False", "":
	default:
		return fmt.Errorf("invalid tariff Enabled XML value: %q", enabled)
	}
	plan := g.Plan
	ok, err := r.IsStartElementNamed("Plan", false)
	if err != nil {
		return err
	}
	if ok {
		v, err := r.ReadElementContentAsObject("Plan", nil, nil, 0)
		if err != nil {
			return err
		}
		plan, err = tariffDecodePlan(v)
		if err != nil {
			return err
		}
	}
	text, err := r.ReadElementContentAsString("ActivationTime", "")
	if err != nil {
		return err
	}
	var dt *types.GXDateTime
	if text != "" {
		dt, err = parseXMLDateTime(text)
		if err != nil {
			return err
		}
	}
	g.CalendarName = name
	g.Enabled = active
	g.ActivationTime = dt
	g.Plan = plan
	return nil
}

// PostLoad completes loading; tariff plans have no external references.
func (g *GXDLMSTariffPlan) PostLoad(r *GXXmlReader) error { return nil }

var _ IGXDLMSBase = (*GXDLMSTariffPlan)(nil)
