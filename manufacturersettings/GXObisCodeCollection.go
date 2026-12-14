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

// GXOBISCodeCollection holds ordered object definitions for one manufacturer.
type GXOBISCodeCollection = GXObisCodeCollection

// GXObisCodeCollection preserves the original collection type identity.
//
// Deprecated: Use [GXOBISCodeCollection].
type GXObisCodeCollection []*GXOBISCode

// FindByLN returns the first matching definition other than skip, or nil.
// ObjectTypeNone matches any class.
func (codes GXObisCodeCollection) FindByLN(class enums.ObjectType, ln string, skip *GXOBISCode) *GXOBISCode {
	for _, code := range codes {
		if code != nil && code != skip && code.LogicalName == ln && (class == enums.ObjectTypeNone || code.ObjectType == class) {
			return code
		}
	}
	return nil
}
