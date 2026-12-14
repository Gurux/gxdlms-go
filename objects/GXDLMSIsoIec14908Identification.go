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
	"encoding/hex"

	"github.com/Gurux/gxdlms-go/dlmserrors"
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/settings"
)

// GXDLMSIsoIec14908Identification represents the COSEM IsoIec14908Identification interface.
type GXDLMSIsoIec14908Identification struct {
	GXDLMSObject
	// NodeId stores the NodeId protocol attribute.
	NodeId uint8
	// SubnetId stores the SubnetId protocol attribute.
	SubnetId uint8
	// DomainId stores the DomainId protocol attribute.
	DomainId []byte
	// ProgramId stores the ProgramId protocol attribute.
	ProgramId []byte
	// UniqueNodeId stores the UniqueNodeId protocol attribute.
	UniqueNodeId []byte
}

// Base returns the embedded object metadata.
func (g *GXDLMSIsoIec14908Identification) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// GetAttributeCount returns the number of COSEM attributes.
func (g *GXDLMSIsoIec14908Identification) GetAttributeCount() int {
	return 6
}

// GetMaxSupportedVersion returns the highest implemented class version.
func (g *GXDLMSIsoIec14908Identification) GetMaxSupportedVersion() int {
	return 0
}

// GetMethodCount returns the methods available in the selected version.
func (g *GXDLMSIsoIec14908Identification) GetMethodCount() int {
	return 0
}

// GetMethodNames returns localized method labels.
func (g *GXDLMSIsoIec14908Identification) GetMethodNames() []string {
	return nil
}

// GetNames returns localized attribute labels.
func (g *GXDLMSIsoIec14908Identification) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemPlcNodeId", "CosemPlcSubnetId", "CosemPlcDomainId", "CosemPlcProgramId", "CosemPlcUniqueNodeId")
}

// GetAttributeIndexToRead returns attributes that remain readable.
func (g *GXDLMSIsoIec14908Identification) GetAttributeIndexToRead(all bool) []int {
	var ret []int
	for i := 1; i <= g.GetAttributeCount(); i++ {
		if all || (i == 1 && g.LogicalName() == "") || (i != 1 && g.CanRead(i)) {
			ret = append(ret, i)
		}
	}
	return ret
}

// GetValues returns the current typed attribute values.
func (g *GXDLMSIsoIec14908Identification) GetValues() []any {
	return []any{g.LogicalName(), g.NodeId, g.SubnetId, g.DomainId, g.ProgramId, g.UniqueNodeId}
}

// GetDataType returns the AXDR type or an invalid-index error.
func (g *GXDLMSIsoIec14908Identification) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1:
		return enums.DataTypeOctetString, nil
	case 2:
		return enums.DataTypeUint8, nil
	case 3:
		return enums.DataTypeUint8, nil
	case 4:
		return enums.DataTypeOctetString, nil
	case 5:
		return enums.DataTypeOctetString, nil
	case 6:
		return enums.DataTypeOctetString, nil
	}
	return 0, dlmserrors.ErrInvalidAttributeIndex
}

// GetValue returns an attribute in its protocol representation.
func (g *GXDLMSIsoIec14908Identification) GetValue(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		return g.NodeId, nil
	case 3:
		return g.SubnetId, nil
	case 4:
		return g.DomainId, nil
	case 5:
		return g.ProgramId, nil
	case 6:
		return g.UniqueNodeId, nil
	}
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, dlmserrors.ErrInvalidAttributeIndex
}

// SetValue updates a validated attribute without unchecked type assertions.
func (g *GXDLMSIsoIec14908Identification) SetValue(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	switch e.Index {
	case 1:
		ln, err := helpers.ToLogicalName(e.Value)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		return g.SetLogicalName(ln)
	case 2:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.NodeId = uint8(v)
	case 3:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.SubnetId = uint8(v)
	case 4:
		v, ok := e.Value.([]byte)
		if !ok && e.Value != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return enums.ErrorCodeUnmatchedType
		}
		g.DomainId = append([]byte(nil), v...)
	case 5:
		v, ok := e.Value.([]byte)
		if !ok && e.Value != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return enums.ErrorCodeUnmatchedType
		}
		g.ProgramId = append([]byte(nil), v...)
	case 6:
		v, ok := e.Value.([]byte)
		if !ok && e.Value != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return enums.ErrorCodeUnmatchedType
		}
		g.UniqueNodeId = append([]byte(nil), v...)
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return dlmserrors.ErrInvalidAttributeIndex
	}
	return nil
}

// Invoke executes supported server actions and reports protocol errors.
func (g *GXDLMSIsoIec14908Identification) Invoke(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// Load loads the reference-compatible XML elements.
func (g *GXDLMSIsoIec14908Identification) Load(r *GXXmlReader) error {
	var err error
	g.NodeId, err = r.ReadElementContentAsUInt8("NodeId", 0)
	if err != nil {
		return err
	}
	g.SubnetId, err = r.ReadElementContentAsUInt8("SubnetId", 0)
	if err != nil {
		return err
	}
	var DomainId string
	DomainId, err = r.ReadElementContentAsString("DomainId", "")
	if err != nil {
		return err
	}
	g.DomainId, err = hex.DecodeString(DomainId)
	if err != nil {
		return err
	}
	var ProgramId string
	ProgramId, err = r.ReadElementContentAsString("ProgramId", "")
	if err != nil {
		return err
	}
	g.ProgramId, err = hex.DecodeString(ProgramId)
	if err != nil {
		return err
	}
	var UniqueNodeId string
	UniqueNodeId, err = r.ReadElementContentAsString("UniqueNodeId", "")
	if err != nil {
		return err
	}
	g.UniqueNodeId, err = hex.DecodeString(UniqueNodeId)
	if err != nil {
		return err
	}
	return nil
}

// Save writes the reference-compatible XML elements.
func (g *GXDLMSIsoIec14908Identification) Save(w *GXXmlWriter) error {
	if err := w.WriteElementString("NodeId", g.NodeId); err != nil {
		return err
	}
	if err := w.WriteElementString("SubnetId", g.SubnetId); err != nil {
		return err
	}
	if err := w.WriteElementString("DomainId", hex.EncodeToString(g.DomainId)); err != nil {
		return err
	}
	if err := w.WriteElementString("ProgramId", hex.EncodeToString(g.ProgramId)); err != nil {
		return err
	}
	if err := w.WriteElementString("UniqueNodeId", hex.EncodeToString(g.UniqueNodeId)); err != nil {
		return err
	}
	return nil
}

// PostLoad completes loading; this class has no object references.
func (g *GXDLMSIsoIec14908Identification) PostLoad(r *GXXmlReader) error {
	return nil
}

// NewGXDLMSIsoIec14908Identification creates an object, validating its logical name. Empty names select the standard default.
func NewGXDLMSIsoIec14908Identification(ln string, sn int16) (*GXDLMSIsoIec14908Identification, error) {
	if ln == "" {
		ln = "0.0.32.0.0.255"
	}
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	g := &GXDLMSIsoIec14908Identification{GXDLMSObject: GXDLMSObject{objectType: enums.ObjectTypeIsoIec14908Identification, logicalName: ln, ShortName: sn, Version: 0}}
	return g, nil
}
