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
	"errors"
	"fmt"
	"strings"
)

// GXBitString represents an ASN.1 BIT STRING.
//
// The bit string is stored as a byte slice and a padBits count indicates how many
// bits at the end are unused and should be ignored.
type GXBitString struct {
	// Number of extra bits at the end of the string.
	padBits int

	// Bit string bytes.
	value []byte
}

// NewGXBitStringFromString creates a bit string value from a string of '0' and '1' characters.
//
// Invalid characters return an error. Bits are packed most-significant first.
func NewGXBitStringFromString(value string) (*GXBitString, error) {
	data := make([]byte, (len(value)+7)/8)
	for i, c := range []byte(value) {
		switch c {
		case '0':
		case '1':
			data[i/8] |= 1 << uint(7-i%8)
		default:
			return nil, fmt.Errorf("invalid bit character at offset %d", i)
		}
	}
	return &GXBitString{value: data, padBits: (8 - len(value)%8) % 8}, nil
}

// NewGXBitString creates a GXBitString from raw bytes and a pad bit count.
func NewGXBitString(value []byte, padBits int) (*GXBitString, error) {
	if padBits < 0 || padBits > 7 || (len(value) == 0 && padBits != 0) {
		return nil, errors.New("invalid bit-string padding")
	}
	return &GXBitString{value: append([]byte(nil), value...), padBits: padBits}, nil
}

// NewGXBitStringFromByteArray creates a GXBitString from an ASN.1 BIT STRING encoded value.
//
// The first byte is treated as the pad bit count, and the remaining bytes are the bit string.
func NewGXBitStringFromByteArray(value []byte) (*GXBitString, error) {
	if len(value) == 0 {
		return nil, errors.New("missing bit-string padding")
	}
	padBits := int(value[0])
	return NewGXBitString(value[1:], padBits)
}

// NewGXBitStringFromInteger creates a GXBitString from an integer value.
//
// The integer bits are converted into a bit string. padCount specifies the total
// number of bits to include, and any unused bits at the end are represented using padBits.
func NewGXBitStringFromInteger(value int, padCount int) (*GXBitString, error) {
	if padCount < 0 {
		return nil, errors.New("negative bit-string length")
	}
	padBits := (8 - padCount%8) % 8
	arr := make([]byte, (padCount+7)/8)
	for pos := 0; pos != len(arr); pos++ {
		arr[pos] = SwapBits(byte(value))
		value >>= 8
	}
	return &GXBitString{value: arr, padBits: padBits}, nil
}

// PadBits returns the number of unused bits at the end of the bit string.
func (g *GXBitString) PadBits() int {
	return g.padBits
}

// SetPadBits sets the number of unused bits at the end of the bit string.
func (g *GXBitString) SetPadBits(value int) error {
	if value < 0 || value > 7 || (len(g.value) == 0 && value != 0) {
		return errors.New("PadBits")
	}
	g.padBits = value
	return nil
}

// Value returns the underlying byte slice of the bit string.
func (g *GXBitString) Value() []byte {
	return g.value
}

// Length returns the number of valid bits in the bit string.
func (g *GXBitString) Length() int {
	if len(g.value) == 0 {
		return 0
	}
	return (8 * len(g.value)) - g.padBits
}

// AppendZeros appends 'count' zero characters to the provided string builder.
func (g *GXBitString) AppendZeros(sb *strings.Builder, count int) {
	for pos := 0; pos != count; pos++ {
		sb.WriteString("0")
	}
}

// String returns the meaningful bits as a string of zero and one characters.
func (g *GXBitString) String() string {
	if len(g.value) == 0 {
		return ""
	}
	return g.ToString(false)
}

// ToBitString appends a bitstring to a string builder.
func ToBitString(sb *strings.Builder, value byte, count int) {
	if count > 0 {
		if count > 8 {
			count = 8
		}
		for pos := 7; pos > 8-count-1; pos-- {
			if (value & (1 << uint(pos))) != 0 {
				sb.WriteByte('1')
			} else {
				sb.WriteByte('0')
			}
		}
	}
}

// ToString converts the bit string into a textual representation of '0' and '1'.
//
// If showBits is true, the output is prefixed with the bit count (e.g., "8 bit 01010101").
func (g *GXBitString) ToString(showBits bool) string {
	if len(g.value) == 0 {
		return ""
	}
	sb := strings.Builder{}
	sb.Grow(8 * len(g.value))
	for _, it := range g.value {
		ToBitString(&sb, it, 8)
	}
	tmp := sb.String()
	// Remove extra bits.
	tmp = tmp[:len(tmp)-g.padBits]
	if showBits {
		tmp = fmt.Sprintf("%d bit ", (8*len(g.value))-g.padBits) + tmp
	}
	return tmp
}

// ToInteger converts the bit string into an integer value.
//
// The bit string is treated as a little-endian integer (lowest-order byte first).
func (g *GXBitString) ToInteger() int {
	ret := uint32(0)
	if g.value != nil {
		bytePos := 0
		for _, it := range g.value {
			tmp := uint32(SwapBits(it))
			tmp <<= bytePos
			ret |= tmp
			bytePos = bytePos + 8
		}
	}
	return int(ret)
}

// SwapBits reverses the bit order in a byte (least significant bit becomes most significant).
//
// This is used internally when converting between integer values and bit-string representations.
func SwapBits(value byte) byte {
	var ret byte = 0
	for pos := 0; pos != 8; pos++ {
		ret = (ret << 1) | (value & 0x01)
		value = (byte)(value >> 1)
	}
	return ret
}
