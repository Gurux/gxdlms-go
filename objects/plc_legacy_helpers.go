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

// plcLegacyReadU8 checks narrow XML fields before conversion.
func plcLegacyReadU8(r *GXXmlReader, name string, def int) (uint8, error) {
	v, err := r.ReadElementContentAsULong(name, uint64(def))
	if err != nil {
		return 0, err
	}
	return plcU8(v)
}

// plcLegacyReadU16 checks narrow XML fields before conversion.
func plcLegacyReadU16(r *GXXmlReader, name string, def int) (uint16, error) {
	v, err := r.ReadElementContentAsULong(name, uint64(def))
	if err != nil {
		return 0, err
	}
	return plcU16(v)
}

// plcLegacyReadU32 checks narrow XML fields before conversion.
func plcLegacyReadU32(r *GXXmlReader, name string, def int) (uint32, error) {
	v, err := r.ReadElementContentAsULong(name, uint64(def))
	if err != nil {
		return 0, err
	}
	return plcU32(v)
}

// plcLegacyReadI8 checks signed XML fields before conversion.
func plcLegacyReadI8(r *GXXmlReader, name string, def int) (int8, error) {
	v, err := r.ReadElementContentAsLong(name, int64(def))
	if err != nil {
		return 0, err
	}
	return plcI8(v)
}

// plcLegacyReadI16 checks signed XML fields before conversion.
func plcLegacyReadI16(r *GXXmlReader, name string, def int) (int16, error) {
	v, err := r.ReadElementContentAsLong(name, int64(def))
	if err != nil {
		return 0, err
	}
	return plcLegacyI16(v)
}

// plcLegacyReadEnum reads a byte-wide enumeration while retaining existing integer fields.
func plcLegacyReadEnum(r *GXXmlReader, name string, def int) (int, error) {
	v, err := plcLegacyReadU8(r, name, def)
	return int(v), err
}

// plcLegacyReadCapabilities reads the sixteen-bit PRIME capabilities field.
func plcLegacyReadCapabilities(r *GXXmlReader, name string, def int) (int, error) {
	v, err := plcLegacyReadU16(r, name, def)
	return int(v), err
}

// plcLegacyI16 converts signed table fields without wrapping or truncation.
func plcLegacyI16(value any) (int16, error) { v, err := cosemInt(value, 16); return int16(v), err }

// plcLegacyASCII uses the reference firmware ASCII representation.
func plcLegacyASCII(value string) []byte {
	var ret []byte
	for _, c := range value {
		if c > 127 {
			ret = append(ret, '?')
		} else {
			ret = append(ret, byte(c))
		}
	}
	return ret
}

// plcLegacyASCIIBytes replaces non-ASCII firmware octets as the reference decoder does.
func plcLegacyASCIIBytes(value []byte) []byte {
	ret := append([]byte(nil), value...)
	for i, c := range ret {
		if c > 127 {
			ret[i] = '?'
		}
	}
	return ret
}
