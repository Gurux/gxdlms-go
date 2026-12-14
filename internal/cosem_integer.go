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
	"fmt"
	"reflect"
	"strconv"

	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/types"
)

// setCosemInteger converts integral inputs without truncation. It writes only the
// value octets; SetData has already written the protocol type tag.
func setCosemInteger(buff *types.GXByteBuffer, dt enums.DataType, value any) error {
	bits := 0
	signed := false
	switch dt {
	case enums.DataTypeInt8:
		bits = 8
		signed = true
	case enums.DataTypeInt16:
		bits = 16
		signed = true
	case enums.DataTypeInt32:
		bits = 32
		signed = true
	case enums.DataTypeInt64:
		bits = 64
		signed = true
	case enums.DataTypeUint8, enums.DataTypeEnum:
		bits = 8
	case enums.DataTypeUint16:
		bits = 16
	case enums.DataTypeUint32:
		bits = 32
	case enums.DataTypeUint64:
		bits = 64
	default:
		return fmt.Errorf("invalid integer data type: %d", dt)
	}
	switch v := value.(type) {
	case types.GXEnum:
		value = v.Value
	case *types.GXEnum:
		if v == nil {
			return fmt.Errorf("nil enum value")
		}
		value = v.Value
	}
	var n int64
	var u uint64
	if text, ok := value.(string); ok {
		var err error
		if signed {
			n, err = strconv.ParseInt(text, 10, bits)
		} else {
			u, err = strconv.ParseUint(text, 10, bits)
		}
		if err != nil {
			return err
		}
	} else {
		v := reflect.ValueOf(value)
		if !v.IsValid() {
			return fmt.Errorf("invalid integer value: %T", value)
		}
		switch v.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			n = v.Int()
			if !signed {
				if n < 0 {
					return fmt.Errorf("unsigned integer out of range: %v", value)
				}
				u = uint64(n)
			}
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			u = v.Uint()
			if signed {
				if u > 1<<63-1 {
					return fmt.Errorf("signed integer out of range: %v", value)
				}
				n = int64(u)
			}
		default:
			return fmt.Errorf("invalid integer value: %T", value)
		}
		if signed {
			if bits < 64 && (n < -(int64(1)<<(bits-1)) || n > int64(1)<<(bits-1)-1) {
				return fmt.Errorf("signed integer out of range: %v", value)
			}
		} else if bits < 64 && u > uint64(1)<<bits-1 {
			return fmt.Errorf("unsigned integer out of range: %v", value)
		}
	}
	if signed {
		switch bits {
		case 8:
			return buff.SetUint8(uint8(int8(n)))
		case 16:
			return buff.SetInt16(int16(n))
		case 32:
			return buff.SetInt32(int32(n))
		default:
			return buff.SetInt64(n)
		}
	}
	switch bits {
	case 8:
		return buff.SetUint8(uint8(u))
	case 16:
		return buff.SetUint16(uint16(u))
	case 32:
		return buff.SetUint32(uint32(u))
	default:
		return buff.SetUint64(u)
	}
}
