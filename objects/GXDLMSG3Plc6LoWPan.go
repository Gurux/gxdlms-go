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
	"encoding/hex"
	"fmt"

	"github.com/Gurux/gxdlms-go/dlmserrors"
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
)

// GXDLMSRoutingConfiguration holds the route discovery timers and metric weights.
type GXDLMSRoutingConfiguration struct {
	NetTraversalTime       uint8
	RoutingTableEntryTtl   uint16
	Kr, Km, Kc, Kq, Kh     uint8
	Krt, RreqRetries       uint8
	RreqReqWait            uint8
	BlacklistTableEntryTtl uint16
	UnicastRreqGenEnable   bool
	RlcEnabled             bool
	AddRevLinkCost         uint8
}

// GXDLMSRoutingTable describes one destination route and its remaining validity.
type GXDLMSRoutingTable struct {
	DestinationAddress uint16
	NextHopAddress     uint16
	RouteCost          uint16
	HopCount           uint8
	WeakLinkCount      uint8
	ValidTime          uint16
}

// GXDLMSContextInformationTable describes an IPv6 compression context.
// CID is a textual bit string; Context contains the address prefix bytes.
type GXDLMSContextInformationTable struct {
	CID           string
	Context       []byte
	Compression   bool
	ValidLifetime uint16
}

// GXDLMSBroadcastLogTable identifies a received broadcast until its validity expires.
type GXDLMSBroadcastLogTable struct {
	SourceAddress  uint16
	SequenceNumber uint8
	ValidTime      uint16
}

// GXDLMSG3Plc6LoWPan models G3-PLC 6LoWPAN adaptation layer setup.
type GXDLMSG3Plc6LoWPan struct {
	// DelayLowLqi is COSEM attribute 24 (version 4 and later).
	DelayLowLqi uint16
	// DelayHighLqi is COSEM attribute 25 (version 4 and later).
	DelayHighLqi uint16
	// RreqJitterLowLqi is COSEM attribute 26 (version 4 and later).
	RreqJitterLowLqi uint8
	// RreqJitterHighLqi is COSEM attribute 27 (version 4 and later).
	RreqJitterHighLqi uint8
	// TrickleDataEnabled is COSEM attribute 28 (version 4 and later).
	TrickleDataEnabled bool
	// TrickleLqiThresholdLow is COSEM attribute 29 (version 4 and later).
	TrickleLqiThresholdLow uint8
	// TrickleStep is COSEM attribute 30 (version 4 and later).
	TrickleStep uint8
	// TrickleImin is COSEM attribute 31 (version 4 and later).
	TrickleImin uint16
	// TrickleMaxKi is COSEM attribute 32 (version 4 and later).
	TrickleMaxKi uint8
	// TrickleAdaptiveImin is COSEM attribute 33 (version 4 and later).
	TrickleAdaptiveImin bool
	// TrickleAdaptiveKi is COSEM attribute 34 (version 4 and later).
	TrickleAdaptiveKi bool
	// ClusterTrickleEnabled is COSEM attribute 35 (version 4 and later).
	ClusterTrickleEnabled bool
	// ClusterMinLqi is COSEM attribute 36 (version 4 and later).
	ClusterMinLqi uint8
	// ClusterTrickleK is COSEM attribute 37 (version 4 and later).
	ClusterTrickleK uint8
	// ClusterRreqRouteCostDeviation is COSEM attribute 38 (version 4 and later).
	ClusterRreqRouteCostDeviation uint8
	// ClusterTrickleI is COSEM attribute 39 (version 4 and later).
	ClusterTrickleI uint16
	// TrickleLqiThresholdHigh is COSEM attribute 40 (version 4 and later).
	TrickleLqiThresholdHigh uint8
	GXDLMSObject
	MaxHops, WeakLqiValue, SecurityLevel uint8
	PrefixTable                          []uint8
	RoutingConfiguration                 []GXDLMSRoutingConfiguration
	BroadcastLogTableTtl                 uint16
	RoutingTable                         []GXDLMSRoutingTable
	ContextInformation                   []GXDLMSContextInformationTable
	BlacklistTable                       []types.GXKeyValuePair[uint16, uint16]
	BroadcastLogTable                    []GXDLMSBroadcastLogTable
	GroupTable                           []uint16
	MaxJoinWaitTime                      uint16
	PathDiscoveryTime, ActiveKeyIndex    uint8
	MetricType                           uint8
	CoordShortAddress                    uint16
	DisableDefaultRouting                bool
	DeviceType                           enums.DeviceType
	DefaultCoordRoute                    bool
	DestinationAddress                   []uint16
	LowLQI, HighLQI                      uint8
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSG3Plc6LoWPan) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// Invoke executes the supported COSEM action and reports invalid access through the event.
func (g *GXDLMSG3Plc6LoWPan) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// GetMethodNames returns labels for the actions supported by the selected version.
func (g *GXDLMSG3Plc6LoWPan) GetMethodNames() []string { return []string{} }

// GetMethodCount returns the number of actions supported by the selected version.
func (g *GXDLMSG3Plc6LoWPan) GetMethodCount() int { return 0 }

// GetAttributeCount returns the number of attributes supported by the selected version.
func (g *GXDLMSG3Plc6LoWPan) GetAttributeCount() int {
	if g.Version >= 4 {
		return 40
	}
	switch g.Version {
	case 0:
		return 16
	case 1:
		return 19
	case 2:
		return 21
	default:
		return 23
	}
}

// GetAttributeIndexToRead selects the readable attributes for the current version.
func (g *GXDLMSG3Plc6LoWPan) GetAttributeIndexToRead(all bool) []int {
	var a []int
	if all || g.LogicalName() == "" {
		a = append(a, 1)
	}
	for i := 2; i <= g.GetAttributeCount(); i++ {
		if all || g.CanRead(i) {
			a = append(a, i)
		}
	}
	return a
}

// GetNames returns the localized attribute labels.
func (g *GXDLMSG3Plc6LoWPan) GetNames() []string {
	result := cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemG3MaxHops", "CosemG3WeakLqiValue", "CosemG3SecurityLevel", "CosemG3PrefixTable", "CosemG3RoutingConfiguration", "CosemG3BroadcastLogTableEntryTtl", "CosemG3RoutingTable", "CosemG3ContextInformationTable", "CosemG3BlacklistTable", "CosemG3BroadcastLogTable", "CosemG3GroupTable", "CosemG3MaxJoinWaitTime", "CosemG3PathDiscoveryTime", "CosemG3ActiveKeyIndex", "CosemG3MetricType", "CosemG3CoordShortAddress", "CosemG3DisableDefaultRouting", "CosemG3DeviceType", "CosemG3Defaultcoordrouteenabled", "CosemG3Destinationaddress", "CosemG3LowLQI", "CosemG3HighLQI")
	if g.Version >= 4 {
		result = append(result, "Delay low lqi", "Delay high lqi", "Rreq jitter low lqi", "Rreq jitter high lqi", "Trickle data enabled", "Trickle lqi threshold low", "Trickle step", "Trickle imin", "Trickle max ki", "Trickle adaptive imin", "Trickle adaptive ki", "Cluster trickle enabled", "Cluster min lqi", "Cluster trickle k", "Cluster rreq route cost deviation", "Cluster trickle i", "Trickle lqi threshold high")
	}
	return result
}

// GetDataType returns the A-XDR type or ErrInvalidAttributeIndex.
func (g *GXDLMSG3Plc6LoWPan) GetDataType(index int) (enums.DataType, error) {
	if g.Version >= 4 {
		switch index {
		case 24:
			return enums.DataTypeUint16, nil
		case 25:
			return enums.DataTypeUint16, nil
		case 26:
			return enums.DataTypeUint8, nil
		case 27:
			return enums.DataTypeUint8, nil
		case 28:
			return enums.DataTypeBoolean, nil
		case 29:
			return enums.DataTypeUint8, nil
		case 30:
			return enums.DataTypeUint8, nil
		case 31:
			return enums.DataTypeUint16, nil
		case 32:
			return enums.DataTypeUint8, nil
		case 33:
			return enums.DataTypeBoolean, nil
		case 34:
			return enums.DataTypeBoolean, nil
		case 35:
			return enums.DataTypeBoolean, nil
		case 36:
			return enums.DataTypeUint8, nil
		case 37:
			return enums.DataTypeUint8, nil
		case 38:
			return enums.DataTypeUint8, nil
		case 39:
			return enums.DataTypeUint16, nil
		case 40:
			return enums.DataTypeUint8, nil
		}
	}
	if index < 1 || index > g.GetAttributeCount() {
		return enums.DataTypeNone, dlmserrors.ErrInvalidAttributeIndex
	}

	switch index {
	case 1:
		return enums.DataTypeOctetString, nil
	case 2, 3, 4, 14, 15, 16, 22, 23:
		return enums.DataTypeUint8, nil
	case 5, 6, 8, 9, 10, 11, 12, 21:
		return enums.DataTypeArray, nil
	case 7, 13, 17:
		return enums.DataTypeUint16, nil
	case 18, 20:
		return enums.DataTypeBoolean, nil
	case 19:
		return enums.DataTypeEnum, nil
	default:
		return enums.DataTypeNone, dlmserrors.ErrInvalidAttributeIndex
	}
}

// GetValue reads a typed attribute or an encoded composite value.
func (g *GXDLMSG3Plc6LoWPan) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	if g.Version >= 4 {
		switch e.Index {
		case 24:
			return g.DelayLowLqi, nil
		case 25:
			return g.DelayHighLqi, nil
		case 26:
			return g.RreqJitterLowLqi, nil
		case 27:
			return g.RreqJitterHighLqi, nil
		case 28:
			return g.TrickleDataEnabled, nil
		case 29:
			return g.TrickleLqiThresholdLow, nil
		case 30:
			return g.TrickleStep, nil
		case 31:
			return g.TrickleImin, nil
		case 32:
			return g.TrickleMaxKi, nil
		case 33:
			return g.TrickleAdaptiveImin, nil
		case 34:
			return g.TrickleAdaptiveKi, nil
		case 35:
			return g.ClusterTrickleEnabled, nil
		case 36:
			return g.ClusterMinLqi, nil
		case 37:
			return g.ClusterTrickleK, nil
		case 38:
			return g.ClusterRreqRouteCostDeviation, nil
		case 39:
			return g.ClusterTrickleI, nil
		case 40:
			return g.TrickleLqiThresholdHigh, nil
		}
	}
	if e.Index < 1 || int(e.Index) > g.GetAttributeCount() {
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, dlmserrors.ErrInvalidAttributeIndex
	}

	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		return g.MaxHops, nil
	case 3:
		return g.WeakLqiValue, nil
	case 4:
		return g.SecurityLevel, nil
	case 5:
		return lowpanEncodeU8(settings, g.PrefixTable)
	case 6:
		return lowpanEncodeRoutingConfiguration(settings, g.RoutingConfiguration)
	case 7:
		return g.BroadcastLogTableTtl, nil
	case 8:
		return lowpanEncodeRoutingTable(settings, g.RoutingTable)
	case 9:
		return lowpanEncodeContextInformation(settings, g.ContextInformation)
	case 10:
		return lowpanEncodeBlacklist(settings, g.BlacklistTable)
	case 11:
		return lowpanEncodeBroadcastLog(settings, g.BroadcastLogTable)
	case 12:
		return lowpanEncodeU16(settings, g.GroupTable)
	case 13:
		return g.MaxJoinWaitTime, nil
	case 14:
		return g.PathDiscoveryTime, nil
	case 15:
		return g.ActiveKeyIndex, nil
	case 16:
		return g.MetricType, nil
	case 17:
		return g.CoordShortAddress, nil
	case 18:
		return g.DisableDefaultRouting, nil
	case 19:
		return uint8(g.DeviceType), nil
	case 20:
		return g.DefaultCoordRoute, nil
	case 21:
		return lowpanEncodeU16(settings, g.DestinationAddress)
	case 22:
		return g.LowLQI, nil
	case 23:
		return g.HighLQI, nil
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, nil
	}
}

func (g *GXDLMSG3Plc6LoWPan) setValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	var err error
	switch e.Index {
	case 1:
		ln, err := helpers.ToLogicalName(e.Value)
		if err != nil {
			return err
		}
		return g.SetLogicalName(ln)
	case 2:
		g.MaxHops, err = plcU8(e.Value)
	case 3:
		g.WeakLqiValue, err = plcU8(e.Value)
	case 4:
		g.SecurityLevel, err = plcU8(e.Value)
	case 5:
		g.PrefixTable, err = lowpanParseU8Array(e.Value)
	case 6:
		g.RoutingConfiguration, err = lowpanParseRoutingConfiguration(e.Value)
	case 7:
		g.BroadcastLogTableTtl, err = plcU16(e.Value)
	case 8:
		g.RoutingTable, err = lowpanParseRoutingTable(e.Value)
	case 9:
		g.ContextInformation, err = lowpanParseContextInfo(e.Value)
	case 10:
		g.BlacklistTable, err = lowpanParseBlacklist(e.Value)
	case 11:
		g.BroadcastLogTable, err = lowpanParseBroadcastLog(e.Value)
	case 12:
		g.GroupTable, err = lowpanParseU16Array(e.Value)
	case 13:
		g.MaxJoinWaitTime, err = plcU16(e.Value)
	case 14:
		g.PathDiscoveryTime, err = plcU8(e.Value)
	case 15:
		g.ActiveKeyIndex, err = plcU8(e.Value)
	case 16:
		g.MetricType, err = plcU8(e.Value)
	case 17:
		g.CoordShortAddress, err = plcU16(e.Value)
	case 18:
		g.DisableDefaultRouting, err = plcBool(e.Value)
	case 19:
		v, err := plcU8(e.Value)
		if err != nil {
			return err
		}
		g.DeviceType = enums.DeviceType(v)
	case 20:
		g.DefaultCoordRoute, err = plcBool(e.Value)
	case 21:
		g.DestinationAddress, err = lowpanParseU16Array(e.Value)
	case 22:
		g.LowLQI, err = plcU8(e.Value)
	case 23:
		g.HighLQI, err = plcU8(e.Value)
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
	}
	return err
}

// Load loads the reference XML representation and propagates parse errors.
func (g *GXDLMSG3Plc6LoWPan) Load(reader *GXXmlReader) error {
	{
		v, err := reader.ReadElementContentAsULong("MaxHops", 0)
		if err != nil {
			return err
		}
		if v > 255 {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MaxHops = uint8(v)
	}
	{
		v, err := reader.ReadElementContentAsULong("WeakLqiValue", 0)
		if err != nil {
			return err
		}
		if v > 255 {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.WeakLqiValue = uint8(v)
	}
	{
		v, err := reader.ReadElementContentAsULong("SecurityLevel", 0)
		if err != nil {
			return err
		}
		if v > 255 {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.SecurityLevel = uint8(v)
	}
	{
		g.PrefixTable = make([]uint8, 0)
		if ok, err := reader.IsStartElementNamed("PrefixTable", true); err != nil {
			return err
		} else if ok {
			for {
				ok, err := reader.IsStartElementNamed("Value", false)
				if err != nil {
					return err
				}
				if !ok {
					break
				}
				var entry uint8
				{
					v, err := reader.ReadElementContentAsULong("Value", 0)
					if err != nil {
						return err
					}
					if v > 255 {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry = uint8(v)
				}
				g.PrefixTable = append(g.PrefixTable, entry)
			}
			if err := reader.ReadEndElement("PrefixTable"); err != nil {
				return err
			}
		}
	}
	{
		g.RoutingConfiguration = make([]GXDLMSRoutingConfiguration, 0)
		if ok, err := reader.IsStartElementNamed("RoutingConfiguration", true); err != nil {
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
				var entry GXDLMSRoutingConfiguration
				{
					v, err := reader.ReadElementContentAsULong("NetTraversalTime", 0)
					if err != nil {
						return err
					}
					if v > 255 {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.NetTraversalTime = uint8(v)
				}
				{
					v, err := reader.ReadElementContentAsULong("RoutingTableEntryTtl", 0)
					if err != nil {
						return err
					}
					if v > 65535 {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.RoutingTableEntryTtl = uint16(v)
				}
				{
					v, err := reader.ReadElementContentAsULong("Kr", 0)
					if err != nil {
						return err
					}
					if v > 255 {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.Kr = uint8(v)
				}
				{
					v, err := reader.ReadElementContentAsULong("Km", 0)
					if err != nil {
						return err
					}
					if v > 255 {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.Km = uint8(v)
				}
				{
					v, err := reader.ReadElementContentAsULong("Kc", 0)
					if err != nil {
						return err
					}
					if v > 255 {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.Kc = uint8(v)
				}
				{
					v, err := reader.ReadElementContentAsULong("Kq", 0)
					if err != nil {
						return err
					}
					if v > 255 {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.Kq = uint8(v)
				}
				{
					v, err := reader.ReadElementContentAsULong("Kh", 0)
					if err != nil {
						return err
					}
					if v > 255 {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.Kh = uint8(v)
				}
				{
					v, err := reader.ReadElementContentAsULong("Krt", 0)
					if err != nil {
						return err
					}
					if v > 255 {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.Krt = uint8(v)
				}
				{
					v, err := reader.ReadElementContentAsULong("RreqRetries", 0)
					if err != nil {
						return err
					}
					if v > 255 {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.RreqRetries = uint8(v)
				}
				{
					v, err := reader.ReadElementContentAsULong("RreqReqWait", 0)
					if err != nil {
						return err
					}
					if v > 255 {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.RreqReqWait = uint8(v)
				}
				{
					v, err := reader.ReadElementContentAsULong("BlacklistTableEntryTtl", 0)
					if err != nil {
						return err
					}
					if v > 65535 {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.BlacklistTableEntryTtl = uint16(v)
				}
				{
					v, err := plcReadBool(reader, "UnicastRreqGenEnable", false)
					if err != nil {
						return err
					}
					entry.UnicastRreqGenEnable = v
				}
				{
					v, err := plcReadBool(reader, "RlcEnabled", false)
					if err != nil {
						return err
					}
					entry.RlcEnabled = v
				}
				{
					v, err := reader.ReadElementContentAsULong("AddRevLinkCost", 0)
					if err != nil {
						return err
					}
					if v > 255 {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.AddRevLinkCost = uint8(v)
				}
				if err := reader.ReadEndElement("Item"); err != nil {
					return err
				}
				g.RoutingConfiguration = append(g.RoutingConfiguration, entry)
			}
			if err := reader.ReadEndElement("RoutingConfiguration"); err != nil {
				return err
			}
		}
	}
	{
		v, err := reader.ReadElementContentAsULong("BroadcastLogTableEntryTtl", 0)
		if err != nil {
			return err
		}
		if v > 65535 {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.BroadcastLogTableTtl = uint16(v)
	}
	{
		g.RoutingTable = make([]GXDLMSRoutingTable, 0)
		if ok, err := reader.IsStartElementNamed("RoutingTable", true); err != nil {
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
				var entry GXDLMSRoutingTable
				{
					v, err := reader.ReadElementContentAsULong("DestinationAddress", 0)
					if err != nil {
						return err
					}
					if v > 65535 {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.DestinationAddress = uint16(v)
				}
				{
					v, err := reader.ReadElementContentAsULong("NextHopAddress", 0)
					if err != nil {
						return err
					}
					if v > 65535 {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.NextHopAddress = uint16(v)
				}
				{
					v, err := reader.ReadElementContentAsULong("RouteCost", 0)
					if err != nil {
						return err
					}
					if v > 65535 {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.RouteCost = uint16(v)
				}
				{
					v, err := reader.ReadElementContentAsULong("HopCount", 0)
					if err != nil {
						return err
					}
					if v > 255 {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.HopCount = uint8(v)
				}
				{
					v, err := reader.ReadElementContentAsULong("WeakLinkCount", 0)
					if err != nil {
						return err
					}
					if v > 255 {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.WeakLinkCount = uint8(v)
				}
				{
					v, err := reader.ReadElementContentAsULong("ValidTime", 0)
					if err != nil {
						return err
					}
					if v > 65535 {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.ValidTime = uint16(v)
				}
				if err := reader.ReadEndElement("Item"); err != nil {
					return err
				}
				g.RoutingTable = append(g.RoutingTable, entry)
			}
			if err := reader.ReadEndElement("RoutingTable"); err != nil {
				return err
			}
		}
	}
	{
		g.ContextInformation = make([]GXDLMSContextInformationTable, 0)
		if ok, err := reader.IsStartElementNamed("ContextInformationTable", true); err != nil {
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
				var entry GXDLMSContextInformationTable
				{
					v, err := reader.ReadElementContentAsString("CID", "")
					if err != nil {
						return err
					}
					entry.CID = v
				}
				{
					v, err := reader.ReadElementContentAsString("Context", "")
					if err != nil {
						return err
					}
					b, err := plcHex(v)
					if err != nil {
						return err
					}
					entry.Context = b
				}
				{
					v, err := plcReadBool(reader, "Compression", false)
					if err != nil {
						return err
					}
					entry.Compression = v
				}
				{
					v, err := reader.ReadElementContentAsULong("ValidLifetime", 0)
					if err != nil {
						return err
					}
					if v > 65535 {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.ValidLifetime = uint16(v)
				}
				if err := reader.ReadEndElement("Item"); err != nil {
					return err
				}
				g.ContextInformation = append(g.ContextInformation, entry)
			}
			if err := reader.ReadEndElement("ContextInformationTable"); err != nil {
				return err
			}
		}
	}
	{
		g.BlacklistTable = make([]types.GXKeyValuePair[uint16, uint16], 0)
		if ok, err := reader.IsStartElementNamed("BlacklistTable", true); err != nil {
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
				var entry types.GXKeyValuePair[uint16, uint16]
				{
					v, err := reader.ReadElementContentAsULong("Key", 0)
					if err != nil {
						return err
					}
					if v > 65535 {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.Key = uint16(v)
				}
				{
					v, err := reader.ReadElementContentAsULong("Value", 0)
					if err != nil {
						return err
					}
					if v > 65535 {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.Value = uint16(v)
				}
				if err := reader.ReadEndElement("Item"); err != nil {
					return err
				}
				g.BlacklistTable = append(g.BlacklistTable, entry)
			}
			if err := reader.ReadEndElement("BlacklistTable"); err != nil {
				return err
			}
		}
	}
	{
		g.BroadcastLogTable = make([]GXDLMSBroadcastLogTable, 0)
		if ok, err := reader.IsStartElementNamed("BroadcastLogTable", true); err != nil {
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
				var entry GXDLMSBroadcastLogTable
				{
					v, err := reader.ReadElementContentAsULong("SourceAddress", 0)
					if err != nil {
						return err
					}
					if v > 65535 {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.SourceAddress = uint16(v)
				}
				{
					v, err := reader.ReadElementContentAsULong("SequenceNumber", 0)
					if err != nil {
						return err
					}
					if v > 255 {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.SequenceNumber = uint8(v)
				}
				{
					v, err := reader.ReadElementContentAsULong("ValidTime", 0)
					if err != nil {
						return err
					}
					if v > 65535 {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry.ValidTime = uint16(v)
				}
				if err := reader.ReadEndElement("Item"); err != nil {
					return err
				}
				g.BroadcastLogTable = append(g.BroadcastLogTable, entry)
			}
			if err := reader.ReadEndElement("BroadcastLogTable"); err != nil {
				return err
			}
		}
	}
	{
		g.GroupTable = make([]uint16, 0)
		if ok, err := reader.IsStartElementNamed("GroupTable", true); err != nil {
			return err
		} else if ok {
			for {
				ok, err := reader.IsStartElementNamed("Value", false)
				if err != nil {
					return err
				}
				if !ok {
					break
				}
				var entry uint16
				{
					v, err := reader.ReadElementContentAsULong("Value", 0)
					if err != nil {
						return err
					}
					if v > 65535 {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry = uint16(v)
				}
				g.GroupTable = append(g.GroupTable, entry)
			}
			if err := reader.ReadEndElement("GroupTable"); err != nil {
				return err
			}
		}
	}
	{
		v, err := reader.ReadElementContentAsULong("MaxJoinWaitTime", 0)
		if err != nil {
			return err
		}
		if v > 65535 {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MaxJoinWaitTime = uint16(v)
	}
	{
		v, err := reader.ReadElementContentAsULong("PathDiscoveryTime", 0)
		if err != nil {
			return err
		}
		if v > 255 {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.PathDiscoveryTime = uint8(v)
	}
	{
		v, err := reader.ReadElementContentAsULong("ActiveKeyIndex", 0)
		if err != nil {
			return err
		}
		if v > 255 {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.ActiveKeyIndex = uint8(v)
	}
	{
		v, err := reader.ReadElementContentAsULong("MetricType", 0)
		if err != nil {
			return err
		}
		if v > 255 {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MetricType = uint8(v)
	}
	{
		v, err := reader.ReadElementContentAsULong("CoordShortAddress", 0)
		if err != nil {
			return err
		}
		if v > 65535 {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.CoordShortAddress = uint16(v)
	}
	{
		v, err := plcReadBool(reader, "DisableDefaultRouting", false)
		if err != nil {
			return err
		}
		g.DisableDefaultRouting = v
	}
	{
		v, err := reader.ReadElementContentAsULong("DeviceType", 0)
		if err != nil {
			return err
		}
		if v > 255 {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.DeviceType = enums.DeviceType(v)
	}
	{
		v, err := plcReadBool(reader, "DefaultCoordRouteEnabled", false)
		if err != nil {
			return err
		}
		g.DefaultCoordRoute = v
	}
	{
		g.DestinationAddress = make([]uint16, 0)
		if ok, err := reader.IsStartElementNamed("DestinationAddress", true); err != nil {
			return err
		} else if ok {
			for {
				ok, err := reader.IsStartElementNamed("Value", false)
				if err != nil {
					return err
				}
				if !ok {
					break
				}
				var entry uint16
				{
					v, err := reader.ReadElementContentAsULong("Value", 0)
					if err != nil {
						return err
					}
					if v > 65535 {
						return fmt.Errorf("invalid PLC XML numeric range")
					}
					entry = uint16(v)
				}
				g.DestinationAddress = append(g.DestinationAddress, entry)
			}
			if err := reader.ReadEndElement("DestinationAddress"); err != nil {
				return err
			}
		}
	}
	{
		v, err := reader.ReadElementContentAsULong("LowLQI", 0)
		if err != nil {
			return err
		}
		if v > 255 {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.LowLQI = uint8(v)
	}
	{
		v, err := reader.ReadElementContentAsULong("HighLQI", 0)
		if err != nil {
			return err
		}
		if v > 255 {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.HighLQI = uint8(v)
	}
	return nil
}

// Save writes the reference XML representation and propagates writer errors.
func (g *GXDLMSG3Plc6LoWPan) Save(writer *GXXmlWriter) error {
	if err := writer.WriteElementString("MaxHops", g.MaxHops); err != nil {
		return err
	}
	if err := writer.WriteElementString("WeakLqiValue", g.WeakLqiValue); err != nil {
		return err
	}
	if err := writer.WriteElementString("SecurityLevel", g.SecurityLevel); err != nil {
		return err
	}
	if g.PrefixTable != nil {
		if err := writer.WriteStartElement("PrefixTable"); err != nil {
			return err
		}
		for _, entry := range g.PrefixTable {
			if err := writer.WriteElementString("Value", entry); err != nil {
				return err
			}
		}
		if err := writer.WriteEndElement(); err != nil {
			return err
		}
	}
	if g.RoutingConfiguration != nil {
		if err := writer.WriteStartElement("RoutingConfiguration"); err != nil {
			return err
		}
		for _, entry := range g.RoutingConfiguration {
			if err := writer.WriteStartElement("Item"); err != nil {
				return err
			}
			if err := writer.WriteElementString("NetTraversalTime", entry.NetTraversalTime); err != nil {
				return err
			}
			if err := writer.WriteElementString("RoutingTableEntryTtl", entry.RoutingTableEntryTtl); err != nil {
				return err
			}
			if err := writer.WriteElementString("Kr", entry.Kr); err != nil {
				return err
			}
			if err := writer.WriteElementString("Km", entry.Km); err != nil {
				return err
			}
			if err := writer.WriteElementString("Kc", entry.Kc); err != nil {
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
			if err := writer.WriteElementString("RreqRetries", entry.RreqRetries); err != nil {
				return err
			}
			if err := writer.WriteElementString("RreqReqWait", entry.RreqReqWait); err != nil {
				return err
			}
			if err := writer.WriteElementString("BlacklistTableEntryTtl", entry.BlacklistTableEntryTtl); err != nil {
				return err
			}
			if err := writer.WriteElementStringBool("UnicastRreqGenEnable", entry.UnicastRreqGenEnable); err != nil {
				return err
			}
			if err := writer.WriteElementStringBool("RlcEnabled", entry.RlcEnabled); err != nil {
				return err
			}
			if err := writer.WriteElementString("AddRevLinkCost", entry.AddRevLinkCost); err != nil {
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
	if err := writer.WriteElementString("BroadcastLogTableEntryTtl", g.BroadcastLogTableTtl); err != nil {
		return err
	}
	if g.RoutingTable != nil {
		if err := writer.WriteStartElement("RoutingTable"); err != nil {
			return err
		}
		for _, entry := range g.RoutingTable {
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
			if err := writer.WriteEndElement(); err != nil {
				return err
			}
		}
		if err := writer.WriteEndElement(); err != nil {
			return err
		}
	}
	if g.ContextInformation != nil {
		if err := writer.WriteStartElement("ContextInformationTable"); err != nil {
			return err
		}
		for _, entry := range g.ContextInformation {
			if err := writer.WriteStartElement("Item"); err != nil {
				return err
			}
			if err := writer.WriteElementString("CID", entry.CID); err != nil {
				return err
			}
			if err := writer.WriteElementString("Context", hex.EncodeToString(entry.Context)); err != nil {
				return err
			}
			if err := writer.WriteElementStringBool("Compression", entry.Compression); err != nil {
				return err
			}
			if err := writer.WriteElementString("ValidLifetime", entry.ValidLifetime); err != nil {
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
	if g.BlacklistTable != nil {
		if err := writer.WriteStartElement("BlacklistTable"); err != nil {
			return err
		}
		for _, entry := range g.BlacklistTable {
			if err := writer.WriteStartElement("Item"); err != nil {
				return err
			}
			if err := writer.WriteElementString("Key", entry.Key); err != nil {
				return err
			}
			if err := writer.WriteElementString("Value", entry.Value); err != nil {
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
	if g.BroadcastLogTable != nil {
		if err := writer.WriteStartElement("BroadcastLogTable"); err != nil {
			return err
		}
		for _, entry := range g.BroadcastLogTable {
			if err := writer.WriteStartElement("Item"); err != nil {
				return err
			}
			if err := writer.WriteElementString("SourceAddress", entry.SourceAddress); err != nil {
				return err
			}
			if err := writer.WriteElementString("SequenceNumber", entry.SequenceNumber); err != nil {
				return err
			}
			if err := writer.WriteElementString("ValidTime", entry.ValidTime); err != nil {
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
	if g.GroupTable != nil {
		if err := writer.WriteStartElement("GroupTable"); err != nil {
			return err
		}
		for _, entry := range g.GroupTable {
			if err := writer.WriteElementString("Value", entry); err != nil {
				return err
			}
		}
		if err := writer.WriteEndElement(); err != nil {
			return err
		}
	}
	if err := writer.WriteElementString("MaxJoinWaitTime", g.MaxJoinWaitTime); err != nil {
		return err
	}
	if err := writer.WriteElementString("PathDiscoveryTime", g.PathDiscoveryTime); err != nil {
		return err
	}
	if err := writer.WriteElementString("ActiveKeyIndex", g.ActiveKeyIndex); err != nil {
		return err
	}
	if err := writer.WriteElementString("MetricType", g.MetricType); err != nil {
		return err
	}
	if err := writer.WriteElementString("CoordShortAddress", g.CoordShortAddress); err != nil {
		return err
	}
	if err := writer.WriteElementStringBool("DisableDefaultRouting", g.DisableDefaultRouting); err != nil {
		return err
	}
	if err := writer.WriteElementString("DeviceType", uint8(g.DeviceType)); err != nil {
		return err
	}
	if err := writer.WriteElementStringBool("DefaultCoordRouteEnabled", g.DefaultCoordRoute); err != nil {
		return err
	}
	if g.DestinationAddress != nil {
		if err := writer.WriteStartElement("DestinationAddress"); err != nil {
			return err
		}
		for _, entry := range g.DestinationAddress {
			if err := writer.WriteElementString("Value", entry); err != nil {
				return err
			}
		}
		if err := writer.WriteEndElement(); err != nil {
			return err
		}
	}
	if err := writer.WriteElementString("LowLQI", g.LowLQI); err != nil {
		return err
	}
	if err := writer.WriteElementString("HighLQI", g.HighLQI); err != nil {
		return err
	}
	return nil
}

// PostLoad completes loading this self-contained object.
func (g *GXDLMSG3Plc6LoWPan) PostLoad(reader *GXXmlReader) error { return nil }

// GetValues returns the typed attribute values for the selected version.
func (g *GXDLMSG3Plc6LoWPan) GetValues() []any {
	result := []any{g.LogicalName(), g.MaxHops, g.WeakLqiValue, g.SecurityLevel, g.PrefixTable, g.RoutingConfiguration, g.BroadcastLogTableTtl, g.RoutingTable, g.ContextInformation, g.BlacklistTable, g.BroadcastLogTable, g.GroupTable, g.MaxJoinWaitTime, g.PathDiscoveryTime, g.ActiveKeyIndex, g.MetricType, g.CoordShortAddress, g.DisableDefaultRouting, g.DeviceType, g.DefaultCoordRoute, g.DestinationAddress, g.LowLQI, g.HighLQI}
	if g.Version >= 4 {
		result = append(result, g.DelayLowLqi, g.DelayHighLqi, g.RreqJitterLowLqi, g.RreqJitterHighLqi, g.TrickleDataEnabled, g.TrickleLqiThresholdLow, g.TrickleStep, g.TrickleImin, g.TrickleMaxKi, g.TrickleAdaptiveImin, g.TrickleAdaptiveKi, g.ClusterTrickleEnabled, g.ClusterMinLqi, g.ClusterTrickleK, g.ClusterRreqRouteCostDeviation, g.ClusterTrickleI, g.TrickleLqiThresholdHigh)
	}
	return result
}

func lowpanToAnySlice(value any) ([]any, bool) {
	v, err := cosemArray(value)
	return v, err == nil
}
func lowpanEncodeU8(settings *settings.GXDLMSSettings, v []uint8) ([]byte, error) {
	bb := types.NewGXByteBuffer()
	_ = bb.SetUint8(uint8(enums.DataTypeArray))
	if err := types.SetObjectCount(len(v), bb); err != nil {
		return nil, err
	}
	for _, it := range v {
		_ = internal.SetData(settings, bb, enums.DataTypeUint8, it)
	}
	return bb.Array(), nil
}
func lowpanEncodeU16(settings *settings.GXDLMSSettings, v []uint16) ([]byte, error) {
	bb := types.NewGXByteBuffer()
	_ = bb.SetUint8(uint8(enums.DataTypeArray))
	if err := types.SetObjectCount(len(v), bb); err != nil {
		return nil, err
	}
	for _, it := range v {
		_ = internal.SetData(settings, bb, enums.DataTypeUint16, it)
	}
	return bb.Array(), nil
}
func lowpanParseU8Array(value any) ([]uint8, error) {
	rows, ok := lowpanToAnySlice(value)
	if !ok {
		return nil, fmt.Errorf("invalid uint8 array: %T", value)
	}
	ret := make([]uint8, 0, len(rows))
	for _, it := range rows {
		v, err := plcU8(it)
		if err != nil {
			return nil, err
		}
		ret = append(ret, v)
	}
	return ret, nil
}
func lowpanParseU16Array(value any) ([]uint16, error) {
	rows, ok := lowpanToAnySlice(value)
	if !ok {
		return nil, fmt.Errorf("invalid uint16 array: %T", value)
	}
	ret := make([]uint16, 0, len(rows))
	for _, it := range rows {
		v, err := plcU16(it)
		if err != nil {
			return nil, err
		}
		ret = append(ret, v)
	}
	return ret, nil
}

func lowpanEncodeRoutingConfiguration(settings *settings.GXDLMSSettings, value []GXDLMSRoutingConfiguration) ([]byte, error) {
	bb := types.NewGXByteBuffer()
	_ = bb.SetUint8(uint8(enums.DataTypeArray))
	if err := types.SetObjectCount(len(value), bb); err != nil {
		return nil, err
	}
	for _, it := range value {
		_ = bb.SetUint8(uint8(enums.DataTypeStructure))
		_ = bb.SetUint8(14)
		_ = internal.SetData(settings, bb, enums.DataTypeUint8, it.NetTraversalTime)
		_ = internal.SetData(settings, bb, enums.DataTypeUint16, it.RoutingTableEntryTtl)
		_ = internal.SetData(settings, bb, enums.DataTypeUint8, it.Kr)
		_ = internal.SetData(settings, bb, enums.DataTypeUint8, it.Km)
		_ = internal.SetData(settings, bb, enums.DataTypeUint8, it.Kc)
		_ = internal.SetData(settings, bb, enums.DataTypeUint8, it.Kq)
		_ = internal.SetData(settings, bb, enums.DataTypeUint8, it.Kh)
		_ = internal.SetData(settings, bb, enums.DataTypeUint8, it.Krt)
		_ = internal.SetData(settings, bb, enums.DataTypeUint8, it.RreqRetries)
		_ = internal.SetData(settings, bb, enums.DataTypeUint8, it.RreqReqWait)
		_ = internal.SetData(settings, bb, enums.DataTypeUint16, it.BlacklistTableEntryTtl)
		_ = internal.SetData(settings, bb, enums.DataTypeBoolean, it.UnicastRreqGenEnable)
		_ = internal.SetData(settings, bb, enums.DataTypeBoolean, it.RlcEnabled)
		_ = internal.SetData(settings, bb, enums.DataTypeUint8, it.AddRevLinkCost)
	}
	return bb.Array(), nil
}
func lowpanParseRoutingConfiguration(value any) ([]GXDLMSRoutingConfiguration, error) {
	rows, err := cosemArray(value)
	if err != nil {
		return nil, err
	}
	ret := make([]GXDLMSRoutingConfiguration, 0, len(rows))
	for _, raw := range rows {
		row, err := cosemArray(raw)
		if err != nil || len(row) != 14 {
			return nil, fmt.Errorf("invalid PLC table row")
		}
		var entry GXDLMSRoutingConfiguration
		v0, err := plcU8(row[0])
		if err != nil {
			return nil, err
		}
		entry.NetTraversalTime = v0
		v1, err := plcU16(row[1])
		if err != nil {
			return nil, err
		}
		entry.RoutingTableEntryTtl = v1
		v2, err := plcU8(row[2])
		if err != nil {
			return nil, err
		}
		entry.Kr = v2
		v3, err := plcU8(row[3])
		if err != nil {
			return nil, err
		}
		entry.Km = v3
		v4, err := plcU8(row[4])
		if err != nil {
			return nil, err
		}
		entry.Kc = v4
		v5, err := plcU8(row[5])
		if err != nil {
			return nil, err
		}
		entry.Kq = v5
		v6, err := plcU8(row[6])
		if err != nil {
			return nil, err
		}
		entry.Kh = v6
		v7, err := plcU8(row[7])
		if err != nil {
			return nil, err
		}
		entry.Krt = v7
		v8, err := plcU8(row[8])
		if err != nil {
			return nil, err
		}
		entry.RreqRetries = v8
		v9, err := plcU8(row[9])
		if err != nil {
			return nil, err
		}
		entry.RreqReqWait = v9
		v10, err := plcU16(row[10])
		if err != nil {
			return nil, err
		}
		entry.BlacklistTableEntryTtl = v10
		v11, err := plcBool(row[11])
		if err != nil {
			return nil, err
		}
		entry.UnicastRreqGenEnable = v11
		v12, err := plcBool(row[12])
		if err != nil {
			return nil, err
		}
		entry.RlcEnabled = v12
		v13, err := plcU8(row[13])
		if err != nil {
			return nil, err
		}
		entry.AddRevLinkCost = v13
		ret = append(ret, entry)
	}
	return ret, nil
}

func lowpanEncodeRoutingTable(settings *settings.GXDLMSSettings, value []GXDLMSRoutingTable) ([]byte, error) {
	bb := types.NewGXByteBuffer()
	_ = bb.SetUint8(uint8(enums.DataTypeArray))
	if err := types.SetObjectCount(len(value), bb); err != nil {
		return nil, err
	}
	for _, it := range value {
		_ = bb.SetUint8(uint8(enums.DataTypeStructure))
		_ = bb.SetUint8(6)
		_ = internal.SetData(settings, bb, enums.DataTypeUint16, it.DestinationAddress)
		_ = internal.SetData(settings, bb, enums.DataTypeUint16, it.NextHopAddress)
		_ = internal.SetData(settings, bb, enums.DataTypeUint16, it.RouteCost)
		_ = internal.SetData(settings, bb, enums.DataTypeUint8, it.HopCount)
		_ = internal.SetData(settings, bb, enums.DataTypeUint8, it.WeakLinkCount)
		_ = internal.SetData(settings, bb, enums.DataTypeUint16, it.ValidTime)
	}
	return bb.Array(), nil
}
func lowpanParseRoutingTable(value any) ([]GXDLMSRoutingTable, error) {
	rows, err := cosemArray(value)
	if err != nil {
		return nil, err
	}
	ret := make([]GXDLMSRoutingTable, 0, len(rows))
	for _, raw := range rows {
		row, err := cosemArray(raw)
		if err != nil || len(row) != 6 {
			return nil, fmt.Errorf("invalid PLC table row")
		}
		var entry GXDLMSRoutingTable
		v0, err := plcU16(row[0])
		if err != nil {
			return nil, err
		}
		entry.DestinationAddress = v0
		v1, err := plcU16(row[1])
		if err != nil {
			return nil, err
		}
		entry.NextHopAddress = v1
		v2, err := plcU16(row[2])
		if err != nil {
			return nil, err
		}
		entry.RouteCost = v2
		v3, err := plcU8(row[3])
		if err != nil {
			return nil, err
		}
		entry.HopCount = v3
		v4, err := plcU8(row[4])
		if err != nil {
			return nil, err
		}
		entry.WeakLinkCount = v4
		v5, err := plcU16(row[5])
		if err != nil {
			return nil, err
		}
		entry.ValidTime = v5
		ret = append(ret, entry)
	}
	return ret, nil
}

func lowpanEncodeContextInformation(settings *settings.GXDLMSSettings, value []GXDLMSContextInformationTable) ([]byte, error) {
	var err error
	bb := types.NewGXByteBuffer()
	_ = bb.SetUint8(uint8(enums.DataTypeArray))
	if err := types.SetObjectCount(len(value), bb); err != nil {
		return nil, err
	}
	for _, it := range value {
		if len(it.Context) > 255 {
			return nil, fmt.Errorf("PLC context length exceeds uint8")
		}
		if _, err := plcBitString(it.CID); err != nil {
			return nil, err
		}
		err = bb.SetUint8(uint8(enums.DataTypeStructure))
		if err != nil {
			return nil, err
		}
		err = bb.SetUint8(5)
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, bb, enums.DataTypeBitString, it.CID)
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, bb, enums.DataTypeUint8, uint8(len(it.Context)))
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, bb, enums.DataTypeOctetString, it.Context)
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, bb, enums.DataTypeBoolean, it.Compression)
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, bb, enums.DataTypeUint16, it.ValidLifetime)
		if err != nil {
			return nil, err
		}
	}
	return bb.Array(), nil
}
func lowpanParseContextInfo(value any) ([]GXDLMSContextInformationTable, error) {
	rows, err := cosemArray(value)
	if err != nil {
		return nil, err
	}
	ret := make([]GXDLMSContextInformationTable, 0, len(rows))
	for _, raw := range rows {
		row, err := cosemArray(raw)
		if err != nil || len(row) != 5 {
			return nil, fmt.Errorf("invalid PLC table row")
		}
		var entry GXDLMSContextInformationTable
		v0, err := plcTextBits(row[0])
		if err != nil {
			return nil, err
		}
		entry.CID = v0
		v1, err := plcU8(row[1])
		if err != nil {
			return nil, err
		}
		_ = v1
		v2, ok := row[2].([]byte)
		if !ok && row[2] != nil {
			return nil, fmt.Errorf("invalid context octets")
		}
		entry.Context = append([]byte(nil), v2...)
		v3, err := plcBool(row[3])
		if err != nil {
			return nil, err
		}
		entry.Compression = v3
		v4, err := plcU16(row[4])
		if err != nil {
			return nil, err
		}
		entry.ValidLifetime = v4
		ret = append(ret, entry)
	}
	return ret, nil
}

func lowpanEncodeBlacklist(settings *settings.GXDLMSSettings, value []types.GXKeyValuePair[uint16, uint16]) ([]byte, error) {
	bb := types.NewGXByteBuffer()
	_ = bb.SetUint8(uint8(enums.DataTypeArray))
	if err := types.SetObjectCount(len(value), bb); err != nil {
		return nil, err
	}
	for _, it := range value {
		_ = bb.SetUint8(uint8(enums.DataTypeStructure))
		_ = bb.SetUint8(2)
		_ = internal.SetData(settings, bb, enums.DataTypeUint16, it.Key)
		_ = internal.SetData(settings, bb, enums.DataTypeUint16, it.Value)
	}
	return bb.Array(), nil
}
func lowpanParseBlacklist(value any) ([]types.GXKeyValuePair[uint16, uint16], error) {
	rows, err := cosemArray(value)
	if err != nil {
		return nil, err
	}
	ret := make([]types.GXKeyValuePair[uint16, uint16], 0, len(rows))
	for _, raw := range rows {
		row, err := cosemArray(raw)
		if err != nil || len(row) != 2 {
			return nil, fmt.Errorf("invalid PLC table row")
		}
		var entry types.GXKeyValuePair[uint16, uint16]
		v0, err := plcU16(row[0])
		if err != nil {
			return nil, err
		}
		entry.Key = v0
		v1, err := plcU16(row[1])
		if err != nil {
			return nil, err
		}
		entry.Value = v1
		ret = append(ret, entry)
	}
	return ret, nil
}

func lowpanEncodeBroadcastLog(settings *settings.GXDLMSSettings, value []GXDLMSBroadcastLogTable) ([]byte, error) {
	bb := types.NewGXByteBuffer()
	_ = bb.SetUint8(uint8(enums.DataTypeArray))
	if err := types.SetObjectCount(len(value), bb); err != nil {
		return nil, err
	}
	for _, it := range value {
		_ = bb.SetUint8(uint8(enums.DataTypeStructure))
		_ = bb.SetUint8(3)
		_ = internal.SetData(settings, bb, enums.DataTypeUint16, it.SourceAddress)
		_ = internal.SetData(settings, bb, enums.DataTypeUint8, it.SequenceNumber)
		_ = internal.SetData(settings, bb, enums.DataTypeUint16, it.ValidTime)
	}
	return bb.Array(), nil
}
func lowpanParseBroadcastLog(value any) ([]GXDLMSBroadcastLogTable, error) {
	rows, err := cosemArray(value)
	if err != nil {
		return nil, err
	}
	ret := make([]GXDLMSBroadcastLogTable, 0, len(rows))
	for _, raw := range rows {
		row, err := cosemArray(raw)
		if err != nil || len(row) != 3 {
			return nil, fmt.Errorf("invalid PLC table row")
		}
		var entry GXDLMSBroadcastLogTable
		v0, err := plcU16(row[0])
		if err != nil {
			return nil, err
		}
		entry.SourceAddress = v0
		v1, err := plcU8(row[1])
		if err != nil {
			return nil, err
		}
		entry.SequenceNumber = v1
		v2, err := plcU16(row[2])
		if err != nil {
			return nil, err
		}
		entry.ValidTime = v2
		ret = append(ret, entry)
	}
	return ret, nil
}

// NewGXDLMSG3Plc6LoWPan creates a new G3-PLC 6LoWPAN setup object.
func NewGXDLMSG3Plc6LoWPan(ln string, sn int16) (*GXDLMSG3Plc6LoWPan, error) {
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSG3Plc6LoWPan{
		RreqJitterLowLqi:              52,
		RreqJitterHighLqi:             120,
		TrickleLqiThresholdLow:        80,
		TrickleStep:                   1,
		TrickleImin:                   1200,
		TrickleMaxKi:                  3,
		TrickleAdaptiveImin:           true,
		ClusterMinLqi:                 90,
		ClusterTrickleK:               3,
		ClusterRreqRouteCostDeviation: 4,
		TrickleLqiThresholdHigh:       90,
		GXDLMSObject:                  GXDLMSObject{objectType: enums.ObjectTypeG3Plc6LoWPan, logicalName: ln, ShortName: sn, Version: 3},
		MaxHops:                       8, WeakLqiValue: 52, SecurityLevel: 5, PrefixTable: []uint8{}, RoutingConfiguration: []GXDLMSRoutingConfiguration{},
		RoutingTable: []GXDLMSRoutingTable{}, ContextInformation: []GXDLMSContextInformationTable{}, BlacklistTable: []types.GXKeyValuePair[uint16, uint16]{},
		BroadcastLogTable: []GXDLMSBroadcastLogTable{}, BroadcastLogTableTtl: 2, GroupTable: []uint16{}, MaxJoinWaitTime: 20, PathDiscoveryTime: 40,
		ActiveKeyIndex: 0, MetricType: 0x0F, CoordShortAddress: 0, DisableDefaultRouting: false, DeviceType: enums.DeviceTypeNotDefined,
		DefaultCoordRoute: false, DestinationAddress: []uint16{},
	}, nil
}

// SetValue validates the complete decoded value and commits it atomically.
// Invalid indexes return ErrInvalidAttributeIndex and malformed values set UnmatchedType.
func (g *GXDLMSG3Plc6LoWPan) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	if g.Version >= 4 {
		switch e.Index {
		case 24:
			value, ok := e.Value.(uint16)
			if !ok {
				e.Error = enums.ErrorCodeUnmatchedType
				return nil
			}
			g.DelayLowLqi = value
			return nil
		case 25:
			value, ok := e.Value.(uint16)
			if !ok {
				e.Error = enums.ErrorCodeUnmatchedType
				return nil
			}
			g.DelayHighLqi = value
			return nil
		case 26:
			value, ok := e.Value.(uint8)
			if !ok {
				e.Error = enums.ErrorCodeUnmatchedType
				return nil
			}
			g.RreqJitterLowLqi = value
			return nil
		case 27:
			value, ok := e.Value.(uint8)
			if !ok {
				e.Error = enums.ErrorCodeUnmatchedType
				return nil
			}
			g.RreqJitterHighLqi = value
			return nil
		case 28:
			value, ok := e.Value.(bool)
			if !ok {
				e.Error = enums.ErrorCodeUnmatchedType
				return nil
			}
			g.TrickleDataEnabled = value
			return nil
		case 29:
			value, ok := e.Value.(uint8)
			if !ok {
				e.Error = enums.ErrorCodeUnmatchedType
				return nil
			}
			g.TrickleLqiThresholdLow = value
			return nil
		case 30:
			value, ok := e.Value.(uint8)
			if !ok {
				e.Error = enums.ErrorCodeUnmatchedType
				return nil
			}
			g.TrickleStep = value
			return nil
		case 31:
			value, ok := e.Value.(uint16)
			if !ok {
				e.Error = enums.ErrorCodeUnmatchedType
				return nil
			}
			g.TrickleImin = value
			return nil
		case 32:
			value, ok := e.Value.(uint8)
			if !ok {
				e.Error = enums.ErrorCodeUnmatchedType
				return nil
			}
			g.TrickleMaxKi = value
			return nil
		case 33:
			value, ok := e.Value.(bool)
			if !ok {
				e.Error = enums.ErrorCodeUnmatchedType
				return nil
			}
			g.TrickleAdaptiveImin = value
			return nil
		case 34:
			value, ok := e.Value.(bool)
			if !ok {
				e.Error = enums.ErrorCodeUnmatchedType
				return nil
			}
			g.TrickleAdaptiveKi = value
			return nil
		case 35:
			value, ok := e.Value.(bool)
			if !ok {
				e.Error = enums.ErrorCodeUnmatchedType
				return nil
			}
			g.ClusterTrickleEnabled = value
			return nil
		case 36:
			value, ok := e.Value.(uint8)
			if !ok {
				e.Error = enums.ErrorCodeUnmatchedType
				return nil
			}
			g.ClusterMinLqi = value
			return nil
		case 37:
			value, ok := e.Value.(uint8)
			if !ok {
				e.Error = enums.ErrorCodeUnmatchedType
				return nil
			}
			g.ClusterTrickleK = value
			return nil
		case 38:
			value, ok := e.Value.(uint8)
			if !ok {
				e.Error = enums.ErrorCodeUnmatchedType
				return nil
			}
			g.ClusterRreqRouteCostDeviation = value
			return nil
		case 39:
			value, ok := e.Value.(uint16)
			if !ok {
				e.Error = enums.ErrorCodeUnmatchedType
				return nil
			}
			g.ClusterTrickleI = value
			return nil
		case 40:
			value, ok := e.Value.(uint8)
			if !ok {
				e.Error = enums.ErrorCodeUnmatchedType
				return nil
			}
			g.TrickleLqiThresholdHigh = value
			return nil
		}
	}
	if e.Index < 1 || int(e.Index) > g.GetAttributeCount() {
		e.Error = enums.ErrorCodeReadWriteDenied
		return dlmserrors.ErrInvalidAttributeIndex
	}
	next := *g
	if err := next.setValue(settings, e); err != nil {
		e.Error = enums.ErrorCodeUnmatchedType
		return err
	}
	*g = next
	return nil
}

// GetMaxSupportedVersion returns the highest G3 PLC class version implemented.
func (g *GXDLMSG3Plc6LoWPan) GetMaxSupportedVersion() int { return 4 }
