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
	"fmt"
	"math"
	"reflect"
	"strings"

	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
)

// ErrInvalidLogicalName indicates that an OBIS logical name is not six decimal
// octets. Callers may match it with errors.Is.
var ErrInvalidLogicalName = errors.New(cosemEnglish["CosemInvalidLogicalName"])

func cosemReadIndices(g IGXDLMSBase, all bool) []int {
	var ret []int
	for i := 1; i <= g.GetAttributeCount(); i++ {
		if all || (i == 1 && g.Base().LogicalName() == "") || (i > 1 && g.Base().CanRead(i)) {
			ret = append(ret, i)
		}
	}
	return ret
}

func cosemSetLogicalName(g *GXDLMSObject, e *internal.ValueEventArgs) error {
	ln, err := helpers.ToLogicalName(e.Value)
	if err == nil {
		err = g.SetLogicalName(ln)
	}
	if err != nil {
		e.Error = enums.ErrorCodeUnmatchedType
	}
	return err
}

// cosemUint accepts decoded integral protocol values without truncation.
func cosemUint(value any, bits int) (uint64, error) {
	if v, ok := value.(types.GXEnum); ok {
		value = v.Value
	}
	if bits < 1 || bits > 64 {
		return 0, fmt.Errorf("invalid integer width: %d", bits)
	}
	v := reflect.ValueOf(value)
	var n uint64
	if !v.IsValid() {
		return 0, fmt.Errorf("invalid integer type: %T", value)
	}
	switch v.Kind() {
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		n = v.Uint()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if v.Int() < 0 {
			return 0, fmt.Errorf("unsigned integer out of range: %v", value)
		}
		n = uint64(v.Int())
	default:
		return 0, fmt.Errorf("invalid integer type: %T", value)
	}
	if bits < 64 && n > uint64(1)<<bits-1 {
		return 0, fmt.Errorf("unsigned integer out of range: %v", value)
	}
	return n, nil
}

func cosemInt(value any, bits int) (int64, error) {
	if bits < 1 || bits > 64 {
		return 0, fmt.Errorf("invalid integer width: %d", bits)
	}
	if v, ok := value.(types.GXEnum); ok {
		value = v.Value
	}
	v := reflect.ValueOf(value)
	var n int64
	if !v.IsValid() {
		return 0, fmt.Errorf("invalid integer type: %T", value)
	}
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n = v.Int()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if v.Uint() > math.MaxInt64 {
			return 0, fmt.Errorf("signed integer out of range: %v", value)
		}
		n = int64(v.Uint())
	default:
		return 0, fmt.Errorf("invalid integer type: %T", value)
	}
	if bits < 64 && (n < -(int64(1)<<(bits-1)) || n > int64(1)<<(bits-1)-1) {
		return 0, fmt.Errorf("signed integer out of range: %v", value)
	}
	return n, nil
}

func cosemArray(value any) ([]any, error) {
	switch v := value.(type) {
	case nil:
		return nil, nil
	case []any:
		return v, nil
	case types.GXArray:
		return []any(v), nil
	case types.GXStructure:
		return []any(v), nil
	default:
		return nil, fmt.Errorf("invalid collection type: %T", value)
	}
}

func cosemStructure(value any, count int) ([]any, error) {
	row, err := cosemArray(value)
	if err != nil {
		return nil, err
	}
	if len(row) != count {
		return nil, fmt.Errorf("invalid structure length: got %d, want %d", len(row), count)
	}
	return row, nil
}

func cosemBytes(value any) ([]byte, error) {
	if value == nil {
		return nil, nil
	}
	v, ok := value.([]byte)
	if !ok {
		return nil, fmt.Errorf("invalid octet string type: %T", value)
	}
	return append([]byte(nil), v...), nil
}

func cosemEncode(s *settings.GXDLMSSettings, dt enums.DataType, value any) ([]byte, error) {
	b := types.NewGXByteBuffer()
	if err := internal.SetData(s, b, dt, value); err != nil {
		return nil, err
	}
	return b.Array(), nil
}

func cosemReadHex(r *GXXmlReader, name string) ([]byte, error) {
	s, err := r.ReadElementContentAsString(name, "")
	if err != nil {
		return nil, err
	}
	return hex.DecodeString(strings.Join(strings.Fields(s), ""))
}

func cosemWriteHex(w *GXXmlWriter, name string, value []byte) error {
	return w.WriteElementString(name, strings.ToUpper(hex.EncodeToString(value)))
}

// cosemDateOctets strips the octet-string envelope from encoded date/time data.
func cosemDateOctets(s *settings.GXDLMSSettings, value any) ([]byte, error) {
	raw, err := cosemEncode(s, enums.DataTypeOctetString, value)
	if err != nil {
		return nil, err
	}
	if len(raw) < 2 || int(raw[1]) != len(raw)-2 {
		return nil, fmt.Errorf("invalid encoded date/time length: %d", len(raw))
	}
	return append([]byte(nil), raw[2:]...), nil
}
