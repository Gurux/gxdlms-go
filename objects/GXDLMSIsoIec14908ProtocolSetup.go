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

// GXDLMSIsoIec14908ProtocolSetup represents the COSEM IsoIec14908ProtocolSetup interface.
type GXDLMSIsoIec14908ProtocolSetup struct {
	GXDLMSObject
	// InactivityTimeout stores the InactivityTimeout protocol attribute.
	InactivityTimeout uint16
}

// Base returns the embedded object metadata.
func (g *GXDLMSIsoIec14908ProtocolSetup) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// GetAttributeCount returns the number of COSEM attributes.
func (g *GXDLMSIsoIec14908ProtocolSetup) GetAttributeCount() int {
	return 2
}

// GetMaxSupportedVersion returns the highest implemented class version.
func (g *GXDLMSIsoIec14908ProtocolSetup) GetMaxSupportedVersion() int {
	return 0
}

// GetMethodCount returns the methods available in the selected version.
func (g *GXDLMSIsoIec14908ProtocolSetup) GetMethodCount() int {
	return 0
}

// GetMethodNames returns localized method labels.
func (g *GXDLMSIsoIec14908ProtocolSetup) GetMethodNames() []string {
	return nil
}

// GetNames returns localized attribute labels.
func (g *GXDLMSIsoIec14908ProtocolSetup) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemPlcInactivityTimeout")
}

// GetAttributeIndexToRead returns attributes that remain readable.
func (g *GXDLMSIsoIec14908ProtocolSetup) GetAttributeIndexToRead(all bool) []int {
	var ret []int
	for i := 1; i <= g.GetAttributeCount(); i++ {
		if all || (i == 1 && g.LogicalName() == "") || (i != 1 && g.CanRead(i)) {
			ret = append(ret, i)
		}
	}
	return ret
}

// GetValues returns the current typed attribute values.
func (g *GXDLMSIsoIec14908ProtocolSetup) GetValues() []any {
	return []any{g.LogicalName(), g.InactivityTimeout}
}

// GetDataType returns the AXDR type or an invalid-index error.
func (g *GXDLMSIsoIec14908ProtocolSetup) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1:
		return enums.DataTypeOctetString, nil
	case 2:
		return enums.DataTypeUint16, nil
	}
	return 0, dlmserrors.ErrInvalidAttributeIndex
}

// GetValue returns an attribute in its protocol representation.
func (g *GXDLMSIsoIec14908ProtocolSetup) GetValue(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		return g.InactivityTimeout, nil
	}
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, dlmserrors.ErrInvalidAttributeIndex
}

// SetValue updates a validated attribute without unchecked type assertions.
func (g *GXDLMSIsoIec14908ProtocolSetup) SetValue(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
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
		g.InactivityTimeout = uint16(v)
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return dlmserrors.ErrInvalidAttributeIndex
	}
	return nil
}

// Invoke executes supported server actions and reports protocol errors.
func (g *GXDLMSIsoIec14908ProtocolSetup) Invoke(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// Load loads the reference-compatible XML elements.
func (g *GXDLMSIsoIec14908ProtocolSetup) Load(r *GXXmlReader) error {
	var err error
	g.InactivityTimeout, err = r.ReadElementContentAsUInt16("InactivityTimeout", 0)
	if err != nil {
		return err
	}
	return nil
}

// Save writes the reference-compatible XML elements.
func (g *GXDLMSIsoIec14908ProtocolSetup) Save(w *GXXmlWriter) error {
	if err := w.WriteElementString("InactivityTimeout", g.InactivityTimeout); err != nil {
		return err
	}
	return nil
}

// PostLoad completes loading; this class has no object references.
func (g *GXDLMSIsoIec14908ProtocolSetup) PostLoad(r *GXXmlReader) error {
	return nil
}

// NewGXDLMSIsoIec14908ProtocolSetup creates an object, validating its logical name. Empty names select the standard default.
func NewGXDLMSIsoIec14908ProtocolSetup(ln string, sn int16) (*GXDLMSIsoIec14908ProtocolSetup, error) {
	if ln == "" {
		ln = "0.0.32.1.0.255"
	}
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	g := &GXDLMSIsoIec14908ProtocolSetup{GXDLMSObject: GXDLMSObject{objectType: enums.ObjectTypeIsoIec14908ProtocolSetup, logicalName: ln, ShortName: sn, Version: 0}}
	return g, nil
}
