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

// GXDLMSIec8802LlcType2Setup represents ISO/IEC 8802-2 LLC type 2 setup.
type GXDLMSIec8802LlcType2Setup struct {
	GXDLMSObject
	TransmitWindowSizeK        uint8
	TransmitWindowSizeRW       uint8
	MaximumOctetsPdu           uint16
	MaximumNumberTransmissions uint8
	AcknowledgementTimer       uint16
	BitTimer                   uint16
	RejectTimer                uint16
	BusyStateTimer             uint16
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSIec8802LlcType2Setup) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// Invoke executes the reference server action or reports denied access.
func (g *GXDLMSIec8802LlcType2Setup) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// GetAttributeIndexToRead selects attributes using the reference read rules.
func (g *GXDLMSIec8802LlcType2Setup) GetAttributeIndexToRead(all bool) []int {
	var a []int
	if all || g.LogicalName() == "" {
		a = append(a, 1)
	}
	for i := 2; i <= 9; i++ {
		if all || g.CanRead(i) {
			a = append(a, i)
		}
	}
	return a
}

// GetNames returns localized attribute labels with English fallback.
func (g *GXDLMSIec8802LlcType2Setup) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemPlcLegacyTransmitWindowSizeK", "CosemPlcLegacyTransmitWindowSizeRW", "CosemPlcLegacyMaximumOctetsPdu", "CosemPlcLegacyMaximumNumberTransmissions", "CosemPlcLegacyAcknowledgementTimer", "CosemPlcLegacyBitTimer", "CosemPlcLegacyRejectTimer", "CosemPlcLegacyBusyStateTimer")
}

// GetMethodNames returns localized method labels with English fallback.
func (g *GXDLMSIec8802LlcType2Setup) GetMethodNames() []string { return []string{} }

// GetAttributeCount returns the number of attributes in class version zero.
func (g *GXDLMSIec8802LlcType2Setup) GetAttributeCount() int { return 9 }

// GetMethodCount returns the number of actions in class version zero.
func (g *GXDLMSIec8802LlcType2Setup) GetMethodCount() int { return 0 }

// GetDataType returns the attribute wire type or ErrInvalidAttributeIndex.
func (g *GXDLMSIec8802LlcType2Setup) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1:
		return enums.DataTypeOctetString, nil
	case 2, 3, 5:
		return enums.DataTypeUint8, nil
	case 4, 6, 7, 8, 9:
		return enums.DataTypeUint16, nil
	default:
		return 0, dlmserrors.ErrInvalidAttributeIndex
	}
}

// GetValue reads a scalar or a complete A-XDR composite value.
func (g *GXDLMSIec8802LlcType2Setup) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	dt, _ := g.GetDataType(int(e.Index))
	e.ByteArray = dt == enums.DataTypeArray || dt == enums.DataTypeStructure

	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		return g.TransmitWindowSizeK, nil
	case 3:
		return g.TransmitWindowSizeRW, nil
	case 4:
		return g.MaximumOctetsPdu, nil
	case 5:
		return g.MaximumNumberTransmissions, nil
	case 6:
		return g.AcknowledgementTimer, nil
	case 7:
		return g.BitTimer, nil
	case 8:
		return g.RejectTimer, nil
	case 9:
		return g.BusyStateTimer, nil
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, nil
	}
}
func (g *GXDLMSIec8802LlcType2Setup) setLegacyValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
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
		g.TransmitWindowSizeK, err = plcU8(e.Value)
	case 3:
		g.TransmitWindowSizeRW, err = plcU8(e.Value)
	case 4:
		g.MaximumOctetsPdu, err = plcU16(e.Value)
	case 5:
		g.MaximumNumberTransmissions, err = plcU8(e.Value)
	case 6:
		g.AcknowledgementTimer, err = plcU16(e.Value)
	case 7:
		g.BitTimer, err = plcU16(e.Value)
	case 8:
		g.RejectTimer, err = plcU16(e.Value)
	case 9:
		g.BusyStateTimer, err = plcU16(e.Value)
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
	}
	return err
}

// Load loads the reference XML fields and returns parsing errors.
func (g *GXDLMSIec8802LlcType2Setup) Load(reader *GXXmlReader) error {
	var err error
	g.TransmitWindowSizeK, err = plcLegacyReadU8(reader, "TransmitWindowSizeK", 0)
	if err != nil {
		return err
	}
	g.TransmitWindowSizeRW, err = plcLegacyReadU8(reader, "TransmitWindowSizeRW", 0)
	if err != nil {
		return err
	}
	g.MaximumOctetsPdu, err = plcLegacyReadU16(reader, "MaximumOctetsPdu", 0)
	if err != nil {
		return err
	}
	g.MaximumNumberTransmissions, err = plcLegacyReadU8(reader, "MaximumNumberTransmissions", 0)
	if err != nil {
		return err
	}
	g.AcknowledgementTimer, err = plcLegacyReadU16(reader, "AcknowledgementTimer", 0)
	if err != nil {
		return err
	}
	g.BitTimer, err = plcLegacyReadU16(reader, "BitTimer", 0)
	if err != nil {
		return err
	}
	g.RejectTimer, err = plcLegacyReadU16(reader, "RejectTimer", 0)
	if err != nil {
		return err
	}
	g.BusyStateTimer, err = plcLegacyReadU16(reader, "BusyStateTimer", 0)
	return err
}

// Save writes the reference XML fields and returns writer errors.
func (g *GXDLMSIec8802LlcType2Setup) Save(writer *GXXmlWriter) error {
	if err := writer.WriteElementString("TransmitWindowSizeK", g.TransmitWindowSizeK); err != nil {
		return err
	}
	if err := writer.WriteElementString("TransmitWindowSizeRW", g.TransmitWindowSizeRW); err != nil {
		return err
	}
	if err := writer.WriteElementString("MaximumOctetsPdu", g.MaximumOctetsPdu); err != nil {
		return err
	}
	if err := writer.WriteElementString("MaximumNumberTransmissions", g.MaximumNumberTransmissions); err != nil {
		return err
	}
	if err := writer.WriteElementString("AcknowledgementTimer", g.AcknowledgementTimer); err != nil {
		return err
	}
	if err := writer.WriteElementString("BitTimer", g.BitTimer); err != nil {
		return err
	}
	if err := writer.WriteElementString("RejectTimer", g.RejectTimer); err != nil {
		return err
	}
	return writer.WriteElementString("BusyStateTimer", g.BusyStateTimer)
}

// PostLoad completes loading this self-contained object.
func (g *GXDLMSIec8802LlcType2Setup) PostLoad(reader *GXXmlReader) error { return nil }

// GetValues returns the current typed attributes in protocol order.
func (g *GXDLMSIec8802LlcType2Setup) GetValues() []any {
	return []any{g.LogicalName(), g.TransmitWindowSizeK, g.TransmitWindowSizeRW, g.MaximumOctetsPdu, g.MaximumNumberTransmissions, g.AcknowledgementTimer, g.BitTimer, g.RejectTimer, g.BusyStateTimer}
}

// NewGXDLMSIec8802LlcType2Setup validates the logical name and creates the reference class defaults.
func NewGXDLMSIec8802LlcType2Setup(ln string, sn int16) (*GXDLMSIec8802LlcType2Setup, error) {
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSIec8802LlcType2Setup{GXDLMSObject: GXDLMSObject{objectType: enums.ObjectTypeIec8802LlcType2Setup, logicalName: ln, ShortName: sn}, TransmitWindowSizeK: 1, TransmitWindowSizeRW: 1, MaximumOctetsPdu: 128}, nil
}

// SetValue validates the complete decoded value before replacing an attribute.
// Unsupported indexes set ReadWriteDenied; malformed values set UnmatchedType.
func (g *GXDLMSIec8802LlcType2Setup) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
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
func (g *GXDLMSIec8802LlcType2Setup) GetMaxSupportedVersion() int { return 0 }
