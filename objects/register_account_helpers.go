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
	"reflect"
	"time"

	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
	"golang.org/x/text/language"
)

// registerAccountDate decodes date-time inputs without mutating caller event values.
func registerAccountDate(s *settings.GXDLMSSettings, value any) (types.GXDateTime, error) {
	if value == nil {
		return types.GXDateTime{}, nil
	}
	switch v := value.(type) {
	case string:
		dt, err := types.NewGXDateTimeFromString(v, nil)
		if err != nil {
			dt, err = types.NewGXDateTimeFromString(v, &language.AmericanEnglish)
		}
		if err != nil {
			return types.GXDateTime{}, err
		}
		return *dt, nil
	case time.Time:
		return *types.NewGXDateTimeFromTime(v), nil
	case []byte:
		if len(v) != 12 {
			return types.GXDateTime{}, enums.ErrorCodeUnmatchedType
		}
		parsed, err := internal.ChangeTypeFromByteArray(s, v, enums.DataTypeDateTime)
		if err != nil {
			return types.GXDateTime{}, err
		}
		switch dt := parsed.(type) {
		case types.GXDateTime:
			return dt, nil
		case *types.GXDateTime:
			if dt != nil {
				return *dt, nil
			}
		}
		return types.GXDateTime{}, enums.ErrorCodeUnmatchedType
	}
	ret, err := internal.Convert(value, enums.DataTypeDateTime)
	if err != nil {
		return types.GXDateTime{}, err
	}
	v, ok := ret.(types.GXDateTime)
	if !ok {
		return types.GXDateTime{}, enums.ErrorCodeUnmatchedType
	}
	return v, nil
}
func registerAccountBits(value any) (types.GXBitString, error) {
	switch v := value.(type) {
	case types.GXBitString:
		return v, nil
	case *types.GXBitString:
		if v != nil {
			return *v, nil
		}
	case string:
		b, err := types.NewGXBitStringFromString(v)
		if err == nil {
			return *b, nil
		}
		return types.GXBitString{}, err
	}
	return types.GXBitString{}, enums.ErrorCodeUnmatchedType
}
func registerScalerUnit(value any) (int8, enums.Unit, error) {
	if value == nil {
		return 0, enums.UnitNone, nil
	}
	f, err := cosemStructure(value, 2)
	if err != nil {
		return 0, 0, err
	}
	exp, err := cosemInt(f[0], 8)
	if err != nil {
		return 0, 0, err
	}
	unit, err := cosemUint(f[1], 8)
	return int8(exp), enums.Unit(unit), err
}
func registerScaledValue(value any, scaler float64) (any, error) {
	if value == nil || scaler == 1 {
		return value, nil
	}
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return float64(v.Int()) * scaler, nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return float64(v.Uint()) * scaler, nil
	case reflect.Float32, reflect.Float64:
		return v.Float() * scaler, nil
	}
	return value, nil
}

func registerInferredType(base *GXDLMSObject, index int, value any) (enums.DataType, error) {
	dt, err := base.GetDataType(index)
	if err == nil && dt == enums.DataTypeNone && value != nil {
		dt, err = internal.GetDLMSDataType(reflect.TypeOf(value))
		if dt == enums.DataTypeString {
			dt = enums.DataTypeNone
		}
	}
	return dt, err
}

func registerAccountAction(value any) (GXDLMSActionItem, error) {
	f, err := cosemStructure(value, 2)
	if err != nil {
		return GXDLMSActionItem{}, err
	}
	ln, err := helpers.ToLogicalName(f[0])
	if err != nil {
		return GXDLMSActionItem{}, err
	}
	selector, err := cosemUint(f[1], 16)
	return GXDLMSActionItem{LogicalName: ln, ScriptSelector: uint16(selector)}, err
}

func registerAccountTarget(s *settings.GXDLMSSettings, value any, withValue bool) (GXDLMSTarget, error) {
	size := 3
	if withValue {
		size = 4
	}
	f, err := cosemStructure(value, size)
	if err != nil {
		return GXDLMSTarget{}, err
	}
	id, err := cosemUint(f[0], 16)
	if err != nil {
		return GXDLMSTarget{}, err
	}
	ln, err := helpers.ToLogicalName(f[1])
	if err != nil {
		return GXDLMSTarget{}, err
	}
	index, err := cosemInt(f[2], 8)
	if err != nil {
		return GXDLMSTarget{}, err
	}
	target, err := cosemResolveObject(s, enums.ObjectType(id), ln)
	if err != nil {
		return GXDLMSTarget{}, err
	}
	ret := GXDLMSTarget{Target: target, AttributeIndex: uint8(index)}
	if withValue {
		ret.Value = f[3]
	}
	return ret, nil
}

func registerAccountWriteDate(w *GXXmlWriter, name string, value *types.GXDateTime) error {
	if value == nil {
		return w.WriteElementString(name, nil)
	}
	return w.WriteElementString(name, *value)
}
