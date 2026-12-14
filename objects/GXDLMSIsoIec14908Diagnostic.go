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

// GXDLMSIsoIec14908Diagnostic represents the COSEM IsoIec14908Diagnostic interface.
type GXDLMSIsoIec14908Diagnostic struct {
	GXDLMSObject
	// PlcSignalQualityStatus stores the PlcSignalQualityStatus protocol attribute.
	PlcSignalQualityStatus enums.IsoIec14908SignalQuality
	// ComModuleState stores the ComModuleState protocol attribute.
	ComModuleState enums.IsoIec14908ModuleState
	// ReceivedMessageStatus stores the ReceivedMessageStatus protocol attribute.
	ReceivedMessageStatus uint8
	// NoReceiveBuffer stores the NoReceiveBuffer protocol attribute.
	NoReceiveBuffer uint16
	// TransmitNoData stores the TransmitNoData protocol attribute.
	TransmitNoData uint16
	// BacklogOverflows stores the BacklogOverflows protocol attribute.
	BacklogOverflows uint16
	// LateAck stores the LateAck protocol attribute.
	LateAck uint16
	// FrequencyInvalid stores the FrequencyInvalid protocol attribute.
	FrequencyInvalid uint16
	// ResetDefaults contains the configured reset value for each counter.
	ResetDefaults [5]uint32
}

// Base returns the embedded object metadata.
func (g *GXDLMSIsoIec14908Diagnostic) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// GetAttributeCount returns the number of COSEM attributes.
func (g *GXDLMSIsoIec14908Diagnostic) GetAttributeCount() int {
	return 9
}

// GetMaxSupportedVersion returns the highest implemented class version.
func (g *GXDLMSIsoIec14908Diagnostic) GetMaxSupportedVersion() int {
	return 1
}

// GetMethodCount returns the methods available in the selected version.
func (g *GXDLMSIsoIec14908Diagnostic) GetMethodCount() int {
	if g.Version == 0 {
		return 0
	}
	return 1
}

// GetMethodNames returns localized method labels.
func (g *GXDLMSIsoIec14908Diagnostic) GetMethodNames() []string {
	if g.GetMethodCount() == 0 {
		return nil
	}
	return cosemNames(&g.GXDLMSObject, "ResetLabel")
}

// GetNames returns localized attribute labels.
func (g *GXDLMSIsoIec14908Diagnostic) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemPlcPlcSignalQualityStatus", "CosemPlcComModuleState", "CosemPlcReceivedMessageStatus", "CosemPlcNoReceiveBuffer", "CosemPlcTransmitNoData", "CosemPlcBacklogOverflows", "CosemPlcLateAck", "CosemPlcFrequencyInvalid")
}

// GetAttributeIndexToRead returns attributes that remain readable.
func (g *GXDLMSIsoIec14908Diagnostic) GetAttributeIndexToRead(all bool) []int {
	var ret []int
	for i := 1; i <= g.GetAttributeCount(); i++ {
		if all || (i == 1 && g.LogicalName() == "") || (i != 1 && g.CanRead(i)) {
			ret = append(ret, i)
		}
	}
	return ret
}

// GetValues returns the current typed attribute values.
func (g *GXDLMSIsoIec14908Diagnostic) GetValues() []any {
	return []any{g.LogicalName(), g.PlcSignalQualityStatus, g.ComModuleState, g.ReceivedMessageStatus, g.NoReceiveBuffer, g.TransmitNoData, g.BacklogOverflows, g.LateAck, g.FrequencyInvalid}
}

// GetDataType returns the AXDR type or an invalid-index error.
func (g *GXDLMSIsoIec14908Diagnostic) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1:
		return enums.DataTypeOctetString, nil
	case 2:
		return enums.DataTypeEnum, nil
	case 3:
		return enums.DataTypeEnum, nil
	case 4:
		return enums.DataTypeUint8, nil
	case 5:
		return enums.DataTypeUint16, nil
	case 6:
		return enums.DataTypeUint16, nil
	case 7:
		return enums.DataTypeUint16, nil
	case 8:
		return enums.DataTypeUint16, nil
	case 9:
		return enums.DataTypeUint16, nil
	}
	return 0, dlmserrors.ErrInvalidAttributeIndex
}

// GetValue returns an attribute in its protocol representation.
func (g *GXDLMSIsoIec14908Diagnostic) GetValue(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		return uint8(g.PlcSignalQualityStatus), nil
	case 3:
		return uint8(g.ComModuleState), nil
	case 4:
		return g.ReceivedMessageStatus, nil
	case 5:
		return g.NoReceiveBuffer, nil
	case 6:
		return g.TransmitNoData, nil
	case 7:
		return g.BacklogOverflows, nil
	case 8:
		return g.LateAck, nil
	case 9:
		return g.FrequencyInvalid, nil
	}
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, dlmserrors.ErrInvalidAttributeIndex
}

// SetValue updates a validated attribute without unchecked type assertions.
func (g *GXDLMSIsoIec14908Diagnostic) SetValue(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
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
		g.PlcSignalQualityStatus = enums.IsoIec14908SignalQuality(v)
	case 3:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.ComModuleState = enums.IsoIec14908ModuleState(v)
	case 4:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.ReceivedMessageStatus = uint8(v)
	case 5:
		v, err := cosemUint(e.Value, 16)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.NoReceiveBuffer = uint16(v)
	case 6:
		v, err := cosemUint(e.Value, 16)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.TransmitNoData = uint16(v)
	case 7:
		v, err := cosemUint(e.Value, 16)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.BacklogOverflows = uint16(v)
	case 8:
		v, err := cosemUint(e.Value, 16)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.LateAck = uint16(v)
	case 9:
		v, err := cosemUint(e.Value, 16)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.FrequencyInvalid = uint16(v)
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return dlmserrors.ErrInvalidAttributeIndex
	}
	return nil
}

// Invoke executes supported server actions and reports protocol errors.
func (g *GXDLMSIsoIec14908Diagnostic) Invoke(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	if e.Index != 1 || g.GetMethodCount() == 0 {
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, nil
	}
	v, err := cosemInt(e.Parameters, 32)
	if err != nil || v != 0 {
		e.Error = enums.ErrorCodeUnmatchedType
		return nil, nil
	}
	if g.ResetDefaults[0] > 65535 {
		e.Error = enums.ErrorCodeUnmatchedType
		return nil, nil
	}
	if g.ResetDefaults[1] > 65535 {
		e.Error = enums.ErrorCodeUnmatchedType
		return nil, nil
	}
	if g.ResetDefaults[2] > 65535 {
		e.Error = enums.ErrorCodeUnmatchedType
		return nil, nil
	}
	if g.ResetDefaults[3] > 65535 {
		e.Error = enums.ErrorCodeUnmatchedType
		return nil, nil
	}
	if g.ResetDefaults[4] > 65535 {
		e.Error = enums.ErrorCodeUnmatchedType
		return nil, nil
	}
	g.NoReceiveBuffer = uint16(g.ResetDefaults[0])
	g.TransmitNoData = uint16(g.ResetDefaults[1])
	g.BacklogOverflows = uint16(g.ResetDefaults[2])
	g.LateAck = uint16(g.ResetDefaults[3])
	g.FrequencyInvalid = uint16(g.ResetDefaults[4])
	return nil, nil
}

// Reset encodes the counter reset action.
func (g *GXDLMSIsoIec14908Diagnostic) Reset(client IGXDLMSClient) ([][]byte, error) {
	return client.Method(g, 1, int8(0), enums.DataTypeInt8)
}

// Load loads the reference-compatible XML elements.
func (g *GXDLMSIsoIec14908Diagnostic) Load(r *GXXmlReader) error {
	var err error
	var PlcSignalQualityStatus uint8
	PlcSignalQualityStatus, err = r.ReadElementContentAsUInt8("PlcSignalQualityStatus", 0)
	g.PlcSignalQualityStatus = enums.IsoIec14908SignalQuality(PlcSignalQualityStatus)
	if err != nil {
		return err
	}
	var ComModuleState uint8
	ComModuleState, err = r.ReadElementContentAsUInt8("ComModuleState", 0)
	g.ComModuleState = enums.IsoIec14908ModuleState(ComModuleState)
	if err != nil {
		return err
	}
	g.ReceivedMessageStatus, err = r.ReadElementContentAsUInt8("ReceivedMessageStatus", 0)
	if err != nil {
		return err
	}
	g.NoReceiveBuffer, err = r.ReadElementContentAsUInt16("NoReceiveBuffer", 0)
	if err != nil {
		return err
	}
	g.TransmitNoData, err = r.ReadElementContentAsUInt16("TransmitNoData", 0)
	if err != nil {
		return err
	}
	g.BacklogOverflows, err = r.ReadElementContentAsUInt16("BacklogOverflows", 0)
	if err != nil {
		return err
	}
	g.LateAck, err = r.ReadElementContentAsUInt16("LateAck", 0)
	if err != nil {
		return err
	}
	g.FrequencyInvalid, err = r.ReadElementContentAsUInt16("FrequencyInvalid", 0)
	if err != nil {
		return err
	}
	g.ResetDefaults[0], err = r.ReadElementContentAsUInt32("DefaultNoReceiveBuffer", 0)
	if err != nil {
		return err
	}
	g.ResetDefaults[1], err = r.ReadElementContentAsUInt32("DefaultTransmitNoData", 0)
	if err != nil {
		return err
	}
	g.ResetDefaults[2], err = r.ReadElementContentAsUInt32("DefaultBacklogOverflows", 0)
	if err != nil {
		return err
	}
	g.ResetDefaults[3], err = r.ReadElementContentAsUInt32("DefaultLateAck", 0)
	if err != nil {
		return err
	}
	g.ResetDefaults[4], err = r.ReadElementContentAsUInt32("DefaultFrequencyInvalid", 0)
	if err != nil {
		return err
	}
	return nil
}

// Save writes the reference-compatible XML elements.
func (g *GXDLMSIsoIec14908Diagnostic) Save(w *GXXmlWriter) error {
	if err := w.WriteElementString("PlcSignalQualityStatus", g.PlcSignalQualityStatus); err != nil {
		return err
	}
	if err := w.WriteElementString("ComModuleState", g.ComModuleState); err != nil {
		return err
	}
	if err := w.WriteElementString("ReceivedMessageStatus", g.ReceivedMessageStatus); err != nil {
		return err
	}
	if err := w.WriteElementString("NoReceiveBuffer", g.NoReceiveBuffer); err != nil {
		return err
	}
	if err := w.WriteElementString("TransmitNoData", g.TransmitNoData); err != nil {
		return err
	}
	if err := w.WriteElementString("BacklogOverflows", g.BacklogOverflows); err != nil {
		return err
	}
	if err := w.WriteElementString("LateAck", g.LateAck); err != nil {
		return err
	}
	if err := w.WriteElementString("FrequencyInvalid", g.FrequencyInvalid); err != nil {
		return err
	}
	if err := w.WriteElementString("DefaultNoReceiveBuffer", g.ResetDefaults[0]); err != nil {
		return err
	}
	if err := w.WriteElementString("DefaultTransmitNoData", g.ResetDefaults[1]); err != nil {
		return err
	}
	if err := w.WriteElementString("DefaultBacklogOverflows", g.ResetDefaults[2]); err != nil {
		return err
	}
	if err := w.WriteElementString("DefaultLateAck", g.ResetDefaults[3]); err != nil {
		return err
	}
	if err := w.WriteElementString("DefaultFrequencyInvalid", g.ResetDefaults[4]); err != nil {
		return err
	}
	return nil
}

// PostLoad completes loading; this class has no object references.
func (g *GXDLMSIsoIec14908Diagnostic) PostLoad(r *GXXmlReader) error {
	return nil
}

// NewGXDLMSIsoIec14908Diagnostic creates an object, validating its logical name. Empty names select the standard default.
func NewGXDLMSIsoIec14908Diagnostic(ln string, sn int16) (*GXDLMSIsoIec14908Diagnostic, error) {
	if ln == "" {
		ln = "0.0.32.3.0.255"
	}
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	g := &GXDLMSIsoIec14908Diagnostic{GXDLMSObject: GXDLMSObject{objectType: enums.ObjectTypeIsoIec14908Diagnostic, logicalName: ln, ShortName: sn, Version: 1}}
	return g, nil
}
