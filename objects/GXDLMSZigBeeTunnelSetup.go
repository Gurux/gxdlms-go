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

// GXDLMSZigBeeTunnelSetup represents the COSEM ZigBeeTunnelSetup interface.
type GXDLMSZigBeeTunnelSetup struct {
	GXDLMSObject
	// MaximumIncomingTransferSize stores the MaximumIncomingTransferSize protocol attribute.
	MaximumIncomingTransferSize uint16
	// MaximumOutgoingTransferSize stores the MaximumOutgoingTransferSize protocol attribute.
	MaximumOutgoingTransferSize uint16
	// ProtocolAddress stores the ProtocolAddress protocol attribute.
	ProtocolAddress []byte
	// CloseTunnelTimeout stores the CloseTunnelTimeout protocol attribute.
	CloseTunnelTimeout uint16
}

// Base returns the embedded object metadata.
func (g *GXDLMSZigBeeTunnelSetup) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// GetAttributeCount returns the number of COSEM attributes.
func (g *GXDLMSZigBeeTunnelSetup) GetAttributeCount() int {
	return 5
}

// GetMaxSupportedVersion returns the highest implemented class version.
func (g *GXDLMSZigBeeTunnelSetup) GetMaxSupportedVersion() int {
	return 0
}

// GetMethodCount returns the methods available in the selected version.
func (g *GXDLMSZigBeeTunnelSetup) GetMethodCount() int {
	return 0
}

// GetMethodNames returns localized method labels.
func (g *GXDLMSZigBeeTunnelSetup) GetMethodNames() []string {
	return nil
}

// GetNames returns localized attribute labels.
func (g *GXDLMSZigBeeTunnelSetup) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemMaximumIncomingTransferSize", "CosemMaximumOutgoingTransferSize", "CosemProtocolAddress", "CosemCloseTunnelTimeout")
}

// GetAttributeIndexToRead returns attributes that remain readable.
func (g *GXDLMSZigBeeTunnelSetup) GetAttributeIndexToRead(all bool) []int {
	var ret []int
	for i := 1; i <= g.GetAttributeCount(); i++ {
		if all || (i == 1 && g.LogicalName() == "") || (i != 1 && g.CanRead(i)) {
			ret = append(ret, i)
		}
	}
	return ret
}

// GetValues returns the current typed attribute values.
func (g *GXDLMSZigBeeTunnelSetup) GetValues() []any {
	return []any{g.LogicalName(), g.MaximumIncomingTransferSize, g.MaximumOutgoingTransferSize, g.ProtocolAddress, g.CloseTunnelTimeout}
}

// GetDataType returns the AXDR type or an invalid-index error.
func (g *GXDLMSZigBeeTunnelSetup) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1:
		return enums.DataTypeOctetString, nil
	case 2:
		return enums.DataTypeUint16, nil
	case 3:
		return enums.DataTypeUint16, nil
	case 4:
		return enums.DataTypeOctetString, nil
	case 5:
		return enums.DataTypeUint16, nil
	}
	return 0, dlmserrors.ErrInvalidAttributeIndex
}

// GetValue returns an attribute in its protocol representation.
func (g *GXDLMSZigBeeTunnelSetup) GetValue(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		return g.MaximumIncomingTransferSize, nil
	case 3:
		return g.MaximumOutgoingTransferSize, nil
	case 4:
		return g.ProtocolAddress, nil
	case 5:
		return g.CloseTunnelTimeout, nil
	}
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, dlmserrors.ErrInvalidAttributeIndex
}

// SetValue updates a validated attribute without unchecked type assertions.
func (g *GXDLMSZigBeeTunnelSetup) SetValue(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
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
		g.MaximumIncomingTransferSize = uint16(v)
	case 3:
		v, err := cosemUint(e.Value, 16)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MaximumOutgoingTransferSize = uint16(v)
	case 4:
		v, ok := e.Value.([]byte)
		if !ok && e.Value != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return enums.ErrorCodeUnmatchedType
		}
		g.ProtocolAddress = append([]byte(nil), v...)
	case 5:
		v, err := cosemUint(e.Value, 16)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.CloseTunnelTimeout = uint16(v)
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return dlmserrors.ErrInvalidAttributeIndex
	}
	return nil
}

// Invoke executes supported server actions and reports protocol errors.
func (g *GXDLMSZigBeeTunnelSetup) Invoke(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// Load loads the reference-compatible XML elements.
func (g *GXDLMSZigBeeTunnelSetup) Load(r *GXXmlReader) error {
	var err error
	g.MaximumIncomingTransferSize, err = r.ReadElementContentAsUInt16("MaximumIncomingTransferSize", 0)
	if err != nil {
		return err
	}
	g.MaximumOutgoingTransferSize, err = r.ReadElementContentAsUInt16("MaximumOutgoingTransferSize", 0)
	if err != nil {
		return err
	}
	var ProtocolAddress string
	ProtocolAddress, err = r.ReadElementContentAsString("ProtocolAddress", "")
	if err != nil {
		return err
	}
	g.ProtocolAddress, err = hex.DecodeString(ProtocolAddress)
	if err != nil {
		return err
	}
	g.CloseTunnelTimeout, err = r.ReadElementContentAsUInt16("CloseTunnelTimeout", 0)
	if err != nil {
		return err
	}
	return nil
}

// Save writes the reference-compatible XML elements.
func (g *GXDLMSZigBeeTunnelSetup) Save(w *GXXmlWriter) error {
	if err := w.WriteElementString("MaximumIncomingTransferSize", g.MaximumIncomingTransferSize); err != nil {
		return err
	}
	if err := w.WriteElementString("MaximumOutgoingTransferSize", g.MaximumOutgoingTransferSize); err != nil {
		return err
	}
	if err := w.WriteElementString("ProtocolAddress", hex.EncodeToString(g.ProtocolAddress)); err != nil {
		return err
	}
	if err := w.WriteElementString("CloseTunnelTimeout", g.CloseTunnelTimeout); err != nil {
		return err
	}
	return nil
}

// PostLoad completes loading; this class has no object references.
func (g *GXDLMSZigBeeTunnelSetup) PostLoad(r *GXXmlReader) error {
	return nil
}

// NewGXDLMSZigBeeTunnelSetup creates an object, validating its logical name. Empty names select the standard default.
func NewGXDLMSZigBeeTunnelSetup(ln string, sn int16) (*GXDLMSZigBeeTunnelSetup, error) {
	if ln == "" {
		ln = "0.0.30.4.0.255"
	}
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	g := &GXDLMSZigBeeTunnelSetup{GXDLMSObject: GXDLMSObject{objectType: enums.ObjectTypeZigBeeTunnelSetup, logicalName: ln, ShortName: sn, Version: 0}}
	g.MaximumIncomingTransferSize = 1500
	g.MaximumOutgoingTransferSize = 1500
	g.ProtocolAddress = make([]byte, 6)
	g.CloseTunnelTimeout = 65535
	return g, nil
}
