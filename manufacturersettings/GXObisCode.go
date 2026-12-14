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

package manufacturersettings

import "github.com/Gurux/gxdlms-go/enums"

// GXOBISCode describes a manufacturer-specific COSEM object and its attributes.
type GXOBISCode = GXObisCode

// GXObisCode preserves the original type identity for existing callers.
//
// Deprecated: Use [GXOBISCode].
type GXObisCode struct {
	// Attribute index.
	AttributeIndex int

	// Logical name of the OBIS item.
	LogicalName string

	// Description of the OBIS item.
	Description string

	// Append includes the object even when the meter omits its association view.
	Append bool

	// UIDataType retains legacy display metadata.
	//
	// Deprecated: Use ObjectType.
	UIDataType string

	// Object type.
	ObjectType enums.ObjectType

	// Object version.
	Version uint8

	// Attributes contains manufacturer-specific attribute overrides.
	Attributes GXAttributeCollection
}

// NewGXOBISCode describes an object with the supplied logical name and class.
func NewGXOBISCode(ln string, objectType enums.ObjectType, description string) *GXOBISCode {
	return &GXOBISCode{
		LogicalName: ln,
		ObjectType:  objectType,
		Description: description,
	}
}

// NewGXObisCode creates a manufacturer-specific object definition.
//
// Deprecated: Use [NewGXOBISCode].
func NewGXObisCode(ln string, objectType enums.ObjectType, description string) *GXObisCode {
	return NewGXOBISCode(ln, objectType, description)
}
