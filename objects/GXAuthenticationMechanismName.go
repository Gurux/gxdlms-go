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

// GXAuthenticationMechanismName identifies authentication by registered OID arcs.
type GXAuthenticationMechanismName struct {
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

	// AuthenticationMechanismName identifies the authentication mechanism OID arc.
	AuthenticationMechanismName uint8

	// MechanismID selects the authentication algorithm.
	MechanismID enums.Authentication
}

// NewGXAuthenticationMechanismName returns the standard OID for no authentication.
func NewGXAuthenticationMechanismName() *GXAuthenticationMechanismName {
	return &GXAuthenticationMechanismName{JointIsoCtt: 2, Country: 16, CountryName: 756, IdentifiedOrganization: 5, DlmsUA: 8, AuthenticationMechanismName: 2, MechanismID: enums.AuthenticationNone}
}

// String returns string presentation of GXAuthenticationMechanismName struct.
func (g *GXAuthenticationMechanismName) String() string {
	return strconv.Itoa(int(g.JointIsoCtt)) + " " + strconv.Itoa(int(g.Country)) + " " +
		strconv.Itoa(int(g.CountryName)) + " " + strconv.Itoa(int(g.IdentifiedOrganization)) + " " +
		strconv.Itoa(int(g.DlmsUA)) + " " + strconv.Itoa(int(g.AuthenticationMechanismName)) + " " + g.MechanismID.String()
}
