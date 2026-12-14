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
	"fmt"
	"strconv"
	"strings"

	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
)

// plcBool accepts the decoded COSEM boolean representation.
func plcBool(value any) (bool, error) {
	if v, ok := value.(bool); ok {
		return v, nil
	}
	return false, fmt.Errorf("invalid COSEM boolean: %T", value)
}

// plcHex decodes the reference hexadecimal XML representation.
func plcHex(value string) ([]byte, error) {
	return hex.DecodeString(strings.Join(strings.Fields(value), ""))
}

// plcReadBool accepts both C# numeric and Go boolean XML, including omitted defaults.
func plcReadBool(reader *GXXmlReader, name string, def bool) (bool, error) {
	fallback := "0"
	if def {
		fallback = "1"
	}
	v, err := reader.ReadElementContentAsString(name, fallback)
	if err != nil {
		return false, err
	}
	return strconv.ParseBool(v)
}

// plcBitString validates the textual bit sequence without the permissive legacy constructor.
func plcBitString(value string) (*types.GXBitString, error) {
	b := make([]byte, (len(value)+7)/8)
	for i, c := range value {
		if c != '0' && c != '1' {
			return nil, fmt.Errorf("invalid PLC bit string")
		}
		if c == '1' {
			b[i/8] |= 1 << uint(7-i%8)
		}
	}
	return types.NewGXBitString(b, (8-len(value)%8)%8)
}

// plcU8 converts a decoded integral value without truncation.
func plcU8(value any) (uint8, error) { v, err := cosemUint(value, 8); return uint8(v), err }

// plcU16 converts a decoded integral value without truncation.
func plcU16(value any) (uint16, error) { v, err := cosemUint(value, 16); return uint16(v), err }

// plcU32 converts a decoded integral value without truncation.
func plcU32(value any) (uint32, error) { v, err := cosemUint(value, 32); return uint32(v), err }

// plcI8 converts a decoded signed value without truncation.
func plcI8(value any) (int8, error) { v, err := cosemInt(value, 8); return int8(v), err }

// plcTextBits retains the public textual representation while checking the wire value.
func plcTextBits(value any) (string, error) {
	var v string
	switch x := value.(type) {
	case string:
		v = x
	case types.GXBitString:
		v = x.String()
	case *types.GXBitString:
		if x == nil {
			return "", fmt.Errorf("nil PLC bit string")
		}
		v = x.String()
	default:
		return "", fmt.Errorf("invalid PLC bit string: %T", value)
	}
	_, err := plcBitString(v)
	return v, err
}

// plcRows encodes rows with explicit protocol widths, including all container tags.
func plcRows(s *settings.GXDLMSSettings, rows [][]any, dts []enums.DataType) ([]byte, error) {
	var b types.GXByteBuffer
	if err := b.SetUint8(uint8(enums.DataTypeArray)); err != nil {
		return nil, err
	}
	if err := types.SetObjectCount(len(rows), &b); err != nil {
		return nil, err
	}
	for _, r := range rows {
		if len(r) != len(dts) {
			return nil, fmt.Errorf("invalid PLC row length: %d", len(r))
		}
		if err := b.SetUint8(uint8(enums.DataTypeStructure)); err != nil {
			return nil, err
		}
		if err := types.SetObjectCount(len(r), &b); err != nil {
			return nil, err
		}
		for i, v := range r {
			if err := internal.SetData(s, &b, dts[i], v); err != nil {
				return nil, err
			}
		}
	}
	return b.Array(), nil
}
