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

import "github.com/Gurux/gxdlms-go/enums"

// GXDLMSHybridRoutingTable represents a typed PLC protocol table row.
type GXDLMSHybridRoutingTable struct {
	// DestinationAddress identifies the final destination of the route.
	DestinationAddress uint16
	// NextHopAddress identifies the next station on the route.
	NextHopAddress uint16
	// RouteCost reports the accumulated routing metric.
	RouteCost uint16
	// HopCount reports the number of forwarding hops.
	HopCount uint8
	// WeakLinkCount reports the number of weak links along the route.
	WeakLinkCount uint8
	// ValidTime specifies the remaining validity, in minutes.
	ValidTime uint16
	// MediaType selects the power-line or radio-frequency transmission medium.
	MediaType enums.HybridPlcMediaType
	// IsRouter specifies whether this node acts as an intermediate router towards the destination.
	IsRouter bool
}

// GXDLMSHybridBlacklistEntry represents a typed PLC protocol table row.
type GXDLMSHybridBlacklistEntry struct {
	// BlacklistedNeighbourAddress identifies the blacklisted station.
	BlacklistedNeighbourAddress uint16
	// ValidTime specifies the remaining validity, in minutes.
	ValidTime uint16
	// MediaType selects the power-line or radio-frequency transmission medium.
	MediaType enums.HybridPlcMediaType
}

// GXDLMSHybridRoutingConfiguration represents a typed PLC protocol table row.
type GXDLMSHybridRoutingConfiguration struct {
	// Kq weights the RF link quality contribution.
	Kq uint8
	// Kh specifies hop contribution weight for RF route cost.
	Kh uint8
	// Krt specifies active-route contribution weight for RF route cost.
	Krt uint8
	// Kdc specifies duty-cycle contribution weight for RF route cost.
	Kdc uint8
}

// GXDLMSHybridRfPosEntry represents a typed PLC protocol table row.
type GXDLMSHybridRfPosEntry struct {
	// ShortAddress identifies the RF neighbouring station.
	ShortAddress uint16
	// ForwardLqi specifies smoothed link quality measured from packets received from this neighbour.
	ForwardLqi uint8
	// ReverseLqi specifies smoothed reverse link quality reported by the neighbour; 255 means not measured.
	ReverseLqi uint8
	// DutyCycle specifies last duty-cycle usage percentage reported by the neighbour.
	DutyCycle uint8
	// ForwardTxPowerOffset specifies transmit-power reduction in decibels for transmissions to this neighbour.
	ForwardTxPowerOffset uint8
	// ReverseTxPowerOffset specifies transmit-power reduction in decibels reported for transmissions from this neighbour.
	ReverseTxPowerOffset uint8
	// PosValidTime specifies remaining validity of this RF neighbour entry, in minutes.
	PosValidTime uint8
	// SlotNumber specifies current hopping slot number computed for this neighbour.
	SlotNumber uint16
	// Offset specifies offset in milliseconds from the start of the neighbour hopping slot.
	Offset uint8
	// ClockDrift specifies maximum absolute neighbour clock drift in parts per million; 255 means unspecified.
	ClockDrift uint8
	// TimingAccuracy specifies neighbour timing accuracy in units of ten microseconds.
	TimingAccuracy uint8
	// ReverseLqiValidTime specifies remaining validity of the reverse link quality, in minutes.
	ReverseLqiValidTime uint8
}

// GXDLMSLlcReplyStatus represents a typed PLC protocol table row.
type GXDLMSLlcReplyStatus struct {
	// LSapSelector identifies the logical service access point.
	LSapSelector uint8
	// LengthOfWaitingLSdu specifies waiting L-SDU length, in subframes for the S-FSK profile.
	LengthOfWaitingLSdu uint8
}

// NewGXDLMSHybridRoutingConfiguration returns the reference routing cost weights.
func NewGXDLMSHybridRoutingConfiguration() *GXDLMSHybridRoutingConfiguration {
	return &GXDLMSHybridRoutingConfiguration{Kq: 10, Kh: 4, Kdc: 10}
}
