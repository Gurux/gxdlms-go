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
	"github.com/Gurux/gxdlms-go/internal/helpers"
)

// GXDLMSRegisterTableDefinition selects homogeneous source objects and their captured attributes.
type GXDLMSRegisterTableDefinition struct {
	// ClassID is the common COSEM interface class.
	ClassID enums.ObjectType
	// LogicalName is the common six-component name with wildcard group E equal to 255.
	LogicalName string
	// GroupEValues lists cell identifiers in capture order. It must be nonnil.
	GroupEValues []byte
	// AttributeIndex selects one attribute; zero captures every public attribute.
	AttributeIndex int8
}

// NewGXDLMSRegisterTableDefinition creates the standard empty Register definition.
func NewGXDLMSRegisterTableDefinition() *GXDLMSRegisterTableDefinition {
	return &GXDLMSRegisterTableDefinition{ClassID: enums.ObjectTypeRegister, LogicalName: "0.0.0.0.255.255", GroupEValues: []byte{}, AttributeIndex: 2}
}

// Validate checks the wildcard name, class identifier, cell list and attribute index.
func (d *GXDLMSRegisterTableDefinition) Validate() error {
	if d == nil {
		return enums.ErrorCodeUnmatchedType
	}
	ln, err := helpers.LogicalNameToBytes(d.LogicalName)
	if err != nil {
		return err
	}
	if len(ln) != 6 || ln[4] != 255 || d.ClassID <= 0 || d.ClassID > 65535 || d.AttributeIndex < 0 || d.GroupEValues == nil {
		return enums.ErrorCodeUnmatchedType
	}
	return nil
}
