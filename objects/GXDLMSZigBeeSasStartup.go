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

// GXDLMSZigBeeSasStartup represents the COSEM ZigBeeSasStartup interface.
type GXDLMSZigBeeSasStartup struct {
	GXDLMSObject
	// ShortAddress stores the ShortAddress protocol attribute.
	ShortAddress uint16
	// ExtendedPanId stores the ExtendedPanId protocol attribute.
	ExtendedPanId []byte
	// PanId stores the PanId protocol attribute.
	PanId uint16
	// ChannelMask stores the ChannelMask protocol attribute.
	ChannelMask uint32
	// ProtocolVersion stores the ProtocolVersion protocol attribute.
	ProtocolVersion uint8
	// StackProfile stores the StackProfile protocol attribute.
	StackProfile uint8
	// StartUpControl stores the StartUpControl protocol attribute.
	StartUpControl uint8
	// TrustCenterAddress stores the TrustCenterAddress protocol attribute.
	TrustCenterAddress []byte
	// LinkKey stores the LinkKey protocol attribute.
	LinkKey []byte
	// NetworkKey stores the NetworkKey protocol attribute.
	NetworkKey []byte
	// UseInsecureJoin stores the UseInsecureJoin protocol attribute.
	UseInsecureJoin bool
}

// Base returns the embedded object metadata.
func (g *GXDLMSZigBeeSasStartup) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// GetAttributeCount returns the number of COSEM attributes.
func (g *GXDLMSZigBeeSasStartup) GetAttributeCount() int {
	return 12
}

// GetMaxSupportedVersion returns the highest implemented class version.
func (g *GXDLMSZigBeeSasStartup) GetMaxSupportedVersion() int {
	return 0
}

// GetMethodCount returns the methods available in the selected version.
func (g *GXDLMSZigBeeSasStartup) GetMethodCount() int {
	return 0
}

// GetMethodNames returns localized method labels.
func (g *GXDLMSZigBeeSasStartup) GetMethodNames() []string {
	return nil
}

// GetNames returns localized attribute labels.
func (g *GXDLMSZigBeeSasStartup) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemShortAddress", "CosemExtendedPanId", "CosemPanId", "CosemChannelMask", "CosemProtocolVersion", "CosemStackProfile", "CosemStartUpControl", "CosemTrustCenterAddress", "CosemLinkKey", "CosemNetworkKey", "CosemUseInsecureJoin")
}

// GetAttributeIndexToRead returns attributes that remain readable.
func (g *GXDLMSZigBeeSasStartup) GetAttributeIndexToRead(all bool) []int {
	var ret []int
	for i := 1; i <= g.GetAttributeCount(); i++ {
		if all || (i == 1 && g.LogicalName() == "") || (i != 1 && g.CanRead(i)) {
			ret = append(ret, i)
		}
	}
	return ret
}

// GetValues returns the current typed attribute values.
func (g *GXDLMSZigBeeSasStartup) GetValues() []any {
	return []any{g.LogicalName(), g.ShortAddress, g.ExtendedPanId, g.PanId, g.ChannelMask, g.ProtocolVersion, g.StackProfile, g.StartUpControl, g.TrustCenterAddress, g.LinkKey, g.NetworkKey, g.UseInsecureJoin}
}

// GetDataType returns the AXDR type or an invalid-index error.
func (g *GXDLMSZigBeeSasStartup) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1:
		return enums.DataTypeOctetString, nil
	case 2:
		return enums.DataTypeUint16, nil
	case 3:
		return enums.DataTypeOctetString, nil
	case 4:
		return enums.DataTypeUint16, nil
	case 5:
		return enums.DataTypeUint32, nil
	case 6:
		return enums.DataTypeUint8, nil
	case 7:
		return enums.DataTypeEnum, nil
	case 8:
		return enums.DataTypeUint8, nil
	case 9:
		return enums.DataTypeOctetString, nil
	case 10:
		return enums.DataTypeOctetString, nil
	case 11:
		return enums.DataTypeOctetString, nil
	case 12:
		return enums.DataTypeBoolean, nil
	}
	return 0, dlmserrors.ErrInvalidAttributeIndex
}

// GetValue returns an attribute in its protocol representation.
func (g *GXDLMSZigBeeSasStartup) GetValue(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		return g.ShortAddress, nil
	case 3:
		return g.ExtendedPanId, nil
	case 4:
		return g.PanId, nil
	case 5:
		return g.ChannelMask, nil
	case 6:
		return g.ProtocolVersion, nil
	case 7:
		return g.StackProfile, nil
	case 8:
		return g.StartUpControl, nil
	case 9:
		return g.TrustCenterAddress, nil
	case 10:
		return g.LinkKey, nil
	case 11:
		return g.NetworkKey, nil
	case 12:
		return g.UseInsecureJoin, nil
	}
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, dlmserrors.ErrInvalidAttributeIndex
}

// SetValue updates a validated attribute without unchecked type assertions.
func (g *GXDLMSZigBeeSasStartup) SetValue(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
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
		g.ShortAddress = uint16(v)
	case 3:
		v, ok := e.Value.([]byte)
		if !ok && e.Value != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return enums.ErrorCodeUnmatchedType
		}
		g.ExtendedPanId = append([]byte(nil), v...)
	case 4:
		v, err := cosemUint(e.Value, 16)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.PanId = uint16(v)
	case 5:
		v, err := cosemUint(e.Value, 32)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.ChannelMask = uint32(v)
	case 6:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.ProtocolVersion = uint8(v)
	case 7:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.StackProfile = uint8(v)
	case 8:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.StartUpControl = uint8(v)
	case 9:
		v, ok := e.Value.([]byte)
		if !ok && e.Value != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return enums.ErrorCodeUnmatchedType
		}
		g.TrustCenterAddress = append([]byte(nil), v...)
	case 10:
		v, ok := e.Value.([]byte)
		if !ok && e.Value != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return enums.ErrorCodeUnmatchedType
		}
		g.LinkKey = append([]byte(nil), v...)
	case 11:
		v, ok := e.Value.([]byte)
		if !ok && e.Value != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return enums.ErrorCodeUnmatchedType
		}
		g.NetworkKey = append([]byte(nil), v...)
	case 12:
		v, ok := e.Value.(bool)
		if !ok {
			e.Error = enums.ErrorCodeUnmatchedType
			return enums.ErrorCodeUnmatchedType
		}
		g.UseInsecureJoin = v
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return dlmserrors.ErrInvalidAttributeIndex
	}
	return nil
}

// Invoke executes supported server actions and reports protocol errors.
func (g *GXDLMSZigBeeSasStartup) Invoke(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// Load loads the reference-compatible XML elements.
func (g *GXDLMSZigBeeSasStartup) Load(r *GXXmlReader) error {
	var err error
	g.ShortAddress, err = r.ReadElementContentAsUInt16("ShortAddress", 0)
	if err != nil {
		return err
	}
	var ExtendedPanId string
	ExtendedPanId, err = r.ReadElementContentAsString("ExtendedPanId", "")
	if err != nil {
		return err
	}
	g.ExtendedPanId, err = hex.DecodeString(ExtendedPanId)
	if err != nil {
		return err
	}
	g.PanId, err = r.ReadElementContentAsUInt16("PanId", 0)
	if err != nil {
		return err
	}
	g.ChannelMask, err = r.ReadElementContentAsUInt32("ChannelMask", 0)
	if err != nil {
		return err
	}
	g.ProtocolVersion, err = r.ReadElementContentAsUInt8("ProtocolVersion", 0)
	if err != nil {
		return err
	}
	g.StackProfile, err = r.ReadElementContentAsUInt8("StackProfile", 0)
	if err != nil {
		return err
	}
	g.StartUpControl, err = r.ReadElementContentAsUInt8("StartUpControl", 0)
	if err != nil {
		return err
	}
	var TrustCenterAddress string
	TrustCenterAddress, err = r.ReadElementContentAsString("TrustCenterAddress", "")
	if err != nil {
		return err
	}
	g.TrustCenterAddress, err = hex.DecodeString(TrustCenterAddress)
	if err != nil {
		return err
	}
	var LinkKey string
	LinkKey, err = r.ReadElementContentAsString("LinkKey", "")
	if err != nil {
		return err
	}
	g.LinkKey, err = hex.DecodeString(LinkKey)
	if err != nil {
		return err
	}
	var NetworkKey string
	NetworkKey, err = r.ReadElementContentAsString("NetworkKey", "")
	if err != nil {
		return err
	}
	g.NetworkKey, err = hex.DecodeString(NetworkKey)
	if err != nil {
		return err
	}
	g.UseInsecureJoin, err = r.ReadElementContentAsBool("UseInsecureJoin", false)
	if err != nil {
		return err
	}
	return nil
}

// Save writes the reference-compatible XML elements.
func (g *GXDLMSZigBeeSasStartup) Save(w *GXXmlWriter) error {
	if err := w.WriteElementString("ShortAddress", g.ShortAddress); err != nil {
		return err
	}
	if err := w.WriteElementString("ExtendedPanId", hex.EncodeToString(g.ExtendedPanId)); err != nil {
		return err
	}
	if err := w.WriteElementString("PanId", g.PanId); err != nil {
		return err
	}
	if err := w.WriteElementString("ChannelMask", g.ChannelMask); err != nil {
		return err
	}
	if err := w.WriteElementString("ProtocolVersion", g.ProtocolVersion); err != nil {
		return err
	}
	if err := w.WriteElementString("StackProfile", g.StackProfile); err != nil {
		return err
	}
	if err := w.WriteElementString("StartUpControl", g.StartUpControl); err != nil {
		return err
	}
	if err := w.WriteElementString("TrustCenterAddress", hex.EncodeToString(g.TrustCenterAddress)); err != nil {
		return err
	}
	if err := w.WriteElementString("LinkKey", hex.EncodeToString(g.LinkKey)); err != nil {
		return err
	}
	if err := w.WriteElementString("NetworkKey", hex.EncodeToString(g.NetworkKey)); err != nil {
		return err
	}
	if err := w.WriteElementString("UseInsecureJoin", g.UseInsecureJoin); err != nil {
		return err
	}
	return nil
}

// PostLoad completes loading; this class has no object references.
func (g *GXDLMSZigBeeSasStartup) PostLoad(r *GXXmlReader) error {
	return nil
}

// NewGXDLMSZigBeeSasStartup creates an object, validating its logical name. Empty names select the standard default.
func NewGXDLMSZigBeeSasStartup(ln string, sn int16) (*GXDLMSZigBeeSasStartup, error) {
	if ln == "" {
		ln = "0.0.30.0.0.255"
	}
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	g := &GXDLMSZigBeeSasStartup{GXDLMSObject: GXDLMSObject{objectType: enums.ObjectTypeZigBeeSasStartup, logicalName: ln, ShortName: sn, Version: 0}}
	g.ShortAddress = 65535
	g.ExtendedPanId = make([]byte, 8)
	g.PanId = 65535
	g.ChannelMask = 0
	g.ProtocolVersion = 2
	g.StackProfile = 2
	g.StartUpControl = 2
	g.TrustCenterAddress = make([]byte, 8)
	g.LinkKey = make([]byte, 16)
	g.NetworkKey = make([]byte, 16)
	g.UseInsecureJoin = false
	return g, nil
}
