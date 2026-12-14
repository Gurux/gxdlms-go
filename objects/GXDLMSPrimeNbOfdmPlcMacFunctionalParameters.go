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
	"github.com/Gurux/gxdlms-go/dlmserrors"
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
)

// GXDLMSPrimeNbOfdmPlcMacFunctionalParameters stores PRIME MAC functional parameters.
type GXDLMSPrimeNbOfdmPlcMacFunctionalParameters struct {
	GXDLMSObject
	LnId               int16
	LsId               uint8
	SId                uint8
	Sna                []byte
	State              enums.MacState
	ScpLength          int16
	NodeHierarchyLevel uint8
	BeaconSlotCount    uint8
	BeaconRxSlot       uint8
	BeaconTxSlot       uint8
	BeaconRxFrequency  uint8
	BeaconTxFrequency  uint8
	Capabilities       enums.MacCapabilities
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSPrimeNbOfdmPlcMacFunctionalParameters) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// Invoke executes the reference server action or reports denied access.
func (g *GXDLMSPrimeNbOfdmPlcMacFunctionalParameters) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// GetAttributeIndexToRead selects attributes using the reference read rules.
func (g *GXDLMSPrimeNbOfdmPlcMacFunctionalParameters) GetAttributeIndexToRead(all bool) []int {
	var attributes []int
	if all || g.LogicalName() == "" {
		attributes = append(attributes, 1)
	}
	for i := 2; i <= 14; i++ {
		if all || g.CanRead(i) {
			attributes = append(attributes, i)
		}
	}
	return attributes
}

// GetNames returns localized attribute labels with English fallback.
func (g *GXDLMSPrimeNbOfdmPlcMacFunctionalParameters) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemPlcLegacyLnId", "CosemPlcLegacyLsId", "CosemPlcLegacySId", "CosemPlcLegacySNa", "CosemPlcLegacyState", "CosemPlcLegacyScpLength", "CosemPlcLegacyNodeHierarchyLevel", "CosemPlcLegacyBeaconSlotCount", "CosemPlcLegacyBeaconRxSlot", "CosemPlcLegacyBeaconTxSlot", "CosemPlcLegacyBeaconRxFrequency", "CosemPlcLegacyBeaconTxFrequency", "CosemPlcLegacyCapabilities")
}

// GetMethodNames returns localized method labels with English fallback.
func (g *GXDLMSPrimeNbOfdmPlcMacFunctionalParameters) GetMethodNames() []string { return []string{} }

// GetAttributeCount returns the number of attributes in class version zero.
func (g *GXDLMSPrimeNbOfdmPlcMacFunctionalParameters) GetAttributeCount() int { return 14 }

// GetMethodCount returns the number of actions in class version zero.
func (g *GXDLMSPrimeNbOfdmPlcMacFunctionalParameters) GetMethodCount() int { return 0 }

// GetDataType returns the attribute wire type or ErrInvalidAttributeIndex.
func (g *GXDLMSPrimeNbOfdmPlcMacFunctionalParameters) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1:
		return enums.DataTypeOctetString, nil
	case 2, 7:
		return enums.DataTypeInt16, nil
	case 3, 4, 8, 9, 10, 11, 12, 13:
		return enums.DataTypeUint8, nil
	case 5:
		return enums.DataTypeOctetString, nil
	case 6:
		return enums.DataTypeEnum, nil
	case 14:
		return enums.DataTypeUint16, nil
	default:
		return 0, dlmserrors.ErrInvalidAttributeIndex
	}
}

// GetValue reads a scalar or a complete A-XDR composite value.
func (g *GXDLMSPrimeNbOfdmPlcMacFunctionalParameters) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	dt, _ := g.GetDataType(int(e.Index))
	e.ByteArray = dt == enums.DataTypeArray || dt == enums.DataTypeStructure

	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		return g.LnId, nil
	case 3:
		return g.LsId, nil
	case 4:
		return g.SId, nil
	case 5:
		return g.Sna, nil
	case 6:
		return uint8(g.State), nil
	case 7:
		return g.ScpLength, nil
	case 8:
		return g.NodeHierarchyLevel, nil
	case 9:
		return g.BeaconSlotCount, nil
	case 10:
		return g.BeaconRxSlot, nil
	case 11:
		return g.BeaconTxSlot, nil
	case 12:
		return g.BeaconRxFrequency, nil
	case 13:
		return g.BeaconTxFrequency, nil
	case 14:
		return uint16(g.Capabilities), nil
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, nil
	}
}
func (g *GXDLMSPrimeNbOfdmPlcMacFunctionalParameters) setLegacyValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	var err error
	switch e.Index {
	case 1:
		ln, err := helpers.ToLogicalName(e.Value)
		if err != nil {
			e.Error = enums.ErrorCodeReadWriteDenied
			return err
		}
		return g.SetLogicalName(ln)
	case 2:
		g.LnId, err = plcLegacyI16(e.Value)
	case 3:
		g.LsId, err = plcU8(e.Value)
	case 4:
		g.SId, err = plcU8(e.Value)
	case 5:
		if text, ok := e.Value.(string); ok {
			g.Sna, err = plcHex(text)
		} else {
			g.Sna, err = cosemBytes(e.Value)
		}
	case 6:
		v, err := plcU8(e.Value)
		if err != nil {
			return err
		}
		g.State = enums.MacState(v)
	case 7:
		g.ScpLength, err = plcLegacyI16(e.Value)
	case 8:
		g.NodeHierarchyLevel, err = plcU8(e.Value)
	case 9:
		g.BeaconSlotCount, err = plcU8(e.Value)
	case 10:
		g.BeaconRxSlot, err = plcU8(e.Value)
	case 11:
		g.BeaconTxSlot, err = plcU8(e.Value)
	case 12:
		g.BeaconRxFrequency, err = plcU8(e.Value)
	case 13:
		g.BeaconTxFrequency, err = plcU8(e.Value)
	case 14:
		v, err := plcU16(e.Value)
		if err != nil {
			return err
		}
		g.Capabilities = enums.MacCapabilities(v)
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
	}
	return err
}

// Load loads the reference XML fields and returns parsing errors.
func (g *GXDLMSPrimeNbOfdmPlcMacFunctionalParameters) Load(reader *GXXmlReader) error {
	var err error
	g.LnId, err = plcLegacyReadI16(reader, "LnId", 0)
	if err != nil {
		return err
	}
	g.LsId, err = plcLegacyReadU8(reader, "LsId", 0)
	if err != nil {
		return err
	}
	g.SId, err = plcLegacyReadU8(reader, "SId", 0)
	if err != nil {
		return err
	}
	if v, err := reader.ReadElementContentAsString("SNa", ""); err != nil {
		return err
	} else {
		decoded, err := plcHex(v)
		if err != nil {
			return err
		}
		g.Sna = decoded
	}
	if v, err := plcLegacyReadEnum(reader, "State", 0); err != nil {
		return err
	} else {
		g.State = enums.MacState(v)
	}
	g.ScpLength, err = plcLegacyReadI16(reader, "ScpLength", 0)
	if err != nil {
		return err
	}
	g.NodeHierarchyLevel, err = plcLegacyReadU8(reader, "NodeHierarchyLevel", 0)
	if err != nil {
		return err
	}
	g.BeaconSlotCount, err = plcLegacyReadU8(reader, "BeaconSlotCount", 0)
	if err != nil {
		return err
	}
	g.BeaconRxSlot, err = plcLegacyReadU8(reader, "BeaconRxSlot", 0)
	if err != nil {
		return err
	}
	g.BeaconTxSlot, err = plcLegacyReadU8(reader, "BeaconTxSlot", 0)
	if err != nil {
		return err
	}
	g.BeaconRxFrequency, err = plcLegacyReadU8(reader, "BeaconRxFrequency", 0)
	if err != nil {
		return err
	}
	g.BeaconTxFrequency, err = plcLegacyReadU8(reader, "BeaconTxFrequency", 0)
	if err != nil {
		return err
	}
	if v, err := plcLegacyReadCapabilities(reader, "Capabilities", 0); err != nil {
		return err
	} else {
		g.Capabilities = enums.MacCapabilities(v)
	}
	return nil
}

// Save writes the reference XML fields and returns writer errors.
func (g *GXDLMSPrimeNbOfdmPlcMacFunctionalParameters) Save(writer *GXXmlWriter) error {
	if err := writer.WriteElementString("LnId", g.LnId); err != nil {
		return err
	}
	if err := writer.WriteElementString("LsId", g.LsId); err != nil {
		return err
	}
	if err := writer.WriteElementString("SId", g.SId); err != nil {
		return err
	}
	if err := writer.WriteElementString("SNa", types.ToHex(g.Sna, false)); err != nil {
		return err
	}
	if err := writer.WriteElementString("State", int(g.State)); err != nil {
		return err
	}
	if err := writer.WriteElementString("ScpLength", g.ScpLength); err != nil {
		return err
	}
	if err := writer.WriteElementString("NodeHierarchyLevel", g.NodeHierarchyLevel); err != nil {
		return err
	}
	if err := writer.WriteElementString("BeaconSlotCount", g.BeaconSlotCount); err != nil {
		return err
	}
	if err := writer.WriteElementString("BeaconRxSlot", g.BeaconRxSlot); err != nil {
		return err
	}
	if err := writer.WriteElementString("BeaconTxSlot", g.BeaconTxSlot); err != nil {
		return err
	}
	if err := writer.WriteElementString("BeaconRxFrequency", g.BeaconRxFrequency); err != nil {
		return err
	}
	if err := writer.WriteElementString("BeaconTxFrequency", g.BeaconTxFrequency); err != nil {
		return err
	}
	return writer.WriteElementString("Capabilities", int(g.Capabilities))
}

// PostLoad completes loading this self-contained object.
func (g *GXDLMSPrimeNbOfdmPlcMacFunctionalParameters) PostLoad(reader *GXXmlReader) error { return nil }

// GetValues returns the current typed attributes in protocol order.
func (g *GXDLMSPrimeNbOfdmPlcMacFunctionalParameters) GetValues() []any {
	return []any{g.LogicalName(), g.LnId, g.LsId, g.SId, g.Sna, g.State, g.ScpLength, g.NodeHierarchyLevel, g.BeaconSlotCount, g.BeaconRxSlot, g.BeaconTxSlot, g.BeaconRxFrequency, g.BeaconTxFrequency, g.Capabilities}
}

// NewGXDLMSPrimeNbOfdmPlcMacFunctionalParameters validates the logical name and creates the reference class defaults.
func NewGXDLMSPrimeNbOfdmPlcMacFunctionalParameters(ln string, sn int16) (*GXDLMSPrimeNbOfdmPlcMacFunctionalParameters, error) {
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSPrimeNbOfdmPlcMacFunctionalParameters{GXDLMSObject: GXDLMSObject{objectType: enums.ObjectTypePrimeNbOfdmPlcMacFunctionalParameters, logicalName: ln, ShortName: sn}}, nil
}

// SetValue validates the complete decoded value before replacing an attribute.
// Unsupported indexes set ReadWriteDenied; malformed values set UnmatchedType.
func (g *GXDLMSPrimeNbOfdmPlcMacFunctionalParameters) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	if e.Index < 1 || int(e.Index) > g.GetAttributeCount() {
		e.Error = enums.ErrorCodeReadWriteDenied
		return dlmserrors.ErrInvalidAttributeIndex
	}
	next := *g
	if err := next.setLegacyValue(settings, e); err != nil {
		e.Error = enums.ErrorCodeUnmatchedType
		return err
	}
	*g = next
	return nil
}

// GetMaxSupportedVersion returns the sole supported class version.
func (g *GXDLMSPrimeNbOfdmPlcMacFunctionalParameters) GetMaxSupportedVersion() int { return 0 }
