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

// GXDLMSZigBeeSasApsFragmentation represents the COSEM ZigBeeSasApsFragmentation interface.
type GXDLMSZigBeeSasApsFragmentation struct {
	GXDLMSObject
	// ApsInterframeDelay stores the ApsInterframeDelay protocol attribute.
	ApsInterframeDelay uint16
	// ApsMaxWindowSize stores the ApsMaxWindowSize protocol attribute.
	ApsMaxWindowSize uint16
}

// Base returns the embedded object metadata.
func (g *GXDLMSZigBeeSasApsFragmentation) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// GetAttributeCount returns the number of COSEM attributes.
func (g *GXDLMSZigBeeSasApsFragmentation) GetAttributeCount() int {
	return 3
}

// GetMaxSupportedVersion returns the highest implemented class version.
func (g *GXDLMSZigBeeSasApsFragmentation) GetMaxSupportedVersion() int {
	return 0
}

// GetMethodCount returns the methods available in the selected version.
func (g *GXDLMSZigBeeSasApsFragmentation) GetMethodCount() int {
	return 0
}

// GetMethodNames returns localized method labels.
func (g *GXDLMSZigBeeSasApsFragmentation) GetMethodNames() []string {
	return nil
}

// GetNames returns localized attribute labels.
func (g *GXDLMSZigBeeSasApsFragmentation) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemApsInterframeDelay", "CosemApsMaxWindowSize")
}

// GetAttributeIndexToRead returns attributes that remain readable.
func (g *GXDLMSZigBeeSasApsFragmentation) GetAttributeIndexToRead(all bool) []int {
	var ret []int
	for i := 1; i <= g.GetAttributeCount(); i++ {
		if all || (i == 1 && g.LogicalName() == "") || (i != 1 && g.CanRead(i)) {
			ret = append(ret, i)
		}
	}
	return ret
}

// GetValues returns the current typed attribute values.
func (g *GXDLMSZigBeeSasApsFragmentation) GetValues() []any {
	return []any{g.LogicalName(), g.ApsInterframeDelay, g.ApsMaxWindowSize}
}

// GetDataType returns the AXDR type or an invalid-index error.
func (g *GXDLMSZigBeeSasApsFragmentation) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1:
		return enums.DataTypeOctetString, nil
	case 2:
		return enums.DataTypeUint16, nil
	case 3:
		return enums.DataTypeUint16, nil
	}
	return 0, dlmserrors.ErrInvalidAttributeIndex
}

// GetValue returns an attribute in its protocol representation.
func (g *GXDLMSZigBeeSasApsFragmentation) GetValue(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		return g.ApsInterframeDelay, nil
	case 3:
		return g.ApsMaxWindowSize, nil
	}
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, dlmserrors.ErrInvalidAttributeIndex
}

// SetValue updates a validated attribute without unchecked type assertions.
func (g *GXDLMSZigBeeSasApsFragmentation) SetValue(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	switch e.Index {
	case 1:
		ln, err := helpers.ToLogicalName(e.Value)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		return g.SetLogicalName(ln)
	case 2:
		v, err := cosemUint(e.Value, 16)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.ApsInterframeDelay = uint16(v)
	case 3:
		v, err := cosemUint(e.Value, 16)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.ApsMaxWindowSize = uint16(v)
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return dlmserrors.ErrInvalidAttributeIndex
	}
	return nil
}

// Invoke executes supported server actions and reports protocol errors.
func (g *GXDLMSZigBeeSasApsFragmentation) Invoke(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// Load loads the reference-compatible XML elements.
func (g *GXDLMSZigBeeSasApsFragmentation) Load(r *GXXmlReader) error {
	var err error
	g.ApsInterframeDelay, err = r.ReadElementContentAsUInt16("ApsInterframeDelay", 0)
	if err != nil {
		return err
	}
	g.ApsMaxWindowSize, err = r.ReadElementContentAsUInt16("ApsMaxWindowSize", 0)
	if err != nil {
		return err
	}
	return nil
}

// Save writes the reference-compatible XML elements.
func (g *GXDLMSZigBeeSasApsFragmentation) Save(w *GXXmlWriter) error {
	if err := w.WriteElementString("ApsInterframeDelay", g.ApsInterframeDelay); err != nil {
		return err
	}
	if err := w.WriteElementString("ApsMaxWindowSize", g.ApsMaxWindowSize); err != nil {
		return err
	}
	return nil
}

// PostLoad completes loading; this class has no object references.
func (g *GXDLMSZigBeeSasApsFragmentation) PostLoad(r *GXXmlReader) error {
	return nil
}

// NewGXDLMSZigBeeSasApsFragmentation creates an object, validating its logical name. Empty names select the standard default.
func NewGXDLMSZigBeeSasApsFragmentation(ln string, sn int16) (*GXDLMSZigBeeSasApsFragmentation, error) {
	if ln == "" {
		ln = "0.0.30.2.0.255"
	}
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	g := &GXDLMSZigBeeSasApsFragmentation{GXDLMSObject: GXDLMSObject{objectType: enums.ObjectTypeZigBeeSasApsFragmentation, logicalName: ln, ShortName: sn, Version: 0}}
	g.ApsInterframeDelay = 50
	g.ApsMaxWindowSize = 1
	return g, nil
}
