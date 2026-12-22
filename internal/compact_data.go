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
package internal

import (
	"errors"
	"fmt"
	"io"
	"strings"

	common "github.com/Gurux/gxcommon-go"
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
)

// ReadCompactValue decodes one untagged value using a caller-owned value budget.
// The budget bounds nested allocations; malformed values return an error and
// incomplete scalars return io.ErrUnexpectedEOF.
func ReadCompactValue(kind enums.DataType, data *types.GXByteBuffer, budget *int) (any, error) {
	if budget == nil {
		return nil, common.ErrInvalidArgument
	}
	return (compactDescription{kind: kind}).decode(data, budget)
}

// getCompactArray only consumes input after the descriptor and declared payload
// are available. The private cursor prevents partial frames changing state.
func getCompactArray(s *settings.GXDLMSSettings, data *types.GXByteBuffer, info *GXDataInfo) (any, error) {
	start := data.Position()
	raw, err := data.SubArray(start, data.Available())
	if err != nil {
		return nil, err
	}
	input := types.NewGXByteBufferWithData(raw)
	descriptor, err := parseCompactDescription(input, info.depth)
	if err != nil {
		if errors.Is(err, io.ErrUnexpectedEOF) {
			info.Complete = false
			return nil, nil
		}
		return nil, err
	}
	if descriptor.kind == enums.DataTypeArray {
		return nil, common.ErrInvalidArgument
	}
	length, err := compactObjectCount(input)
	if err != nil {
		if errors.Is(err, io.ErrUnexpectedEOF) {
			info.Complete = false
			return nil, nil
		}
		return nil, err
	}
	if length < 0 {
		return nil, common.ErrInvalidArgument
	}
	if length > input.Available() {
		info.Complete = false
		return nil, nil
	}
	payload, err := input.SubArray(input.Position(), length)
	if err != nil {
		return nil, err
	}
	if length > 0 && compactMinimumSize(descriptor) == 0 {
		return nil, common.ErrInvalidArgument
	}
	contents := types.NewGXByteBufferWithData(payload)
	rows := []any{}
	budget := 1 << 20
	for contents.Available() > 0 {
		before := contents.Position()
		v, err := descriptor.decode(contents, &budget)
		if err != nil {
			return nil, err
		}
		if contents.Position() == before {
			return nil, common.ErrInvalidArgument
		}
		rows = append(rows, v)
	}
	if err := data.SetPosition(start + input.Position() + length); err != nil {
		return nil, err
	}
	info.Complete = true
	if info.Xml != nil {
		appendCompactXML(info, descriptor, payload, rows)
	}
	if descriptor.kind == enums.DataTypeStructure {
		return types.GXStructure(rows), nil
	}
	return types.GXArray(rows), nil
}

// compactObjectCount distinguishes incomplete count octets from malformed
// length headers without advancing the cursor on a partial header.
func compactObjectCount(data *types.GXByteBuffer) (int, error) {
	if data.Available() == 0 {
		return 0, io.ErrUnexpectedEOF
	}
	header, err := data.Uint8At(data.Position())
	if err != nil {
		return 0, err
	}
	width := 1
	if header >= 0x80 {
		switch header {
		case 0x81:
			width = 2
		case 0x82:
			width = 3
		case 0x84:
			width = 5
		default:
			return 0, common.ErrInvalidArgument
		}
	}
	if data.Available() < width {
		return 0, io.ErrUnexpectedEOF
	}
	n, err := types.GetObjectCount(data)
	if err != nil {
		return 0, err
	}
	if n < 0 {
		return 0, common.ErrInvalidArgument
	}
	return n, nil
}

// compactDescription stores an unexpanded type description. Keeping array counts
// separate from their element type prevents allocation based on template counts.
type compactDescription struct {
	kind     enums.DataType
	count    int
	children []compactDescription
}

// DecodeCompactData decodes the compact-data object's template and untagged
// buffer. Structure rows use types.GXStructure; nested arrays use types.GXArray.
// Empty input returns an empty slice. Malformed, oversized or excessively nested
// templates return common.ErrInvalidArgument; truncated contents return io.ErrUnexpectedEOF.
// Decoding is bounded to 64 template levels, 65,536 descriptor nodes and
// 1,048,576 total decoded values, including nested containers.
func DecodeCompactData(template, buffer []byte) ([]any, error) {
	if len(template) == 0 || len(buffer) == 0 {
		return []any{}, nil
	}
	input := types.NewGXByteBufferWithData(template)
	description, err := parseCompactDescription(input, 0)
	if err != nil {
		return nil, err
	}
	if input.Available() != 0 || description.kind == enums.DataTypeArray {
		return nil, common.ErrInvalidArgument
	}
	if compactMinimumSize(description) == 0 {
		return nil, common.ErrInvalidArgument
	}
	data := types.NewGXByteBufferWithData(buffer)
	rows := make([]any, 0)
	budget := 1 << 20
	for data.Available() != 0 {
		start := data.Position()
		value, err := description.decode(data, &budget)
		if err != nil {
			return nil, err
		}
		if data.Position() == start {
			return nil, common.ErrInvalidArgument
		}
		rows = append(rows, value)
	}
	return rows, nil
}

func parseCompactDescription(data *types.GXByteBuffer, depth int) (compactDescription, error) {
	budget := 1 << 16
	return parseCompactDescriptionBounded(data, depth, &budget)
}

func parseCompactDescriptionBounded(data *types.GXByteBuffer, depth int, budget *int) (compactDescription, error) {
	if depth >= 64 || *budget == 0 {
		return compactDescription{}, common.ErrInvalidArgument
	}
	*budget--
	tag, err := data.Uint8()
	if err != nil {
		return compactDescription{}, io.ErrUnexpectedEOF
	}
	ret := compactDescription{kind: enums.DataType(tag)}
	switch ret.kind {
	case enums.DataTypeStructure:
		count, err := compactObjectCount(data)
		if err != nil {
			return ret, err
		}
		if count > data.Available() {
			return ret, io.ErrUnexpectedEOF
		}
		if count > *budget {
			return ret, common.ErrInvalidArgument
		}
		ret.count = count
		ret.children = make([]compactDescription, count)
		for i := range ret.children {
			ret.children[i], err = parseCompactDescriptionBounded(data, depth+1, budget)
			if err != nil {
				return ret, err
			}
		}
	case enums.DataTypeArray:
		count, err := data.Uint16()
		if err != nil {
			return ret, io.ErrUnexpectedEOF
		}
		ret.count = int(count)
		if count != 0 {
			child, err := parseCompactDescriptionBounded(data, depth+1, budget)
			if err != nil {
				return ret, err
			}
			ret.children = []compactDescription{child}
		}
	case enums.DataTypeNone, enums.DataTypeBoolean, enums.DataTypeBitString, enums.DataTypeInt8, enums.DataTypeInt16, enums.DataTypeInt32, enums.DataTypeInt64, enums.DataTypeUint8, enums.DataTypeUint16, enums.DataTypeUint32, enums.DataTypeUint64, enums.DataTypeEnum, enums.DataTypeFloat32, enums.DataTypeFloat64, enums.DataTypeString, enums.DataTypeStringUTF8, enums.DataTypeOctetString, enums.DataTypeBcd, enums.DataTypeDate, enums.DataTypeTime, enums.DataTypeDateTime, enums.DataTypeDeltaInt8, enums.DataTypeDeltaInt16, enums.DataTypeDeltaInt32, enums.DataTypeDeltaUint8, enums.DataTypeDeltaUint16, enums.DataTypeDeltaUint32:
	default:
		return ret, common.ErrInvalidArgument
	}
	return ret, nil
}

func compactMinimumSize(d compactDescription) int {
	switch d.kind {
	case enums.DataTypeNone:
		return 0
	case enums.DataTypeStructure:
		for _, child := range d.children {
			if compactMinimumSize(child) > 0 {
				return 1
			}
		}
		return 0
	default:
		return 1
	}
}

func (d compactDescription) decode(data *types.GXByteBuffer, budget *int) (any, error) {
	if *budget <= 0 {
		return nil, common.ErrInvalidArgument
	}
	*budget--
	switch d.kind {
	case enums.DataTypeNone:
		return nil, nil
	case enums.DataTypeStructure:
		if len(d.children) > *budget {
			return nil, common.ErrInvalidArgument
		}
		value := make(types.GXStructure, len(d.children))
		for i, child := range d.children {
			item, err := child.decode(data, budget)
			if err != nil {
				return nil, err
			}
			value[i] = item
		}
		return value, nil
	case enums.DataTypeArray:
		count, err := compactObjectCount(data)
		if err != nil {
			return nil, err
		}
		if count != d.count || count > *budget {
			return nil, common.ErrInvalidArgument
		}
		value := make(types.GXArray, count)
		for i := range value {
			item, err := d.children[0].decode(data, budget)
			if err != nil {
				return nil, err
			}
			value[i] = item
		}
		return value, nil
	case enums.DataTypeOctetString, enums.DataTypeString, enums.DataTypeStringUTF8:
		count, err := compactObjectCount(data)
		if err != nil {
			return nil, err
		}
		if count > data.Available() {
			return nil, io.ErrUnexpectedEOF
		}
		value := make([]byte, count)
		if err = data.Get(value); err != nil {
			return nil, err
		}
		if d.kind == enums.DataTypeOctetString {
			return value, nil
		}
		return string(value), nil
	default:
		if width := GetDataTypeSize(d.kind); width > 0 && data.Available() < width {
			return nil, io.ErrUnexpectedEOF
		}
		info := GXDataInfo{Type: d.kind}
		value, err := GetData(nil, data, &info)
		if err != nil {
			return nil, err
		}
		if !info.Complete {
			return nil, io.ErrUnexpectedEOF
		}
		return value, nil
	}
}

// CompactDataTypes returns a template's nested data types using GXStructure and
// GXArray containers. Array descriptions contain one element description and
// their fixed count is available through the template bytes.
func CompactDataTypes(template []byte) ([]any, error) {
	if len(template) == 0 {
		return []any{}, nil
	}
	input := types.NewGXByteBufferWithData(template)
	description, err := parseCompactDescription(input, 0)
	if err != nil {
		return nil, err
	}
	if input.Available() != 0 {
		return nil, common.ErrInvalidArgument
	}
	if description.kind == enums.DataTypeStructure {
		value := description.dataTypes().(types.GXStructure)
		return []any(value), nil
	}
	return []any{description.dataTypes()}, nil
}
func (d compactDescription) dataTypes() any {
	switch d.kind {
	case enums.DataTypeStructure:
		value := make(types.GXStructure, len(d.children))
		for i, child := range d.children {
			value[i] = child.dataTypes()
		}
		return value
	case enums.DataTypeArray:
		value := make(types.GXArray, 0, 1)
		if len(d.children) != 0 {
			value = append(value, d.children[0].dataTypes())
		}
		return value
	default:
		return d.kind
	}
}

// appendCompactXML renders the descriptor independently of row values, preserving
// the encoded type and fixed array counts when an XML translator is attached.
func appendCompactXML(info *GXDataInfo, description compactDescription, payload []byte, rows []any) {
	x := info.Xml
	x.AppendStartTag(settings.DataTypeOffset+int(enums.DataTypeCompactArray), "", "", false)
	x.AppendStartTag(int(TranslatorTagsContentsDescription), "", "", false)
	var descriptor func(compactDescription)
	descriptor = func(d compactDescription) {
		tag := settings.DataTypeOffset + int(d.kind)
		if d.kind != enums.DataTypeArray && d.kind != enums.DataTypeStructure {
			x.AppendEmptyTag(tag)
			return
		}
		x.AppendStartTag(tag, "", "", false)
		if d.kind == enums.DataTypeArray {
			for i := 0; i < d.count; i++ {
				descriptor(d.children[0])
			}
		} else {
			for _, child := range d.children {
				descriptor(child)
			}
		}
		x.AppendEndTag(tag, false)
	}
	if description.kind == enums.DataTypeStructure {
		for _, child := range description.children {
			descriptor(child)
		}
	} else {
		descriptor(description)
	}
	x.AppendEndTag(int(TranslatorTagsContentsDescription), false)
	x.AppendStartTag(int(TranslatorTagsArrayContents), "", "", true)
	if x.OutputType() == enums.TranslatorOutputTypeStandardXML {
		x.AppendString(types.ToHex(payload, true))
	} else {
		var text func(any) string
		text = func(v any) string {
			switch value := v.(type) {
			case []byte:
				return types.ToHex(value, true)
			case types.GXStructure:
				values := make([]string, len(value))
				for i, child := range value {
					values[i] = text(child)
				}
				return strings.Join(values, ";")
			case types.GXArray:
				values := make([]string, len(value))
				for i, child := range value {
					values[i] = text(child)
				}
				return strings.Join(values, ";")
			default:
				return fmt.Sprint(v)
			}
		}
		values := make([]string, len(rows))
		for i, row := range rows {
			values[i] = text(row)
		}
		separator := ";"
		if description.kind == enums.DataTypeStructure {
			separator = "\r\n"
		}
		x.AppendString(strings.Join(values, separator))
	}
	x.AppendEndTag(int(TranslatorTagsArrayContents), true)
	x.AppendEndTag(settings.DataTypeOffset+int(enums.DataTypeCompactArray), false)
}
