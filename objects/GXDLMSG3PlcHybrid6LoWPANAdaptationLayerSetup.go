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

	"github.com/Gurux/gxdlms-go/dlmserrors"
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/settings"
)

// GXDLMSG3PlcHybrid6LoWPANAdaptationLayerSetup represents the COSEM G3PlcHybrid6LoWPANAdaptationLayerSetup interface class.
type GXDLMSG3PlcHybrid6LoWPANAdaptationLayerSetup struct {
	GXDLMSObject
	// AdpRoutingTable specifies hybrid routes, including the next-hop medium and version-dependent router indication.
	AdpRoutingTable []GXDLMSHybridRoutingTable
	// AdpBlacklistTable specifies blacklisted hybrid neighbours, their remaining valid times, and their communication media.
	AdpBlacklistTable []GXDLMSHybridBlacklistEntry
	// AdpLowLqiValueRf specifies RF link quality below which a neighbour link is considered unreliable.
	AdpLowLqiValueRf uint8
	// AdpHighLqiValueRf specifies RF link quality above which a neighbour link is considered reliable.
	AdpHighLqiValueRf uint8
	// AdpRoutingConfigurationRf specifies RF routing metric weights for link quality, hops, route load, and duty cycle.
	AdpRoutingConfigurationRf []GXDLMSHybridRoutingConfiguration
	// AdpUseBackupMedia specifies whether a failed transmission may be retried using the backup communication medium.
	AdpUseBackupMedia bool
	// AdpWeakLqiValueRf specifies RF link quality below which a neighbour link is considered weak.
	AdpWeakLqiValueRf uint8
	// AdpTrickleLqiThresholdLowRf specifies low RF LQI threshold used to schedule broadcasts and select redundancy neighbours.
	AdpTrickleLqiThresholdLowRf uint8
	// AdpDelayLowLqiRf specifies RREQ retransmission delay for low-quality RF links, in milliseconds.
	AdpDelayLowLqiRf uint16
	// AdpDelayHighLqiRf specifies RREQ retransmission delay for high-quality RF links, in milliseconds.
	AdpDelayHighLqiRf uint16
	// AdpRreqJitterLowLqiRf specifies RREQ retransmission jitter setting for low-quality RF links.
	AdpRreqJitterLowLqiRf uint8
	// AdpRreqJitterHighLqiRf specifies RREQ retransmission jitter setting for high-quality RF links.
	AdpRreqJitterHighLqiRf uint8
	// AdpClusterTrickleIRf specifies RF cluster trickle interval, in milliseconds.
	AdpClusterTrickleIRf uint16
	// AdpClusterTrickleKRf specifies RF cluster trickle redundancy constant.
	AdpClusterTrickleKRf uint8
	// AdpClusterMinLqiRf specifies minimum RF link quality required for membership in the same cluster.
	AdpClusterMinLqiRf uint8
	// AdpLastGasp specifies whether last-gasp operation is enabled after loss of AC power.
	AdpLastGasp bool
	// AdpProbingInterval specifies interval between neighbour probing operations, in minutes; zero disables probing.
	AdpProbingInterval uint8
	// AdpTrickleLqiThresholdHighRf specifies high RF LQI threshold used to increment the trickle counter.
	AdpTrickleLqiThresholdHighRf uint8
}

// Base returns the common COSEM object state.
func (g *GXDLMSG3PlcHybrid6LoWPANAdaptationLayerSetup) Base() *GXDLMSObject { return &g.GXDLMSObject }

// GetMaxSupportedVersion returns the highest implemented class version.
func (g *GXDLMSG3PlcHybrid6LoWPANAdaptationLayerSetup) GetMaxSupportedVersion() int { return 1 }

// GetAttributeCount returns the attribute count for the selected version.
func (g *GXDLMSG3PlcHybrid6LoWPANAdaptationLayerSetup) GetAttributeCount() int {
	if g.Version == 0 {
		return 7
	}
	return 19
}

// GetMethodCount returns the number of supported actions.
func (g *GXDLMSG3PlcHybrid6LoWPANAdaptationLayerSetup) GetMethodCount() int { return 0 }

// GetAttributeIndexToRead selects readable attributes, optionally including all attributes.
func (g *GXDLMSG3PlcHybrid6LoWPANAdaptationLayerSetup) GetAttributeIndexToRead(all bool) []int {
	var ret []int
	for i := 1; i <= g.GetAttributeCount(); i++ {
		if all || (i == 1 && g.LogicalName() == "") || (i > 1 && g.CanRead(i)) {
			ret = append(ret, i)
		}
	}
	return ret
}

// GetNames returns localized attribute names.
func (g *GXDLMSG3PlcHybrid6LoWPANAdaptationLayerSetup) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemPlcAdpRoutingTable", "CosemPlcAdpBlacklistTable", "CosemPlcAdpLowLqiValueRf", "CosemPlcAdpHighLqiValueRf", "CosemPlcAdpRoutingConfigurationRf", "CosemPlcAdpUseBackupMedia", "CosemPlcAdpWeakLqiValueRf", "CosemPlcAdpTrickleLqiThresholdLowRf", "CosemPlcAdpDelayLowLqiRf", "CosemPlcAdpDelayHighLqiRf", "CosemPlcAdpRreqJitterLowLqiRf", "CosemPlcAdpRreqJitterHighLqiRf", "CosemPlcAdpClusterTrickleIRf", "CosemPlcAdpClusterTrickleKRf", "CosemPlcAdpClusterMinLqiRf", "CosemPlcAdpLastGasp", "CosemPlcAdpProbingInterval", "CosemPlcAdpTrickleLqiThresholdHighRf")[:g.GetAttributeCount()]
}

// GetMethodNames returns localized action names.
func (g *GXDLMSG3PlcHybrid6LoWPANAdaptationLayerSetup) GetMethodNames() []string { return []string{} }

// GetValues returns the current typed attribute values.
func (g *GXDLMSG3PlcHybrid6LoWPANAdaptationLayerSetup) GetValues() []any {
	return []any{g.LogicalName(), g.AdpRoutingTable, g.AdpBlacklistTable, g.AdpLowLqiValueRf, g.AdpHighLqiValueRf, g.AdpRoutingConfigurationRf, g.AdpUseBackupMedia, g.AdpWeakLqiValueRf, g.AdpTrickleLqiThresholdLowRf, g.AdpDelayLowLqiRf, g.AdpDelayHighLqiRf, g.AdpRreqJitterLowLqiRf, g.AdpRreqJitterHighLqiRf, g.AdpClusterTrickleIRf, g.AdpClusterTrickleKRf, g.AdpClusterMinLqiRf, g.AdpLastGasp, g.AdpProbingInterval, g.AdpTrickleLqiThresholdHighRf}[:g.GetAttributeCount()]
}

// GetDataType returns the A-XDR type or ErrInvalidAttributeIndex.
func (g *GXDLMSG3PlcHybrid6LoWPANAdaptationLayerSetup) GetDataType(index int) (enums.DataType, error) {
	if index < 1 || index > g.GetAttributeCount() {
		return 0, dlmserrors.ErrInvalidAttributeIndex
	}
	switch index {
	case 1:
		return enums.DataTypeOctetString, nil
	case 2:
		return enums.DataTypeArray, nil
	case 3:
		return enums.DataTypeArray, nil
	case 4:
		return enums.DataTypeUint8, nil
	case 5:
		return enums.DataTypeUint8, nil
	case 6:
		return enums.DataTypeArray, nil
	case 7:
		return enums.DataTypeBoolean, nil
	case 8:
		return enums.DataTypeUint8, nil
	case 9:
		return enums.DataTypeUint8, nil
	case 10:
		return enums.DataTypeUint16, nil
	case 11:
		return enums.DataTypeUint16, nil
	case 12:
		return enums.DataTypeUint8, nil
	case 13:
		return enums.DataTypeUint8, nil
	case 14:
		return enums.DataTypeUint16, nil
	case 15:
		return enums.DataTypeUint8, nil
	case 16:
		return enums.DataTypeUint8, nil
	case 17:
		return enums.DataTypeBoolean, nil
	case 18:
		return enums.DataTypeUint8, nil
	case 19:
		return enums.DataTypeUint8, nil
	}
	return 0, dlmserrors.ErrInvalidAttributeIndex
}

// encodeAdpRoutingTable writes the version-specific typed table layout.
func (g *GXDLMSG3PlcHybrid6LoWPANAdaptationLayerSetup) encodeAdpRoutingTable(s *settings.GXDLMSSettings, entries []GXDLMSHybridRoutingTable) ([]byte, error) {
	rows := make([][]any, 0, len(entries))
	for _, entry := range entries {
		row := []any{entry.DestinationAddress, entry.NextHopAddress, entry.RouteCost, entry.HopCount, entry.WeakLinkCount, entry.ValidTime, uint8(entry.MediaType)}
		if g.Version > 0 {
			row = append(row, entry.IsRouter)
		}
		rows = append(rows, row)
	}
	dts := []enums.DataType{enums.DataTypeUint16, enums.DataTypeUint16, enums.DataTypeUint16, enums.DataTypeUint8, enums.DataTypeUint8, enums.DataTypeUint16, enums.DataTypeEnum}
	if g.Version > 0 {
		dts = append(dts, enums.DataTypeBoolean)
	}
	return plcRows(s, rows, dts)
}

// encodeAdpBlacklistTable writes the version-specific typed table layout.
func (g *GXDLMSG3PlcHybrid6LoWPANAdaptationLayerSetup) encodeAdpBlacklistTable(s *settings.GXDLMSSettings, entries []GXDLMSHybridBlacklistEntry) ([]byte, error) {
	rows := make([][]any, 0, len(entries))
	for _, entry := range entries {
		row := []any{entry.BlacklistedNeighbourAddress, entry.ValidTime, uint8(entry.MediaType)}
		rows = append(rows, row)
	}
	dts := []enums.DataType{enums.DataTypeUint16, enums.DataTypeUint16, enums.DataTypeEnum}
	return plcRows(s, rows, dts)
}

// encodeAdpRoutingConfigurationRf writes the version-specific typed table layout.
func (g *GXDLMSG3PlcHybrid6LoWPANAdaptationLayerSetup) encodeAdpRoutingConfigurationRf(s *settings.GXDLMSSettings, entries []GXDLMSHybridRoutingConfiguration) ([]byte, error) {
	rows := make([][]any, 0, len(entries))
	for _, entry := range entries {
		row := []any{entry.Kq, entry.Kh, entry.Krt, entry.Kdc}
		rows = append(rows, row)
	}
	dts := []enums.DataType{enums.DataTypeUint8, enums.DataTypeUint8, enums.DataTypeUint8, enums.DataTypeUint8}
	return plcRows(s, rows, dts)
}

// GetValue reads an attribute, encoding composite values with their A-XDR tags.
func (g *GXDLMSG3PlcHybrid6LoWPANAdaptationLayerSetup) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	if e.Index < 1 || int(e.Index) > g.GetAttributeCount() {
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, dlmserrors.ErrInvalidAttributeIndex
	}
	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		e.ByteArray = true
		return g.encodeAdpRoutingTable(settings, g.AdpRoutingTable)
	case 3:
		e.ByteArray = true
		return g.encodeAdpBlacklistTable(settings, g.AdpBlacklistTable)
	case 4:
		return g.AdpLowLqiValueRf, nil
	case 5:
		return g.AdpHighLqiValueRf, nil
	case 6:
		e.ByteArray = true
		return g.encodeAdpRoutingConfigurationRf(settings, g.AdpRoutingConfigurationRf)
	case 7:
		return g.AdpUseBackupMedia, nil
	case 8:
		return g.AdpWeakLqiValueRf, nil
	case 9:
		return g.AdpTrickleLqiThresholdLowRf, nil
	case 10:
		return g.AdpDelayLowLqiRf, nil
	case 11:
		return g.AdpDelayHighLqiRf, nil
	case 12:
		return g.AdpRreqJitterLowLqiRf, nil
	case 13:
		return g.AdpRreqJitterHighLqiRf, nil
	case 14:
		return g.AdpClusterTrickleIRf, nil
	case 15:
		return g.AdpClusterTrickleKRf, nil
	case 16:
		return g.AdpClusterMinLqiRf, nil
	case 17:
		return g.AdpLastGasp, nil
	case 18:
		return g.AdpProbingInterval, nil
	case 19:
		return g.AdpTrickleLqiThresholdHighRf, nil
	}
	return nil, dlmserrors.ErrInvalidAttributeIndex
}

// SetValue updates a typed attribute after validating its complete value.
func (g *GXDLMSG3PlcHybrid6LoWPANAdaptationLayerSetup) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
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
		rows, err := cosemArray(e.Value)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		next := make([]GXDLMSHybridRoutingTable, 0, len(rows))
		for _, raw := range rows {
			row, err := cosemArray(raw)
			if err != nil || len(row) != func() int {
				if g.Version == 0 {
					return 7
				}
				return 8
			}() {
				e.Error = enums.ErrorCodeUnmatchedType
				return fmt.Errorf("invalid PLC table row")
			}
			var entry GXDLMSHybridRoutingTable
			v0, err := cosemUint(row[0], 16)
			if err != nil {
				e.Error = enums.ErrorCodeUnmatchedType
				return err
			}
			entry.DestinationAddress = uint16(v0)
			v1, err := cosemUint(row[1], 16)
			if err != nil {
				e.Error = enums.ErrorCodeUnmatchedType
				return err
			}
			entry.NextHopAddress = uint16(v1)
			v2, err := cosemUint(row[2], 16)
			if err != nil {
				e.Error = enums.ErrorCodeUnmatchedType
				return err
			}
			entry.RouteCost = uint16(v2)
			v3, err := cosemUint(row[3], 8)
			if err != nil {
				e.Error = enums.ErrorCodeUnmatchedType
				return err
			}
			entry.HopCount = uint8(v3)
			v4, err := cosemUint(row[4], 8)
			if err != nil {
				e.Error = enums.ErrorCodeUnmatchedType
				return err
			}
			entry.WeakLinkCount = uint8(v4)
			v5, err := cosemUint(row[5], 16)
			if err != nil {
				e.Error = enums.ErrorCodeUnmatchedType
				return err
			}
			entry.ValidTime = uint16(v5)
			v6, err := cosemUint(row[6], 8)
			if err != nil {
				e.Error = enums.ErrorCodeUnmatchedType
				return err
			}
			entry.MediaType = enums.HybridPlcMediaType(v6)
			if g.Version > 0 {
				v7, err := plcBool(row[7])
				if err != nil {
					e.Error = enums.ErrorCodeUnmatchedType
					return err
				}
				entry.IsRouter = bool(v7)
			}
			next = append(next, entry)
		}
		g.AdpRoutingTable = next
		return nil
	case 3:
		rows, err := cosemArray(e.Value)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		next := make([]GXDLMSHybridBlacklistEntry, 0, len(rows))
		for _, raw := range rows {
			row, err := cosemArray(raw)
			if err != nil || len(row) != 3 {
				e.Error = enums.ErrorCodeUnmatchedType
				return fmt.Errorf("invalid PLC table row")
			}
			var entry GXDLMSHybridBlacklistEntry
			v0, err := cosemUint(row[0], 16)
			if err != nil {
				e.Error = enums.ErrorCodeUnmatchedType
				return err
			}
			entry.BlacklistedNeighbourAddress = uint16(v0)
			v1, err := cosemUint(row[1], 16)
			if err != nil {
				e.Error = enums.ErrorCodeUnmatchedType
				return err
			}
			entry.ValidTime = uint16(v1)
			v2, err := cosemUint(row[2], 8)
			if err != nil {
				e.Error = enums.ErrorCodeUnmatchedType
				return err
			}
			entry.MediaType = enums.HybridPlcMediaType(v2)
			next = append(next, entry)
		}
		g.AdpBlacklistTable = next
		return nil
	case 4:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.AdpLowLqiValueRf = uint8(v)
		return nil
	case 5:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.AdpHighLqiValueRf = uint8(v)
		return nil
	case 6:
		rows, err := cosemArray(e.Value)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		next := make([]GXDLMSHybridRoutingConfiguration, 0, len(rows))
		for _, raw := range rows {
			row, err := cosemArray(raw)
			if err != nil || len(row) != 4 {
				e.Error = enums.ErrorCodeUnmatchedType
				return fmt.Errorf("invalid PLC table row")
			}
			var entry GXDLMSHybridRoutingConfiguration
			v0, err := cosemUint(row[0], 8)
			if err != nil {
				e.Error = enums.ErrorCodeUnmatchedType
				return err
			}
			entry.Kq = uint8(v0)
			v1, err := cosemUint(row[1], 8)
			if err != nil {
				e.Error = enums.ErrorCodeUnmatchedType
				return err
			}
			entry.Kh = uint8(v1)
			v2, err := cosemUint(row[2], 8)
			if err != nil {
				e.Error = enums.ErrorCodeUnmatchedType
				return err
			}
			entry.Krt = uint8(v2)
			v3, err := cosemUint(row[3], 8)
			if err != nil {
				e.Error = enums.ErrorCodeUnmatchedType
				return err
			}
			entry.Kdc = uint8(v3)
			next = append(next, entry)
		}
		g.AdpRoutingConfigurationRf = next
		return nil
	case 7:
		v, err := plcBool(e.Value)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.AdpUseBackupMedia = v
		return nil
	case 8:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.AdpWeakLqiValueRf = uint8(v)
		return nil
	case 9:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.AdpTrickleLqiThresholdLowRf = uint8(v)
		return nil
	case 10:
		v, err := cosemUint(e.Value, 16)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.AdpDelayLowLqiRf = uint16(v)
		return nil
	case 11:
		v, err := cosemUint(e.Value, 16)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.AdpDelayHighLqiRf = uint16(v)
		return nil
	case 12:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.AdpRreqJitterLowLqiRf = uint8(v)
		return nil
	case 13:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.AdpRreqJitterHighLqiRf = uint8(v)
		return nil
	case 14:
		v, err := cosemUint(e.Value, 16)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.AdpClusterTrickleIRf = uint16(v)
		return nil
	case 15:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.AdpClusterTrickleKRf = uint8(v)
		return nil
	case 16:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.AdpClusterMinLqiRf = uint8(v)
		return nil
	case 17:
		v, err := plcBool(e.Value)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.AdpLastGasp = v
		return nil
	case 18:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.AdpProbingInterval = uint8(v)
		return nil
	case 19:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.AdpTrickleLqiThresholdHighRf = uint8(v)
		return nil
	}
	return dlmserrors.ErrInvalidAttributeIndex
}

// Load loads the reference-compatible XML fields.
func (g *GXDLMSG3PlcHybrid6LoWPANAdaptationLayerSetup) Load(reader *GXXmlReader) error {
	{
		g.AdpRoutingTable = make([]GXDLMSHybridRoutingTable, 0)
		if ok, err := reader.IsStartElementNamed("AdpRoutingTable", true); err != nil {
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
				var entry GXDLMSHybridRoutingTable
				{
					v, err := reader.ReadElementContentAsULong("DestinationAddress", 0)
					if err != nil {
						return err
					}
					if v > uint64(1<<16-1) {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.DestinationAddress = uint16(v)
				}
				{
					v, err := reader.ReadElementContentAsULong("NextHopAddress", 0)
					if err != nil {
						return err
					}
					if v > uint64(1<<16-1) {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.NextHopAddress = uint16(v)
				}
				{
					v, err := reader.ReadElementContentAsULong("RouteCost", 0)
					if err != nil {
						return err
					}
					if v > uint64(1<<16-1) {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.RouteCost = uint16(v)
				}
				{
					v, err := reader.ReadElementContentAsULong("HopCount", 0)
					if err != nil {
						return err
					}
					if v > uint64(1<<8-1) {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.HopCount = uint8(v)
				}
				{
					v, err := reader.ReadElementContentAsULong("WeakLinkCount", 0)
					if err != nil {
						return err
					}
					if v > uint64(1<<8-1) {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.WeakLinkCount = uint8(v)
				}
				{
					v, err := reader.ReadElementContentAsULong("ValidTime", 0)
					if err != nil {
						return err
					}
					if v > uint64(1<<16-1) {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.ValidTime = uint16(v)
				}
				{
					v, err := reader.ReadElementContentAsULong("MediaType", 0)
					if err != nil {
						return err
					}
					if v > uint64(1<<8-1) {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.MediaType = enums.HybridPlcMediaType(v)
				}
				{
					if g.Version > 0 {
						v, err := plcReadBool(reader, "IsRouter", false)
						if err != nil {
							return err
						}
						entry.IsRouter = v
					}
				}
				if err := reader.ReadEndElement("Item"); err != nil {
					return err
				}
				g.AdpRoutingTable = append(g.AdpRoutingTable, entry)
			}
			if err := reader.ReadEndElement("AdpRoutingTable"); err != nil {
				return err
			}
		}
	}
	{
		g.AdpBlacklistTable = make([]GXDLMSHybridBlacklistEntry, 0)
		if ok, err := reader.IsStartElementNamed("AdpBlacklistTable", true); err != nil {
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
				var entry GXDLMSHybridBlacklistEntry
				{
					v, err := reader.ReadElementContentAsULong("BlacklistedNeighbourAddress", 0)
					if err != nil {
						return err
					}
					if v > uint64(1<<16-1) {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.BlacklistedNeighbourAddress = uint16(v)
				}
				{
					v, err := reader.ReadElementContentAsULong("ValidTime", 0)
					if err != nil {
						return err
					}
					if v > uint64(1<<16-1) {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.ValidTime = uint16(v)
				}
				{
					v, err := reader.ReadElementContentAsULong("MediaType", 0)
					if err != nil {
						return err
					}
					if v > uint64(1<<8-1) {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.MediaType = enums.HybridPlcMediaType(v)
				}
				if err := reader.ReadEndElement("Item"); err != nil {
					return err
				}
				g.AdpBlacklistTable = append(g.AdpBlacklistTable, entry)
			}
			if err := reader.ReadEndElement("AdpBlacklistTable"); err != nil {
				return err
			}
		}
	}
	{
		v, err := reader.ReadElementContentAsULong("AdpLowLqiValueRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<8-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.AdpLowLqiValueRf = uint8(v)
	}
	{
		v, err := reader.ReadElementContentAsULong("AdpHighLqiValueRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<8-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.AdpHighLqiValueRf = uint8(v)
	}
	{
		g.AdpRoutingConfigurationRf = make([]GXDLMSHybridRoutingConfiguration, 0)
		if ok, err := reader.IsStartElementNamed("AdpRoutingConfigurationRf", true); err != nil {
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
				var entry GXDLMSHybridRoutingConfiguration
				{
					v, err := reader.ReadElementContentAsULong("Kq", 0)
					if err != nil {
						return err
					}
					if v > uint64(1<<8-1) {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.Kq = uint8(v)
				}
				{
					v, err := reader.ReadElementContentAsULong("Kh", 0)
					if err != nil {
						return err
					}
					if v > uint64(1<<8-1) {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.Kh = uint8(v)
				}
				{
					v, err := reader.ReadElementContentAsULong("Krt", 0)
					if err != nil {
						return err
					}
					if v > uint64(1<<8-1) {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.Krt = uint8(v)
				}
				{
					v, err := reader.ReadElementContentAsULong("Kdc", 0)
					if err != nil {
						return err
					}
					if v > uint64(1<<8-1) {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.Kdc = uint8(v)
				}
				if err := reader.ReadEndElement("Item"); err != nil {
					return err
				}
				g.AdpRoutingConfigurationRf = append(g.AdpRoutingConfigurationRf, entry)
			}
			if err := reader.ReadEndElement("AdpRoutingConfigurationRf"); err != nil {
				return err
			}
		}
	}
	{
		v, err := plcReadBool(reader, "AdpUseBackupMedia", false)
		if err != nil {
			return err
		}
		g.AdpUseBackupMedia = v
	}
	if g.Version > 0 {
		v, err := reader.ReadElementContentAsULong("AdpWeakLqiValueRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<8-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.AdpWeakLqiValueRf = uint8(v)
	}
	if g.Version > 0 {
		v, err := reader.ReadElementContentAsULong("AdpTrickleLqiThresholdLowRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<8-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.AdpTrickleLqiThresholdLowRf = uint8(v)
	}
	if g.Version > 0 {
		v, err := reader.ReadElementContentAsULong("AdpDelayLowLqiRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<16-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.AdpDelayLowLqiRf = uint16(v)
	}
	if g.Version > 0 {
		v, err := reader.ReadElementContentAsULong("AdpDelayHighLqiRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<16-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.AdpDelayHighLqiRf = uint16(v)
	}
	if g.Version > 0 {
		v, err := reader.ReadElementContentAsULong("AdpRreqJitterLowLqiRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<8-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.AdpRreqJitterLowLqiRf = uint8(v)
	}
	if g.Version > 0 {
		v, err := reader.ReadElementContentAsULong("AdpRreqJitterHighLqiRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<8-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.AdpRreqJitterHighLqiRf = uint8(v)
	}
	if g.Version > 0 {
		v, err := reader.ReadElementContentAsULong("AdpClusterTrickleIRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<16-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.AdpClusterTrickleIRf = uint16(v)
	}
	if g.Version > 0 {
		v, err := reader.ReadElementContentAsULong("AdpClusterTrickleKRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<8-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.AdpClusterTrickleKRf = uint8(v)
	}
	if g.Version > 0 {
		v, err := reader.ReadElementContentAsULong("AdpClusterMinLqiRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<8-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.AdpClusterMinLqiRf = uint8(v)
	}
	if g.Version > 0 {
		v, err := plcReadBool(reader, "AdpLastGasp", false)
		if err != nil {
			return err
		}
		g.AdpLastGasp = v
	}
	if g.Version > 0 {
		v, err := reader.ReadElementContentAsULong("AdpProbingInterval", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<8-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.AdpProbingInterval = uint8(v)
	}
	if g.Version > 0 {
		v, err := reader.ReadElementContentAsULong("AdpTrickleLqiThresholdHighRf", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<8-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.AdpTrickleLqiThresholdHighRf = uint8(v)
	}
	return nil
}

// Save saves the reference-compatible XML fields.
func (g *GXDLMSG3PlcHybrid6LoWPANAdaptationLayerSetup) Save(writer *GXXmlWriter) error {
	{
		if err := writer.WriteStartElement("AdpRoutingTable"); err != nil {
			return err
		}
		for _, entry := range g.AdpRoutingTable {
			if err := writer.WriteStartElement("Item"); err != nil {
				return err
			}
			if err := writer.WriteElementString("DestinationAddress", entry.DestinationAddress); err != nil {
				return err
			}
			if err := writer.WriteElementString("NextHopAddress", entry.NextHopAddress); err != nil {
				return err
			}
			if err := writer.WriteElementString("RouteCost", entry.RouteCost); err != nil {
				return err
			}
			if err := writer.WriteElementString("HopCount", entry.HopCount); err != nil {
				return err
			}
			if err := writer.WriteElementString("WeakLinkCount", entry.WeakLinkCount); err != nil {
				return err
			}
			if err := writer.WriteElementString("ValidTime", entry.ValidTime); err != nil {
				return err
			}
			if err := writer.WriteElementString("MediaType", entry.MediaType); err != nil {
				return err
			}
			if g.Version > 0 {
				if err := writer.WriteElementStringBool("IsRouter", entry.IsRouter); err != nil {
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
		if err := writer.WriteStartElement("AdpBlacklistTable"); err != nil {
			return err
		}
		for _, entry := range g.AdpBlacklistTable {
			if err := writer.WriteStartElement("Item"); err != nil {
				return err
			}
			if err := writer.WriteElementString("BlacklistedNeighbourAddress", entry.BlacklistedNeighbourAddress); err != nil {
				return err
			}
			if err := writer.WriteElementString("ValidTime", entry.ValidTime); err != nil {
				return err
			}
			if err := writer.WriteElementString("MediaType", entry.MediaType); err != nil {
				return err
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
		if err := writer.WriteElementString("AdpLowLqiValueRf", g.AdpLowLqiValueRf); err != nil {
			return err
		}
	}
	{
		if err := writer.WriteElementString("AdpHighLqiValueRf", g.AdpHighLqiValueRf); err != nil {
			return err
		}
	}
	{
		if err := writer.WriteStartElement("AdpRoutingConfigurationRf"); err != nil {
			return err
		}
		for _, entry := range g.AdpRoutingConfigurationRf {
			if err := writer.WriteStartElement("Item"); err != nil {
				return err
			}
			if err := writer.WriteElementString("Kq", entry.Kq); err != nil {
				return err
			}
			if err := writer.WriteElementString("Kh", entry.Kh); err != nil {
				return err
			}
			if err := writer.WriteElementString("Krt", entry.Krt); err != nil {
				return err
			}
			if err := writer.WriteElementString("Kdc", entry.Kdc); err != nil {
				return err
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
		if err := writer.WriteElementStringBool("AdpUseBackupMedia", g.AdpUseBackupMedia); err != nil {
			return err
		}
	}
	if g.Version > 0 {
		if err := writer.WriteElementString("AdpWeakLqiValueRf", g.AdpWeakLqiValueRf); err != nil {
			return err
		}
	}
	if g.Version > 0 {
		if err := writer.WriteElementString("AdpTrickleLqiThresholdLowRf", g.AdpTrickleLqiThresholdLowRf); err != nil {
			return err
		}
	}
	if g.Version > 0 {
		if err := writer.WriteElementString("AdpDelayLowLqiRf", g.AdpDelayLowLqiRf); err != nil {
			return err
		}
	}
	if g.Version > 0 {
		if err := writer.WriteElementString("AdpDelayHighLqiRf", g.AdpDelayHighLqiRf); err != nil {
			return err
		}
	}
	if g.Version > 0 {
		if err := writer.WriteElementString("AdpRreqJitterLowLqiRf", g.AdpRreqJitterLowLqiRf); err != nil {
			return err
		}
	}
	if g.Version > 0 {
		if err := writer.WriteElementString("AdpRreqJitterHighLqiRf", g.AdpRreqJitterHighLqiRf); err != nil {
			return err
		}
	}
	if g.Version > 0 {
		if err := writer.WriteElementString("AdpClusterTrickleIRf", g.AdpClusterTrickleIRf); err != nil {
			return err
		}
	}
	if g.Version > 0 {
		if err := writer.WriteElementString("AdpClusterTrickleKRf", g.AdpClusterTrickleKRf); err != nil {
			return err
		}
	}
	if g.Version > 0 {
		if err := writer.WriteElementString("AdpClusterMinLqiRf", g.AdpClusterMinLqiRf); err != nil {
			return err
		}
	}
	if g.Version > 0 {
		if err := writer.WriteElementStringBool("AdpLastGasp", g.AdpLastGasp); err != nil {
			return err
		}
	}
	if g.Version > 0 {
		if err := writer.WriteElementString("AdpProbingInterval", g.AdpProbingInterval); err != nil {
			return err
		}
	}
	if g.Version > 0 {
		if err := writer.WriteElementString("AdpTrickleLqiThresholdHighRf", g.AdpTrickleLqiThresholdHighRf); err != nil {
			return err
		}
	}
	return nil
}

// PostLoad finishes loading this self-contained object.
func (g *GXDLMSG3PlcHybrid6LoWPANAdaptationLayerSetup) PostLoad(reader *GXXmlReader) error {
	return nil
}

// Invoke executes a supported action or reports the COSEM access error.
func (g *GXDLMSG3PlcHybrid6LoWPANAdaptationLayerSetup) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// NewGXDLMSG3PlcHybrid6LoWPANAdaptationLayerSetup creates the reference defaults; an empty logical name selects 0.0.29.5.0.255.
// A malformed logical name returns a validation error.
func NewGXDLMSG3PlcHybrid6LoWPANAdaptationLayerSetup(ln string, sn int16) (*GXDLMSG3PlcHybrid6LoWPANAdaptationLayerSetup, error) {
	if ln == "" {
		ln = "0.0.29.5.0.255"
	}
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSG3PlcHybrid6LoWPANAdaptationLayerSetup{GXDLMSObject: GXDLMSObject{objectType: enums.ObjectTypeG3PlcHybrid6LoWPANAdaptationLayerSetup, logicalName: ln, ShortName: sn, Version: 1}, AdpRoutingTable: []GXDLMSHybridRoutingTable{}, AdpBlacklistTable: []GXDLMSHybridBlacklistEntry{}, AdpLowLqiValueRf: 75, AdpHighLqiValueRf: 150, AdpRoutingConfigurationRf: []GXDLMSHybridRoutingConfiguration{}, AdpUseBackupMedia: true, AdpWeakLqiValueRf: 85, AdpTrickleLqiThresholdLowRf: 85, AdpDelayLowLqiRf: 1500, AdpDelayHighLqiRf: 300, AdpRreqJitterLowLqiRf: 60, AdpRreqJitterHighLqiRf: 180, AdpClusterTrickleKRf: 3, AdpClusterMinLqiRf: 90, AdpProbingInterval: 0, AdpTrickleLqiThresholdHighRf: 95}, nil
}
