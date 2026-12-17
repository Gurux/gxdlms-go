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
	"reflect"
	"strconv"

	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/types"
	"golang.org/x/text/language"
)

// GXXmlWriter writes typed COSEM object XML to a caller-owned buffered stream. Call Flush to deliver buffered output; the writer does not close the stream.
//
// Deprecated: Use [GXXMLWriter].
type GXXmlWriter struct {
	enc *xml.Encoder
	out *bufio.Writer

	settings *GXXmlWriterSettings

	// Simple element stack so we can implement WriteString easily.
	open []string
}

func newGXXmlWriterStream(stream *bufio.Writer, settings *GXXmlWriterSettings) *GXXmlWriter {
	w := bufio.NewWriter(stream)
	encoder := xml.NewEncoder(w)
	encoder.Indent("", "  ")
	return &GXXmlWriter{
		out:      w,
		enc:      encoder,
		settings: settings,
	}
}
func (w *GXXmlWriter) close() error { return nil }

func (x *GXXmlWriter) ignoreDefaultValues() bool {
	return x.settings != nil && x.settings.IgnoreDefaultValues
}

func (x *GXXmlWriter) useMeterTime() bool {
	return x.settings != nil && x.settings.UseMeterTime
}

// WriteStartDocument ~ writer.WriteStartDocument()
func (x *GXXmlWriter) WriteStartDocument() error {
	// xml.Encoder doesn't have explicit StartDocument; write XML header manually.
	_, err := x.out.WriteString(xml.Header)
	return err
}

// WriteStartElement opens an element and records it for a matching WriteEndElement call.
func (x *GXXmlWriter) WriteStartElement(name string) error {
	x.open = append(x.open, name)
	return x.enc.EncodeToken(xml.StartElement{Name: xml.Name{Local: name}})
}

// WriteAttributeString returns an error because attributes must be supplied when opening an element. Use WriteStartElementWithAttrs.
func (x *GXXmlWriter) WriteAttributeString(name, value string) error {
	if len(x.open) == 0 {
		return fmt.Errorf("WriteAttributeString called with no open element")
	}
	// Go encoder can't "add attribute to already emitted StartElement" unless we emit the start with attrs.
	// So we implement a stricter pattern: use WriteStartElementWithAttrs.
	return fmt.Errorf("use WriteStartElementWithAttrs in Go version (attributes must be known at start)")
}

// WriteStartElementWithAttrs opens an element with the supplied attributes.
func (x *GXXmlWriter) WriteStartElementWithAttrs(name string, attrs map[string]string) error {
	x.open = append(x.open, name)
	var a []xml.Attr
	for k, v := range attrs {
		a = append(a, xml.Attr{Name: xml.Name{Local: k}, Value: v})
	}
	return x.enc.EncodeToken(xml.StartElement{Name: xml.Name{Local: name}, Attr: a})
}

// WriteEndElement closes the last opened element and reports an error when none is open.
func (x *GXXmlWriter) WriteEndElement() error {
	if len(x.open) == 0 {
		return fmt.Errorf("WriteEndElement: no open elements")
	}
	name := x.open[len(x.open)-1]
	x.open = x.open[:len(x.open)-1]
	return x.enc.EncodeToken(xml.EndElement{Name: xml.Name{Local: name}})
}

// WriteEndDocument flushes XML tokens to the buffered stream; Flush also flushes the underlying buffer.
func (x *GXXmlWriter) WriteEndDocument() error {
	// Just flush.
	return x.enc.Flush()
}

// Flush delivers XML tokens and buffered output to the caller-owned stream, returning writer errors.
func (x *GXXmlWriter) Flush() error {
	if err := x.enc.Flush(); err != nil {
		return err
	}
	return x.out.Flush()
}

// WriteString writes character data inside current element.
func (x *GXXmlWriter) WriteString(s string) error {
	return x.enc.EncodeToken(xml.CharData([]byte(s)))
}

// --- Element string writers (matching C# behavior) ---------------------

// WriteElementStringU64 writes an unsigned decimal element, respecting default-value suppression.
func (x *GXXmlWriter) WriteElementStringU64(name string, value uint64) error {
	if !x.ignoreDefaultValues() || value != 0 {
		return x.writeSimpleElement(name, strconv.FormatUint(value, 10))
	}
	return nil
}

// WriteElementStringU32 writes an unsigned decimal element, respecting default-value suppression.
func (x *GXXmlWriter) WriteElementStringU32(name string, value uint32) error {
	return x.WriteElementStringU64(name, uint64(value))
}

// WriteElementStringDouble writes an invariant floating-point value and optionally omits the supplied default.
func (x *GXXmlWriter) WriteElementStringDouble(name string, value float64, defaultValue float64) error {
	if !x.ignoreDefaultValues() || value != defaultValue {
		// invariant culture = '.' decimal, Go does that by default.
		return x.writeSimpleElement(name, strconv.FormatFloat(value, 'g', -1, 64))
	}
	return nil
}

// WriteElementStringInt writes a decimal element, respecting default-value suppression.
func (x *GXXmlWriter) WriteElementStringInt(name string, value int) error {
	if !x.ignoreDefaultValues() || value != 0 {
		return x.writeSimpleElement(name, strconv.Itoa(value))
	}
	return nil
}

// WriteElementString writes text or an invariant COSEM date/time element, returning encoding errors.
func (x *GXXmlWriter) WriteElementString(name string, value any) error {
	if value != nil {
		if v, ok := value.(bool); ok {
			return x.WriteElementStringBool(name, v)
		}
		switch v := value.(type) {
		case *types.GXDateTime:
			if v != nil {
				return x.writeSimpleElement(name, xmlTimestamp(*v))
			}
			value = nil
		case *types.GXDate:
			if v != nil {
				return x.writeSimpleElement(name, v.ToFormatMeterString(&language.AmericanEnglish))
			}
			value = nil
		case *types.GXTime:
			if v != nil {
				return x.writeSimpleElement(name, v.ToFormatMeterString(&language.AmericanEnglish))
			}
			value = nil
		}
		if value == nil {
			if x.ignoreDefaultValues() {
				return nil
			}
			return x.writeSimpleElement(name, "")
		}
		if v, ok := value.(types.GXDate); ok {
			return x.writeSimpleElement(name, v.ToFormatMeterString(&language.AmericanEnglish))
		}
		if v, ok := value.(types.GXTime); ok {
			return x.writeSimpleElement(name, v.ToFormatMeterString(&language.AmericanEnglish))
		}
		if v, ok := value.(types.GXDateTime); ok {
			return x.writeSimpleElement(name, xmlTimestamp(v))
		}
		return x.writeSimpleElement(name, fmt.Sprint(value))
	}
	if !x.ignoreDefaultValues() {
		return x.writeSimpleElement(name, "")
	}
	return nil
}

// WriteElementStringBool writes a boolean element, respecting default-value suppression.
func (x *GXXmlWriter) WriteElementStringBool(name string, value bool) error {
	if !x.ignoreDefaultValues() || value {
		if value {
			return x.writeSimpleElement(name, "1")
		}
		return x.writeSimpleElement(name, "0")
	}
	return nil
}

// WriteElementStringGXDateTime writes a timestamp element with the configured meter-time formatting.
func (x *GXXmlWriter) WriteElementStringGXDateTime(name string, value *types.GXDateTime) error {
	if value != nil && !value.Value.IsZero() {
		return x.writeSimpleElement(name, xmlTimestamp(*value))
	}
	if !x.ignoreDefaultValues() {
		return x.writeSimpleElement(name, "")
	}
	return nil
}

// Use invariant XML fields and preserve unspecified parts without adding a local offset.
func xmlTimestamp(v types.GXDateTime) string {
	t := v.Value
	fields := []string{t.Format("01"), t.Format("02"), t.Format("2006"), t.Format("15"), t.Format("04"), t.Format("05")}
	for i, bit := range []enums.DateTimeSkips{enums.DateTimeSkipsMonth, enums.DateTimeSkipsDay, enums.DateTimeSkipsYear, enums.DateTimeSkipsHour, enums.DateTimeSkipsMinute, enums.DateTimeSkipsSecond} {
		if v.Skip&bit != 0 {
			fields[i] = "*"
		}
	}
	for i, bit := range []enums.DateTimeExtraInfo{enums.DateTimeExtraInfoDstBegin, enums.DateTimeExtraInfoDstEnd, enums.DateTimeExtraInfoLastDay, enums.DateTimeExtraInfoLastDay2} {
		if v.Extra&bit != 0 {
			fields[i/2] = []string{"BEGIN", "END", "LASTDAY", "LASTDAY2"}[i]
		}
	}
	s := fmt.Sprintf("%s/%s/%s %s:%s:%s", fields[0], fields[1], fields[2], fields[3], fields[4], fields[5])
	if v.Skip&enums.DateTimeSkipsMs == 0 && t.Nanosecond() != 0 {
		s += t.Format(".000")
	}
	if v.Skip&enums.DateTimeSkipsDeviation == 0 {
		s += t.Format("-07:00")
	}
	return s
}

func (x *GXXmlWriter) writeSimpleElement(name, text string) error {
	start := xml.StartElement{Name: xml.Name{Local: name}}
	if err := x.enc.EncodeToken(start); err != nil {
		return err
	}
	if err := x.enc.EncodeToken(xml.CharData([]byte(text))); err != nil {
		return err
	}
	return x.enc.EncodeToken(xml.EndElement{Name: start.Name})
}

// WriteElementObject writes typed scalar or nested container XML. A None type is inferred from nonnil values; typed nil pointers are serialized as null. Unsupported values and output failures return errors.
func (x *GXXmlWriter) WriteElementObject(name string, value any, dt enums.DataType, uiType enums.DataType) error {
	if value != nil {
		v := reflect.ValueOf(value)
		if v.Kind() == reflect.Pointer && v.IsNil() {
			value = nil
		}
	}
	if value == nil {
		if x.ignoreDefaultValues() {
			return nil
		}
		// <name Type="0" />
		return x.writeEmptyElementWithAttrs(name, map[string]string{"Type": "0"})
	}
	if dt == enums.DataTypeNone {
		var err error
		dt, err = internal.GetDLMSDataType(reflect.TypeOf(value))
		if err != nil {
			return err
		}
	}

	attrs := map[string]string{
		"Type": strconv.Itoa(int(dt)),
	}

	// UIType writing rules (match C# roughly)
	if uiType != enums.DataTypeNone && dt != uiType && (uiType != enums.DataTypeString || dt == enums.DataTypeOctetString) {
		attrs["UIType"] = strconv.Itoa(int(uiType))
	} else {
		switch value.(type) {
		case float64:
			attrs["UIType"] = strconv.Itoa(int(enums.DataTypeFloat64))
		case float32:
			attrs["UIType"] = strconv.Itoa(int(enums.DataTypeFloat32))
		}
	}

	// Start element with attrs
	start := xml.StartElement{Name: xml.Name{Local: name}}
	for k, v := range attrs {
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: k}, Value: v})
	}
	if err := x.enc.EncodeToken(start); err != nil {
		return err
	}

	// Content
	if dt == enums.DataTypeArray || dt == enums.DataTypeStructure {
		if err := x.writeArray(value); err != nil {
			return err
		}
	} else {
		var s string
		switch v := value.(type) {
		case types.GXBitString:
			s = v.String()
		case *types.GXBitString:
			if v != nil {
				s = v.String()
			}
		case types.GXEnum:
			s = strconv.Itoa(int(v.Value))
		case types.GXDateTime:
			s = xmlTimestamp(v)
		case types.GXDate:
			s = v.ToFormatMeterString(&language.AmericanEnglish)
		case *types.GXDate:
			s = v.ToFormatMeterString(&language.AmericanEnglish)
		case types.GXTime:
			s = v.ToFormatMeterString(&language.AmericanEnglish)
		case *types.GXTime:
			s = v.ToFormatMeterString(&language.AmericanEnglish)
		case *types.GXDateTime:
			s = xmlTimestamp(*v)
		case []byte:
			s = types.ToHex(v, false)
		default:
			s = fmt.Sprint(v)
		}
		if err := x.enc.EncodeToken(xml.CharData([]byte(s))); err != nil {
			return err
		}
	}

	// End
	return x.enc.EncodeToken(xml.EndElement{Name: start.Name})
}

func (x *GXXmlWriter) writeEmptyElementWithAttrs(name string, attrs map[string]string) error {
	start := xml.StartElement{Name: xml.Name{Local: name}}
	for k, v := range attrs {
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: k}, Value: v})
	}
	// <name ...></name> (Encoder doesn't emit <name/> reliably with tokens; this is fine)
	if err := x.enc.EncodeToken(start); err != nil {
		return err
	}
	return x.enc.EncodeToken(xml.EndElement{Name: start.Name})
}

func (x *GXXmlWriter) writeArray(data any) error {
	// C# checks List<object>, GXArray, GXStructure
	var list []any

	switch v := data.(type) {
	case []any:
		list = v
	case types.GXArray:
		list = []any(v)
	case types.GXStructure:
		list = []any(v)
	default:
		return nil
	}

	for _, tmp := range list {
		switch t := tmp.(type) {
		case []byte:
			//TODO:
			if err := x.WriteElementObject("Item", t, enums.DataTypeNone, enums.DataTypeNone); err != nil {
				return err
			}
		case types.GXArray:
			// <Item Type="Array"> ... </Item>
			if err := x.startItemWithType(enums.DataTypeArray); err != nil {
				return err
			}
			if err := x.writeArray(t); err != nil {
				return err
			}
			if err := x.enc.EncodeToken(xml.EndElement{Name: xml.Name{Local: "Item"}}); err != nil {
				return err
			}
		case types.GXStructure:
			if err := x.startItemWithType(enums.DataTypeStructure); err != nil {
				return err
			}
			if err := x.writeArray(t); err != nil {
				return err
			}
			if err := x.enc.EncodeToken(xml.EndElement{Name: xml.Name{Local: "Item"}}); err != nil {
				return err
			}
		default:
			if err := x.WriteElementObject("Item", t, enums.DataTypeNone, enums.DataTypeNone); err != nil {
				return err
			}
		}
	}
	return nil
}

func (x *GXXmlWriter) startItemWithType(dt enums.DataType) error {
	start := xml.StartElement{
		Name: xml.Name{Local: "Item"},
		Attr: []xml.Attr{{Name: xml.Name{Local: "Type"}, Value: strconv.Itoa(int(dt))}},
	}
	return x.enc.EncodeToken(start)
}
