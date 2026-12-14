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

// GXDLMSIec8802LlcType1Setup represents ISO/IEC 8802-2 LLC type 1 setup.
type GXDLMSIec8802LlcType1Setup struct {
	GXDLMSObject
	MaximumOctetsUiPdu uint16
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSIec8802LlcType1Setup) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// Invoke executes the reference server action or reports denied access.
func (g *GXDLMSIec8802LlcType1Setup) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// GetAttributeIndexToRead selects attributes using the reference read rules.
func (g *GXDLMSIec8802LlcType1Setup) GetAttributeIndexToRead(all bool) []int {
	var attributes []int
	if all || g.LogicalName() == "" {
		attributes = append(attributes, 1)
	}
	if all || g.CanRead(2) {
		attributes = append(attributes, 2)
	}
	return attributes
}

// GetNames returns localized attribute labels with English fallback.
func (g *GXDLMSIec8802LlcType1Setup) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemPlcLegacyMaximumOctetsUiPdu")
}

// GetMethodNames returns localized method labels with English fallback.
func (g *GXDLMSIec8802LlcType1Setup) GetMethodNames() []string { return []string{} }

// GetAttributeCount returns the number of attributes in class version zero.
func (g *GXDLMSIec8802LlcType1Setup) GetAttributeCount() int { return 2 }

// GetMethodCount returns the number of actions in class version zero.
func (g *GXDLMSIec8802LlcType1Setup) GetMethodCount() int { return 0 }

// GetDataType returns the attribute wire type or ErrInvalidAttributeIndex.
func (g *GXDLMSIec8802LlcType1Setup) GetDataType(index int) (enums.DataType, error) {
	if index == 1 {
		return enums.DataTypeOctetString, nil
	}
	if index == 2 {
		return enums.DataTypeUint16, nil
	}
	return 0, dlmserrors.ErrInvalidAttributeIndex
}

// GetValue reads a scalar or a complete A-XDR composite value.
func (g *GXDLMSIec8802LlcType1Setup) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	dt, _ := g.GetDataType(int(e.Index))
	e.ByteArray = dt == enums.DataTypeArray || dt == enums.DataTypeStructure

	if e.Index == 1 {
		return helpers.LogicalNameToBytes(g.LogicalName())
	}
	if e.Index == 2 {
		return g.MaximumOctetsUiPdu, nil
	}
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}
func (g *GXDLMSIec8802LlcType1Setup) setLegacyValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	if e.Index == 1 {
		ln, err := helpers.ToLogicalName(e.Value)
		if err != nil {
			e.Error = enums.ErrorCodeReadWriteDenied
			return err
		}
		return g.SetLogicalName(ln)
	}
	if e.Index == 2 {
		v, err := plcU16(e.Value)
		if err != nil {
			return err
		}
		g.MaximumOctetsUiPdu = v
		return nil
	}
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil
}

// Load loads the reference XML fields and returns parsing errors.
func (g *GXDLMSIec8802LlcType1Setup) Load(reader *GXXmlReader) error {
	v, err := plcLegacyReadU16(reader, "MaximumOctetsUiPdu", 0)
	if err != nil {
		return err
	}
	g.MaximumOctetsUiPdu = v
	return nil
}

// Save writes the reference XML fields and returns writer errors.
func (g *GXDLMSIec8802LlcType1Setup) Save(writer *GXXmlWriter) error {
	return writer.WriteElementString("MaximumOctetsUiPdu", g.MaximumOctetsUiPdu)
}

// PostLoad completes loading this self-contained object.
func (g *GXDLMSIec8802LlcType1Setup) PostLoad(reader *GXXmlReader) error { return nil }

// GetValues returns the current typed attributes in protocol order.
func (g *GXDLMSIec8802LlcType1Setup) GetValues() []any {
	return []any{g.LogicalName(), g.MaximumOctetsUiPdu}
}

// NewGXDLMSIec8802LlcType1Setup validates the logical name and creates the reference class defaults.
func NewGXDLMSIec8802LlcType1Setup(ln string, sn int16) (*GXDLMSIec8802LlcType1Setup, error) {
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSIec8802LlcType1Setup{GXDLMSObject: GXDLMSObject{objectType: enums.ObjectTypeIec8802LlcType1Setup, logicalName: ln, ShortName: sn}, MaximumOctetsUiPdu: 128}, nil
}

// SetValue validates the complete decoded value before replacing an attribute.
// Unsupported indexes set ReadWriteDenied; malformed values set UnmatchedType.
func (g *GXDLMSIec8802LlcType1Setup) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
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
func (g *GXDLMSIec8802LlcType1Setup) GetMaxSupportedVersion() int { return 0 }
