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
	"bufio"
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/types"
	"golang.org/x/text/language"
)

// GXXmlReader restores COSEM object XML using caller-owned input. It is not safe for concurrent use.
//
// Deprecated: Use [GXXMLReader].
type GXXmlReader struct {
	dec     *xml.Decoder
	tok     xml.Token // current token
	readErr error
	Objects *GXDLMSObjectCollection
}

// NewGXXmlReaderFromStream creates a reader over the caller-owned stream. Closing the reader does not close that stream.
//
// Deprecated: Use [NewGXXMLReaderFromStream].
func NewGXXmlReaderFromStream(stream *bufio.Reader) *GXXmlReader {
	//var tok xml.Token
	r := bufio.NewReader(stream)
	dec := xml.NewDecoder(r)
	tok, err := dec.Token()
	if _, ok := tok.(xml.ProcInst); ok {
		tok, err = dec.Token()
	}
	if err == io.EOF {
		err = nil
	}
	return &GXXmlReader{
		dec: dec, tok: tok, readErr: err}
}

// Err returns the last XML token error; ordinary end of input is not an error.
func (r *GXXmlReader) Err() error { return r.readErr }

// Close completes use of the reader without closing its caller-owned stream.
func (r *GXXmlReader) Close() error { return nil }

// EOF reports whether the reader has no current XML token.
func (r *GXXmlReader) EOF() bool {
	return r.tok == nil || r.tok == io.EOF
}

// IsStartElement skips whitespace and reports whether the current token starts an element.
func (r *GXXmlReader) IsStartElement() bool {
	_ = r.getNext()
	r.nodeType()
	_, ok := r.tok.(xml.StartElement)
	return ok
}

// Name returns the current element name, or an empty string for other tokens.
func (r *GXXmlReader) Name() string {
	switch r.tok.(type) {
	case xml.StartElement:
		return r.tok.(xml.StartElement).Name.Local
	case xml.EndElement:
		return r.tok.(xml.EndElement).Name.Local
	}
	return ""
}

// Read advances by one XML token and returns malformed-XML errors. End of input clears the current token.
func (r *GXXmlReader) Read() error {
	if r.readErr != nil {
		return r.readErr
	}
	v, err := r.dec.Token()
	r.tok = v
	if err == io.EOF {
		r.tok = nil
		err = nil
	}
	r.readErr = err
	return err
}

// skipElement skips an unknown extension subtree and advances to the following
// token. Every successful call consumes input, preventing a stalled load loop.
func (r *GXXmlReader) skipElement() error {
	if _, ok := r.tok.(xml.StartElement); ok {
		if err := r.dec.Skip(); err != nil {
			return err
		}
	}
	return r.Read()
}

// GetAttribute returns the current element attribute at a zero-based index, or an empty string if absent.
func (r *GXXmlReader) GetAttribute(index int) string {
	if se, ok := r.tok.(xml.StartElement); ok && index >= 0 && index < len(se.Attr) {
		return se.Attr[index].Value
	}
	return ""
}

func (x *GXXmlReader) nodeType() string {
	switch x.tok.(type) {
	case xml.StartElement:
		return "StartElement"
	case xml.EndElement:
		return "EndElement"
	case xml.CharData:
		return "CharData"
	case xml.Comment:
		return "Comment"
	case xml.Directive:
		return "Directive"
	case xml.ProcInst:
		return "ProcInst"
	default:
		return "None"
	}
}

// getNext skips comments and whitespace-only character data.
func (x *GXXmlReader) getNext() error {
	if x.readErr != nil {
		return x.readErr
	}
	for {
		switch t := x.tok.(type) {
		case xml.Comment:
			err := x.Read()
			if err != nil {
				return err
			}
		case xml.CharData:
			if strings.TrimSpace(string(t)) == "" {
				err := x.Read()
				if err != nil {
					return err
				}
			} else {
				return nil
			}
		default:
			return nil
		}
	}
}
func (x *GXXmlReader) isStartElementNamed(name string) bool {
	se, ok := x.tok.(xml.StartElement)
	if !ok {
		return false
	}
	return strings.EqualFold(se.Name.Local, name)
}

// ReadEndElement consumes the matching end element when present.
func (x *GXXmlReader) ReadEndElement(name string) error {
	if err := x.getNext(); err != nil {
		return err
	}
	if ee, ok := x.tok.(xml.EndElement); ok && strings.EqualFold(ee.Name.Local, name) {
		if err := x.Read(); err != nil {
			return err
		}
		return x.getNext()
	}
	return nil
}

// IsStartElementNamed checks an element name and optionally advances into its contents, skipping empty elements.
func (x *GXXmlReader) IsStartElementNamed(name string, getNext bool) (bool, error) {
	if err := x.getNext(); err != nil {
		return false, err
	}
	ret := x.isStartElementNamed(name)

	if getNext && (ret || x.isEndElementNamed(name)) {
		// C# checks IsEmptyElement; in Go StartElement has no direct IsEmpty.
		// We approximate: if it's StartElement and next token is EndElement immediately, treat as empty.
		var wasStart bool
		if ret {
			wasStart = true
		}

		if err := x.Read(); err != nil {
			return false, err
		}

		if !ret {
			return x.IsStartElementNamed(name, getNext)
		}

		if wasStart && x.isEndElementNamed(name) {
			// empty element <name/>
			// advance past end element
			if err := x.Read(); err != nil {
				return false, err
			}
			if err := x.getNext(); err != nil {
				return false, err
			}
			return false, nil
		}
	}

	if err := x.getNext(); err != nil {
		return false, err
	}
	return ret, nil
}

func (x *GXXmlReader) isEndElementNamed(name string) bool {
	ee, ok := x.tok.(xml.EndElement)
	if !ok {
		return false
	}
	return strings.EqualFold(ee.Name.Local, name)
}

// ReadElementContentAsString consumes the named element and returns its text, or def when absent.
func (x *GXXmlReader) ReadElementContentAsString(name string, def string) (string, error) {
	if err := x.getNext(); err != nil {
		return def, err
	}
	if !strings.EqualFold(x.Name(), name) {
		return def, nil
	}
	s, err := x.readElementText(name)
	if err != nil {
		return def, err
	}
	return s, nil
}

// ReadElementContentAsGXDateTime parses the named timestamp using the invariant XML locale. Invalid text returns an error.
func (x *GXXmlReader) ReadElementContentAsGXDateTime(name string) (types.GXDateTime, error) {
	ret, err := x.ReadElementContentAsString(name, "")
	if err != nil || ret == "" {
		return types.GXDateTime{}, err
	}
	// Preserve the wall time and the explicit UTC offset used by the other XML writers.
	if parsed, parseErr := time.Parse("01/02/2006 15:04:05Z07:00", ret); parseErr == nil {
		return *types.NewGXDateTimeFromTime(parsed), nil
	}
	ret2, err := parseXMLDateTime(ret)
	if err != nil {
		return types.GXDateTime{}, err
	}
	return *ret2, err
}

// ReadElementContentAsGXDate parses the named date using the invariant XML locale. Invalid text returns an error.
func (x *GXXmlReader) ReadElementContentAsGXDate(name string) (types.GXDate, error) {
	ret, err := x.ReadElementContentAsString(name, "")
	if err != nil || ret == "" {
		return types.GXDate{}, err
	}
	sdt, err := parseXMLDate(ret)
	if err != nil {
		return types.GXDate{}, err
	}
	return *sdt, err
}

// ReadElementContentAsTime parses the named time using the invariant XML locale. Invalid text returns an error.
func (x *GXXmlReader) ReadElementContentAsTime(name string) (types.GXTime, error) {
	ret, err := x.ReadElementContentAsString(name, "")
	if err != nil || ret == "" {
		return types.GXTime{}, err
	}
	sdt, err := types.NewGXTimeFromString(ret, &language.AmericanEnglish)
	if err != nil {
		return types.GXTime{}, err
	}
	return *sdt, err
}

// ReadElementContentAsInt reads a decimal integer, returning def when absent and parsing errors for invalid values.
func (x *GXXmlReader) ReadElementContentAsInt(name string, def int) (int, error) {
	if err := x.getNext(); err != nil {
		return def, err
	}
	if !strings.EqualFold(x.Name(), name) {
		return def, nil
	}
	s, err := x.readElementText(name)
	if err != nil {
		return def, err
	}
	v, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return def, err
	}
	return v, nil
}

// ReadElementContentAsBool reads a boolean, preserving def when the element is absent.
func (x *GXXmlReader) ReadElementContentAsBool(name string, def bool) (bool, error) {
	ret, err := x.ReadElementContentAsString(name, strconv.FormatBool(def))
	if err != nil {
		return false, err
	}
	return strconv.ParseBool(ret)
}

// ReadElementContentAsInt32 reads a decimal value within its declared width, returning def when absent and an error for overflow or invalid text.
func (x *GXXmlReader) ReadElementContentAsInt32(name string, def int32) (int32, error) {
	text, err := x.ReadElementContentAsString(name, strconv.FormatInt(int64(def), 10))
	if err != nil {
		return 0, err
	}
	v, err := strconv.ParseInt(strings.TrimSpace(text), 10, 32)
	return int32(v), err
}

// ReadElementContentAsInt8 reads a decimal value within its declared width, returning def when absent and an error for overflow or invalid text.
func (x *GXXmlReader) ReadElementContentAsInt8(name string, def int) (int8, error) {
	text, err := x.ReadElementContentAsString(name, strconv.FormatInt(int64(def), 10))
	if err != nil {
		return 0, err
	}
	v, err := strconv.ParseInt(strings.TrimSpace(text), 10, 8)
	return int8(v), err
}

// ReadElementContentAsInt16 reads a decimal value within its declared width, returning def when absent and an error for overflow or invalid text.
func (x *GXXmlReader) ReadElementContentAsInt16(name string, def int) (int16, error) {
	text, err := x.ReadElementContentAsString(name, strconv.FormatInt(int64(def), 10))
	if err != nil {
		return 0, err
	}
	v, err := strconv.ParseInt(strings.TrimSpace(text), 10, 16)
	return int16(v), err
}

// ReadElementContentAsUInt8 reads a decimal value within its declared width, returning def when absent and an error for overflow or invalid text.
func (x *GXXmlReader) ReadElementContentAsUInt8(name string, def int) (uint8, error) {
	text, err := x.ReadElementContentAsString(name, strconv.FormatInt(int64(def), 10))
	if err != nil {
		return 0, err
	}
	v, err := strconv.ParseUint(strings.TrimSpace(text), 10, 8)
	return uint8(v), err
}

// ReadElementContentAsUInt16 reads a decimal value within its declared width, returning def when absent and an error for overflow or invalid text.
func (x *GXXmlReader) ReadElementContentAsUInt16(name string, def int) (uint16, error) {
	text, err := x.ReadElementContentAsString(name, strconv.FormatInt(int64(def), 10))
	if err != nil {
		return 0, err
	}
	v, err := strconv.ParseUint(strings.TrimSpace(text), 10, 16)
	return uint16(v), err
}

// ReadElementContentAsUInt32 reads a decimal value within its declared width, returning def when absent and an error for overflow or invalid text.
func (x *GXXmlReader) ReadElementContentAsUInt32(name string, def int) (uint32, error) {
	text, err := x.ReadElementContentAsString(name, strconv.FormatInt(int64(def), 10))
	if err != nil {
		return 0, err
	}
	v, err := strconv.ParseUint(strings.TrimSpace(text), 10, 32)
	return uint32(v), err
}

// ReadElementContentAsLong reads a signed 64-bit decimal integer, or def when absent.
func (x *GXXmlReader) ReadElementContentAsLong(name string, def int64) (int64, error) {
	if err := x.getNext(); err != nil {
		return def, err
	}
	if !strings.EqualFold(x.Name(), name) {
		return def, nil
	}
	s, err := x.readElementText(name)
	if err != nil {
		return def, err
	}
	v, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil {
		return def, err
	}
	return v, nil
}

// ReadElementContentAsULong reads an unsigned 64-bit decimal integer, or def when absent.
func (x *GXXmlReader) ReadElementContentAsULong(name string, def uint64) (uint64, error) {
	if err := x.getNext(); err != nil {
		return def, err
	}
	if !strings.EqualFold(x.Name(), name) {
		return def, nil
	}
	s, err := x.readElementText(name)
	if err != nil {
		return def, err
	}
	v, err := strconv.ParseUint(strings.TrimSpace(s), 10, 64)
	if err != nil {
		return def, err
	}
	return v, nil
}

// ReadElementContentAsDouble reads a floating-point value, or def when absent.
func (x *GXXmlReader) ReadElementContentAsDouble(name string, def float64) (float64, error) {
	if err := x.getNext(); err != nil {
		return def, err
	}
	if !strings.EqualFold(x.Name(), name) {
		return def, nil
	}
	s, err := x.readElementText(name)
	if err != nil {
		return def, err
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil {
		return def, err
	}
	return v, nil
}

// ReadElementContentAsDateTime restores a timestamp with invariant formatting and propagates parse errors.
func (x *GXXmlReader) ReadElementContentAsDateTime(name string, def *types.GXDateTime) (types.GXDateTime, error) {
	ret, err := x.ReadElementContentAsString(name, "")
	if err != nil {
		if def == nil {
			return types.GXDateTime{}, err
		}
		return *def, err
	}

	ret2, err := parseXMLDateTime(ret)
	if err != nil {
		return types.GXDateTime{}, err
	}
	return *ret2, err
}

// ReadElementContentAsObject restores typed scalar, array or structure XML. Type supplies protocol metadata and UIType controls scalar interpretation; absent elements return def.
func (x *GXXmlReader) ReadElementContentAsObject(name string, def any, obj IGXDLMSBase, index int) (any, error) {
	if err := x.getNext(); err != nil {
		return def, err
	}
	if !strings.EqualFold(x.Name(), name) {
		return def, nil
	}
	se, _ := x.tok.(xml.StartElement)
	attrCount := len(se.Attr)

	if attrCount == 0 {
		// consume element text
		_, err := x.readElementText(name)
		if err != nil {
			return nil, err
		}
		if obj != nil {
			obj.Base().SetDataType(index, enums.DataTypeNone)
		}
		return nil, nil
	}

	var dtStr, uiStr string
	for _, a := range se.Attr {
		switch a.Name.Local {
		case "Type":
			dtStr = a.Value
		case "UIType":
			uiStr = a.Value
		}
	}
	if dtStr == "" {
		return def, fmt.Errorf("missing XML Type attribute: %s", name)
	}
	v, err := strconv.Atoi(strings.TrimSpace(dtStr))
	if err != nil {
		return nil, err
	}
	dt := enums.DataType(v)
	if obj != nil {
		obj.Base().SetDataType(index, dt)
	}

	uiType := dt
	if uiStr != "" {
		if n, err := strconv.Atoi(uiStr); err == nil {
			uiType = enums.DataType(n)
		} else if t, err := enums.DataTypeParse(uiStr); err == nil {
			uiType = t
		} else {
			return def, err
		}
	}
	if obj != nil && obj.GetUIDataType(index) == enums.DataTypeNone {
		obj.Base().SetUIDataType(index, uiType)
	}

	if dt == enums.DataTypeArray || dt == enums.DataTypeStructure {
		// Move inside element and read items.
		if err := x.Read(); err != nil {
			return def, err
		}
		if err := x.getNext(); err != nil {
			return def, err
		}
		arr, err := x.readArray()
		if err != nil {
			return def, err
		}
		if err := x.ReadEndElement(name); err != nil {
			return def, err
		}
		if dt == enums.DataTypeStructure {
			return types.GXStructure(arr), nil
		}
		return types.GXArray(arr), nil
	}
	ret, err := x.readElementText(name)
	if err != nil {
		return def, err
	}
	if dt == enums.DataTypeNone {
		return nil, nil
	}
	switch uiType {
	case enums.DataTypeDateTime:
		v, err := parseXMLDateTime(ret)
		if err != nil {
			return nil, err
		}
		return *v, nil
	case enums.DataTypeDate:
		v, err := parseXMLDate(ret)
		if err != nil {
			return nil, err
		}
		return *v, nil
	case enums.DataTypeTime:
		v, err := types.NewGXTimeFromString(ret, &language.AmericanEnglish)
		if err != nil {
			return nil, err
		}
		return *v, nil
	}
	if dt != enums.DataTypeNone {
		return internal.Convert(ret, uiType)
	}
	return ret, err
}

func (x *GXXmlReader) readArray() ([]any, error) {
	var list []any
	for {
		ok, err := x.IsStartElementNamed("Item", false)
		if err != nil {
			return nil, err
		}
		if !ok {
			break
		}
		v, err := x.ReadElementContentAsObject("Item", nil, nil, 0)
		if err != nil {
			return nil, err
		}
		list = append(list, v)
	}
	return list, nil
}

// readElementText reads the text content for a start element currently at x.tok,
// consuming until it has read the matching end element.
func (x *GXXmlReader) readElementText(name string) (string, error) {
	// Current token should be StartElement(name)
	// We'll use Decoder.Token() loop until end element.
	var b strings.Builder

	// Read next token after start
	for {
		t, err := x.dec.Token()
		if err == io.EOF {
			x.tok = nil
			return b.String(), nil
		}
		if err != nil {
			return "", err
		}
		x.tok = t

		switch tt := t.(type) {
		case xml.CharData:
			b.WriteString(string(tt))
		case xml.EndElement:
			if strings.EqualFold(tt.Name.Local, name) {
				// advance once more so x.tok points to next thing (like C# does often)
				err := x.Read()
				if err != nil {
					return "", err
				}
				if err := x.getNext(); err != nil {
					return "", err
				}
				return b.String(), nil
			}
		}
	}
}

// String describes the current XML token and element name for diagnostics.
func (x *GXXmlReader) String() string {
	if x.dec != nil {
		return fmt.Sprintf("%s, Name=%q", x.nodeType(), x.Name())
	}
	return "GXXmlReader(nil)"
}

func parseXMLDateTime(ret string) (*types.GXDateTime, error) {
	parts := strings.Fields(ret)
	if len(parts) != 0 {
		date := strings.Split(parts[0], "/")
		if len(date) == 3 {
			var skip enums.DateTimeSkips
			for i, bit := range []enums.DateTimeSkips{enums.DateTimeSkipsMonth, enums.DateTimeSkipsDay, enums.DateTimeSkipsYear} {
				if date[i] == "*" {
					skip |= bit
					date[i] = []string{"01", "01", "2000"}[i]
				}
			}
			var extra enums.DateTimeExtraInfo
			for i, token := range []string{"BEGIN", "END", "LASTDAY", "LASTDAY2"} {
				if date[i/2] == token {
					extra |= []enums.DateTimeExtraInfo{enums.DateTimeExtraInfoDstBegin, enums.DateTimeExtraInfoDstEnd, enums.DateTimeExtraInfoLastDay, enums.DateTimeExtraInfoLastDay2}[i]
					date[i/2] = "01"
				}
			}
			if len(parts) == 2 {
				clock := strings.Split(parts[1], ":")
				if len(clock) == 3 {
					for i, bit := range []enums.DateTimeSkips{enums.DateTimeSkipsHour, enums.DateTimeSkipsMinute, enums.DateTimeSkipsSecond} {
						if clock[i] == "*" {
							skip |= bit
							clock[i] = "00"
						}
					}
					parts[1] = strings.Join(clock, ":")
				}
			}
			parts[0] = strings.Join(date, "/")
			for _, layout := range []string{"01/02/2006", "01/02/2006 15:04:05", "01/02/2006 03:04:05 PM -0700", "01/02/2006 15:04:05Z07:00"} {
				if t, err := time.ParseInLocation(layout, strings.Join(parts, " "), time.Local); err == nil {
					value := types.NewGXDateTimeFromTime(t)
					value.Extra |= extra
					value.Skip |= skip
					if !strings.Contains(layout, "07") {
						value.Skip |= enums.DateTimeSkipsDeviation
					}
					return value, nil
				}
			}
		}
	}
	return types.NewGXDateTimeFromString(ret, &language.AmericanEnglish)
}

func parseXMLDate(ret string) (*types.GXDate, error) {
	if strings.Contains(ret, "/") {
		ret = strings.TrimSpace(strings.TrimSuffix(strings.TrimSuffix(ret, " AM"), " PM"))
		if dt, err := parseXMLDateTime(ret); err == nil {
			date, err := types.NewGXDateFromTime(dt.Value)
			if err == nil {
				date.Skip |= dt.Skip
			}
			return date, err
		}
	}
	return types.NewGXDateFromString(ret, &language.AmericanEnglish)
}
