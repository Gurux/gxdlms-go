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

// GXDLMSIec8802LlcType3Setup represents ISO/IEC 8802-2 LLC type 3 setup.
type GXDLMSIec8802LlcType3Setup struct {
	GXDLMSObject
	MaximumOctetsACnPdu  uint16
	MaximumTransmissions uint8
	AcknowledgementTime  uint16
	ReceiveLifetime      uint16
	TransmitLifetime     uint16
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSIec8802LlcType3Setup) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// Invoke executes the reference server action or reports denied access.
func (g *GXDLMSIec8802LlcType3Setup) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// GetAttributeIndexToRead selects attributes using the reference read rules.
func (g *GXDLMSIec8802LlcType3Setup) GetAttributeIndexToRead(all bool) []int {
	var a []int
	if all || g.LogicalName() == "" {
		a = append(a, 1)
	}
	for i := 2; i <= 6; i++ {
		if all || g.CanRead(i) {
			a = append(a, i)
		}
	}
	return a
}

// GetNames returns localized attribute labels with English fallback.
func (g *GXDLMSIec8802LlcType3Setup) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemPlcLegacyMaximumOctetsACnPdu", "CosemPlcLegacyMaximumTransmissions", "CosemPlcLegacyAcknowledgementTime", "CosemPlcLegacyReceiveLifetime", "CosemPlcLegacyTransmitLifetime")
}

// GetMethodNames returns localized method labels with English fallback.
func (g *GXDLMSIec8802LlcType3Setup) GetMethodNames() []string { return []string{} }

// GetAttributeCount returns the number of attributes in class version zero.
func (g *GXDLMSIec8802LlcType3Setup) GetAttributeCount() int { return 6 }

// GetMethodCount returns the number of actions in class version zero.
func (g *GXDLMSIec8802LlcType3Setup) GetMethodCount() int { return 0 }

// GetDataType returns the attribute wire type or ErrInvalidAttributeIndex.
func (g *GXDLMSIec8802LlcType3Setup) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1:
		return enums.DataTypeOctetString, nil
	case 3:
		return enums.DataTypeUint8, nil
	case 2, 4, 5, 6:
		return enums.DataTypeUint16, nil
	default:
		return 0, dlmserrors.ErrInvalidAttributeIndex
	}
}

// GetValue reads a scalar or a complete A-XDR composite value.
func (g *GXDLMSIec8802LlcType3Setup) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	dt, _ := g.GetDataType(int(e.Index))
	e.ByteArray = dt == enums.DataTypeArray || dt == enums.DataTypeStructure

	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		return g.MaximumOctetsACnPdu, nil
	case 3:
		return g.MaximumTransmissions, nil
	case 4:
		return g.AcknowledgementTime, nil
	case 5:
		return g.ReceiveLifetime, nil
	case 6:
		return g.TransmitLifetime, nil
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, nil
	}
}
func (g *GXDLMSIec8802LlcType3Setup) setLegacyValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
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
		g.MaximumOctetsACnPdu, err = plcU16(e.Value)
	case 3:
		g.MaximumTransmissions, err = plcU8(e.Value)
	case 4:
		g.AcknowledgementTime, err = plcU16(e.Value)
	case 5:
		g.ReceiveLifetime, err = plcU16(e.Value)
	case 6:
		g.TransmitLifetime, err = plcU16(e.Value)
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
	}
	return err
}

// Load loads the reference XML fields and returns parsing errors.
func (g *GXDLMSIec8802LlcType3Setup) Load(reader *GXXmlReader) error {
	var err error
	g.MaximumOctetsACnPdu, err = plcLegacyReadU16(reader, "MaximumOctetsACnPdu", 0)
	if err != nil {
		return err
	}
	g.MaximumTransmissions, err = plcLegacyReadU8(reader, "MaximumTransmissions", 0)
	if err != nil {
		return err
	}
	g.AcknowledgementTime, err = plcLegacyReadU16(reader, "AcknowledgementTime", 0)
	if err != nil {
		return err
	}
	g.ReceiveLifetime, err = plcLegacyReadU16(reader, "ReceiveLifetime", 0)
	if err != nil {
		return err
	}
	g.TransmitLifetime, err = plcLegacyReadU16(reader, "TransmitLifetime", 0)
	return err
}

// Save writes the reference XML fields and returns writer errors.
func (g *GXDLMSIec8802LlcType3Setup) Save(writer *GXXmlWriter) error {
	if err := writer.WriteElementString("MaximumOctetsACnPdu", g.MaximumOctetsACnPdu); err != nil {
		return err
	}
	if err := writer.WriteElementString("MaximumTransmissions", g.MaximumTransmissions); err != nil {
		return err
	}
	if err := writer.WriteElementString("AcknowledgementTime", g.AcknowledgementTime); err != nil {
		return err
	}
	if err := writer.WriteElementString("ReceiveLifetime", g.ReceiveLifetime); err != nil {
		return err
	}
	return writer.WriteElementString("TransmitLifetime", g.TransmitLifetime)
}

// PostLoad completes loading this self-contained object.
func (g *GXDLMSIec8802LlcType3Setup) PostLoad(reader *GXXmlReader) error { return nil }

// GetValues returns the current typed attributes in protocol order.
func (g *GXDLMSIec8802LlcType3Setup) GetValues() []any {
	return []any{g.LogicalName(), g.MaximumOctetsACnPdu, g.MaximumTransmissions, g.AcknowledgementTime, g.ReceiveLifetime, g.TransmitLifetime}
}

// NewGXDLMSIec8802LlcType3Setup validates the logical name and creates the reference class defaults.
func NewGXDLMSIec8802LlcType3Setup(ln string, sn int16) (*GXDLMSIec8802LlcType3Setup, error) {
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSIec8802LlcType3Setup{GXDLMSObject: GXDLMSObject{objectType: enums.ObjectTypeIec8802LlcType3Setup, logicalName: ln, ShortName: sn}}, nil
}

// SetValue validates the complete decoded value before replacing an attribute.
// Unsupported indexes set ReadWriteDenied; malformed values set UnmatchedType.
func (g *GXDLMSIec8802LlcType3Setup) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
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
func (g *GXDLMSIec8802LlcType3Setup) GetMaxSupportedVersion() int { return 0 }
