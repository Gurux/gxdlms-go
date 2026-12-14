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

// IsoIec14908ModuleState describes the ISO/IEC 14908 communication state.
type IsoIec14908ModuleState uint8

const (
	// IsoIec14908ModuleStateInvalid invalid communication module state.
	IsoIec14908ModuleStateInvalid IsoIec14908ModuleState = 0
	// IsoIec14908ModuleStateUnconfigured module has not been configured.
	IsoIec14908ModuleStateUnconfigured IsoIec14908ModuleState = 2
	// IsoIec14908ModuleStateApplicationless module has no application.
	IsoIec14908ModuleStateApplicationless IsoIec14908ModuleState = 3
	// IsoIec14908ModuleStateConfigured module is configured and online.
	IsoIec14908ModuleStateConfigured IsoIec14908ModuleState = 4
	// IsoIec14908ModuleStateHardOffline module is physically offline.
	IsoIec14908ModuleStateHardOffline IsoIec14908ModuleState = 6
	// IsoIec14908ModuleStateSoftOffline configured module is logically offline.
	IsoIec14908ModuleStateSoftOffline IsoIec14908ModuleState = 12
	// IsoIec14908ModuleStateBypass configured module operates in bypass mode.
	IsoIec14908ModuleStateBypass IsoIec14908ModuleState = 140
	// IsoIec14908ModuleStateNoReply module did not reply to a status request.
	IsoIec14908ModuleStateNoReply IsoIec14908ModuleState = 255
)
