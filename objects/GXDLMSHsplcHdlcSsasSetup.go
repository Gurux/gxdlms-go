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

// GXDLMSHsplcHdlcSsasSetup represents the COSEM HsplcHdlcSsasSetup interface class.
type GXDLMSHsplcHdlcSsasSetup struct {
	GXDLMSObject
	// MasterStationId specifies identifier of the destination master station at the HDLC SSAS.
	MasterStationId uint64
}

// Base returns the common COSEM object state.
func (g *GXDLMSHsplcHdlcSsasSetup) Base() *GXDLMSObject { return &g.GXDLMSObject }

// GetMaxSupportedVersion returns the highest implemented class version.
func (g *GXDLMSHsplcHdlcSsasSetup) GetMaxSupportedVersion() int { return 0 }

// GetAttributeCount returns the attribute count for the selected version.
func (g *GXDLMSHsplcHdlcSsasSetup) GetAttributeCount() int { return 2 }

// GetMethodCount returns the number of supported actions.
func (g *GXDLMSHsplcHdlcSsasSetup) GetMethodCount() int { return 0 }

// GetAttributeIndexToRead selects readable attributes, optionally including all attributes.
func (g *GXDLMSHsplcHdlcSsasSetup) GetAttributeIndexToRead(all bool) []int {
	var ret []int
	for i := 1; i <= g.GetAttributeCount(); i++ {
		if all || (i == 1 && g.LogicalName() == "") || (i > 1 && g.CanRead(i)) {
			ret = append(ret, i)
		}
	}
	return ret
}

// GetNames returns localized attribute names.
func (g *GXDLMSHsplcHdlcSsasSetup) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemPlcMasterStationId")[:g.GetAttributeCount()]
}

// GetMethodNames returns localized action names.
func (g *GXDLMSHsplcHdlcSsasSetup) GetMethodNames() []string { return []string{} }

// GetValues returns the current typed attribute values.
func (g *GXDLMSHsplcHdlcSsasSetup) GetValues() []any {
	return []any{g.LogicalName(), g.MasterStationId}[:g.GetAttributeCount()]
}

// GetDataType returns the A-XDR type or ErrInvalidAttributeIndex.
func (g *GXDLMSHsplcHdlcSsasSetup) GetDataType(index int) (enums.DataType, error) {
	if index < 1 || index > g.GetAttributeCount() {
		return 0, dlmserrors.ErrInvalidAttributeIndex
	}
	switch index {
	case 1:
		return enums.DataTypeOctetString, nil
	case 2:
		return enums.DataTypeUint64, nil
	}
	return 0, dlmserrors.ErrInvalidAttributeIndex
}

// GetValue reads an attribute, encoding composite values with their A-XDR tags.
func (g *GXDLMSHsplcHdlcSsasSetup) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	if e.Index < 1 || int(e.Index) > g.GetAttributeCount() {
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, dlmserrors.ErrInvalidAttributeIndex
	}
	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		return g.MasterStationId, nil
	}
	return nil, dlmserrors.ErrInvalidAttributeIndex
}

// SetValue updates a typed attribute after validating its complete value.
func (g *GXDLMSHsplcHdlcSsasSetup) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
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
		v, err := cosemUint(e.Value, 64)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MasterStationId = uint64(v)
		return nil
	}
	return dlmserrors.ErrInvalidAttributeIndex
}

// Load loads the reference-compatible XML fields.
func (g *GXDLMSHsplcHdlcSsasSetup) Load(reader *GXXmlReader) error {
	{
		v, err := reader.ReadElementContentAsULong("MasterStationId", 0)
		if err != nil {
			return err
		}
		if v > ^uint64(0) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.MasterStationId = uint64(v)
	}
	return nil
}

// Save saves the reference-compatible XML fields.
func (g *GXDLMSHsplcHdlcSsasSetup) Save(writer *GXXmlWriter) error {
	{
		if err := writer.WriteElementString("MasterStationId", g.MasterStationId); err != nil {
			return err
		}
	}
	return nil
}

// PostLoad finishes loading this self-contained object.
func (g *GXDLMSHsplcHdlcSsasSetup) PostLoad(reader *GXXmlReader) error { return nil }

// Invoke executes a supported action or reports the COSEM access error.
func (g *GXDLMSHsplcHdlcSsasSetup) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// NewGXDLMSHsplcHdlcSsasSetup creates the reference defaults; an empty logical name selects 0.0.33.3.0.255.
// A malformed logical name returns a validation error.
func NewGXDLMSHsplcHdlcSsasSetup(ln string, sn int16) (*GXDLMSHsplcHdlcSsasSetup, error) {
	if ln == "" {
		ln = "0.0.33.3.0.255"
	}
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSHsplcHdlcSsasSetup{GXDLMSObject: GXDLMSObject{objectType: enums.ObjectTypeHsplcHdlcSsasSetup, logicalName: ln, ShortName: sn, Version: 0}}, nil
}
