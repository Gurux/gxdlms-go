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
	"github.com/Gurux/gxdlms-go/types"
)

// GXLoRaWanDeviceOperation counts modem joining attempts and measures elapsed time since the last request and acceptance.
type GXLoRaWanDeviceOperation struct {
	// TotalJoinRequestCounter is the number of join requests initiated since the last reset.
	TotalJoinRequestCounter uint16
	// TimeSinceLastJoinRequest is seconds elapsed since the device last initiated joining.
	TimeSinceLastJoinRequest uint16
	// TimeSinceLastJoinAccept is seconds elapsed since the device last connected to the network.
	TimeSinceLastJoinAccept uint16
}

// GXLoRaWanModemVersions preserves the independently selected octet-string or visible-string representation of each modem version.
type GXLoRaWanModemVersions struct {
	// HardwareVersion is the modem hardware identifier as an octet string or visible string.
	HardwareVersion any
	// SoftwareVersion is the modem software identifier as an octet string or visible string.
	SoftwareVersion any
	// RegionalParametersVersion is the regional-parameter specification version as an octet string or visible string.
	RegionalParametersVersion any
	// ProtocolVersion is the modem protocol specification version as an octet string or visible string.
	ProtocolVersion any
}

// GXLoRaWanMulticastParameters configures a multicast group key, frame limits and scheduled class B or C receive session.
type GXLoRaWanMulticastParameters struct {
	// Address is the multicast device address; zero denotes an unused group.
	Address uint32
	// Key is the 128-bit multicast payload encryption key.
	Key []byte
	// MinimumFrameCounter is the lowest accepted multicast frame counter.
	MinimumFrameCounter uint32
	// MaximumFrameCounter is the highest accepted multicast frame counter.
	MaximumFrameCounter uint32
	// StartTime is the scheduled multicast session start date and time.
	StartTime *types.GXDateTime
	// Duration is the maximum multicast session duration.
	Duration uint16
	// Class is class B or class C reception during the multicast window.
	Class enums.LoRaWanMulticastClass
	// DownlinkDataRate is the regional data-rate code used during the multicast receive session.
	DownlinkDataRate uint8
	// DownlinkFrequency is the multicast downlink frequency in hertz.
	DownlinkFrequency uint32
}

// GXSchcCompressionRule groups ordered SCHC field descriptors under a compression/decompression rule identifier.
type GXSchcCompressionRule struct {
	// RuleID is the rule identifier selecting this compression or fragmentation context.
	RuleID uint8
	// FieldDescriptors is the ordered header field matching and reconstruction descriptors.
	FieldDescriptors []GXSchcFieldDescriptor
}

// GXSchcFieldDescriptor defines how SCHC matches, compresses and reconstructs one IPv6, UDP or DLMS wrapper header field.
type GXSchcFieldDescriptor struct {
	// FieldID is the IPv6, UDP or DLMS wrapper header field described by this rule entry.
	FieldID enums.SchcFieldId
	// FieldLength is the header field length in bits.
	FieldLength uint8
	// FieldPosition is the occurrence position of the header field in the packet.
	FieldPosition uint8
	// DirectionIndicator specifies whether the descriptor applies to uplink, downlink or both directions.
	DirectionIndicator enums.SchcDirection
	// TargetValue is the comparison target, preserving its DLMS simple or complex CHOICE type.
	TargetValue any
	// MatchingOperator is how the packet field is compared with the configured target.
	MatchingOperator enums.SchcMatchingOperator
	// CompressionDecompressionAction is how the field is elided, transmitted or reconstructed by SCHC.
	CompressionDecompressionAction enums.SchcCompressionAction
}

// GXSchcFragmentationParameters configures SCHC fragmentation packet sizing, padding, interleaving and per-rule reliability.
type GXSchcFragmentationParameters struct {
	// RuleIDScheme specifies whether RuleIDs use a fixed-size or variable-size numbering scheme.
	RuleIDScheme enums.SchcRuleIdScheme
	// MaximumPacketSize is the maximum reconstructed SCHC packet size in octets.
	MaximumPacketSize uint16
	// PaddingLayer2WordSize is the layer 2 word size in bits used for padding.
	PaddingLayer2WordSize uint8
	// PaddingBitsValue is the padding bit value, either zero or one.
	PaddingBitsValue uint8
	// DelayAfterTransmission is the additional delay after each transmission in milliseconds.
	DelayAfterTransmission uint16
	// InterleavedPacketTransmission specifies whether interleaved transmission of fragmented packets is supported.
	InterleavedPacketTransmission bool
	// WindowSize is the fragmentation window size for reliability modes using windows.
	WindowSize uint8
	// RuleParameters is the per-rule fragmentation header lengths, reliability modes and timers.
	RuleParameters []GXSchcFragmentationRule
}

// GXSchcFragmentationRule defines fragmentation header widths, checksum, reliability and timeouts for one SCHC rule.
type GXSchcFragmentationRule struct {
	// RuleID is the rule identifier selecting this compression or fragmentation context.
	RuleID uint8
	// RuleIDLength is the number of bits in the fragmentation RuleID header field.
	RuleIDLength uint8
	// DatagramTagLength is the number of bits in the fragmentation DTag header field.
	DatagramTagLength uint8
	// WindowLength is the number of bits in the fragmentation W header field.
	WindowLength uint8
	// FragmentCompressedNumberLength is the number of bits in the fragmentation FCN header field.
	FragmentCompressedNumberLength uint8
	// RcsAlgorithm is the reassembly check-sequence algorithm, including the specified CRC32 polynomial.
	RcsAlgorithm enums.SchcRcsAlgorithm
	// ReliabilityMode specifies whether acknowledgements are absent, sent on error or always required.
	ReliabilityMode enums.SchcReliabilityMode
	// RetransmissionTimer is the retransmission timeout in milliseconds.
	RetransmissionTimer uint16
	// InactivityTimer is the reassembly inactivity timeout in milliseconds.
	InactivityTimer uint16
	// MaximumAckRequests is the maximum permitted number of acknowledgement requests.
	MaximumAckRequests uint8
}

// GXSchcTargetValue specifies a SCHC target CHOICE whose wire type cannot be inferred from its CLR value.
type GXSchcTargetValue struct {
	// Type is the explicit DLMS CHOICE alternative used to encode the target.
	Type enums.DataType
	// Value is the target content; compact arrays contain their complete encoded AXDR bytes including the type tag.
	Value any
}

// GXWiSunChannelExclusions describes permanent regional channel exclusions with a channel count and bit mask.
type GXWiSunChannelExclusions struct {
	// NumberOfChannels is the total number of PHY channels represented by the regulatory exclusion mask.
	NumberOfChannels uint16
	// ExcludedChannels is the mask of channels that must not be used, where the first bit represents channel zero.
	ExcludedChannels *types.GXBitString
}

// GXWiSunChannelPlan selects the regional PHY channel configuration using a regulatory domain and operating class.
type GXWiSunChannelPlan struct {
	// RegulatoryDomainIdentifier is the PHY regulatory domain selecting permitted bands, PHY modes and channel spacing.
	RegulatoryDomainIdentifier uint8
	// OperatingClassDesignator is the operating class, whose meaning is local to the regulatory domain.
	OperatingClassDesignator uint8
}

// GXWiSunChannelRange identifies an inclusive contiguous range of channels excluded from hopping.
type GXWiSunChannelRange struct {
	// StartChannelNumber is the first channel included in an excluded range.
	StartChannelNumber uint16
	// EndChannelNumber is the last channel included in an excluded range.
	EndChannelNumber uint16
}

// GXWiSunExcludedChannels represents the mutually exclusive null, channel-range, and bit-mask exclusion choices.
type GXWiSunExcludedChannels struct {
	// Mask is the individual excluded-channel mask; null selects the ranges or null-data alternative.
	Mask *types.GXBitString
	// Ranges is the excluded channel ranges; null selects null-data when no mask is supplied.
	Ranges []GXWiSunChannelRange
}

// GXWiSunInterface describes an RFC 1213 network interface and its inbound and outbound traffic counters.
type GXWiSunInterface struct {
	// Description is the ASCII manufacturer, product and hardware-version description of the interface.
	Description []byte
	// PhysicalAddress is the interface EUI-64 address, or an empty octet string when no physical address exists.
	PhysicalAddress []byte
	// InOctets is the received octet count, including framing characters.
	InOctets uint32
	// InUnicastPackets is the subnetwork-unicast packets delivered to the DLMS/COSEM application.
	InUnicastPackets uint32
	// InNonUnicastPackets is the broadcast and multicast packets delivered to a higher-layer protocol.
	InNonUnicastPackets uint32
	// InErrors is the inbound packet count rejected because of errors.
	InErrors uint32
	// InUnknownProtocols is the packet count discarded because the network-layer protocol was unsupported.
	InUnknownProtocols uint32
	// OutOctets transmitted network-layer octets, including framing characters.
	OutOctets uint32
	// OutUnicastPackets higher-layer unicast transmission requests, including discarded or unsent packets.
	OutUnicastPackets uint32
	// OutNonUnicastPackets higher-layer broadcast and multicast transmission requests, including unsent packets.
	OutNonUnicastPackets uint32
	// OutErrors outbound packets that could not be transmitted because of errors.
	OutErrors uint32
	// OutQueueLength is the number of packets waiting in the network-layer output queue.
	OutQueueLength uint32
}

// GXWiSunNeighbour describes a one-hop FAN neighbour and the quality of the route through that neighbour.
type GXWiSunNeighbour struct {
	// NeighbourID is the modified EUI-64 identifier of the adjacent FAN device or interface.
	NeighbourID []byte
	// NeighbourType specifies whether the adjacent device is a parent, child, sibling or undetermined neighbour.
	NeighbourType enums.WiSunNeighbourType
	// DeviceRank is the distance-related rank; smaller values indicate proximity to the DODAG root.
	DeviceRank uint8
	// RSSI is the unsigned signal-strength measure reported for this neighbour.
	RSSI uint16
	// ETXToParent expected transmissions via the parent; one is perfect and 0xFFFFFFFF represents infinity.
	ETXToParent uint32
}

// GXWiSunTransmission counts receptions and successful or failed transmissions for an identified FAN interface.
type GXWiSunTransmission struct {
	// NeighbourID is the modified EUI-64 identifier of the adjacent FAN device or interface.
	NeighbourID []byte
	// NumberOfReceptions is the total number of receptions from the identified interface.
	NumberOfReceptions uint32
	// NumberOfSuccessfulTransmissions transmissions successfully acknowledged by the identified interface.
	NumberOfSuccessfulTransmissions uint32
	// NumberOfFailedTransmissions failed transmissions associated with the identified interface.
	NumberOfFailedTransmissions uint32
}

// NewGXLoRaWanModemVersions initializes all identifiers to empty octet strings.
func NewGXLoRaWanModemVersions() GXLoRaWanModemVersions {
	return GXLoRaWanModemVersions{HardwareVersion: []byte{}, SoftwareVersion: []byte{}, RegionalParametersVersion: []byte{}, ProtocolVersion: []byte{}}
}

// NewGXLoRaWanMulticastParameters initializes the optional group with an empty key and COSEM date-time.
func NewGXLoRaWanMulticastParameters() GXLoRaWanMulticastParameters {
	return GXLoRaWanMulticastParameters{Key: []byte{}, StartTime: &types.GXDateTime{}}
}

// NewGXWiSunChannelExclusions initializes the regulatory exclusions with an empty mask.
func NewGXWiSunChannelExclusions() GXWiSunChannelExclusions {
	return GXWiSunChannelExclusions{ExcludedChannels: lpwanEmptyBits()}
}

// NewGXSchcFragmentationParameters initializes the fragmentation rules to an empty list.
func NewGXSchcFragmentationParameters() GXSchcFragmentationParameters {
	return GXSchcFragmentationParameters{RuleParameters: []GXSchcFragmentationRule{}}
}
