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

package types

import (
	"fmt"
	"strings"
	"time"

	"github.com/Gurux/gxcommon-go"
	"github.com/Gurux/gxdlms-go/enums"
	"golang.org/x/text/language"
)

// GXDateTime represents a COSEM date/time value where individual fields can be omitted (skipped).
//
// It wraps a Go time.Time and provides COSEM-specific serialization and parsing behavior,
// including support for skipping year/month/day/hour/minute/second fields, handling meter
// timezone formatting, and encoding additional clock status info.
//
// The Skip field controls which components are treated as omitted when converting to/from
// string or binary representations. The Extra field carries COSEM-specific markers such as
// DST transition hints or "last day" rules. DayOfWeek and Status reflect additional clock
// state information.
type GXDateTime struct {
	// Value is the underlying date/time value.
	Value time.Time

	// Skip indicates which date/time fields are omitted.
	Skip enums.DateTimeSkips

	// Extra provides COSEM date/time extra information (DST begin/end, last day markers).
	Extra enums.DateTimeExtraInfo

	// DayOfWeek is the COSEM day-of-week value (1=Monday..7=Sunday), or 0xFF if unknown.
	DayOfWeek int

	// Status indicates the clock status (e.g. daylight saving active).
	Status enums.ClockStatus
}

func isNumeric(value byte) bool {
	return value >= '0' && value <= '9'
}

// Available date time formats.
var dateTimeFormats = map[string]string{
	"FI": "02.01.2006 15.04.05.000 -0700",
	"SE": "2006-01-02 15:04:05.000 -0700",
	"US": "01/02/2006 03:04:05.000 PM -0700",
	"DE": "02.01.2006 15:04:05.000 -0700",
	"GB": "02/01/2006 15:04:05.000 -0700",
	"ES": "02/01/2006 15:04:05.000 -0700",
	"ET": "02.01.2006 15:04:05.000 -0700",
	"FR": "02/01/2006 15:04:05.000 -0700",
	"IT": "02/01/2006 15:04:05.000 -0700",
	"HI": "02/01/2006 03:04:05.000 PM -0700",
	"SV": "02/01/2006 15:04:05.000 -0700",
}

// getDateTimeFormat returns a date-time layout for the given language and skipped fields.
func getDateTimeFormat(language *language.Tag, skip enums.DateTimeSkips) string {
	if language == nil {
		l := gxcommon.CurrentLanguage()
		language = &l
	}
	region, _ := language.Region()
	format, ok := dateTimeFormats[region.String()]
	if !ok {
		format = dateTimeFormats["US"]
	}

	var timeSeparator, dateSeparator string
	detectSeparators(format, &timeSeparator, &dateSeparator)
	if (skip & enums.DateTimeSkipsYear) != 0 {
		//Remove year.
		format = remove(format, "2006", dateSeparator)
		//Remove time zone if year is removed.
		format = remove(format, "-0700", "")
	}
	if (skip & enums.DateTimeSkipsMonth) != 0 {
		//Remove month.
		format = remove(format, "01", dateSeparator)
		format = remove(format, "-0700", "")
	}
	if (skip & enums.DateTimeSkipsDay) != 0 {
		//remove day.
		format = remove(format, "02", dateSeparator)
		format = remove(format, "-0700", "")
	}
	if (skip & enums.DateTimeSkipsHour) != 0 {
		//Hour can be 15 or 03. Remove both.
		format = remove(format, "15", timeSeparator)
		format = remove(format, "03", timeSeparator)
		format = remove(format, "tt", timeSeparator)
		format = remove(format, "-0700", "")
	}
	if (skip & enums.DateTimeSkipsMs) != 0 {
		format = strings.ReplaceAll(format, ".000", "")
	} else if !strings.Contains(format, ".000") {
		format = strings.ReplaceAll(format, "05", "05.000")
	}
	if (skip & enums.DateTimeSkipsSecond) != 0 {
		format = remove(format, "05", timeSeparator)
	} else if !strings.Contains(format, "05") {
		format = strings.ReplaceAll(format, "05", "04"+timeSeparator+"05")
	}
	if (skip & enums.DateTimeSkipsMinute) != 0 {
		format = remove(format, "04", timeSeparator)
		format = remove(format, "-0700", "")
	}
	format = strings.TrimSpace(format)
	return format
}

// timeZonePosition returns the start index of a trailing timezone offset (+/-HHMM), or -1.
func timeZonePosition(value string) int {
	if len(value) > 5 {
		pos := len(value) - 5
		sep := value[pos]
		if sep == '-' || sep == '+' {
			return pos
		}
	}
	return -1
}

func remove(value string, tag string, sep string) string {
	if sep != "" {
		if strings.Contains(value, tag+sep) {
			value = strings.ReplaceAll(value, tag+sep, "")
			return value
		} else if strings.Contains(value, sep+tag) {
			value = strings.ReplaceAll(value, sep+tag, "")
			return value
		}
	}
	value = strings.ReplaceAll(value, tag, "")
	return value
}

// String implements fmt.Stringer and returns a localized string representation of the value.
//
// It formats the value in the current locale (when language is nil) and uses the local
// timezone. Skipped components (such as year, month, day, hour, minute, second) are
// rendered as '*' according to COSEM conventions.
func (g *GXDateTime) String() string {
	return g.ToString(nil, true)
}

func isDateSeparator(b byte) bool {
	return b == '.' || b == '/' || b == '-'
}

// detectSeparators detects date and time separators from the given layout and sets them to the provided pointers.
func detectSeparators(layout string, timeSeparator *string, dateSeparator *string) {
	// Detect date separator
	datePatterns := []string{"2006", "02", "01"}
	for _, p := range datePatterns {
		if idx := strings.Index(layout, p); idx != -1 {
			// look right after pattern
			end := idx + len(p)
			if end < len(layout) {
				c := layout[end]
				if isDateSeparator(c) {
					*dateSeparator = string(c)
					break
				}
			}
		}
	}

	// Detect time separator
	timePatterns := []string{"15", "03", "04", "05"}
	for _, p := range timePatterns {
		if idx := strings.Index(layout, p); idx != -1 {
			end := idx + len(p)
			if end < len(layout) {
				c := layout[end]
				if c == ':' || c == '.' {
					*timeSeparator = string(c)
					break
				}
			}
		}
	}
}

// ToString returns a localized string representation of the date/time.
//
// The output format is selected based on the provided language tag. If language is nil,
// the current system language is used. Skipped components are shown as '*' and the
// formatting follows COSEM conventions.
//
// If useLocalTime is true, the value is converted to the local timezone before formatting.
func (g *GXDateTime) ToString(language *language.Tag, useLocalTime bool) string {
	return toString(g, language, useLocalTime, false)
}

func toString(target any, language *language.Tag, useLocalTime bool, useFormat bool) string {
	//Get current date time format.
	var skip, formatSkip enums.DateTimeSkips
	var value time.Time
	if v, ok := target.(*GXDateTime); ok {
		value = v.Value
		skip = v.Skip
		//Don't show ms if it's not used.
		if (skip&enums.DateTimeSkipsMs) != 0 || value.Nanosecond()/int(time.Millisecond) == 0 {
			formatSkip |= enums.DateTimeSkipsMs
		}
	} else if v, ok := target.(*GXDate); ok {
		value = v.Value
		skip = v.Skip
		if useFormat {
			formatSkip = enums.DateTimeSkipsHour | enums.DateTimeSkipsMinute | enums.DateTimeSkipsSecond | enums.DateTimeSkipsDeviation | enums.DateTimeSkipsMs
		} else {
			formatSkip = skip
		}
	} else if v, ok := target.(*GXTime); ok {
		value = v.Value
		skip = v.Skip
		if useFormat {
			formatSkip = enums.DateTimeSkipsYear | enums.DateTimeSkipsMonth | enums.DateTimeSkipsDay | enums.DateTimeSkipsDayOfWeek
		} else {
			formatSkip = skip
		}
		//Don't show ms if it's not used.
		if (skip&enums.DateTimeSkipsMs) != 0 || value.Nanosecond()/int(time.Millisecond) == 0 {
			formatSkip |= enums.DateTimeSkipsMs
		}
	}
	format := getDateTimeFormat(language, formatSkip)
	if value.Hour() > 11 {
		format = strings.ReplaceAll(format, "AM", "PM")
	}
	if useLocalTime {
		//Remove time zone if year is removed.
		format = remove(format, "-0700", "")
		format = strings.TrimSpace(format)
	}
	if skip != enums.DateTimeSkipsNone {
		if (skip & enums.DateTimeSkipsYear) != 0 {
			format = strings.ReplaceAll(format, "2006", "*")
		}
		if (skip & enums.DateTimeSkipsMonth) != 0 {
			format = strings.ReplaceAll(format, "01", "*")
		}
		if (skip & enums.DateTimeSkipsDay) != 0 {
			format = strings.ReplaceAll(format, "02", "*")
		}
		if (skip & enums.DateTimeSkipsHour) != 0 {
			format = strings.ReplaceAll(format, "15", "*")
		}
		if (skip & enums.DateTimeSkipsMinute) != 0 {
			format = strings.ReplaceAll(format, "04", "*")
		}
		if (skip & enums.DateTimeSkipsSecond) != 0 {
			format = strings.ReplaceAll(format, "05", "*")
		}
		if useLocalTime {
			return value.Local().Format(format)
		}
		ret := value.Format(format)
		_, offset := value.Zone()
		if offset == 0 && strings.Contains(format, "-0700") && strings.HasSuffix(ret, " +0000") {
			ret = ret[:len(ret)-6] + "Z"
		}
		return ret
	}
	if useLocalTime {
		return value.Local().Format(format)
	}
	return value.Format(format)
}

// ToFormatString returns the date/time using a deterministic, fixed output format.
//
// The returned string is not localized (it always uses a consistent layout), but the
// date/time components are still influenced by the Skip flags. If useLocalTime is true,
// the value is converted to the local timezone before formatting.
func (g *GXDateTime) ToFormatString(language *language.Tag, useLocalTime bool) string {
	return toString(g, language, useLocalTime, true)
}

// ToFormatMeterString returns the date/time using meter timezone formatting.
//
// Meter timezone formatting uses a fixed layout and includes the meter's timezone offset
// ("+/-HHMM"). This is typically required when interacting with DLMS/COSEM meters.
func (g *GXDateTime) ToFormatMeterString(language *language.Tag) string {
	return toString(g, language, false, true)
}

// GXDateTimeFromUnixTime creates a GXDateTime from Unix epoch seconds.
func GXDateTimeFromUnixTime(unixTime int64) *GXDateTime {
	return &GXDateTime{
		Value: time.Unix(unixTime, 0),
	}
}

// GXDateTimeFromHighResolutionTime creates a GXDateTime from high-resolution clock seconds.
func GXDateTimeFromHighResolutionTime(highResolution int64) *GXDateTime {
	return &GXDateTime{
		Value: time.Unix(int64(highResolution), 0),
	}
}

// ToUnixTime converts the date-time to Unix epoch seconds.
func (g *GXDateTime) ToUnixTime() int64 {
	return g.Value.Unix()
}

// ToHighResolutionTime converts the date-time to high-resolution clock seconds.
func (g *GXDateTime) ToHighResolutionTime() uint64 {
	if g.Value.IsZero() {
		return 0
	}
	return uint64(g.Value.Unix())
}

// ToHex returns the date-time as a hexadecimal string.
// If addSpace is true, spaces are added between bytes.
// If useMeterTimeZone is true, meter timezone is used instead of local PC timezone.
func (g *GXDateTime) ToHex(addSpace bool, useMeterTimeZone bool) string {
	buff := GXByteBuffer{}
	return buff.ToHexByIndex(addSpace, 0)
}

func getDateTimeToken(format string, index int) (string, enums.DateTimeSkips) {
	if index < 0 || index >= len(format) {
		return "", enums.DateTimeSkipsNone
	}
	tokens := []struct {
		token string
		field enums.DateTimeSkips
	}{
		{"-0700", enums.DateTimeSkipsDeviation},
		{"2006", enums.DateTimeSkipsYear},
		{".000", enums.DateTimeSkipsMs},
		{"15", enums.DateTimeSkipsHour},
		{"03", enums.DateTimeSkipsHour},
		{"04", enums.DateTimeSkipsMinute},
		{"05", enums.DateTimeSkipsSecond},
		{"01", enums.DateTimeSkipsMonth},
		{"02", enums.DateTimeSkipsDay},
	}
	for _, it := range tokens {
		if strings.HasPrefix(format[index:], it.token) {
			return it.token, it.field
		}
	}
	return "", enums.DateTimeSkipsNone
}

func updateSingleDigitParts(value string, layout string) string {
	v := strings.FieldsFunc(value, func(r rune) bool {
		return r == '/' || r == '.' || r == '-' || r == ':' || r == ' '
	})

	l := strings.FieldsFunc(layout, func(r rune) bool {
		return r == '/' || r == '.' || r == '-' || r == ':' || r == ' '
	})

	for i := 0; i < len(v) && i < len(l); i++ {
		part := l[i]
		switch part {
		case "02", "01", "03", "04", "05":
			if len(v[i]) != len(part) {
				layout = strings.ReplaceAll(layout, l[i], l[i][1:])
			}
		}
	}
	return layout
}

// parseInternal parses a date-time string into GXDateTime, GXDate, or GXTime targets.
func parseInternal(target any, value string, language *language.Tag) error {
	if strings.HasSuffix(value, "Z") {
		value = strings.TrimSpace(strings.TrimSuffix(value, "Z")) + " +0000"
	}
	addTimeZone := true
	var g *GXDateTime
	//Get current date time format.
	var skip enums.DateTimeSkips
	if v, ok := target.(*GXDateTime); ok {
		g = v
	} else if v, ok := target.(*GXDate); ok {
		g = &v.GXDateTime
		skip = v.Skip
	} else if v, ok := target.(*GXTime); ok {
		g = &v.GXDateTime
		skip = v.Skip
	}
	g.DayOfWeek = 0xFF
	if value != "" {
		format := getDateTimeFormat(language, skip)
		// Other Gurux XML writers use the invariant 24-hour clock with US date order.
		if strings.Contains(format, "03:04") && !strings.Contains(value, "AM") && !strings.Contains(value, "PM") {
			format = strings.Replace(format, "03:04", "15:04", 1)
			format = strings.Replace(format, " PM", "", 1)
		}
		if strings.Contains(value, "PM") {
			format = strings.ReplaceAll(format, "AM", "PM")
		}
		var timeSeparator, dateSeparator string
		detectSeparators(format, &timeSeparator, &dateSeparator)
		if strings.Contains(value, "BEGIN") {
			g.Extra |= enums.DateTimeExtraInfoDstBegin
			value = strings.ReplaceAll(value, "BEGIN", "01")
		}
		if strings.Contains(value, "END") {
			g.Extra |= enums.DateTimeExtraInfoDstEnd
			value = strings.ReplaceAll(value, "END", "01")
		}
		if strings.Contains(value, "LASTDAY2") {
			g.Extra |= enums.DateTimeExtraInfoLastDay2
			value = strings.ReplaceAll(value, "LASTDAY2", "01")
		}
		if strings.Contains(value, "LASTDAY") {
			g.Extra |= enums.DateTimeExtraInfoLastDay
			value = strings.ReplaceAll(value, "LASTDAY", "01")
		}

		v := value
		if strings.IndexByte(value, '*') != -1 {
			//Day of week is not supported when date time is give as a string.
			g.Skip |= enums.DateTimeSkipsDayOfWeek
			lastFormatIndex := -1
			offset := 0
			for pos := 0; pos < len(value); pos++ {
				c := value[pos]
				if !isNumeric(c) {
					if c == '*' {
						token, field := getDateTimeToken(format, lastFormatIndex+1)
						if token == "" {
							return fmt.Errorf("invalid date time format")
						}
						val := "1" + strings.Repeat("0", len(token)-1)
						switch field {
						case enums.DateTimeSkipsYear:
							val = "2006"
							addTimeZone = false
							g.Skip |= enums.DateTimeSkipsYear
						case enums.DateTimeSkipsMonth:
							addTimeZone = false
							g.Skip |= enums.DateTimeSkipsMonth
						case enums.DateTimeSkipsDay:
							addTimeZone = false
							g.Skip |= enums.DateTimeSkipsDay
						case enums.DateTimeSkipsHour:
							addTimeZone = false
							g.Skip |= enums.DateTimeSkipsHour
						case enums.DateTimeSkipsMinute:
							addTimeZone = false
							g.Skip |= enums.DateTimeSkipsMinute
						case enums.DateTimeSkipsSecond:
							g.Skip |= enums.DateTimeSkipsSecond
						default:
							return fmt.Errorf("invalid date time format")
						}
						v = v[:pos+offset] + val + value[pos+1:]
						offset += len(val) - 1
					} else {
						start := lastFormatIndex + 1
						tmp := strings.IndexByte(format[start:], c)
						if tmp != -1 {
							lastFormatIndex = start + tmp
						} else {
							lastFormatIndex = -1
						}
						//Dot is used time separator in some countries.
						if lastFormatIndex == -1 && c == byte(timeSeparator[0]) {
							tmp = strings.IndexByte(format[start:], '.')
							if tmp != -1 {
								lastFormatIndex = start + tmp
							}
						}
					}
				}
			}
		}
		format = updateSingleDigitParts(value, format)
		// If time zone is used.
		pos := timeZonePosition(value)
		if !addTimeZone || pos == -1 {
			g.Skip |= enums.DateTimeSkipsDeviation
			format = remove(format, "-0700", timeSeparator)
			// Trim
			format = strings.TrimSpace(format)
			if language == nil {
				g.Skip |= enums.DateTimeSkipsDeviation
			}
		}
		parseWithLayout := func(layout string) (time.Time, error) {
			if language == nil {
				return time.Parse(layout, v)
			}
			return time.ParseInLocation(layout, v, time.Local)
		}
		var err error
		g.Value, err = parseWithLayout(format)
		if err != nil && g.Skip&enums.DateTimeSkipsMs == 0 {
			//Remove ms.
			g.Skip |= enums.DateTimeSkipsMs
			format = remove(format, ".000", "")
			// Trim
			format = strings.TrimSpace(format)
			g.Value, err = parseWithLayout(format)
			if err != nil && g.Skip&enums.DateTimeSkipsSecond == 0 {
				//Remove seconds.
				format = remove(format, "05", timeSeparator)
				// Trim
				format = strings.TrimSpace(format)
				g.Value, err = parseWithLayout(format)
				if err == nil {
					g.Skip |= enums.DateTimeSkipsMs | enums.DateTimeSkipsSecond
				}
			} else {
				g.Skip |= enums.DateTimeSkipsMs
			}
		}
		if err != nil {
			g.Value = time.Date(2006, 1, 2, 3, 4, 5, 0, time.Local)
			expected := g.ToFormatString(language, true)
			expected = strings.ReplaceAll(expected, "2006", "yyyy")
			expected = strings.ReplaceAll(expected, "01", "MM")
			expected = strings.ReplaceAll(expected, "02", "dd")
			expected = strings.ReplaceAll(expected, "03", "hh")
			expected = strings.ReplaceAll(expected, "04", "mm")
			expected = strings.ReplaceAll(expected, "05", "ss")
			return fmt.Errorf("parsing '%s' failed. Expected format: '%s'", value, expected)
		}
		g.Skip |= enums.DateTimeSkipsDayOfWeek
		if (g.Skip & (enums.DateTimeSkipsYear | enums.DateTimeSkipsMonth | enums.DateTimeSkipsDay | enums.DateTimeSkipsHour | enums.DateTimeSkipsMinute)) == 0 {
			if g.Value.IsDST() {
				g.Status |= enums.ClockStatusDaylightSavingActive
			}
		}
	}
	return nil
}

// NewGXDateTimeFromString parses a string using COSEM date/time formatting rules and
// returns a GXDateTime instance.
//
// The output format is determined by the provided language (if non-nil) and may include
// skipped components represented as '*'.
func NewGXDateTimeFromString(value string, language *language.Tag) (*GXDateTime, error) {
	g := &GXDateTime{}
	err := parseInternal(g, value, language)
	if err != nil {
		return nil, err
	}
	return g, nil
}

// NewGXDateTimeFromTime creates a GXDateTime from a Go time.Time value.
//
// The resulting GXDateTime will not have any Skip flags set; it represents the full
// date and time carried by the provided value.
func NewGXDateTimeFromTime(value time.Time) *GXDateTime {
	return &GXDateTime{Value: value}
}
