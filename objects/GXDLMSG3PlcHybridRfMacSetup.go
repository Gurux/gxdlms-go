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
	"fmt"
	"strings"

	"github.com/Gurux/gxdlms-go/dlmserrors"
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
)

// GXDLMSG3PlcHybridRfMacSetup represents the COSEM G3PlcHybridRfMacSetup interface class.
type GXDLMSG3PlcHybridRfMacSetup struct {
	GXDLMSObject
	// MacMaxBeRf specifies maximum RF CSMA backoff exponent; this must exceed the minimum exponent.
	MacMaxBeRf uint8
	// MacMaxCsmaBackoffsRf specifies maximum number of RF channel-access backoff attempts.
	MacMaxCsmaBackoffsRf uint8
	// MacMaxFrameRetriesRf specifies maximum number of RF frame retransmissions.
	MacMaxFrameRetriesRf uint8
	// MacMinBeRf specifies minimum RF CSMA backoff exponent.
	MacMinBeRf uint8
	// MacFrameCounterRf specifies outgoing RF MAC frame counter used for frame ciphering.
	MacFrameCounterRf uint32
	// MacDuplicateDetectionTtlRf specifies retention time in seconds for RF source-address and sequence-number duplicate detection.
	MacDuplicateDetectionTtlRf uint8
	// MacPosTableRf specifies RF personal operating space entries for neighbouring devices.
	MacPosTableRf []GXDLMSHybridRfPosEntry
	// MacOperatingModeRf specifies IEEE 802.15.4 RF operating mode identifier.
	MacOperatingModeRf uint8
	// MacChannelNumberRf specifies RF channel number used for scanning and data transmission.
	MacChannelNumberRf uint16
	// MacDutyCycleUsageRf specifies percentage of the permitted RF transmission time used in the current measurement window.
	MacDutyCycleUsageRf uint8
	// MacDutyCyclePeriodRf specifies sliding-window RF duty-cycle measurement period, in seconds.
	MacDutyCyclePeriodRf uint16
	// MacDutyCycleLimitRf specifies permitted RF transmission time within the measurement period, in seconds.
	MacDutyCycleLimitRf uint16
	// MacDutyCycleThresholdRf specifies RF duty-cycle percentage at which transmissions are stopped.
	MacDutyCycleThresholdRf uint8
	// MacDisablePhyRf specifies whether RF physical-layer transmission and reception are disabled.
	MacDisablePhyRf bool
	// MacFrequencyBandRf specifies IEEE 802.15.4 frequency-band enumeration value.
	MacFrequencyBandRf uint8
	// MacTransmitAttenRf specifies attenuation in decibels applied to all RF transmissions.
	MacTransmitAttenRf uint8
	// MacAdaptivePowerStepRf specifies maximum RF transmit-power adjustment in decibels per adaptation step.
	MacAdaptivePowerStepRf uint8
	// MacAdaptivePowerHighBoundRf specifies reverse LQI threshold above which RF transmit power is reduced; 255 disables the threshold.
	MacAdaptivePowerHighBoundRf uint8
	// MacAdaptivePowerLowBoundRf specifies reverse LQI threshold below which RF transmit power is increased; zero disables the threshold.
	MacAdaptivePowerLowBoundRf uint8
	// MacPosRecentEntriesRf specifies number of recently refreshed RF neighbours above the low trickle LQI threshold.
	MacPosRecentEntriesRf uint16
	// MacHoppingEnabledRf specifies frequency-hopping control flag as specified by the G3 hybrid RF MAC PIB.
	MacHoppingEnabledRf bool
	// MacBroadcastIntervalDurationRf specifies time in milliseconds between the start of consecutive RF broadcast slots.
	MacBroadcastIntervalDurationRf uint16
	// MacBroadcastSlotDurationRf specifies duration of an RF broadcast slot, in milliseconds.
	MacBroadcastSlotDurationRf uint8
	// MacUnicastSlotDurationRf specifies duration of an RF unicast slot, in milliseconds.
	MacUnicastSlotDurationRf uint8
	// MacExtendedBitmapRf specifies 129-bit channel availability map, with one bit for each numbered RF channel.
	MacExtendedBitmapRf string
	// MacBeaconRandomizationWindowLengthRf specifies RF beacon randomization window, in milliseconds.
	MacBeaconRandomizationWindowLengthRf uint16
	// MacAdditionalChannelScanTimeRf specifies additional RF channel listening time after beacon randomization, in milliseconds.
	MacAdditionalChannelScanTimeRf uint8
	// MacMaxCcaAttemptsRetriesRf specifies maximum number of retries following a clear-channel-assessment failure.
	MacMaxCcaAttemptsRetriesRf uint8
	// MacMinInterTxIntervalRf specifies minimum interval between transmissions on the same RF channel, in milliseconds.
	MacMinInterTxIntervalRf uint16
	// MacInitialRetryTimeRf specifies initial RF frame retransmission delay, in milliseconds.
	MacInitialRetryTimeRf uint16
	// MacMaximumRetryTimeRf specifies maximum RF frame retransmission delay, in milliseconds.
	MacMaximumRetryTimeRf uint16
	// MacMaxClockDriftRf specifies maximum absolute local clock drift in parts per million; 255 means unspecified.
	MacMaxClockDriftRf uint8
	// MacFhUnicastScheduleAddressRf specifies short address used to calculate the device frequency-hopping unicast channel.
	MacFhUnicastScheduleAddressRf uint16
	// MacFhUnicastSlotNumberRf specifies current frequency-hopping unicast slot number.
	MacFhUnicastSlotNumberRf uint16
	// MacFhUnicastOffsetRf specifies offset from the start of the current unicast slot, in milliseconds.
	MacFhUnicastOffsetRf uint8
	// MacMinGuardTimeRf specifies minimum guard time used by the RF frequency-hopping mechanism, in milliseconds.
	MacMinGuardTimeRf uint8
	// MacMaxBcastResyncWaitUnitRf specifies maximum number of broadcast intervals to wait during RF broadcast resynchronization.
	MacMaxBcastResyncWaitUnitRf uint8
}

// Base returns the common COSEM object state.
func (g *GXDLMSG3PlcHybridRfMacSetup) Base() *GXDLMSObject { return &g.GXDLMSObject }

// GetMaxSupportedVersion returns the highest implemented class version.
func (g *GXDLMSG3PlcHybridRfMacSetup) GetMaxSupportedVersion() int { return 1 }

// GetAttributeCount returns the attribute count for the selected version.
func (g *GXDLMSG3PlcHybridRfMacSetup) GetAttributeCount() int {
	if g.Version == 0 {
		return 15
	}
	return 38
}

// GetMethodCount returns the number of supported actions.
func (g *GXDLMSG3PlcHybridRfMacSetup) GetMethodCount() int { return 1 }

// GetAttributeIndexToRead selects readable attributes, optionally including all attributes.
func (g *GXDLMSG3PlcHybridRfMacSetup) GetAttributeIndexToRead(all bool) []int {
	var ret []int
	for i := 1; i <= g.GetAttributeCount(); i++ {
		if all || (i == 1 && g.LogicalName() == "") || (i > 1 && g.CanRead(i)) {
			ret = append(ret, i)
		}
	}
	return ret
}

// GetNames returns localized attribute names.
func (g *GXDLMSG3PlcHybridRfMacSetup) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemPlcMacMaxBeRf", "CosemPlcMacMaxCsmaBackoffsRf", "CosemPlcMacMaxFrameRetriesRf", "CosemPlcMacMinBeRf", "CosemPlcMacFrameCounterRf", "CosemPlcMacDuplicateDetectionTtlRf", "CosemPlcMacPosTableRf", "CosemPlcMacOperatingModeRf", "CosemPlcMacChannelNumberRf", "CosemPlcMacDutyCycleUsageRf", "CosemPlcMacDutyCyclePeriodRf", "CosemPlcMacDutyCycleLimitRf", "CosemPlcMacDutyCycleThresholdRf", "CosemPlcMacDisablePhyRf", "CosemPlcMacFrequencyBandRf", "CosemPlcMacTransmitAttenRf", "CosemPlcMacAdaptivePowerStepRf", "CosemPlcMacAdaptivePowerHighBoundRf", "CosemPlcMacAdaptivePowerLowBoundRf", "CosemPlcMacPosRecentEntriesRf", "CosemPlcMacHoppingEnabledRf", "CosemPlcMacBroadcastIntervalDurationRf", "CosemPlcMacBroadcastSlotDurationRf", "CosemPlcMacUnicastSlotDurationRf", "CosemPlcMacExtendedBitmapRf", "CosemPlcMacBeaconRandomizationWindowLengthRf", "CosemPlcMacAdditionalChannelScanTimeRf", "CosemPlcMacMaxCcaAttemptsRetriesRf", "CosemPlcMacMinInterTxIntervalRf", "CosemPlcMacInitialRetryTimeRf", "CosemPlcMacMaximumRetryTimeRf", "CosemPlcMacMaxClockDriftRf", "CosemPlcMacFhUnicastScheduleAddressRf", "CosemPlcMacFhUnicastSlotNumberRf", "CosemPlcMacFhUnicastOffsetRf", "CosemPlcMacMinGuardTimeRf", "CosemPlcMacMaxBcastResyncWaitUnitRf")[:g.GetAttributeCount()]
}

// GetMethodNames returns localized action names.
func (g *GXDLMSG3PlcHybridRfMacSetup) GetMethodNames() []string {
	return cosemNames(&g.GXDLMSObject, "CosemPlcGetPosTableEntry")
}

// GetValues returns the current typed attribute values.
func (g *GXDLMSG3PlcHybridRfMacSetup) GetValues() []any {
	return []any{g.LogicalName(), g.MacMaxBeRf, g.MacMaxCsmaBackoffsRf, g.MacMaxFrameRetriesRf, g.MacMinBeRf, g.MacFrameCounterRf, g.MacDuplicateDetectionTtlRf, g.MacPosTableRf, g.MacOperatingModeRf, g.MacChannelNumberRf, g.MacDutyCycleUsageRf, g.MacDutyCyclePeriodRf, g.MacDutyCycleLimitRf, g.MacDutyCycleThresholdRf, g.MacDisablePhyRf, g.MacFrequencyBandRf, g.MacTransmitAttenRf, g.MacAdaptivePowerStepRf, g.MacAdaptivePowerHighBoundRf, g.MacAdaptivePowerLowBoundRf, g.MacPosRecentEntriesRf, g.MacHoppingEnabledRf, g.MacBroadcastIntervalDurationRf, g.MacBroadcastSlotDurationRf, g.MacUnicastSlotDurationRf, g.MacExtendedBitmapRf, g.MacBeaconRandomizationWindowLengthRf, g.MacAdditionalChannelScanTimeRf, g.MacMaxCcaAttemptsRetriesRf, g.MacMinInterTxIntervalRf, g.MacInitialRetryTimeRf, g.MacMaximumRetryTimeRf, g.MacMaxClockDriftRf, g.MacFhUnicastScheduleAddressRf, g.MacFhUnicastSlotNumberRf, g.MacFhUnicastOffsetRf, g.MacMinGuardTimeRf, g.MacMaxBcastResyncWaitUnitRf}[:g.GetAttributeCount()]
}

// GetDataType returns the A-XDR type or ErrInvalidAttributeIndex.
func (g *GXDLMSG3PlcHybridRfMacSetup) GetDataType(index int) (enums.DataType, error) {
	if index < 1 || index > g.GetAttributeCount() {
		return 0, dlmserrors.ErrInvalidAttributeIndex
	}
	switch index {
	case 1:
		return enums.DataTypeOctetString, nil
	case 2:
		return enums.DataTypeUint8, nil
	case 3:
		return enums.DataTypeUint8, nil
	case 4:
		return enums.DataTypeUint8, nil
	case 5:
		return enums.DataTypeUint8, nil
	case 6:
		return enums.DataTypeUint32, nil
	case 7:
		if g.Version == 0 {
			return enums.DataTypeBitString, nil
		}
		return enums.DataTypeUint8, nil
	case 8:
		return enums.DataTypeArray, nil
	case 9:
		return enums.DataTypeUint8, nil
	case 10:
		return enums.DataTypeUint16, nil
	case 11:
		return enums.DataTypeUint8, nil
	case 12:
		return enums.DataTypeUint16, nil
	case 13:
		return enums.DataTypeUint16, nil
	case 14:
		return enums.DataTypeUint8, nil
	case 15:
		return enums.DataTypeBoolean, nil
	case 16:
		return enums.DataTypeEnum, nil
	case 17:
		return enums.DataTypeUint8, nil
	case 18:
		return enums.DataTypeUint8, nil
	case 19:
		return enums.DataTypeUint8, nil
	case 20:
		return enums.DataTypeUint8, nil
	case 21:
		return enums.DataTypeUint16, nil
	case 22:
		return enums.DataTypeBoolean, nil
	case 23:
		return enums.DataTypeUint16, nil
	case 24:
		return enums.DataTypeUint8, nil
	case 25:
		return enums.DataTypeUint8, nil
	case 26:
		return enums.DataTypeBitString, nil
	case 27:
		return enums.DataTypeUint16, nil
	case 28:
		return enums.DataTypeUint8, nil
	case 29:
		return enums.DataTypeUint8, nil
	case 30:
		return enums.DataTypeUint16, nil
	case 31:
		return enums.DataTypeUint16, nil
	case 32:
		return enums.DataTypeUint16, nil
	case 33:
		return enums.DataTypeUint8, nil
	case 34:
		return enums.DataTypeUint16, nil
	case 35:
		return enums.DataTypeUint16, nil
	case 36:
		return enums.DataTypeUint8, nil
	case 37:
		return enums.DataTypeUint8, nil
	case 38:
		return enums.DataTypeUint8, nil
	}
	return 0, dlmserrors.ErrInvalidAttributeIndex
}

// encodeMacPosTableRf writes the version-specific typed table layout.
func (g *GXDLMSG3PlcHybridRfMacSetup) encodeMacPosTableRf(s *settings.GXDLMSSettings, entries []GXDLMSHybridRfPosEntry) ([]byte, error) {
	rows := make([][]any, 0, len(entries))
	for _, entry := range entries {
		row := []any{entry.ShortAddress, entry.ForwardLqi, entry.ReverseLqi, entry.DutyCycle, entry.ForwardTxPowerOffset, entry.ReverseTxPowerOffset, entry.PosValidTime}
		if g.Version > 0 {
			row = append(row, entry.SlotNumber, entry.Offset, entry.ClockDrift, entry.TimingAccuracy, entry.ReverseLqiValidTime)
		}
		rows = append(rows, row)
	}
	dts := []enums.DataType{enums.DataTypeUint16, enums.DataTypeUint8, enums.DataTypeUint8, enums.DataTypeUint8, enums.DataTypeUint8, enums.DataTypeUint8, enums.DataTypeUint8}
	if g.Version > 0 {
		dts = append(dts, enums.DataTypeUint16, enums.DataTypeUint8, enums.DataTypeUint8, enums.DataTypeUint8, enums.DataTypeUint8)
	}
	return plcRows(s, rows, dts)
}

// GetValue reads an attribute, encoding composite values with their A-XDR tags.
func (g *GXDLMSG3PlcHybridRfMacSetup) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	if e.Index < 1 || int(e.Index) > g.GetAttributeCount() {
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, dlmserrors.ErrInvalidAttributeIndex
	}
	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		return g.MacMaxBeRf, nil
	case 3:
		return g.MacMaxCsmaBackoffsRf, nil
	case 4:
		return g.MacMaxFrameRetriesRf, nil
	case 5:
		return g.MacMinBeRf, nil
	case 6:
		return g.MacFrameCounterRf, nil
	case 7:
		if g.Version == 0 {
			return types.NewGXBitStringFromInteger(int(g.MacDuplicateDetectionTtlRf), 8)
		}
		return g.MacDuplicateDetectionTtlRf, nil
	case 8:
		e.ByteArray = true
		return g.encodeMacPosTableRf(settings, g.MacPosTableRf)
	case 9:
		return g.MacOperatingModeRf, nil
	case 10:
		return g.MacChannelNumberRf, nil
	case 11:
		return g.MacDutyCycleUsageRf, nil
	case 12:
		return g.MacDutyCyclePeriodRf, nil
	case 13:
		return g.MacDutyCycleLimitRf, nil
	case 14:
		return g.MacDutyCycleThresholdRf, nil
	case 15:
		return g.MacDisablePhyRf, nil
	case 16:
		return g.MacFrequencyBandRf, nil
	case 17:
		return g.MacTransmitAttenRf, nil
	case 18:
		return g.MacAdaptivePowerStepRf, nil
	case 19:
		return g.MacAdaptivePowerHighBoundRf, nil
	case 20:
		return g.MacAdaptivePowerLowBoundRf, nil
	case 21:
		return g.MacPosRecentEntriesRf, nil
	case 22:
		return g.MacHoppingEnabledRf, nil
	case 23:
		return g.MacBroadcastIntervalDurationRf, nil
	case 24:
		return g.MacBroadcastSlotDurationRf, nil
	case 25:
		return g.MacUnicastSlotDurationRf, nil
	case 26:
		return g.MacExtendedBitmapRf, nil
	case 27:
		return g.MacBeaconRandomizationWindowLengthRf, nil
	case 28:
		return g.MacAdditionalChannelScanTimeRf, nil
	case 29:
		return g.MacMaxCcaAttemptsRetriesRf, nil
	case 30:
		return g.MacMinInterTxIntervalRf, nil
	case 31:
		return g.MacInitialRetryTimeRf, nil
	case 32:
		return g.MacMaximumRetryTimeRf, nil
	case 33:
		return g.MacMaxClockDriftRf, nil
	case 34:
		return g.MacFhUnicastScheduleAddressRf, nil
	case 35:
		return g.MacFhUnicastSlotNumberRf, nil
	case 36:
		return g.MacFhUnicastOffsetRf, nil
	case 37:
		return g.MacMinGuardTimeRf, nil
	case 38:
		return g.MacMaxBcastResyncWaitUnitRf, nil
	}
	return nil, dlmserrors.ErrInvalidAttributeIndex
}

// SetValue updates a typed attribute after validating its complete value.
func (g *GXDLMSG3PlcHybridRfMacSetup) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	if e.Index < 1 || int(e.Index) > g.GetAttributeCount() {
		e.Error = enums.ErrorCodeReadWriteDenied
		return dlmserrors.ErrInvalidAttributeIndex
	}
	switch e.Index {
	case 1:
		ln, err := helpers.ToLogicalName(e.Value)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		return g.SetLogicalName(ln)
	case 2:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MacMaxBeRf = uint8(v)
		return nil
	case 3:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MacMaxCsmaBackoffsRf = uint8(v)
		return nil
	case 4:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MacMaxFrameRetriesRf = uint8(v)
		return nil
	case 5:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MacMinBeRf = uint8(v)
		return nil
	case 6:
		v, err := cosemUint(e.Value, 32)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MacFrameCounterRf = uint32(v)
		return nil
	case 7:
		if g.Version == 0 {
			switch v := e.Value.(type) {
			case *types.GXBitString:
				if v == nil || v.Length() != 8 {
					e.Error = enums.ErrorCodeUnmatchedType
					return fmt.Errorf("invalid PLC bit string")
				}
				g.MacDuplicateDetectionTtlRf = uint8(v.ToInteger())
				return nil
			case types.GXBitString:
				if v.Length() != 8 {
					e.Error = enums.ErrorCodeUnmatchedType
					return fmt.Errorf("invalid PLC bit string")
				}
				g.MacDuplicateDetectionTtlRf = uint8(v.ToInteger())
				return nil
			}
		}
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MacDuplicateDetectionTtlRf = uint8(v)
		return nil
	case 8:
		rows, err := cosemArray(e.Value)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		next := make([]GXDLMSHybridRfPosEntry, 0, len(rows))
		for _, raw := range rows {
			row, err := cosemArray(raw)
			if err != nil || len(row) != func() int {
				if g.Version == 0 {
					return 7
				}
				return 12
			}() {
				e.Error = enums.ErrorCodeUnmatchedType
				return fmt.Errorf("invalid PLC table row")
			}
			var entry GXDLMSHybridRfPosEntry
			v0, err := cosemUint(row[0], 16)
			if err != nil {
				e.Error = enums.ErrorCodeUnmatchedType
				return err
			}
			entry.ShortAddress = uint16(v0)
			v1, err := cosemUint(row[1], 8)
			if err != nil {
				e.Error = enums.ErrorCodeUnmatchedType
				return err
			}
			entry.ForwardLqi = uint8(v1)
			v2, err := cosemUint(row[2], 8)
			if err != nil {
				e.Error = enums.ErrorCodeUnmatchedType
				return err
			}
			entry.ReverseLqi = uint8(v2)
			v3, err := cosemUint(row[3], 8)
			if err != nil {
				e.Error = enums.ErrorCodeUnmatchedType
				return err
			}
			entry.DutyCycle = uint8(v3)
			v4, err := cosemUint(row[4], 8)
			if err != nil {
				e.Error = enums.ErrorCodeUnmatchedType
				return err
			}
			entry.ForwardTxPowerOffset = uint8(v4)
			v5, err := cosemUint(row[5], 8)
			if err != nil {
				e.Error = enums.ErrorCodeUnmatchedType
				return err
			}
			entry.ReverseTxPowerOffset = uint8(v5)
			v6, err := cosemUint(row[6], 8)
			if err != nil {
				e.Error = enums.ErrorCodeUnmatchedType
				return err
			}
			entry.PosValidTime = uint8(v6)
			if g.Version > 0 {
				v7, err := cosemUint(row[7], 16)
				if err != nil {
					e.Error = enums.ErrorCodeUnmatchedType
					return err
				}
				entry.SlotNumber = uint16(v7)
			}
			if g.Version > 0 {
				v8, err := cosemUint(row[8], 8)
				if err != nil {
					e.Error = enums.ErrorCodeUnmatchedType
					return err
				}
				entry.Offset = uint8(v8)
			}
			if g.Version > 0 {
				v9, err := cosemUint(row[9], 8)
				if err != nil {
					e.Error = enums.ErrorCodeUnmatchedType
					return err
				}
				entry.ClockDrift = uint8(v9)
			}
			if g.Version > 0 {
				v10, err := cosemUint(row[10], 8)
				if err != nil {
					e.Error = enums.ErrorCodeUnmatchedType
					return err
				}
				entry.TimingAccuracy = uint8(v10)
			}
			if g.Version > 0 {
				v11, err := cosemUint(row[11], 8)
				if err != nil {
					e.Error = enums.ErrorCodeUnmatchedType
					return err
				}
				entry.ReverseLqiValidTime = uint8(v11)
			}
			next = append(next, entry)
		}
		g.MacPosTableRf = next
		return nil
	case 9:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MacOperatingModeRf = uint8(v)
		return nil
	case 10:
		v, err := cosemUint(e.Value, 16)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MacChannelNumberRf = uint16(v)
		return nil
	case 11:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MacDutyCycleUsageRf = uint8(v)
		return nil
	case 12:
		v, err := cosemUint(e.Value, 16)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MacDutyCyclePeriodRf = uint16(v)
		return nil
	case 13:
		v, err := cosemUint(e.Value, 16)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MacDutyCycleLimitRf = uint16(v)
		return nil
	case 14:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MacDutyCycleThresholdRf = uint8(v)
		return nil
	case 15:
		v, err := plcBool(e.Value)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MacDisablePhyRf = v
		return nil
	case 16:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MacFrequencyBandRf = uint8(v)
		return nil
	case 17:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MacTransmitAttenRf = uint8(v)
		return nil
	case 18:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MacAdaptivePowerStepRf = uint8(v)
		return nil
	case 19:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MacAdaptivePowerHighBoundRf = uint8(v)
		return nil
	case 20:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MacAdaptivePowerLowBoundRf = uint8(v)
		return nil
	case 21:
		v, err := cosemUint(e.Value, 16)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MacPosRecentEntriesRf = uint16(v)
		return nil
	case 22:
		v, err := plcBool(e.Value)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MacHoppingEnabledRf = v
		return nil
	case 23:
		v, err := cosemUint(e.Value, 16)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MacBroadcastIntervalDurationRf = uint16(v)
		return nil
	case 24:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MacBroadcastSlotDurationRf = uint8(v)
		return nil
	case 25:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MacUnicastSlotDurationRf = uint8(v)
		return nil
	case 26:
		var v string
		switch x := e.Value.(type) {
		case string:
			v = x
		case *types.GXBitString:
			if x == nil {
				e.Error = enums.ErrorCodeUnmatchedType
				return fmt.Errorf("nil PLC bit string")
			}
			v = x.String()
		case types.GXBitString:
			v = x.String()
		default:
			e.Error = enums.ErrorCodeUnmatchedType
			return fmt.Errorf("invalid PLC bit string")
		}
		if _, err := plcBitString(v); err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MacExtendedBitmapRf = v
		return nil
	case 27:
		v, err := cosemUint(e.Value, 16)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MacBeaconRandomizationWindowLengthRf = uint16(v)
		return nil
	case 28:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MacAdditionalChannelScanTimeRf = uint8(v)
		return nil
	case 29:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MacMaxCcaAttemptsRetriesRf = uint8(v)
		return nil
	case 30:
		v, err := cosemUint(e.Value, 16)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MacMinInterTxIntervalRf = uint16(v)
		return nil
	case 31:
		v, err := cosemUint(e.Value, 16)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MacInitialRetryTimeRf = uint16(v)
		return nil
	case 32:
		v, err := cosemUint(e.Value, 16)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MacMaximumRetryTimeRf = uint16(v)
		return nil
	case 33:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MacMaxClockDriftRf = uint8(v)
		return nil
	case 34:
		v, err := cosemUint(e.Value, 16)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MacFhUnicastScheduleAddressRf = uint16(v)
		return nil
	case 35:
		v, err := cosemUint(e.Value, 16)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MacFhUnicastSlotNumberRf = uint16(v)
		return nil
	case 36:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MacFhUnicastOffsetRf = uint8(v)
		return nil
	case 37:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MacMinGuardTimeRf = uint8(v)
		return nil
	case 38:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MacMaxBcastResyncWaitUnitRf = uint8(v)
		return nil
	}
	return dlmserrors.ErrInvalidAttributeIndex
}

// Load loads the reference-compatible XML fields.
func (g *GXDLMSG3PlcHybridRfMacSetup) Load(reader *GXXmlReader) error {
	{
		v, err := reader.ReadElementContentAsULong("MacMaxBeRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<8-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MacMaxBeRf = uint8(v)
	}
	{
		v, err := reader.ReadElementContentAsULong("MacMaxCsmaBackoffsRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<8-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MacMaxCsmaBackoffsRf = uint8(v)
	}
	{
		v, err := reader.ReadElementContentAsULong("MacMaxFrameRetriesRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<8-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MacMaxFrameRetriesRf = uint8(v)
	}
	{
		v, err := reader.ReadElementContentAsULong("MacMinBeRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<8-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MacMinBeRf = uint8(v)
	}
	{
		v, err := reader.ReadElementContentAsULong("MacFrameCounterRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<32-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MacFrameCounterRf = uint32(v)
	}
	{
		v, err := reader.ReadElementContentAsULong("MacDuplicateDetectionTtlRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<8-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MacDuplicateDetectionTtlRf = uint8(v)
	}
	{
		g.MacPosTableRf = make([]GXDLMSHybridRfPosEntry, 0)
		if ok, err := reader.IsStartElementNamed("MacPosTableRf", true); err != nil {
			return err
		} else if ok {
			for {
				ok, err := reader.IsStartElementNamed("Item", true)
				if err != nil {
					return err
				}
				if !ok {
					break
				}
				var entry GXDLMSHybridRfPosEntry
				{
					v, err := reader.ReadElementContentAsULong("ShortAddress", 0)
					if err != nil {
						return err
					}
					if v > uint64(1<<16-1) {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.ShortAddress = uint16(v)
				}
				{
					v, err := reader.ReadElementContentAsULong("ForwardLqi", 0)
					if err != nil {
						return err
					}
					if v > uint64(1<<8-1) {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.ForwardLqi = uint8(v)
				}
				{
					v, err := reader.ReadElementContentAsULong("ReverseLqi", 0)
					if err != nil {
						return err
					}
					if v > uint64(1<<8-1) {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.ReverseLqi = uint8(v)
				}
				{
					v, err := reader.ReadElementContentAsULong("DutyCycle", 0)
					if err != nil {
						return err
					}
					if v > uint64(1<<8-1) {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.DutyCycle = uint8(v)
				}
				{
					v, err := reader.ReadElementContentAsULong("ForwardTxPowerOffset", 0)
					if err != nil {
						return err
					}
					if v > uint64(1<<8-1) {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.ForwardTxPowerOffset = uint8(v)
				}
				{
					v, err := reader.ReadElementContentAsULong("ReverseTxPowerOffset", 0)
					if err != nil {
						return err
					}
					if v > uint64(1<<8-1) {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.ReverseTxPowerOffset = uint8(v)
				}
				{
					v, err := reader.ReadElementContentAsULong("PosValidTime", 0)
					if err != nil {
						return err
					}
					if v > uint64(1<<8-1) {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.PosValidTime = uint8(v)
				}
				{
					if g.Version > 0 {
						v, err := reader.ReadElementContentAsULong("SlotNumber", 0)
						if err != nil {
							return err
						}
						if v > uint64(1<<16-1) {
							return fmt.Errorf("invalid PLC XML numeric range")
						}
						entry.SlotNumber = uint16(v)
					}
				}
				{
					if g.Version > 0 {
						v, err := reader.ReadElementContentAsULong("Offset", 0)
						if err != nil {
							return err
						}
						if v > uint64(1<<8-1) {
							return fmt.Errorf("invalid PLC XML numeric range")
						}
						entry.Offset = uint8(v)
					}
				}
				{
					if g.Version > 0 {
						v, err := reader.ReadElementContentAsULong("ClockDrift", 0)
						if err != nil {
							return err
						}
						if v > uint64(1<<8-1) {
							return fmt.Errorf("invalid PLC XML numeric range")
						}
						entry.ClockDrift = uint8(v)
					}
				}
				{
					if g.Version > 0 {
						v, err := reader.ReadElementContentAsULong("TimingAccuracy", 0)
						if err != nil {
							return err
						}
						if v > uint64(1<<8-1) {
							return fmt.Errorf("invalid PLC XML numeric range")
						}
						entry.TimingAccuracy = uint8(v)
					}
				}
				{
					if g.Version > 0 {
						v, err := reader.ReadElementContentAsULong("ReverseLqiValidTime", 0)
						if err != nil {
							return err
						}
						if v > uint64(1<<8-1) {
							return fmt.Errorf("invalid PLC XML numeric range")
						}
						entry.ReverseLqiValidTime = uint8(v)
					}
				}
				if err := reader.ReadEndElement("Item"); err != nil {
					return err
				}
				g.MacPosTableRf = append(g.MacPosTableRf, entry)
			}
			if err := reader.ReadEndElement("MacPosTableRf"); err != nil {
				return err
			}
		}
	}
	{
		v, err := reader.ReadElementContentAsULong("MacOperatingModeRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<8-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MacOperatingModeRf = uint8(v)
	}
	{
		v, err := reader.ReadElementContentAsULong("MacChannelNumberRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<16-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MacChannelNumberRf = uint16(v)
	}
	{
		v, err := reader.ReadElementContentAsULong("MacDutyCycleUsageRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<8-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MacDutyCycleUsageRf = uint8(v)
	}
	{
		v, err := reader.ReadElementContentAsULong("MacDutyCyclePeriodRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<16-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MacDutyCyclePeriodRf = uint16(v)
	}
	{
		v, err := reader.ReadElementContentAsULong("MacDutyCycleLimitRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<16-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MacDutyCycleLimitRf = uint16(v)
	}
	{
		v, err := reader.ReadElementContentAsULong("MacDutyCycleThresholdRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<8-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MacDutyCycleThresholdRf = uint8(v)
	}
	{
		v, err := plcReadBool(reader, "MacDisablePhyRf", false)
		if err != nil {
			return err
		}
		g.MacDisablePhyRf = v
	}
	if g.Version > 0 {
		v, err := reader.ReadElementContentAsULong("MacFrequencyBandRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<8-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MacFrequencyBandRf = uint8(v)
	}
	if g.Version > 0 {
		v, err := reader.ReadElementContentAsULong("MacTransmitAttenRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<8-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MacTransmitAttenRf = uint8(v)
	}
	if g.Version > 0 {
		v, err := reader.ReadElementContentAsULong("MacAdaptivePowerStepRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<8-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MacAdaptivePowerStepRf = uint8(v)
	}
	if g.Version > 0 {
		v, err := reader.ReadElementContentAsULong("MacAdaptivePowerHighBoundRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<8-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MacAdaptivePowerHighBoundRf = uint8(v)
	}
	if g.Version > 0 {
		v, err := reader.ReadElementContentAsULong("MacAdaptivePowerLowBoundRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<8-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MacAdaptivePowerLowBoundRf = uint8(v)
	}
	if g.Version > 0 {
		v, err := reader.ReadElementContentAsULong("MacPosRecentEntriesRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<16-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MacPosRecentEntriesRf = uint16(v)
	}
	if g.Version > 0 {
		v, err := plcReadBool(reader, "MacHoppingEnabledRf", false)
		if err != nil {
			return err
		}
		g.MacHoppingEnabledRf = v
	}
	if g.Version > 0 {
		v, err := reader.ReadElementContentAsULong("MacBroadcastIntervalDurationRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<16-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MacBroadcastIntervalDurationRf = uint16(v)
	}
	if g.Version > 0 {
		v, err := reader.ReadElementContentAsULong("MacBroadcastSlotDurationRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<8-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MacBroadcastSlotDurationRf = uint8(v)
	}
	if g.Version > 0 {
		v, err := reader.ReadElementContentAsULong("MacUnicastSlotDurationRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<8-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MacUnicastSlotDurationRf = uint8(v)
	}
	if g.Version > 0 {
		v, err := reader.ReadElementContentAsString("MacExtendedBitmapRf", "")
		if err != nil {
			return err
		}
		if _, err := plcBitString(v); err != nil {
			return err
		}
		g.MacExtendedBitmapRf = v
	}
	if g.Version > 0 {
		v, err := reader.ReadElementContentAsULong("MacBeaconRandomizationWindowLengthRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<16-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MacBeaconRandomizationWindowLengthRf = uint16(v)
	}
	if g.Version > 0 {
		v, err := reader.ReadElementContentAsULong("MacAdditionalChannelScanTimeRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<8-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MacAdditionalChannelScanTimeRf = uint8(v)
	}
	if g.Version > 0 {
		v, err := reader.ReadElementContentAsULong("MacMaxCcaAttemptsRetriesRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<8-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MacMaxCcaAttemptsRetriesRf = uint8(v)
	}
	if g.Version > 0 {
		v, err := reader.ReadElementContentAsULong("MacMinInterTxIntervalRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<16-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MacMinInterTxIntervalRf = uint16(v)
	}
	if g.Version > 0 {
		v, err := reader.ReadElementContentAsULong("MacInitialRetryTimeRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<16-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MacInitialRetryTimeRf = uint16(v)
	}
	if g.Version > 0 {
		v, err := reader.ReadElementContentAsULong("MacMaximumRetryTimeRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<16-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MacMaximumRetryTimeRf = uint16(v)
	}
	if g.Version > 0 {
		v, err := reader.ReadElementContentAsULong("MacMaxClockDriftRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<8-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MacMaxClockDriftRf = uint8(v)
	}
	if g.Version > 0 {
		v, err := reader.ReadElementContentAsULong("MacFhUnicastScheduleAddressRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<16-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MacFhUnicastScheduleAddressRf = uint16(v)
	}
	if g.Version > 0 {
		v, err := reader.ReadElementContentAsULong("MacFhUnicastSlotNumberRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<16-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MacFhUnicastSlotNumberRf = uint16(v)
	}
	if g.Version > 0 {
		v, err := reader.ReadElementContentAsULong("MacFhUnicastOffsetRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<8-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MacFhUnicastOffsetRf = uint8(v)
	}
	if g.Version > 0 {
		v, err := reader.ReadElementContentAsULong("MacMinGuardTimeRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<8-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MacMinGuardTimeRf = uint8(v)
	}
	if g.Version > 0 {
		v, err := reader.ReadElementContentAsULong("MacMaxBcastResyncWaitUnitRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<8-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MacMaxBcastResyncWaitUnitRf = uint8(v)
	}
	return nil
}

// Save saves the reference-compatible XML fields.
func (g *GXDLMSG3PlcHybridRfMacSetup) Save(writer *GXXmlWriter) error {
	{
		if err := writer.WriteElementString("MacMaxBeRf", g.MacMaxBeRf); err != nil {
			return err
		}
	}
	{
		if err := writer.WriteElementString("MacMaxCsmaBackoffsRf", g.MacMaxCsmaBackoffsRf); err != nil {
			return err
		}
	}
	{
		if err := writer.WriteElementString("MacMaxFrameRetriesRf", g.MacMaxFrameRetriesRf); err != nil {
			return err
		}
	}
	{
		if err := writer.WriteElementString("MacMinBeRf", g.MacMinBeRf); err != nil {
			return err
		}
	}
	{
		if err := writer.WriteElementString("MacFrameCounterRf", g.MacFrameCounterRf); err != nil {
			return err
		}
	}
	{
		if err := writer.WriteElementString("MacDuplicateDetectionTtlRf", g.MacDuplicateDetectionTtlRf); err != nil {
			return err
		}
	}
	{
		if err := writer.WriteStartElement("MacPosTableRf"); err != nil {
			return err
		}
		for _, entry := range g.MacPosTableRf {
			if err := writer.WriteStartElement("Item"); err != nil {
				return err
			}
			if err := writer.WriteElementString("ShortAddress", entry.ShortAddress); err != nil {
				return err
			}
			if err := writer.WriteElementString("ForwardLqi", entry.ForwardLqi); err != nil {
				return err
			}
			if err := writer.WriteElementString("ReverseLqi", entry.ReverseLqi); err != nil {
				return err
			}
			if err := writer.WriteElementString("DutyCycle", entry.DutyCycle); err != nil {
				return err
			}
			if err := writer.WriteElementString("ForwardTxPowerOffset", entry.ForwardTxPowerOffset); err != nil {
				return err
			}
			if err := writer.WriteElementString("ReverseTxPowerOffset", entry.ReverseTxPowerOffset); err != nil {
				return err
			}
			if err := writer.WriteElementString("PosValidTime", entry.PosValidTime); err != nil {
				return err
			}
			if g.Version > 0 {
				if err := writer.WriteElementString("SlotNumber", entry.SlotNumber); err != nil {
					return err
				}
			}
			if g.Version > 0 {
				if err := writer.WriteElementString("Offset", entry.Offset); err != nil {
					return err
				}
			}
			if g.Version > 0 {
				if err := writer.WriteElementString("ClockDrift", entry.ClockDrift); err != nil {
					return err
				}
			}
			if g.Version > 0 {
				if err := writer.WriteElementString("TimingAccuracy", entry.TimingAccuracy); err != nil {
					return err
				}
			}
			if g.Version > 0 {
				if err := writer.WriteElementString("ReverseLqiValidTime", entry.ReverseLqiValidTime); err != nil {
					return err
				}
			}
			if err := writer.WriteEndElement(); err != nil {
				return err
			}
		}
		if err := writer.WriteEndElement(); err != nil {
			return err
		}
	}
	{
		if err := writer.WriteElementString("MacOperatingModeRf", g.MacOperatingModeRf); err != nil {
			return err
		}
	}
	{
		if err := writer.WriteElementString("MacChannelNumberRf", g.MacChannelNumberRf); err != nil {
			return err
		}
	}
	{
		if err := writer.WriteElementString("MacDutyCycleUsageRf", g.MacDutyCycleUsageRf); err != nil {
			return err
		}
	}
	{
		if err := writer.WriteElementString("MacDutyCyclePeriodRf", g.MacDutyCyclePeriodRf); err != nil {
			return err
		}
	}
	{
		if err := writer.WriteElementString("MacDutyCycleLimitRf", g.MacDutyCycleLimitRf); err != nil {
			return err
		}
	}
	{
		if err := writer.WriteElementString("MacDutyCycleThresholdRf", g.MacDutyCycleThresholdRf); err != nil {
			return err
		}
	}
	{
		if err := writer.WriteElementStringBool("MacDisablePhyRf", g.MacDisablePhyRf); err != nil {
			return err
		}
	}
	if g.Version > 0 {
		if err := writer.WriteElementString("MacFrequencyBandRf", g.MacFrequencyBandRf); err != nil {
			return err
		}
	}
	if g.Version > 0 {
		if err := writer.WriteElementString("MacTransmitAttenRf", g.MacTransmitAttenRf); err != nil {
			return err
		}
	}
	if g.Version > 0 {
		if err := writer.WriteElementString("MacAdaptivePowerStepRf", g.MacAdaptivePowerStepRf); err != nil {
			return err
		}
	}
	if g.Version > 0 {
		if err := writer.WriteElementString("MacAdaptivePowerHighBoundRf", g.MacAdaptivePowerHighBoundRf); err != nil {
			return err
		}
	}
	if g.Version > 0 {
		if err := writer.WriteElementString("MacAdaptivePowerLowBoundRf", g.MacAdaptivePowerLowBoundRf); err != nil {
			return err
		}
	}
	if g.Version > 0 {
		if err := writer.WriteElementString("MacPosRecentEntriesRf", g.MacPosRecentEntriesRf); err != nil {
			return err
		}
	}
	if g.Version > 0 {
		if err := writer.WriteElementStringBool("MacHoppingEnabledRf", g.MacHoppingEnabledRf); err != nil {
			return err
		}
	}
	if g.Version > 0 {
		if err := writer.WriteElementString("MacBroadcastIntervalDurationRf", g.MacBroadcastIntervalDurationRf); err != nil {
			return err
		}
	}
	if g.Version > 0 {
		if err := writer.WriteElementString("MacBroadcastSlotDurationRf", g.MacBroadcastSlotDurationRf); err != nil {
			return err
		}
	}
	if g.Version > 0 {
		if err := writer.WriteElementString("MacUnicastSlotDurationRf", g.MacUnicastSlotDurationRf); err != nil {
			return err
		}
	}
	if g.Version > 0 {
		if err := writer.WriteElementString("MacExtendedBitmapRf", g.MacExtendedBitmapRf); err != nil {
			return err
		}
	}
	if g.Version > 0 {
		if err := writer.WriteElementString("MacBeaconRandomizationWindowLengthRf", g.MacBeaconRandomizationWindowLengthRf); err != nil {
			return err
		}
	}
	if g.Version > 0 {
		if err := writer.WriteElementString("MacAdditionalChannelScanTimeRf", g.MacAdditionalChannelScanTimeRf); err != nil {
			return err
		}
	}
	if g.Version > 0 {
		if err := writer.WriteElementString("MacMaxCcaAttemptsRetriesRf", g.MacMaxCcaAttemptsRetriesRf); err != nil {
			return err
		}
	}
	if g.Version > 0 {
		if err := writer.WriteElementString("MacMinInterTxIntervalRf", g.MacMinInterTxIntervalRf); err != nil {
			return err
		}
	}
	if g.Version > 0 {
		if err := writer.WriteElementString("MacInitialRetryTimeRf", g.MacInitialRetryTimeRf); err != nil {
			return err
		}
	}
	if g.Version > 0 {
		if err := writer.WriteElementString("MacMaximumRetryTimeRf", g.MacMaximumRetryTimeRf); err != nil {
			return err
		}
	}
	if g.Version > 0 {
		if err := writer.WriteElementString("MacMaxClockDriftRf", g.MacMaxClockDriftRf); err != nil {
			return err
		}
	}
	if g.Version > 0 {
		if err := writer.WriteElementString("MacFhUnicastScheduleAddressRf", g.MacFhUnicastScheduleAddressRf); err != nil {
			return err
		}
	}
	if g.Version > 0 {
		if err := writer.WriteElementString("MacFhUnicastSlotNumberRf", g.MacFhUnicastSlotNumberRf); err != nil {
			return err
		}
	}
	if g.Version > 0 {
		if err := writer.WriteElementString("MacFhUnicastOffsetRf", g.MacFhUnicastOffsetRf); err != nil {
			return err
		}
	}
	if g.Version > 0 {
		if err := writer.WriteElementString("MacMinGuardTimeRf", g.MacMinGuardTimeRf); err != nil {
			return err
		}
	}
	if g.Version > 0 {
		if err := writer.WriteElementString("MacMaxBcastResyncWaitUnitRf", g.MacMaxBcastResyncWaitUnitRf); err != nil {
			return err
		}
	}
	return nil
}

// PostLoad finishes loading this self-contained object.
func (g *GXDLMSG3PlcHybridRfMacSetup) PostLoad(reader *GXXmlReader) error { return nil }

// GetPosTableEntry builds the RF neighbour lookup action request.
func (g *GXDLMSG3PlcHybridRfMacSetup) GetPosTableEntry(client IGXDLMSClient, shortAddress uint16) ([][]byte, error) {
	return client.Method(g, 1, shortAddress, enums.DataTypeUint16)
}

// Invoke executes a supported action or reports the COSEM access error.
func (g *GXDLMSG3PlcHybridRfMacSetup) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	if e.Index != 1 {
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, nil
	}
	v, err := cosemUint(e.Parameters, 16)
	if err != nil {
		e.Error = enums.ErrorCodeUnmatchedType
		return nil, nil
	}
	var rows []GXDLMSHybridRfPosEntry
	for _, r := range g.MacPosTableRf {
		if r.ShortAddress == uint16(v) {
			rows = append(rows, r)
		}
	}
	return g.encodeMacPosTableRf(settings, rows)
}

// NewGXDLMSG3PlcHybridRfMacSetup creates the reference defaults; an empty logical name selects 0.0.29.4.0.255.
// A malformed logical name returns a validation error.
func NewGXDLMSG3PlcHybridRfMacSetup(ln string, sn int16) (*GXDLMSG3PlcHybridRfMacSetup, error) {
	if ln == "" {
		ln = "0.0.29.4.0.255"
	}
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSG3PlcHybridRfMacSetup{GXDLMSObject: GXDLMSObject{objectType: enums.ObjectTypeG3PlcHybridRfMacSetup, logicalName: ln, ShortName: sn, Version: 1}, MacMaxBeRf: 8, MacMaxCsmaBackoffsRf: 4, MacMaxFrameRetriesRf: 3, MacMinBeRf: 3, MacFrameCounterRf: 0, MacDuplicateDetectionTtlRf: 3, MacPosTableRf: []GXDLMSHybridRfPosEntry{}, MacOperatingModeRf: 1, MacChannelNumberRf: 29, MacDutyCycleUsageRf: 0, MacDutyCyclePeriodRf: 3600, MacDutyCycleLimitRf: 90, MacDutyCycleThresholdRf: 90, MacFrequencyBandRf: 4, MacTransmitAttenRf: 0, MacAdaptivePowerStepRf: 3, MacAdaptivePowerHighBoundRf: 104, MacAdaptivePowerLowBoundRf: 0, MacBroadcastIntervalDurationRf: 400, MacBroadcastSlotDurationRf: 100, MacUnicastSlotDurationRf: 100, MacExtendedBitmapRf: strings.Repeat("1", 129), MacBeaconRandomizationWindowLengthRf: 12000, MacAdditionalChannelScanTimeRf: 50, MacMaxCcaAttemptsRetriesRf: 15, MacMinInterTxIntervalRf: 0, MacInitialRetryTimeRf: 50, MacMaximumRetryTimeRf: 1000, MacMaxClockDriftRf: 20, MacFhUnicastScheduleAddressRf: 65535, MacMinGuardTimeRf: 2, MacMaxBcastResyncWaitUnitRf: 5}, nil
}
