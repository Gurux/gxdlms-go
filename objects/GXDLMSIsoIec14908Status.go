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

// GXDLMSIsoIec14908Status represents the COSEM IsoIec14908Status interface.
type GXDLMSIsoIec14908Status struct {
	GXDLMSObject
	// TransmissionErrors stores the TransmissionErrors protocol attribute.
	TransmissionErrors uint16
	// TransmitTxFailure stores the TransmitTxFailure protocol attribute.
	TransmitTxFailure uint16
	// TransmitTxRetries stores the TransmitTxRetries protocol attribute.
	TransmitTxRetries uint16
	// ReceiveTxFull stores the ReceiveTxFull protocol attribute.
	ReceiveTxFull uint16
	// LostMessages stores the LostMessages protocol attribute.
	LostMessages uint16
	// MissedMessages stores the MissedMessages protocol attribute.
	MissedMessages uint16
	// Layer2Received stores the Layer2Received protocol attribute.
	Layer2Received uint16
	// Layer3Received stores the Layer3Received protocol attribute.
	Layer3Received uint16
	// MessagesReceived stores the MessagesReceived protocol attribute.
	MessagesReceived uint32
	// MessagesValidated stores the MessagesValidated protocol attribute.
	MessagesValidated uint32
	// ResetDefaults contains the configured reset value for each counter.
	ResetDefaults [10]uint32
}

// Base returns the embedded object metadata.
func (g *GXDLMSIsoIec14908Status) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// GetAttributeCount returns the number of COSEM attributes.
func (g *GXDLMSIsoIec14908Status) GetAttributeCount() int {
	return 11
}

// GetMaxSupportedVersion returns the highest implemented class version.
func (g *GXDLMSIsoIec14908Status) GetMaxSupportedVersion() int {
	return 1
}

// GetMethodCount returns the methods available in the selected version.
func (g *GXDLMSIsoIec14908Status) GetMethodCount() int {
	if g.Version == 0 {
		return 0
	}
	return 1
}

// GetMethodNames returns localized method labels.
func (g *GXDLMSIsoIec14908Status) GetMethodNames() []string {
	if g.GetMethodCount() == 0 {
		return nil
	}
	return cosemNames(&g.GXDLMSObject, "ResetLabel")
}

// GetNames returns localized attribute labels.
func (g *GXDLMSIsoIec14908Status) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemPlcTransmissionErrors", "CosemPlcTransmitTxFailure", "CosemPlcTransmitTxRetries", "CosemPlcReceiveTxFull", "CosemPlcLostMessages", "CosemPlcMissedMessages", "CosemPlcLayer2Received", "CosemPlcLayer3Received", "CosemPlcMessagesReceived", "CosemPlcMessagesValidated")
}

// GetAttributeIndexToRead returns attributes that remain readable.
func (g *GXDLMSIsoIec14908Status) GetAttributeIndexToRead(all bool) []int {
	var ret []int
	for i := 1; i <= g.GetAttributeCount(); i++ {
		if all || (i == 1 && g.LogicalName() == "") || (i != 1 && g.CanRead(i)) {
			ret = append(ret, i)
		}
	}
	return ret
}

// GetValues returns the current typed attribute values.
func (g *GXDLMSIsoIec14908Status) GetValues() []any {
	return []any{g.LogicalName(), g.TransmissionErrors, g.TransmitTxFailure, g.TransmitTxRetries, g.ReceiveTxFull, g.LostMessages, g.MissedMessages, g.Layer2Received, g.Layer3Received, g.MessagesReceived, g.MessagesValidated}
}

// GetDataType returns the AXDR type or an invalid-index error.
func (g *GXDLMSIsoIec14908Status) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1:
		return enums.DataTypeOctetString, nil
	case 2:
		return enums.DataTypeUint16, nil
	case 3:
		return enums.DataTypeUint16, nil
	case 4:
		return enums.DataTypeUint16, nil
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
	case 10:
		return enums.DataTypeUint32, nil
	case 11:
		return enums.DataTypeUint32, nil
	}
	return 0, dlmserrors.ErrInvalidAttributeIndex
}

// GetValue returns an attribute in its protocol representation.
func (g *GXDLMSIsoIec14908Status) GetValue(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		return g.TransmissionErrors, nil
	case 3:
		return g.TransmitTxFailure, nil
	case 4:
		return g.TransmitTxRetries, nil
	case 5:
		return g.ReceiveTxFull, nil
	case 6:
		return g.LostMessages, nil
	case 7:
		return g.MissedMessages, nil
	case 8:
		return g.Layer2Received, nil
	case 9:
		return g.Layer3Received, nil
	case 10:
		return g.MessagesReceived, nil
	case 11:
		return g.MessagesValidated, nil
	}
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, dlmserrors.ErrInvalidAttributeIndex
}

// SetValue updates a validated attribute without unchecked type assertions.
func (g *GXDLMSIsoIec14908Status) SetValue(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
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
		g.TransmissionErrors = uint16(v)
	case 3:
		v, err := cosemUint(e.Value, 16)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.TransmitTxFailure = uint16(v)
	case 4:
		v, err := cosemUint(e.Value, 16)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.TransmitTxRetries = uint16(v)
	case 5:
		v, err := cosemUint(e.Value, 16)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.ReceiveTxFull = uint16(v)
	case 6:
		v, err := cosemUint(e.Value, 16)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.LostMessages = uint16(v)
	case 7:
		v, err := cosemUint(e.Value, 16)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MissedMessages = uint16(v)
	case 8:
		v, err := cosemUint(e.Value, 16)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.Layer2Received = uint16(v)
	case 9:
		v, err := cosemUint(e.Value, 16)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.Layer3Received = uint16(v)
	case 10:
		v, err := cosemUint(e.Value, 32)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MessagesReceived = uint32(v)
	case 11:
		v, err := cosemUint(e.Value, 32)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.MessagesValidated = uint32(v)
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return dlmserrors.ErrInvalidAttributeIndex
	}
	return nil
}

// Invoke executes supported server actions and reports protocol errors.
func (g *GXDLMSIsoIec14908Status) Invoke(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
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
	if g.ResetDefaults[5] > 65535 {
		e.Error = enums.ErrorCodeUnmatchedType
		return nil, nil
	}
	if g.ResetDefaults[6] > 65535 {
		e.Error = enums.ErrorCodeUnmatchedType
		return nil, nil
	}
	if g.ResetDefaults[7] > 65535 {
		e.Error = enums.ErrorCodeUnmatchedType
		return nil, nil
	}
	g.TransmissionErrors = uint16(g.ResetDefaults[0])
	g.TransmitTxFailure = uint16(g.ResetDefaults[1])
	g.TransmitTxRetries = uint16(g.ResetDefaults[2])
	g.ReceiveTxFull = uint16(g.ResetDefaults[3])
	g.LostMessages = uint16(g.ResetDefaults[4])
	g.MissedMessages = uint16(g.ResetDefaults[5])
	g.Layer2Received = uint16(g.ResetDefaults[6])
	g.Layer3Received = uint16(g.ResetDefaults[7])
	g.MessagesReceived = uint32(g.ResetDefaults[8])
	g.MessagesValidated = uint32(g.ResetDefaults[9])
	return nil, nil
}

// Reset encodes the counter reset action.
func (g *GXDLMSIsoIec14908Status) Reset(client IGXDLMSClient) ([][]byte, error) {
	return client.Method(g, 1, int8(0), enums.DataTypeInt8)
}

// Load loads the reference-compatible XML elements.
func (g *GXDLMSIsoIec14908Status) Load(r *GXXmlReader) error {
	var err error
	g.TransmissionErrors, err = r.ReadElementContentAsUInt16("TransmissionErrors", 0)
	if err != nil {
		return err
	}
	g.TransmitTxFailure, err = r.ReadElementContentAsUInt16("TransmitTxFailure", 0)
	if err != nil {
		return err
	}
	g.TransmitTxRetries, err = r.ReadElementContentAsUInt16("TransmitTxRetries", 0)
	if err != nil {
		return err
	}
	g.ReceiveTxFull, err = r.ReadElementContentAsUInt16("ReceiveTxFull", 0)
	if err != nil {
		return err
	}
	g.LostMessages, err = r.ReadElementContentAsUInt16("LostMessages", 0)
	if err != nil {
		return err
	}
	g.MissedMessages, err = r.ReadElementContentAsUInt16("MissedMessages", 0)
	if err != nil {
		return err
	}
	g.Layer2Received, err = r.ReadElementContentAsUInt16("Layer2Received", 0)
	if err != nil {
		return err
	}
	g.Layer3Received, err = r.ReadElementContentAsUInt16("Layer3Received", 0)
	if err != nil {
		return err
	}
	g.MessagesReceived, err = r.ReadElementContentAsUInt32("MessagesReceived", 0)
	if err != nil {
		return err
	}
	g.MessagesValidated, err = r.ReadElementContentAsUInt32("MessagesValidated", 0)
	if err != nil {
		return err
	}
	g.ResetDefaults[0], err = r.ReadElementContentAsUInt32("DefaultTransmissionErrors", 0)
	if err != nil {
		return err
	}
	g.ResetDefaults[1], err = r.ReadElementContentAsUInt32("DefaultTransmitTxFailure", 0)
	if err != nil {
		return err
	}
	g.ResetDefaults[2], err = r.ReadElementContentAsUInt32("DefaultTransmitTxRetries", 0)
	if err != nil {
		return err
	}
	g.ResetDefaults[3], err = r.ReadElementContentAsUInt32("DefaultReceiveTxFull", 0)
	if err != nil {
		return err
	}
	g.ResetDefaults[4], err = r.ReadElementContentAsUInt32("DefaultLostMessages", 0)
	if err != nil {
		return err
	}
	g.ResetDefaults[5], err = r.ReadElementContentAsUInt32("DefaultMissedMessages", 0)
	if err != nil {
		return err
	}
	g.ResetDefaults[6], err = r.ReadElementContentAsUInt32("DefaultLayer2Received", 0)
	if err != nil {
		return err
	}
	g.ResetDefaults[7], err = r.ReadElementContentAsUInt32("DefaultLayer3Received", 0)
	if err != nil {
		return err
	}
	g.ResetDefaults[8], err = r.ReadElementContentAsUInt32("DefaultMessagesReceived", 0)
	if err != nil {
		return err
	}
	g.ResetDefaults[9], err = r.ReadElementContentAsUInt32("DefaultMessagesValidated", 0)
	if err != nil {
		return err
	}
	return nil
}

// Save writes the reference-compatible XML elements.
func (g *GXDLMSIsoIec14908Status) Save(w *GXXmlWriter) error {
	if err := w.WriteElementString("TransmissionErrors", g.TransmissionErrors); err != nil {
		return err
	}
	if err := w.WriteElementString("TransmitTxFailure", g.TransmitTxFailure); err != nil {
		return err
	}
	if err := w.WriteElementString("TransmitTxRetries", g.TransmitTxRetries); err != nil {
		return err
	}
	if err := w.WriteElementString("ReceiveTxFull", g.ReceiveTxFull); err != nil {
		return err
	}
	if err := w.WriteElementString("LostMessages", g.LostMessages); err != nil {
		return err
	}
	if err := w.WriteElementString("MissedMessages", g.MissedMessages); err != nil {
		return err
	}
	if err := w.WriteElementString("Layer2Received", g.Layer2Received); err != nil {
		return err
	}
	if err := w.WriteElementString("Layer3Received", g.Layer3Received); err != nil {
		return err
	}
	if err := w.WriteElementString("MessagesReceived", g.MessagesReceived); err != nil {
		return err
	}
	if err := w.WriteElementString("MessagesValidated", g.MessagesValidated); err != nil {
		return err
	}
	if err := w.WriteElementString("DefaultTransmissionErrors", g.ResetDefaults[0]); err != nil {
		return err
	}
	if err := w.WriteElementString("DefaultTransmitTxFailure", g.ResetDefaults[1]); err != nil {
		return err
	}
	if err := w.WriteElementString("DefaultTransmitTxRetries", g.ResetDefaults[2]); err != nil {
		return err
	}
	if err := w.WriteElementString("DefaultReceiveTxFull", g.ResetDefaults[3]); err != nil {
		return err
	}
	if err := w.WriteElementString("DefaultLostMessages", g.ResetDefaults[4]); err != nil {
		return err
	}
	if err := w.WriteElementString("DefaultMissedMessages", g.ResetDefaults[5]); err != nil {
		return err
	}
	if err := w.WriteElementString("DefaultLayer2Received", g.ResetDefaults[6]); err != nil {
		return err
	}
	if err := w.WriteElementString("DefaultLayer3Received", g.ResetDefaults[7]); err != nil {
		return err
	}
	if err := w.WriteElementString("DefaultMessagesReceived", g.ResetDefaults[8]); err != nil {
		return err
	}
	if err := w.WriteElementString("DefaultMessagesValidated", g.ResetDefaults[9]); err != nil {
		return err
	}
	return nil
}

// PostLoad completes loading; this class has no object references.
func (g *GXDLMSIsoIec14908Status) PostLoad(r *GXXmlReader) error {
	return nil
}

// NewGXDLMSIsoIec14908Status creates an object, validating its logical name. Empty names select the standard default.
func NewGXDLMSIsoIec14908Status(ln string, sn int16) (*GXDLMSIsoIec14908Status, error) {
	if ln == "" {
		ln = "0.0.32.2.0.255"
	}
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	g := &GXDLMSIsoIec14908Status{GXDLMSObject: GXDLMSObject{objectType: enums.ObjectTypeIsoIec14908Status, logicalName: ln, ShortName: sn, Version: 1}}
	return g, nil
}
