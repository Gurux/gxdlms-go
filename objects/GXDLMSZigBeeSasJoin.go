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

// GXDLMSZigBeeSasJoin represents the COSEM ZigBeeSasJoin interface.
type GXDLMSZigBeeSasJoin struct {
	GXDLMSObject
	// ScanAttempts stores the ScanAttempts protocol attribute.
	ScanAttempts uint8
	// TimeBetweenScans stores the TimeBetweenScans protocol attribute.
	TimeBetweenScans uint16
	// RejoinInterval stores the RejoinInterval protocol attribute.
	RejoinInterval uint16
	// RejoinRetryInterval stores the RejoinRetryInterval protocol attribute.
	RejoinRetryInterval uint16
}

// Base returns the embedded object metadata.
func (g *GXDLMSZigBeeSasJoin) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// GetAttributeCount returns the number of COSEM attributes.
func (g *GXDLMSZigBeeSasJoin) GetAttributeCount() int {
	return 5
}

// GetMaxSupportedVersion returns the highest implemented class version.
func (g *GXDLMSZigBeeSasJoin) GetMaxSupportedVersion() int {
	return 0
}

// GetMethodCount returns the methods available in the selected version.
func (g *GXDLMSZigBeeSasJoin) GetMethodCount() int {
	return 0
}

// GetMethodNames returns localized method labels.
func (g *GXDLMSZigBeeSasJoin) GetMethodNames() []string {
	return nil
}

// GetNames returns localized attribute labels.
func (g *GXDLMSZigBeeSasJoin) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemScanAttempts", "CosemTimeBetweenScans", "CosemRejoinInterval", "CosemRejoinRetryInterval")
}

// GetAttributeIndexToRead returns attributes that remain readable.
func (g *GXDLMSZigBeeSasJoin) GetAttributeIndexToRead(all bool) []int {
	var ret []int
	for i := 1; i <= g.GetAttributeCount(); i++ {
		if all || (i == 1 && g.LogicalName() == "") || (i != 1 && g.CanRead(i)) {
			ret = append(ret, i)
		}
	}
	return ret
}

// GetValues returns the current typed attribute values.
func (g *GXDLMSZigBeeSasJoin) GetValues() []any {
	return []any{g.LogicalName(), g.ScanAttempts, g.TimeBetweenScans, g.RejoinInterval, g.RejoinRetryInterval}
}

// GetDataType returns the AXDR type or an invalid-index error.
func (g *GXDLMSZigBeeSasJoin) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1:
		return enums.DataTypeOctetString, nil
	case 2:
		return enums.DataTypeUint8, nil
	case 3:
		return enums.DataTypeUint16, nil
	case 4:
		return enums.DataTypeUint16, nil
	case 5:
		return enums.DataTypeUint16, nil
	}
	return 0, dlmserrors.ErrInvalidAttributeIndex
}

// GetValue returns an attribute in its protocol representation.
func (g *GXDLMSZigBeeSasJoin) GetValue(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		return g.ScanAttempts, nil
	case 3:
		return g.TimeBetweenScans, nil
	case 4:
		return g.RejoinInterval, nil
	case 5:
		return g.RejoinRetryInterval, nil
	}
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, dlmserrors.ErrInvalidAttributeIndex
}

// SetValue updates a validated attribute without unchecked type assertions.
func (g *GXDLMSZigBeeSasJoin) SetValue(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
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
		g.ScanAttempts = uint8(v)
	case 3:
		v, err := cosemUint(e.Value, 16)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.TimeBetweenScans = uint16(v)
	case 4:
		v, err := cosemUint(e.Value, 16)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.RejoinInterval = uint16(v)
	case 5:
		v, err := cosemUint(e.Value, 16)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.RejoinRetryInterval = uint16(v)
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return dlmserrors.ErrInvalidAttributeIndex
	}
	return nil
}

// Invoke executes supported server actions and reports protocol errors.
func (g *GXDLMSZigBeeSasJoin) Invoke(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// Load loads the reference-compatible XML elements.
func (g *GXDLMSZigBeeSasJoin) Load(r *GXXmlReader) error {
	var err error
	g.ScanAttempts, err = r.ReadElementContentAsUInt8("ScanAttempts", 0)
	if err != nil {
		return err
	}
	g.TimeBetweenScans, err = r.ReadElementContentAsUInt16("TimeBetweenScans", 0)
	if err != nil {
		return err
	}
	g.RejoinInterval, err = r.ReadElementContentAsUInt16("RejoinInterval", 0)
	if err != nil {
		return err
	}
	g.RejoinRetryInterval, err = r.ReadElementContentAsUInt16("RejoinRetryInterval", 0)
	if err != nil {
		return err
	}
	return nil
}

// Save writes the reference-compatible XML elements.
func (g *GXDLMSZigBeeSasJoin) Save(w *GXXmlWriter) error {
	if err := w.WriteElementString("ScanAttempts", g.ScanAttempts); err != nil {
		return err
	}
	if err := w.WriteElementString("TimeBetweenScans", g.TimeBetweenScans); err != nil {
		return err
	}
	if err := w.WriteElementString("RejoinInterval", g.RejoinInterval); err != nil {
		return err
	}
	if err := w.WriteElementString("RejoinRetryInterval", g.RejoinRetryInterval); err != nil {
		return err
	}
	return nil
}

// PostLoad completes loading; this class has no object references.
func (g *GXDLMSZigBeeSasJoin) PostLoad(r *GXXmlReader) error {
	return nil
}

// NewGXDLMSZigBeeSasJoin creates an object, validating its logical name. Empty names select the standard default.
func NewGXDLMSZigBeeSasJoin(ln string, sn int16) (*GXDLMSZigBeeSasJoin, error) {
	if ln == "" {
		ln = "0.0.30.1.0.255"
	}
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	g := &GXDLMSZigBeeSasJoin{GXDLMSObject: GXDLMSObject{objectType: enums.ObjectTypeZigBeeSasJoin, logicalName: ln, ShortName: sn, Version: 0}}
	g.ScanAttempts = 3
	g.TimeBetweenScans = 1
	g.RejoinInterval = 60
	g.RejoinRetryInterval = 900
	return g, nil
}
