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
	"fmt"

	"github.com/Gurux/gxdlms-go/dlmserrors"
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/settings"
)

// GXDLMSHsplcMacSetup represents the COSEM HsplcMacSetup interface class.
type GXDLMSHsplcMacSetup struct {
	GXDLMSObject
	// GroupId specifies primary HS-PLC group identifier, represented using the COSEM unsigned 64-bit wire type.
	GroupId uint64
	// SecondaryGroupId specifies secondary HS-PLC group identifier, represented using the COSEM unsigned 64-bit wire type.
	SecondaryGroupId uint64
	// StationId specifies identifier of this HS-PLC station.
	StationId uint64
	// ParentStationId specifies identifier of the directly neighbouring parent station towards the access point.
	ParentStationId uint64
	// RepeaterStatus specifies whether the station currently operates as a repeater.
	RepeaterStatus bool
	// EncryptionMode specifies encryption algorithm selected by the HS-PLC MAC layer.
	EncryptionMode enums.HsplcEncryptionMode
	// InitialEncryptionKey specifies encryption key used during the initial PLC registration period.
	InitialEncryptionKey []byte
	// RtsCts specifies whether Request To Send and Clear To Send collision avoidance is enabled.
	RtsCts bool
}

// Base returns the common COSEM object state.
func (g *GXDLMSHsplcMacSetup) Base() *GXDLMSObject { return &g.GXDLMSObject }

// GetMaxSupportedVersion returns the highest implemented class version.
func (g *GXDLMSHsplcMacSetup) GetMaxSupportedVersion() int { return 0 }

// GetAttributeCount returns the attribute count for the selected version.
func (g *GXDLMSHsplcMacSetup) GetAttributeCount() int { return 9 }

// GetMethodCount returns the number of supported actions.
func (g *GXDLMSHsplcMacSetup) GetMethodCount() int { return 0 }

// GetAttributeIndexToRead selects readable attributes, optionally including all attributes.
func (g *GXDLMSHsplcMacSetup) GetAttributeIndexToRead(all bool) []int {
	var ret []int
	for i := 1; i <= g.GetAttributeCount(); i++ {
		if all || (i == 1 && g.LogicalName() == "") || (i > 1 && g.CanRead(i)) {
			ret = append(ret, i)
		}
	}
	return ret
}

// GetNames returns localized attribute names.
func (g *GXDLMSHsplcMacSetup) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemPlcGroupId", "CosemPlcSecondaryGroupId", "CosemPlcStationId", "CosemPlcParentStationId", "CosemPlcRepeaterStatus", "CosemPlcEncryptionMode", "CosemPlcInitialEncryptionKey", "CosemPlcRtsCts")[:g.GetAttributeCount()]
}

// GetMethodNames returns localized action names.
func (g *GXDLMSHsplcMacSetup) GetMethodNames() []string { return []string{} }

// GetValues returns the current typed attribute values.
func (g *GXDLMSHsplcMacSetup) GetValues() []any {
	return []any{g.LogicalName(), g.GroupId, g.SecondaryGroupId, g.StationId, g.ParentStationId, g.RepeaterStatus, g.EncryptionMode, g.InitialEncryptionKey, g.RtsCts}[:g.GetAttributeCount()]
}

// GetDataType returns the A-XDR type or ErrInvalidAttributeIndex.
func (g *GXDLMSHsplcMacSetup) GetDataType(index int) (enums.DataType, error) {
	if index < 1 || index > g.GetAttributeCount() {
		return 0, dlmserrors.ErrInvalidAttributeIndex
	}
	switch index {
	case 1:
		return enums.DataTypeOctetString, nil
	case 2:
		return enums.DataTypeUint64, nil
	case 3:
		return enums.DataTypeUint64, nil
	case 4:
		return enums.DataTypeUint64, nil
	case 5:
		return enums.DataTypeUint64, nil
	case 6:
		return enums.DataTypeBoolean, nil
	case 7:
		return enums.DataTypeEnum, nil
	case 8:
		return enums.DataTypeOctetString, nil
	case 9:
		return enums.DataTypeBoolean, nil
	}
	return 0, dlmserrors.ErrInvalidAttributeIndex
}

// GetValue reads an attribute, encoding composite values with their A-XDR tags.
func (g *GXDLMSHsplcMacSetup) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	if e.Index < 1 || int(e.Index) > g.GetAttributeCount() {
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, dlmserrors.ErrInvalidAttributeIndex
	}
	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		return g.GroupId, nil
	case 3:
		return g.SecondaryGroupId, nil
	case 4:
		return g.StationId, nil
	case 5:
		return g.ParentStationId, nil
	case 6:
		return g.RepeaterStatus, nil
	case 7:
		return g.EncryptionMode, nil
	case 8:
		return g.InitialEncryptionKey, nil
	case 9:
		return g.RtsCts, nil
	}
	return nil, dlmserrors.ErrInvalidAttributeIndex
}

// SetValue updates a typed attribute after validating its complete value.
func (g *GXDLMSHsplcMacSetup) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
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
		g.GroupId = uint64(v)
		return nil
	case 3:
		v, err := cosemUint(e.Value, 64)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.SecondaryGroupId = uint64(v)
		return nil
	case 4:
		v, err := cosemUint(e.Value, 64)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.StationId = uint64(v)
		return nil
	case 5:
		v, err := cosemUint(e.Value, 64)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.ParentStationId = uint64(v)
		return nil
	case 6:
		v, err := plcBool(e.Value)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.RepeaterStatus = v
		return nil
	case 7:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.EncryptionMode = enums.HsplcEncryptionMode(v)
		return nil
	case 8:
		v, ok := e.Value.([]byte)
		if !ok && e.Value != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return fmt.Errorf("invalid PLC octet string")
		}
		g.InitialEncryptionKey = append([]byte(nil), v...)
		return nil
	case 9:
		v, err := plcBool(e.Value)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.RtsCts = v
		return nil
	}
	return dlmserrors.ErrInvalidAttributeIndex
}

// Load loads the reference-compatible XML fields.
func (g *GXDLMSHsplcMacSetup) Load(reader *GXXmlReader) error {
	{
		v, err := reader.ReadElementContentAsULong("GroupId", 0)
		if err != nil {
			return err
		}
		if v > ^uint64(0) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.GroupId = uint64(v)
	}
	{
		v, err := reader.ReadElementContentAsULong("SecondaryGroupId", 0)
		if err != nil {
			return err
		}
		if v > ^uint64(0) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.SecondaryGroupId = uint64(v)
	}
	{
		v, err := reader.ReadElementContentAsULong("StationId", 0)
		if err != nil {
			return err
		}
		if v > ^uint64(0) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.StationId = uint64(v)
	}
	{
		v, err := reader.ReadElementContentAsULong("ParentStationId", 0)
		if err != nil {
			return err
		}
		if v > ^uint64(0) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.ParentStationId = uint64(v)
	}
	{
		v, err := plcReadBool(reader, "RepeaterStatus", false)
		if err != nil {
			return err
		}
		g.RepeaterStatus = v
	}
	{
		v, err := reader.ReadElementContentAsULong("EncryptionMode", 0)
		if err != nil {
			return err
		}
		if v > uint64(1<<8-1) {
			return fmt.Errorf("invalid PLC XML numeric range")
		}
		g.EncryptionMode = enums.HsplcEncryptionMode(v)
	}
	{
		v, err := reader.ReadElementContentAsString("InitialEncryptionKey", "")
		if err != nil {
			return err
		}
		b, err := plcHex(v)
		if err != nil {
			return err
		}
		g.InitialEncryptionKey = b
	}
	{
		v, err := plcReadBool(reader, "RtsCts", false)
		if err != nil {
			return err
		}
		g.RtsCts = v
	}
	return nil
}

// Save saves the reference-compatible XML fields.
func (g *GXDLMSHsplcMacSetup) Save(writer *GXXmlWriter) error {
	{
		if err := writer.WriteElementString("GroupId", g.GroupId); err != nil {
			return err
		}
	}
	{
		if err := writer.WriteElementString("SecondaryGroupId", g.SecondaryGroupId); err != nil {
			return err
		}
	}
	{
		if err := writer.WriteElementString("StationId", g.StationId); err != nil {
			return err
		}
	}
	{
		if err := writer.WriteElementString("ParentStationId", g.ParentStationId); err != nil {
			return err
		}
	}
	{
		if err := writer.WriteElementStringBool("RepeaterStatus", g.RepeaterStatus); err != nil {
			return err
		}
	}
	{
		if err := writer.WriteElementString("EncryptionMode", g.EncryptionMode); err != nil {
			return err
		}
	}
	{
		if err := writer.WriteElementString("InitialEncryptionKey", hex.EncodeToString(g.InitialEncryptionKey)); err != nil {
			return err
		}
	}
	{
		if err := writer.WriteElementStringBool("RtsCts", g.RtsCts); err != nil {
			return err
		}
	}
	return nil
}

// PostLoad finishes loading this self-contained object.
func (g *GXDLMSHsplcMacSetup) PostLoad(reader *GXXmlReader) error { return nil }

// Invoke executes a supported action or reports the COSEM access error.
func (g *GXDLMSHsplcMacSetup) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// NewGXDLMSHsplcMacSetup creates the reference defaults; an empty logical name selects 0.0.33.0.0.255.
// A malformed logical name returns a validation error.
func NewGXDLMSHsplcMacSetup(ln string, sn int16) (*GXDLMSHsplcMacSetup, error) {
	if ln == "" {
		ln = "0.0.33.0.0.255"
	}
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSHsplcMacSetup{GXDLMSObject: GXDLMSObject{objectType: enums.ObjectTypeHsplcMacSetup, logicalName: ln, ShortName: sn, Version: 0}, InitialEncryptionKey: make([]byte, 16)}, nil
}
