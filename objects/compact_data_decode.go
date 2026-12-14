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
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/types"
)

// DecodeCompactData decodes a compact-data template and untagged buffer.
// Structure rows use GXStructure and nested arrays use GXArray. Malformed or
// oversized templates return common.ErrInvalidArgument; truncated contents
// return io.ErrUnexpectedEOF. Decoding is bounded to 64 template levels,
// 65,536 descriptor nodes and 1,048,576 decoded values.
func DecodeCompactData(template, buffer []byte) ([]any, error) {
	return internal.DecodeCompactData(template, buffer)
}

// CompactDataTypes returns nested GXStructure/GXArray template data types.
// Malformed or excessively nested templates return an error.
func CompactDataTypes(template []byte) ([]any, error) {
	return internal.CompactDataTypes(template)
}

// compactDescription bridges existing compact-data scalar copying to the shared
// decoder, keeping the original object capture implementation unchanged.
type compactDescription struct{ kind enums.DataType }

func (d compactDescription) decode(data *types.GXByteBuffer, budget *int) (any, error) {
	return internal.ReadCompactValue(d.kind, data, budget)
}
