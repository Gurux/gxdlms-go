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
	"encoding/hex"
	"errors"
	"reflect"
	"strconv"
	"strings"

	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
)

// errLPWANInvalidValue reports a malformed typed protocol value.
var errLPWANInvalidValue = errors.New(enums.ErrorCodeUnmatchedType.String())

// lpwanEmptyBits returns an empty mask with a defined bit count.
func lpwanEmptyBits() *types.GXBitString { v, _ := types.NewGXBitStringFromString(""); return v }

// lpwanDecode constructs a typed value before committing any changes to its owner.
func lpwanDecode[T any](value any) (T, error) {
	var result T
	err := lpwanAssign(reflect.ValueOf(&result).Elem(), value)
	return result, err
}

// lpwanAssign validates the fixed record field order shared by these interfaces.
func lpwanAssign(dst reflect.Value, value any) error {
	invalid := errLPWANInvalidValue
	if dst.Type() == reflect.TypeOf(GXWiSunExcludedChannels{}) {
		var v GXWiSunExcludedChannels
		if value == nil {
			dst.Set(reflect.ValueOf(v))
			return nil
		}
		switch b := value.(type) {
		case *types.GXBitString:
			v.Mask = b
		case types.GXBitString:
			v.Mask = &b
		case string:
			var err error
			v.Mask, err = types.NewGXBitStringFromString(b)
			if err != nil {
				return err
			}
		default:
			a, err := cosemArray(value)
			if err != nil || len(a) != 2 {
				return invalid
			}
			n, err := cosemInt(a[0], 8)
			if err != nil {
				return err
			}
			v.Ranges, err = lpwanDecode[[]GXWiSunChannelRange](a[1])
			if err != nil {
				return err
			}
			if n != int64(len(v.Ranges)) || n > 127 {
				return invalid
			}
		}
		dst.Set(reflect.ValueOf(v))
		return nil
	}
	if dst.Type() == reflect.TypeOf((*types.GXBitString)(nil)) {
		switch v := value.(type) {
		case *types.GXBitString:
			if v == nil {
				return invalid
			}
			dst.Set(reflect.ValueOf(v))
			return nil
		case types.GXBitString:
			dst.Set(reflect.ValueOf(&v))
			return nil
		case string:
			b, err := types.NewGXBitStringFromString(v)
			if err != nil {
				return err
			}
			dst.Set(reflect.ValueOf(b))
			return nil
		}
		return invalid
	}
	if dst.Type() == reflect.TypeOf((*types.GXDateTime)(nil)) {
		switch v := value.(type) {
		case *types.GXDateTime:
			if v == nil {
				return invalid
			}
			dst.Set(reflect.ValueOf(v))
			return nil
		case types.GXDateTime:
			dst.Set(reflect.ValueOf(&v))
			return nil
		case []byte:
			d, err := internal.ChangeTypeFromByteArray(nil, v, enums.DataTypeDateTime)
			if err != nil {
				return err
			}
			return lpwanAssign(dst, d)
		case string:
			d, err := types.NewGXDateTimeFromString(v, nil)
			if err != nil {
				return err
			}
			dst.Set(reflect.ValueOf(d))
			return nil
		}
		return invalid
	}
	if e, ok := value.(types.GXEnum); ok {
		value = e.Value
	}
	switch dst.Kind() {
	case reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		n, err := cosemUint(value, dst.Type().Bits())
		if err != nil {
			return err
		}
		dst.SetUint(n)
	case reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n, err := cosemInt(value, dst.Type().Bits())
		if err != nil {
			return err
		}
		dst.SetInt(n)
	case reflect.Bool:
		v, ok := value.(bool)
		if !ok {
			return invalid
		}
		dst.SetBool(v)
	case reflect.String:
		v, ok := value.(string)
		if !ok {
			return invalid
		}
		dst.SetString(v)
	case reflect.Interface:
		if value == nil {
			dst.SetZero()
		} else {
			dst.Set(reflect.ValueOf(value))
		}
	case reflect.Slice:
		if value == nil && dst.Type().Elem().Kind() != reflect.Uint8 {
			return invalid
		}
		if dst.Type().Elem().Kind() == reflect.Uint8 {
			v, ok := value.([]byte)
			if !ok {
				return invalid
			}
			dst.SetBytes(append([]byte{}, v...))
			return nil
		}
		a, err := cosemArray(value)
		if err != nil {
			return err
		}
		v := reflect.MakeSlice(dst.Type(), len(a), len(a))
		for i, item := range a {
			if err := lpwanAssign(v.Index(i), item); err != nil {
				return err
			}
		}
		dst.Set(v)
	case reflect.Struct:
		a, err := cosemArray(value)
		if err != nil || len(a) != dst.NumField() {
			return invalid
		}
		v := reflect.New(dst.Type()).Elem()
		for i, item := range a {
			if err := lpwanAssign(v.Field(i), item); err != nil {
				return err
			}
		}
		if dst.Type() == reflect.TypeOf(GXLoRaWanModemVersions{}) {
			for _, item := range a {
				switch item.(type) {
				case string, []byte:
				default:
					return invalid
				}
			}
		}
		dst.Set(v)
	default:
		return invalid
	}
	return nil
}

// lpwanNative preserves enum widths and structure-versus-array distinctions.
func lpwanNative(value any) (any, error) {
	switch v := value.(type) {
	case GXWiSunExcludedChannels:
		if v.Mask != nil && v.Ranges != nil {
			return nil, errLPWANInvalidValue
		}
		if v.Mask != nil {
			return v.Mask, nil
		}
		if v.Ranges == nil {
			return nil, nil
		}
		if len(v.Ranges) > 127 {
			return nil, errLPWANInvalidValue
		}
		a, err := lpwanNative(v.Ranges)
		return types.GXStructure{int8(len(v.Ranges)), a}, err
	case GXLoRaWanModemVersions:
		fields := []any{v.HardwareVersion, v.SoftwareVersion, v.RegionalParametersVersion, v.ProtocolVersion}
		for _, f := range fields {
			switch f.(type) {
			case []byte, string:
			default:
				return nil, errLPWANInvalidValue
			}
		}
		return types.GXStructure(fields), nil
	case *types.GXDateTime, types.GXDateTime, *types.GXBitString, types.GXBitString, types.GXEnum, GXSchcTargetValue, *GXSchcTargetValue, types.GXArray, types.GXStructure:
		return value, nil
	}
	if value == nil {
		return nil, nil
	}
	v := reflect.ValueOf(value)
	if v.Kind() == reflect.Uint8 && v.Type().PkgPath() == "github.com/Gurux/gxdlms-go/enums" {
		return types.GXEnum{Value: uint8(v.Uint())}, nil
	}
	switch v.Kind() {
	case reflect.Struct:
		a := make(types.GXStructure, v.NumField())
		for i := range a {
			n, err := lpwanNative(v.Field(i).Interface())
			if err != nil {
				return nil, err
			}
			a[i] = n
		}
		return a, nil
	case reflect.Slice:
		if v.Type().Elem().Kind() == reflect.Uint8 {
			return value, nil
		}
		a := make(types.GXArray, v.Len())
		for i := range a {
			n, err := lpwanNative(v.Index(i).Interface())
			if err != nil {
				return nil, err
			}
			a[i] = n
		}
		return a, nil
	}
	return value, nil
}

// lpwanType handles Gurux wrapper types absent from the shared type inference.
func lpwanType(value any) (enums.DataType, error) {
	switch v := value.(type) {
	case types.GXEnum:
		return enums.DataTypeEnum, nil
	case types.GXDateTime, *types.GXDateTime:
		return enums.DataTypeDateTime, nil
	case GXSchcTargetValue:
		return v.Type, nil
	case *GXSchcTargetValue:
		if v == nil {
			return enums.DataTypeNone, errLPWANInvalidValue
		}
		return v.Type, nil
	}
	return internal.GetDLMSDataType(reflect.TypeOf(value))
}

// lpwanEncode recursively encodes wrappers, preserving non-byte-aligned bit masks.
func lpwanEncode(s *settings.GXDLMSSettings, dt enums.DataType, value any) ([]byte, error) {
	b := types.NewGXByteBuffer()
	if err := lpwanWrite(s, b, dt, value); err != nil {
		return nil, err
	}
	return b.Array(), nil
}

// lpwanWrite writes an A-XDR value after preserving its explicit CHOICE tag.
func lpwanWrite(s *settings.GXDLMSSettings, b *types.GXByteBuffer, dt enums.DataType, value any) error {
	if v, ok := value.(*GXSchcTargetValue); ok {
		if v == nil {
			return errLPWANInvalidValue
		}
		return lpwanWrite(s, b, v.Type, v.Value)
	}
	if v, ok := value.(GXSchcTargetValue); ok {
		return lpwanWrite(s, b, v.Type, v.Value)
	}
	if dt == enums.DataTypeBcd {
		n, err := cosemInt(value, 8)
		if err != nil {
			u, e := cosemUint(value, 8)
			if e != nil {
				return err
			}
			n = int64(u)
		}
		if err = b.SetUint8(uint8(dt)); err != nil {
			return err
		}
		return b.SetUint8(uint8(n))
	}
	if dt == enums.DataTypeDateTime {
		return internal.SetData(s, b, dt, value)
	}
	if dt == enums.DataTypeBitString {
		var bits string
		switch v := value.(type) {
		case string:
			bits = v
		case *types.GXBitString:
			if v == nil {
				return errLPWANInvalidValue
			}
			bits = v.String()
		case types.GXBitString:
			bits = v.String()
		default:
			return errLPWANInvalidValue
		}
		data := make([]byte, (len(bits)+7)/8)
		for i, c := range bits {
			if c != '0' && c != '1' {
				return errLPWANInvalidValue
			}
			if c == '1' {
				data[i/8] |= 1 << uint(7-i%8)
			}
		}
		if err := b.SetUint8(uint8(dt)); err != nil {
			return err
		}
		if err := types.SetObjectCount(len(bits), b); err != nil {
			return err
		}
		return b.Set(data)
	}
	if dt == enums.DataTypeCompactArray {
		v, ok := value.([]byte)
		if !ok || len(v) < 3 || v[0] != byte(dt) {
			return errLPWANInvalidValue
		}
		check := types.NewGXByteBufferWithData(v)
		info := &internal.GXDataInfo{}
		if _, err := internal.GetData(s, check, info); err != nil {
			return err
		}
		if !info.Complete || check.Available() != 0 {
			return errLPWANInvalidValue
		}
		return b.Set(v)
	}
	if dt == enums.DataTypeArray || dt == enums.DataTypeStructure {
		a, err := cosemArray(value)
		if err != nil {
			return err
		}
		if err = b.SetUint8(uint8(dt)); err != nil {
			return err
		}
		if err = types.SetObjectCount(len(a), b); err != nil {
			return err
		}
		for _, v := range a {
			t, err := lpwanType(v)
			if err != nil {
				return err
			}
			if err = lpwanWrite(s, b, t, v); err != nil {
				return err
			}
		}
		return nil
	}
	if v, ok := value.(types.GXEnum); ok {
		value = v.Value
	}
	if dt == enums.DataTypeBitString {
		switch v := value.(type) {
		case *types.GXBitString:
			if v == nil {
				return errLPWANInvalidValue
			}
			value = v.String()
		case types.GXBitString:
			value = v.String()
		}
	}
	return internal.SetData(s, b, dt, value)
}

// lpwanResetParameter accepts only the integral zero representations in the reference.
func lpwanResetParameter(value any) bool {
	switch value.(type) {
	case int8, uint8, int16, uint16, int32, int:
		n, err := cosemInt(value, 32)
		return err == nil && n == 0
	}
	return false
}

// lpwanWriteXML retains nested item types in the existing XML representation.
func lpwanWriteXML(w *GXXmlWriter, name string, value any, dt, ui enums.DataType) error {
	if dt == enums.DataTypeArray || dt == enums.DataTypeStructure {
		a, err := cosemArray(value)
		if err != nil {
			return err
		}
		if err = w.WriteStartElementWithAttrs(name, map[string]string{"Type": strconv.Itoa(int(dt))}); err != nil {
			return err
		}
		for _, v := range a {
			t, err := lpwanType(v)
			if err != nil {
				return err
			}
			if err = lpwanWriteXML(w, "Item", v, t, t); err != nil {
				return err
			}
		}
		return w.WriteEndElement()
	}
	if v, ok := value.(types.GXEnum); ok {
		value = v.Value
	}
	switch v := value.(type) {
	case *types.GXBitString:
		value = v.String()
	case types.GXBitString:
		value = v.String()
	}
	return w.WriteElementObject(name, value, dt, ui)
}

// lpwanWriteChoiceXML stores canonical A-XDR hexadecimal for arbitrary target CHOICE values.
func lpwanWriteChoiceXML(w *GXXmlWriter, name string, value any) error {
	v, err := lpwanEncode(nil, enums.DataTypeArray, value)
	if err != nil {
		return err
	}
	return w.WriteElementString(name, strings.ToUpper(hex.EncodeToString(v)))
}

// lpwanReadChoiceXML restores complete canonical A-XDR compression rules from XML.
func lpwanReadChoiceXML(r *GXXmlReader, name string) (any, error) {
	s, err := r.ReadElementContentAsString(name, "")
	if err != nil {
		return nil, err
	}
	data, err := hex.DecodeString(strings.ReplaceAll(s, " ", ""))
	if err != nil {
		return nil, err
	}
	b := types.NewGXByteBufferWithData(data)
	v, err := lpwanReadChoice(b)
	if err != nil {
		return nil, err
	}
	if b.Available() != 0 {
		return nil, errLPWANInvalidValue
	}
	return v, nil
}

// lpwanReadChoice decodes recursively while retaining otherwise ambiguous wire alternatives.
func lpwanReadChoice(b *types.GXByteBuffer) (any, error) {
	start := b.Position()
	tag, err := b.Uint8()
	if err != nil {
		return nil, err
	}
	dt := enums.DataType(tag)
	if dt == enums.DataTypeArray || dt == enums.DataTypeStructure {
		n, err := types.GetObjectCount(b)
		if err != nil {
			return nil, err
		}
		if n > b.Available() {
			return nil, errLPWANInvalidValue
		}
		a := make([]any, n)
		for i := range a {
			a[i], err = lpwanReadChoice(b)
			if err != nil {
				return nil, err
			}
		}
		if dt == enums.DataTypeArray {
			return types.GXArray(a), nil
		}
		return types.GXStructure(a), nil
	}
	if err = b.SetPosition(start); err != nil {
		return nil, err
	}
	info := &internal.GXDataInfo{}
	v, err := internal.GetData(nil, b, info)
	if err != nil {
		return nil, err
	}
	if !info.Complete {
		return nil, errLPWANInvalidValue
	}
	if dt == enums.DataTypeStringUTF8 || dt == enums.DataTypeBcd {
		return GXSchcTargetValue{Type: dt, Value: v}, nil
	}
	if dt == enums.DataTypeCompactArray {
		return GXSchcTargetValue{Type: dt, Value: append([]byte{}, b.Array()[start:b.Position()]...)}, nil
	}
	return v, nil
}
