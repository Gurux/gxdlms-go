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

// GXDLMSPrimeNbOfdmPlcPhysicalLayerCounters represents PRIME NB OFDM PLC physical layer counters.
type GXDLMSPrimeNbOfdmPlcPhysicalLayerCounters struct {
	GXDLMSObject
	CrcIncorrectCount uint16
	CrcFailedCount    uint16
	TxDropCount       uint16
	RxDropCount       uint16
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSPrimeNbOfdmPlcPhysicalLayerCounters) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// Invoke executes the reference server action or reports denied access.
func (g *GXDLMSPrimeNbOfdmPlcPhysicalLayerCounters) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	if e.Index == 1 {
		g.CrcIncorrectCount, g.CrcFailedCount, g.TxDropCount, g.RxDropCount = 0, 0, 0, 0
	} else {
		e.Error = enums.ErrorCodeReadWriteDenied
	}
	return nil, nil
}

// GetAttributeIndexToRead selects attributes using the reference read rules.
func (g *GXDLMSPrimeNbOfdmPlcPhysicalLayerCounters) GetAttributeIndexToRead(all bool) []int {
	var attributes []int
	if all || g.LogicalName() == "" {
		attributes = append(attributes, 1)
	}
	if all || g.CanRead(2) {
		attributes = append(attributes, 2)
	}
	if all || g.CanRead(3) {
		attributes = append(attributes, 3)
	}
	if all || g.CanRead(4) {
		attributes = append(attributes, 4)
	}
	if all || g.CanRead(5) {
		attributes = append(attributes, 5)
	}
	return attributes
}

// GetNames returns localized attribute labels with English fallback.
func (g *GXDLMSPrimeNbOfdmPlcPhysicalLayerCounters) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemPlcLegacyCrcIncorrectCount", "CosemPlcLegacyCrcFailedCount", "CosemPlcLegacyTxDropCount", "CosemPlcLegacyRxDropCount")
}

// GetMethodNames returns localized method labels with English fallback.
func (g *GXDLMSPrimeNbOfdmPlcPhysicalLayerCounters) GetMethodNames() []string {
	return cosemNames(&g.GXDLMSObject, "CosemPlcLegacyReset")
}

// GetAttributeCount returns the number of attributes in class version zero.
func (g *GXDLMSPrimeNbOfdmPlcPhysicalLayerCounters) GetAttributeCount() int { return 5 }

// GetMethodCount returns the number of actions in class version zero.
func (g *GXDLMSPrimeNbOfdmPlcPhysicalLayerCounters) GetMethodCount() int { return 1 }

// GetDataType returns the attribute wire type or ErrInvalidAttributeIndex.
func (g *GXDLMSPrimeNbOfdmPlcPhysicalLayerCounters) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1:
		return enums.DataTypeOctetString, nil
	case 2, 3, 4, 5:
		return enums.DataTypeUint16, nil
	default:
		return 0, dlmserrors.ErrInvalidAttributeIndex
	}
}

// GetValue reads a scalar or a complete A-XDR composite value.
func (g *GXDLMSPrimeNbOfdmPlcPhysicalLayerCounters) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	dt, _ := g.GetDataType(int(e.Index))
	e.ByteArray = dt == enums.DataTypeArray || dt == enums.DataTypeStructure

	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		return g.CrcIncorrectCount, nil
	case 3:
		return g.CrcFailedCount, nil
	case 4:
		return g.TxDropCount, nil
	case 5:
		return g.RxDropCount, nil
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, nil
	}
}

func (g *GXDLMSPrimeNbOfdmPlcPhysicalLayerCounters) setLegacyValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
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
		g.CrcIncorrectCount, err = plcU16(e.Value)
	case 3:
		g.CrcFailedCount, err = plcU16(e.Value)
	case 4:
		g.TxDropCount, err = plcU16(e.Value)
	case 5:
		g.RxDropCount, err = plcU16(e.Value)
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
	}
	return err
}

// Load loads the reference XML fields and returns parsing errors.
func (g *GXDLMSPrimeNbOfdmPlcPhysicalLayerCounters) Load(reader *GXXmlReader) error {
	var err error
	g.CrcIncorrectCount, err = plcLegacyReadU16(reader, "CrcIncorrectCount", 0)
	if err != nil {
		return err
	}
	g.CrcFailedCount, err = plcLegacyReadU16(reader, "CrcFailedCount", 0)
	if err != nil {
		return err
	}
	g.TxDropCount, err = plcLegacyReadU16(reader, "TxDropCount", 0)
	if err != nil {
		return err
	}
	g.RxDropCount, err = plcLegacyReadU16(reader, "RxDropCount", 0)
	return err
}

// Save writes the reference XML fields and returns writer errors.
func (g *GXDLMSPrimeNbOfdmPlcPhysicalLayerCounters) Save(writer *GXXmlWriter) error {
	if err := writer.WriteElementString("CrcIncorrectCount", g.CrcIncorrectCount); err != nil {
		return err
	}
	if err := writer.WriteElementString("CrcFailedCount", g.CrcFailedCount); err != nil {
		return err
	}
	if err := writer.WriteElementString("TxDropCount", g.TxDropCount); err != nil {
		return err
	}
	return writer.WriteElementString("RxDropCount", g.RxDropCount)
}

// PostLoad completes loading this self-contained object.
func (g *GXDLMSPrimeNbOfdmPlcPhysicalLayerCounters) PostLoad(reader *GXXmlReader) error { return nil }

// GetValues returns the current typed attributes in protocol order.
func (g *GXDLMSPrimeNbOfdmPlcPhysicalLayerCounters) GetValues() []any {
	return []any{g.LogicalName(), g.CrcIncorrectCount, g.CrcFailedCount, g.TxDropCount, g.RxDropCount}
}

// NewGXDLMSPrimeNbOfdmPlcPhysicalLayerCounters validates the logical name and creates the reference class defaults.
func NewGXDLMSPrimeNbOfdmPlcPhysicalLayerCounters(ln string, sn int16) (*GXDLMSPrimeNbOfdmPlcPhysicalLayerCounters, error) {
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSPrimeNbOfdmPlcPhysicalLayerCounters{GXDLMSObject: GXDLMSObject{objectType: enums.ObjectTypePrimeNbOfdmPlcPhysicalLayerCounters, logicalName: ln, ShortName: sn}}, nil
}

// SetValue validates the complete decoded value before replacing an attribute.
// Unsupported indexes set ReadWriteDenied; malformed values set UnmatchedType.
func (g *GXDLMSPrimeNbOfdmPlcPhysicalLayerCounters) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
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
func (g *GXDLMSPrimeNbOfdmPlcPhysicalLayerCounters) GetMaxSupportedVersion() int { return 0 }
