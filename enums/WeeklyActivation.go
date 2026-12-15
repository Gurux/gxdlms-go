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

package enums

// WeeklyActivation selects recurring holidays in the Italian tariff plan
// (UNI/TS 11291-11-2:2017, Table I.4). Bits 11 through 15 are unassigned.
type WeeklyActivation uint16

const (
	// WeeklyActivationNone disables all holidays.
	WeeklyActivationNone WeeklyActivation = 0
	// WeeklyActivationJanuary1 selects January 1.
	WeeklyActivationJanuary1 WeeklyActivation = 1 << 0
	// WeeklyActivationJanuary6 selects January 6.
	WeeklyActivationJanuary6 WeeklyActivation = 1 << 1
	// WeeklyActivationEasterMonday selects Easter Monday.
	WeeklyActivationEasterMonday WeeklyActivation = 1 << 2
	// WeeklyActivationApril25 selects April 25.
	WeeklyActivationApril25 WeeklyActivation = 1 << 3
	// WeeklyActivationMay1 selects May 1.
	WeeklyActivationMay1 WeeklyActivation = 1 << 4
	// WeeklyActivationJune2 selects June 2.
	WeeklyActivationJune2 WeeklyActivation = 1 << 5
	// WeeklyActivationAugust15 selects August 15.
	WeeklyActivationAugust15 WeeklyActivation = 1 << 6
	// WeeklyActivationNovember1 selects November 1.
	WeeklyActivationNovember1 WeeklyActivation = 1 << 7
	// WeeklyActivationDecember8 selects December 8.
	WeeklyActivationDecember8 WeeklyActivation = 1 << 8
	// WeeklyActivationDecember25 selects December 25.
	WeeklyActivationDecember25 WeeklyActivation = 1 << 9
	// WeeklyActivationDecember26 selects December 26.
	WeeklyActivationDecember26 WeeklyActivation = 1 << 10
)
