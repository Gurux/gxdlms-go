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
)

// GXDLMSPrimeNbOfdmPlcMacSetup represents PRIME NB OFDM PLC MAC setup.
type GXDLMSPrimeNbOfdmPlcMacSetup struct {
	GXDLMSObject
	MacMinSwitchSearchTime  uint8
	MacMaxPromotionPdu      uint8
	MacPromotionPduTxPeriod uint8
	MacBeaconsPerFrame      uint8
	MacScpMaxTxAttempts     uint8
	MacCtlReTxTimer         uint8
	MacMaxCtlReTx           uint8
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSPrimeNbOfdmPlcMacSetup) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// Invoke executes the reference server action or reports denied access.
func (g *GXDLMSPrimeNbOfdmPlcMacSetup) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// GetAttributeIndexToRead selects attributes using the reference read rules.
func (g *GXDLMSPrimeNbOfdmPlcMacSetup) GetAttributeIndexToRead(all bool) []int {
	var attributes []int
	if all || g.LogicalName() == "" {
		attributes = append(attributes, 1)
	}
	for i := 2; i <= 8; i++ {
		if all || g.CanRead(i) {
			attributes = append(attributes, i)
		}
	}
	return attributes
}

// GetNames returns localized attribute labels with English fallback.
func (g *GXDLMSPrimeNbOfdmPlcMacSetup) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemPlcLegacyMacMinSwitchSearchTime", "CosemPlcLegacyMacMaxPromotionPdu", "CosemPlcLegacyMacPromotionPduTxPeriod", "CosemPlcLegacyMacBeaconsPerFrame", "CosemPlcLegacyMacScpMaxTxAttempts", "CosemPlcLegacyMacCtlReTxTimer", "CosemPlcLegacyMacMaxCtlReTx")
}

// GetMethodNames returns localized method labels with English fallback.
func (g *GXDLMSPrimeNbOfdmPlcMacSetup) GetMethodNames() []string { return []string{} }

// GetAttributeCount returns the number of attributes in class version zero.
func (g *GXDLMSPrimeNbOfdmPlcMacSetup) GetAttributeCount() int { return 8 }

// GetMethodCount returns the number of actions in class version zero.
func (g *GXDLMSPrimeNbOfdmPlcMacSetup) GetMethodCount() int { return 0 }

// GetDataType returns the attribute wire type or ErrInvalidAttributeIndex.
func (g *GXDLMSPrimeNbOfdmPlcMacSetup) GetDataType(index int) (enums.DataType, error) {
	if index == 1 {
		return enums.DataTypeOctetString, nil
	}
	if index >= 2 && index <= 8 {
		return enums.DataTypeUint8, nil
	}
	return 0, dlmserrors.ErrInvalidAttributeIndex
}

// GetValue reads a scalar or a complete A-XDR composite value.
func (g *GXDLMSPrimeNbOfdmPlcMacSetup) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	dt, _ := g.GetDataType(int(e.Index))
	e.ByteArray = dt == enums.DataTypeArray || dt == enums.DataTypeStructure

	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		return g.MacMinSwitchSearchTime, nil
	case 3:
		return g.MacMaxPromotionPdu, nil
	case 4:
		return g.MacPromotionPduTxPeriod, nil
	case 5:
		return g.MacBeaconsPerFrame, nil
	case 6:
		return g.MacScpMaxTxAttempts, nil
	case 7:
		return g.MacCtlReTxTimer, nil
	case 8:
		return g.MacMaxCtlReTx, nil
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, nil
	}
}
func (g *GXDLMSPrimeNbOfdmPlcMacSetup) setLegacyValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	switch e.Index {
	case 1:
		ln, err := helpers.ToLogicalName(e.Value)
		if err != nil {
			e.Error = enums.ErrorCodeReadWriteDenied
			return err
		}
		return g.SetLogicalName(ln)
	case 2:
		v, err := plcU8(e.Value)
		if err != nil {
			return err
		}
		g.MacMinSwitchSearchTime = v
	case 3:
		v, err := plcU8(e.Value)
		if err != nil {
			return err
		}
		g.MacMaxPromotionPdu = v
	case 4:
		v, err := plcU8(e.Value)
		if err != nil {
			return err
		}
		g.MacPromotionPduTxPeriod = v
	case 5:
		v, err := plcU8(e.Value)
		if err != nil {
			return err
		}
		g.MacBeaconsPerFrame = v
	case 6:
		v, err := plcU8(e.Value)
		if err != nil {
			return err
		}
		g.MacScpMaxTxAttempts = v
	case 7:
		v, err := plcU8(e.Value)
		if err != nil {
			return err
		}
		g.MacCtlReTxTimer = v
	case 8:
		v, err := plcU8(e.Value)
		if err != nil {
			return err
		}
		g.MacMaxCtlReTx = v
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
	}
	return nil
}

// Load loads the reference XML fields and returns parsing errors.
func (g *GXDLMSPrimeNbOfdmPlcMacSetup) Load(reader *GXXmlReader) error {
	var err error
	g.MacMinSwitchSearchTime, err = plcLegacyReadU8(reader, "MacMinSwitchSearchTime", 0)
	if err != nil {
		return err
	}
	g.MacMaxPromotionPdu, err = plcLegacyReadU8(reader, "MacMaxPromotionPdu", 0)
	if err != nil {
		return err
	}
	g.MacPromotionPduTxPeriod, err = plcLegacyReadU8(reader, "MacPromotionPduTxPeriod", 0)
	if err != nil {
		return err
	}
	g.MacBeaconsPerFrame, err = plcLegacyReadU8(reader, "MacBeaconsPerFrame", 0)
	if err != nil {
		return err
	}
	g.MacScpMaxTxAttempts, err = plcLegacyReadU8(reader, "MacScpMaxTxAttempts", 0)
	if err != nil {
		return err
	}
	g.MacCtlReTxTimer, err = plcLegacyReadU8(reader, "MacCtlReTxTimer", 0)
	if err != nil {
		return err
	}
	g.MacMaxCtlReTx, err = plcLegacyReadU8(reader, "MacMaxCtlReTx", 0)
	return err
}

// Save writes the reference XML fields and returns writer errors.
func (g *GXDLMSPrimeNbOfdmPlcMacSetup) Save(writer *GXXmlWriter) error {
	if err := writer.WriteElementString("MacMinSwitchSearchTime", g.MacMinSwitchSearchTime); err != nil {
		return err
	}
	if err := writer.WriteElementString("MacMaxPromotionPdu", g.MacMaxPromotionPdu); err != nil {
		return err
	}
	if err := writer.WriteElementString("MacPromotionPduTxPeriod", g.MacPromotionPduTxPeriod); err != nil {
		return err
	}
	if err := writer.WriteElementString("MacBeaconsPerFrame", g.MacBeaconsPerFrame); err != nil {
		return err
	}
	if err := writer.WriteElementString("MacScpMaxTxAttempts", g.MacScpMaxTxAttempts); err != nil {
		return err
	}
	if err := writer.WriteElementString("MacCtlReTxTimer", g.MacCtlReTxTimer); err != nil {
		return err
	}
	return writer.WriteElementString("MacMaxCtlReTx", g.MacMaxCtlReTx)
}

// PostLoad completes loading this self-contained object.
func (g *GXDLMSPrimeNbOfdmPlcMacSetup) PostLoad(reader *GXXmlReader) error { return nil }

// GetValues returns the current typed attributes in protocol order.
func (g *GXDLMSPrimeNbOfdmPlcMacSetup) GetValues() []any {
	return []any{g.LogicalName(), g.MacMinSwitchSearchTime, g.MacMaxPromotionPdu, g.MacPromotionPduTxPeriod, g.MacBeaconsPerFrame, g.MacScpMaxTxAttempts, g.MacCtlReTxTimer, g.MacMaxCtlReTx}
}

// NewGXDLMSPrimeNbOfdmPlcMacSetup validates the logical name and creates the reference class defaults.
func NewGXDLMSPrimeNbOfdmPlcMacSetup(ln string, sn int16) (*GXDLMSPrimeNbOfdmPlcMacSetup, error) {
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSPrimeNbOfdmPlcMacSetup{GXDLMSObject: GXDLMSObject{objectType: enums.ObjectTypePrimeNbOfdmPlcMacSetup, logicalName: ln, ShortName: sn}}, nil
}

// SetValue validates the complete decoded value before replacing an attribute.
// Unsupported indexes set ReadWriteDenied; malformed values set UnmatchedType.
func (g *GXDLMSPrimeNbOfdmPlcMacSetup) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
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
func (g *GXDLMSPrimeNbOfdmPlcMacSetup) GetMaxSupportedVersion() int { return 0 }
