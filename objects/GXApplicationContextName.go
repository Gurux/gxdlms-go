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
	"strconv"

	"github.com/Gurux/gxdlms-go/enums"
)

// GXApplicationContextName identifies the application context by registered OID arcs.
type GXApplicationContextName struct {
	// JointIsoCtt is the joint ISO/ITU-T OID arc.
	JointIsoCtt uint8

	// Country identifies the country registration OID arc.
	Country uint8

	// CountryName is the Swiss country identifier, normally 756.
	CountryName uint16

	// IdentifiedOrganization identifies the registered organization OID arc.
	IdentifiedOrganization uint8

	// DlmsUA identifies the DLMS User Association OID arc.
	DlmsUA uint8

	// ApplicationContext identifies the application context OID arc.
	ApplicationContext uint8

	// ContextID selects logical or short name referencing and ciphering.
	ContextID enums.ApplicationContextName
}

// String returns the OID arcs and the application context identifier.
func (g *GXApplicationContextName) String() string {
	return strconv.Itoa(int(g.JointIsoCtt)) + " " + strconv.Itoa(int(g.Country)) + " " + strconv.Itoa(int(g.CountryName)) + " " + strconv.Itoa(int(g.IdentifiedOrganization)) + " " + strconv.Itoa(int(g.DlmsUA)) + " " + strconv.Itoa(int(g.ApplicationContext)) + " " + g.ContextID.String()
}

// NewGXApplicationContextName returns the standard logical-name application context OID.
func NewGXApplicationContextName() *GXApplicationContextName {
	return &GXApplicationContextName{JointIsoCtt: 2, Country: 16, CountryName: 756, IdentifiedOrganization: 5, DlmsUA: 8, ApplicationContext: 1, ContextID: enums.ApplicationContextNameLogicalName}
}
