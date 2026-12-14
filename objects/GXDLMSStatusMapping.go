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
	"reflect"

	"github.com/Gurux/gxdlms-go/dlmserrors"
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
)

// GXMappingTable maps status bit positions to entries in a reference table.
type GXMappingTable struct {
	// ReferenceTableID selects the reference status table.
	ReferenceTableID uint8
	// ReferenceTableMapping is a starting entry or a typed per-bit mapping array.
	ReferenceTableMapping any
}

// GXDLMSStatusMapping represents class 63 status-word interpretation.
type GXDLMSStatusMapping struct {
	GXDLMSObject
	// StatusWord contains the current raw status value.
	StatusWord any
	// MappingTable identifies the reference table and its entry mapping.
	MappingTable GXMappingTable
}

// NewGXDLMSStatusMapping validates ln and creates an empty status mapping.
func NewGXDLMSStatusMapping(ln string, sn int16) (*GXDLMSStatusMapping, error) {
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSStatusMapping{GXDLMSObject: GXDLMSObject{objectType: enums.ObjectTypeStatusMapping, logicalName: ln, ShortName: sn}}, nil
}

// Base returns the common object metadata.
func (g *GXDLMSStatusMapping) Base() *GXDLMSObject { return &g.GXDLMSObject }

// GetValues returns status and mapping attributes in protocol order.
func (g *GXDLMSStatusMapping) GetValues() []any {
	return []any{g.LogicalName(), g.StatusWord, g.MappingTable}
}

// GetAttributeCount returns the three attributes.
func (g *GXDLMSStatusMapping) GetAttributeCount() int { return 3 }

// GetMethodCount returns zero; this class exposes no methods.
func (g *GXDLMSStatusMapping) GetMethodCount() int { return 0 }

// GetMaxSupportedVersion returns the implemented class version.
func (g *GXDLMSStatusMapping) GetMaxSupportedVersion() int { return 0 }

// GetAttributeIndexToRead selects readable attributes or every attribute.
func (g *GXDLMSStatusMapping) GetAttributeIndexToRead(all bool) []int {
	return cosemReadIndices(g, all)
}

// GetNames returns localized attribute labels.
func (g *GXDLMSStatusMapping) GetNames() []string {
	return cosemNames(g.Base(), "LogicalNameTxt", "CosemStatusWord", "CosemMappingTable")
}

// GetMethodNames returns an empty list because this class has no actions.
func (g *GXDLMSStatusMapping) GetMethodNames() []string { return []string{} }

// GetDataType returns the status type inferred from its value when unspecified.
// An invalid index returns ErrInvalidAttributeIndex.
func (g *GXDLMSStatusMapping) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1:
		return enums.DataTypeOctetString, nil
	case 2:
		dt, err := g.GXDLMSObject.GetDataType(2)
		if err != nil {
			return dt, err
		}
		if dt == enums.DataTypeNone && g.StatusWord != nil {
			dt, err = internal.GetDLMSDataType(reflect.TypeOf(g.StatusWord))
			if dt == enums.DataTypeString {
				dt = enums.DataTypeNone
			}
		}
		return dt, err
	case 3:
		return enums.DataTypeStructure, nil
	}
	return enums.DataTypeNone, dlmserrors.ErrInvalidAttributeIndex
}

// GetUIDataType follows the status mapping's protocol data type.
func (g *GXDLMSStatusMapping) GetUIDataType(index int) enums.DataType {
	dt, _ := g.GetDataType(index)
	return dt
}

// GetValue returns the status word or the complete encoded mapping structure.
func (g *GXDLMSStatusMapping) GetValue(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		return g.StatusWord, nil
	case 3:
		e.ByteArray = true
		return cosemEncode(s, enums.DataTypeStructure, types.GXStructure{g.MappingTable.ReferenceTableID, g.MappingTable.ReferenceTableMapping})
	}
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// SetValue checks the mapping structure before replacing the table.
func (g *GXDLMSStatusMapping) SetValue(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	switch e.Index {
	case 1:
		return cosemSetLogicalName(g.Base(), e)
	case 2:
		g.StatusWord = e.Value
		return nil
	case 3:
		f, err := cosemStructure(e.Value, 2)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		id, err := cosemUint(f[0], 8)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MappingTable = GXMappingTable{ReferenceTableID: uint8(id), ReferenceTableMapping: f[1]}
		return nil
	}
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil
}

// Invoke rejects method calls because the class has no actions.
func (g *GXDLMSStatusMapping) Invoke(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// Load restores reference XML, retaining its historical Refefence spelling.
func (g *GXDLMSStatusMapping) Load(r *GXXmlReader) error {
	status, err := r.ReadElementContentAsObject("StatusWord", nil, g, 2)
	if err != nil {
		return err
	}
	id, err := r.ReadElementContentAsUInt8("TableId", 0)
	if err != nil {
		return err
	}
	mapping, err := r.ReadElementContentAsObject("RefefenceTableMapping", nil, nil, 0)
	if err != nil {
		return err
	}
	g.StatusWord = status
	g.MappingTable = GXMappingTable{ReferenceTableID: id, ReferenceTableMapping: mapping}
	return nil
}

// Save writes status and mapping in the reference XML format.
func (g *GXDLMSStatusMapping) Save(w *GXXmlWriter) error {
	dt, err := g.GetDataType(2)
	if err != nil {
		return err
	}
	if err := w.WriteElementObject("StatusWord", g.StatusWord, dt, g.GetUIDataType(2)); err != nil {
		return err
	}
	if err := w.WriteElementString("TableId", g.MappingTable.ReferenceTableID); err != nil {
		return err
	}
	return w.WriteElementObject("RefefenceTableMapping", g.MappingTable.ReferenceTableMapping, enums.DataTypeNone, enums.DataTypeNone)
}

// PostLoad completes loading; no object references need resolving.
func (g *GXDLMSStatusMapping) PostLoad(r *GXXmlReader) error { return nil }

var _ IGXDLMSBase = (*GXDLMSStatusMapping)(nil)
