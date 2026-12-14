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

// LoRaWanClass identifies a normative wireless protocol value.
type LoRaWanClass uint8

const (
	// LoRaWanClassA selects A.
	LoRaWanClassA LoRaWanClass = 0
	// LoRaWanClassB selects B.
	LoRaWanClassB LoRaWanClass = 1
	// LoRaWanClassC selects C.
	LoRaWanClassC LoRaWanClass = 2
)

// LoRaWanMulticastClass identifies a normative wireless protocol value.
type LoRaWanMulticastClass uint8

const (
	// LoRaWanMulticastClassB selects B.
	LoRaWanMulticastClassB LoRaWanMulticastClass = 0
	// LoRaWanMulticastClassC selects C.
	LoRaWanMulticastClassC LoRaWanMulticastClass = 1
)

// LoRaWanRegion identifies a normative wireless protocol value.
type LoRaWanRegion uint8

const (
	// LoRaWanRegionEu868 selects Eu868.
	LoRaWanRegionEu868 LoRaWanRegion = 0
	// LoRaWanRegionUs915 selects Us915.
	LoRaWanRegionUs915 LoRaWanRegion = 1
	// LoRaWanRegionCn779 selects Cn779.
	LoRaWanRegionCn779 LoRaWanRegion = 2
	// LoRaWanRegionEu433 selects Eu433.
	LoRaWanRegionEu433 LoRaWanRegion = 3
	// LoRaWanRegionAu915 selects Au915.
	LoRaWanRegionAu915 LoRaWanRegion = 4
	// LoRaWanRegionCn470 selects Cn470.
	LoRaWanRegionCn470 LoRaWanRegion = 5
	// LoRaWanRegionAs923_1 selects As923_1.
	LoRaWanRegionAs923_1 LoRaWanRegion = 6
	// LoRaWanRegionAs923_2 selects As923_2.
	LoRaWanRegionAs923_2 LoRaWanRegion = 7
	// LoRaWanRegionAs923_3 selects As923_3.
	LoRaWanRegionAs923_3 LoRaWanRegion = 8
	// LoRaWanRegionKr920 selects Kr920.
	LoRaWanRegionKr920 LoRaWanRegion = 9
	// LoRaWanRegionIn865 selects In865.
	LoRaWanRegionIn865 LoRaWanRegion = 10
	// LoRaWanRegionRu864 selects Ru864.
	LoRaWanRegionRu864 LoRaWanRegion = 11
)

// LoRaWanState identifies a normative wireless protocol value.
type LoRaWanState uint8

const (
	// LoRaWanStateNotConnected selects NotConnected.
	LoRaWanStateNotConnected LoRaWanState = 0
	// LoRaWanStateJoining selects Joining.
	LoRaWanStateJoining LoRaWanState = 1
	// LoRaWanStatePreviouslyConnected selects PreviouslyConnected.
	LoRaWanStatePreviouslyConnected LoRaWanState = 2
	// LoRaWanStateConnected selects Connected.
	LoRaWanStateConnected LoRaWanState = 3
	// LoRaWanStateJoinError selects JoinError.
	LoRaWanStateJoinError LoRaWanState = 4
)

// RPLModeOfOperation identifies a normative wireless protocol value.
type RPLModeOfOperation uint8

const (
	// RPLModeOfOperationNoDownwardRoutes selects NoDownwardRoutes.
	RPLModeOfOperationNoDownwardRoutes RPLModeOfOperation = 0
	// RPLModeOfOperationNonStoring selects NonStoring.
	RPLModeOfOperationNonStoring RPLModeOfOperation = 1
	// RPLModeOfOperationStoringWithoutMulticast selects StoringWithoutMulticast.
	RPLModeOfOperationStoringWithoutMulticast RPLModeOfOperation = 2
	// RPLModeOfOperationStoringWithMulticast selects StoringWithMulticast.
	RPLModeOfOperationStoringWithMulticast RPLModeOfOperation = 3
)

// SchcCompressionAction identifies a normative wireless protocol value.
type SchcCompressionAction uint8

const (
	// SchcCompressionActionNotSent selects NotSent.
	SchcCompressionActionNotSent SchcCompressionAction = 0
	// SchcCompressionActionValueSent selects ValueSent.
	SchcCompressionActionValueSent SchcCompressionAction = 1
	// SchcCompressionActionMappingSent selects MappingSent.
	SchcCompressionActionMappingSent SchcCompressionAction = 2
	// SchcCompressionActionLeastSignificantBits selects LeastSignificantBits.
	SchcCompressionActionLeastSignificantBits SchcCompressionAction = 3
	// SchcCompressionActionComputeLength selects ComputeLength.
	SchcCompressionActionComputeLength SchcCompressionAction = 4
	// SchcCompressionActionComputeChecksum selects ComputeChecksum.
	SchcCompressionActionComputeChecksum SchcCompressionAction = 5
	// SchcCompressionActionDeviceIid selects DeviceIid.
	SchcCompressionActionDeviceIid SchcCompressionAction = 6
	// SchcCompressionActionApplicationIid selects ApplicationIid.
	SchcCompressionActionApplicationIid SchcCompressionAction = 7
)

// SchcDirection identifies a normative wireless protocol value.
type SchcDirection uint8

const (
	// SchcDirectionUplink selects Uplink.
	SchcDirectionUplink SchcDirection = 0
	// SchcDirectionDownlink selects Downlink.
	SchcDirectionDownlink SchcDirection = 1
	// SchcDirectionBidirectional selects Bidirectional.
	SchcDirectionBidirectional SchcDirection = 2
)

// SchcFieldId identifies a normative wireless protocol value.
type SchcFieldId uint8

const (
	// SchcFieldIdIpv6Version selects Ipv6Version.
	SchcFieldIdIpv6Version SchcFieldId = 0
	// SchcFieldIdIpv6DiffServ selects Ipv6DiffServ.
	SchcFieldIdIpv6DiffServ SchcFieldId = 1
	// SchcFieldIdIpv6FlowLabel selects Ipv6FlowLabel.
	SchcFieldIdIpv6FlowLabel SchcFieldId = 2
	// SchcFieldIdIpv6Length selects Ipv6Length.
	SchcFieldIdIpv6Length SchcFieldId = 3
	// SchcFieldIdIpv6NextHeader selects Ipv6NextHeader.
	SchcFieldIdIpv6NextHeader SchcFieldId = 4
	// SchcFieldIdIpv6HopLimit selects Ipv6HopLimit.
	SchcFieldIdIpv6HopLimit SchcFieldId = 5
	// SchcFieldIdIpv6DevicePrefix selects Ipv6DevicePrefix.
	SchcFieldIdIpv6DevicePrefix SchcFieldId = 6
	// SchcFieldIdIpv6DeviceIid selects Ipv6DeviceIid.
	SchcFieldIdIpv6DeviceIid SchcFieldId = 7
	// SchcFieldIdIpv6ApplicationPrefix selects Ipv6ApplicationPrefix.
	SchcFieldIdIpv6ApplicationPrefix SchcFieldId = 8
	// SchcFieldIdIpv6ApplicationIid selects Ipv6ApplicationIid.
	SchcFieldIdIpv6ApplicationIid SchcFieldId = 9
	// SchcFieldIdUdpDevicePort selects UdpDevicePort.
	SchcFieldIdUdpDevicePort SchcFieldId = 10
	// SchcFieldIdUdpApplicationPort selects UdpApplicationPort.
	SchcFieldIdUdpApplicationPort SchcFieldId = 11
	// SchcFieldIdUdpLength selects UdpLength.
	SchcFieldIdUdpLength SchcFieldId = 12
	// SchcFieldIdUdpChecksum selects UdpChecksum.
	SchcFieldIdUdpChecksum SchcFieldId = 13
	// SchcFieldIdWrapperVersion selects WrapperVersion.
	SchcFieldIdWrapperVersion SchcFieldId = 14
	// SchcFieldIdWrapperSsap selects WrapperSsap.
	SchcFieldIdWrapperSsap SchcFieldId = 15
	// SchcFieldIdWrapperCsap selects WrapperCsap.
	SchcFieldIdWrapperCsap SchcFieldId = 16
	// SchcFieldIdWrapperLength selects WrapperLength.
	SchcFieldIdWrapperLength SchcFieldId = 17
)

// SchcMatchingOperator identifies a normative wireless protocol value.
type SchcMatchingOperator uint8

const (
	// SchcMatchingOperatorEqual selects Equal.
	SchcMatchingOperatorEqual SchcMatchingOperator = 0
	// SchcMatchingOperatorIgnore selects Ignore.
	SchcMatchingOperatorIgnore SchcMatchingOperator = 1
	// SchcMatchingOperatorMostSignificantBits selects MostSignificantBits.
	SchcMatchingOperatorMostSignificantBits SchcMatchingOperator = 2
	// SchcMatchingOperatorMatchMapping selects MatchMapping.
	SchcMatchingOperatorMatchMapping SchcMatchingOperator = 3
)

// SchcRcsAlgorithm identifies a normative wireless protocol value.
type SchcRcsAlgorithm uint8

const (
	// SchcRcsAlgorithmNone selects None.
	SchcRcsAlgorithmNone SchcRcsAlgorithm = 0
	// SchcRcsAlgorithmCrc32 selects Crc32.
	SchcRcsAlgorithmCrc32 SchcRcsAlgorithm = 1
)

// SchcReliabilityMode identifies a normative wireless protocol value.
type SchcReliabilityMode uint8

const (
	// SchcReliabilityModeNoAck selects NoAck.
	SchcReliabilityModeNoAck SchcReliabilityMode = 0
	// SchcReliabilityModeAckOnError selects AckOnError.
	SchcReliabilityModeAckOnError SchcReliabilityMode = 1
	// SchcReliabilityModeAckAlways selects AckAlways.
	SchcReliabilityModeAckAlways SchcReliabilityMode = 2
)

// SchcRuleIdScheme identifies a normative wireless protocol value.
type SchcRuleIdScheme uint8

const (
	// SchcRuleIdSchemeFixedSize selects FixedSize.
	SchcRuleIdSchemeFixedSize SchcRuleIdScheme = 0
	// SchcRuleIdSchemeVariableSize selects VariableSize.
	SchcRuleIdSchemeVariableSize SchcRuleIdScheme = 1
)

// WiSunChannelFunction identifies a normative wireless protocol value.
type WiSunChannelFunction uint8

const (
	// WiSunChannelFunctionFixed selects Fixed.
	WiSunChannelFunctionFixed WiSunChannelFunction = 0
	// WiSunChannelFunctionTr51Cf selects Tr51Cf.
	WiSunChannelFunctionTr51Cf WiSunChannelFunction = 1
	// WiSunChannelFunctionDh1Cf selects Dh1Cf.
	WiSunChannelFunctionDh1Cf WiSunChannelFunction = 2
	// WiSunChannelFunctionVendorDefined selects VendorDefined.
	WiSunChannelFunctionVendorDefined WiSunChannelFunction = 3
)

// WiSunJoinState identifies a normative wireless protocol value.
type WiSunJoinState uint8

const (
	// WiSunJoinStateInitialization selects Initialization.
	WiSunJoinStateInitialization WiSunJoinState = 0
	// WiSunJoinStateSelectPAN selects SelectPAN.
	WiSunJoinStateSelectPAN WiSunJoinState = 1
	// WiSunJoinStateAuthenticate selects Authenticate.
	WiSunJoinStateAuthenticate WiSunJoinState = 2
	// WiSunJoinStateAcquirePANConfiguration selects AcquirePANConfiguration.
	WiSunJoinStateAcquirePANConfiguration WiSunJoinState = 3
	// WiSunJoinStateConfigureRouting selects ConfigureRouting.
	WiSunJoinStateConfigureRouting WiSunJoinState = 4
	// WiSunJoinStateOperational selects Operational.
	WiSunJoinStateOperational WiSunJoinState = 5
)

// WiSunNeighbourType identifies a normative wireless protocol value.
type WiSunNeighbourType uint8

const (
	// WiSunNeighbourTypeUndetermined selects Undetermined.
	WiSunNeighbourTypeUndetermined WiSunNeighbourType = 0
	// WiSunNeighbourTypeParent selects Parent.
	WiSunNeighbourTypeParent WiSunNeighbourType = 1
	// WiSunNeighbourTypeChild selects Child.
	WiSunNeighbourTypeChild WiSunNeighbourType = 2
	// WiSunNeighbourTypeSibling selects Sibling.
	WiSunNeighbourTypeSibling WiSunNeighbourType = 3
)

// WiSunRoutingMethod identifies a normative wireless protocol value.
type WiSunRoutingMethod uint8

const (
	// WiSunRoutingMethodLayer2 selects Layer2.
	WiSunRoutingMethodLayer2 WiSunRoutingMethod = 0
	// WiSunRoutingMethodLayer3 selects Layer3.
	WiSunRoutingMethodLayer3 WiSunRoutingMethod = 1
)
