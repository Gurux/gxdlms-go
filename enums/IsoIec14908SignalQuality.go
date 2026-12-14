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

// IsoIec14908SignalQuality describes the ISO/IEC 14908 communication state.
type IsoIec14908SignalQuality uint8

const (
	// IsoIec14908SignalQualityNoTraffic no PLC traffic was detected.
	IsoIec14908SignalQualityNoTraffic IsoIec14908SignalQuality = 0
	// IsoIec14908SignalQualityOtherTraffic detected traffic is addressed to other devices.
	IsoIec14908SignalQualityOtherTraffic IsoIec14908SignalQuality = 1
	// IsoIec14908SignalQualityLowMargin received packet has a margin of at most 9 dB.
	IsoIec14908SignalQualityLowMargin IsoIec14908SignalQuality = 2
	// IsoIec14908SignalQualityMediumMargin received packet has a margin of 12 or 15 dB.
	IsoIec14908SignalQualityMediumMargin IsoIec14908SignalQuality = 3
	// IsoIec14908SignalQualityHighMargin received packet has a margin of at least 18 dB.
	IsoIec14908SignalQualityHighMargin IsoIec14908SignalQuality = 4
	// IsoIec14908SignalQualityExpiredLowMargin inactivity timeout expired after a low margin packet.
	IsoIec14908SignalQualityExpiredLowMargin IsoIec14908SignalQuality = 5
	// IsoIec14908SignalQualityExpiredMediumMargin inactivity timeout expired after a medium margin packet.
	IsoIec14908SignalQualityExpiredMediumMargin IsoIec14908SignalQuality = 6
	// IsoIec14908SignalQualityExpiredHighMargin inactivity timeout expired after a high margin packet.
	IsoIec14908SignalQualityExpiredHighMargin IsoIec14908SignalQuality = 7
)
