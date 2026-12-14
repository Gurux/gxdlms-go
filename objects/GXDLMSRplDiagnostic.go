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

// GXDLMSRplDiagnostic models the RPLDiagnostic COSEM interface.
type GXDLMSRplDiagnostic struct {
	GXDLMSObject
	// RPLInstanceID is the RPL instance identifier: 0 through 127 are global and 128 through 191 are local.
	RPLInstanceID uint8
	// DODAGVersionNumber is the eight-bit topology version number issued by the DODAG root.
	DODAGVersionNumber uint8
	// DODAGRank is the signed COSEM long value reporting the node rank in its DODAG.
	DODAGRank int16
	// Grounded specifies whether the advertised DODAG satisfies the application-defined routing goal.
	Grounded bool
	// ModeOfOperation is the downward-route storage and multicast support provisioned by the RPL root.
	ModeOfOperation enums.RPLModeOfOperation
	// DODAGPreference is the root preference from zero, least preferred, through seven, most preferred.
	DODAGPreference uint8
	// DODAGDestinationAdvertisementTriggerSequenceNumber is the eight-bit DTSN used to maintain downward routes.
	DODAGDestinationAdvertisementTriggerSequenceNumber uint8
	// DODAGID is the sixteen-octet routable IPv6 address uniquely identifying the DODAG root.
	DODAGID []byte
}

// Base returns the common COSEM identity and access metadata.
func (g *GXDLMSRplDiagnostic) Base() *GXDLMSObject { return &g.GXDLMSObject }

// GetValues returns attributes in their normative order.
func (g *GXDLMSRplDiagnostic) GetValues() []any {
	return []any{g.LogicalName(), g.RPLInstanceID, g.DODAGVersionNumber, g.DODAGRank, g.Grounded, g.ModeOfOperation, g.DODAGPreference, g.DODAGDestinationAdvertisementTriggerSequenceNumber, g.DODAGID}
}

// GetNames returns localized attribute names.
func (g *GXDLMSRplDiagnostic) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemRplInstanceId", "CosemDodagVersionNumber", "CosemDodagRank", "CosemGrounded", "CosemModeOfOperation", "CosemDodagPreference", "CosemDodagDestinationAdvertisementTriggerSequenceNumber", "CosemDodagId")
}

// GetMethodNames returns localized action names.
func (g *GXDLMSRplDiagnostic) GetMethodNames() []string {
	return cosemNames(&g.GXDLMSObject, "ResetLabel")
}

// GetAttributeCount returns the supported attribute count.
func (g *GXDLMSRplDiagnostic) GetAttributeCount() int { return 9 }

// GetMethodCount returns the supported action count.
func (g *GXDLMSRplDiagnostic) GetMethodCount() int { return 1 }

// GetMaxSupportedVersion returns the highest implemented interface version.
func (g *GXDLMSRplDiagnostic) GetMaxSupportedVersion() int { return 0 }

// GetAttributeIndexToRead returns readable attributes that need refreshing.
func (g *GXDLMSRplDiagnostic) GetAttributeIndexToRead(all bool) []int {
	var ret []int
	if all || g.LogicalName() == "" {
		ret = append(ret, 1)
	}
	for i := 2; i <= g.GetAttributeCount(); i++ {
		if all || g.CanRead(i) {
			ret = append(ret, i)
		}
	}
	return ret
}

// GetDataType returns the normative wire type or an invalid-index error.
func (g *GXDLMSRplDiagnostic) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1:
		return enums.DataTypeOctetString, nil
	case 2:
		return enums.DataTypeUint8, nil
	case 3:
		return enums.DataTypeUint8, nil
	case 4:
		return enums.DataTypeInt16, nil
	case 5:
		return enums.DataTypeBoolean, nil
	case 6:
		return enums.DataTypeEnum, nil
	case 7:
		return enums.DataTypeUint8, nil
	case 8:
		return enums.DataTypeUint8, nil
	case 9:
		return enums.DataTypeOctetString, nil
	}
	return enums.DataTypeNone, dlmserrors.ErrInvalidAttributeIndex
}

// nativeValue returns a value with nested wire types retained.
func (g *GXDLMSRplDiagnostic) nativeValue(index int) (any, error) {
	switch index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		return lpwanNative(g.RPLInstanceID)
	case 3:
		return lpwanNative(g.DODAGVersionNumber)
	case 4:
		return lpwanNative(g.DODAGRank)
	case 5:
		return lpwanNative(g.Grounded)
	case 6:
		return lpwanNative(g.ModeOfOperation)
	case 7:
		return lpwanNative(g.DODAGPreference)
	case 8:
		return lpwanNative(g.DODAGDestinationAdvertisementTriggerSequenceNumber)
	case 9:
		return lpwanNative(g.DODAGID)
	}
	return nil, dlmserrors.ErrInvalidAttributeIndex
}

// GetValue reads an attribute, encoding complex values as complete A-XDR.
func (g *GXDLMSRplDiagnostic) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	dt, err := g.GetDataType(int(e.Index))
	if err != nil {
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, err
	}
	v, err := g.nativeValue(int(e.Index))
	if err != nil {
		e.Error = enums.ErrorCodeUnmatchedType
		return nil, err
	}
	if dt == enums.DataTypeArray || dt == enums.DataTypeStructure {
		e.ByteArray = true
		return lpwanEncode(settings, dt, v)
	}
	return v, nil
}

// SetValue validates and assigns an attribute without partial composite mutation.
func (g *GXDLMSRplDiagnostic) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	var err error
	switch e.Index {
	case 1:
		var ln string
		ln, err = helpers.ToLogicalName(e.Value)
		if err == nil {
			err = g.SetLogicalName(ln)
		}
	case 2:
		var v uint8
		v, err = lpwanDecode[uint8](e.Value)
		if err == nil {
			g.RPLInstanceID = v
		}
	case 3:
		var v uint8
		v, err = lpwanDecode[uint8](e.Value)
		if err == nil {
			g.DODAGVersionNumber = v
		}
	case 4:
		var v int16
		v, err = lpwanDecode[int16](e.Value)
		if err == nil {
			g.DODAGRank = v
		}
	case 5:
		var v bool
		v, err = lpwanDecode[bool](e.Value)
		if err == nil {
			g.Grounded = v
		}
	case 6:
		var v enums.RPLModeOfOperation
		v, err = lpwanDecode[enums.RPLModeOfOperation](e.Value)
		if err == nil {
			g.ModeOfOperation = v
		}
	case 7:
		var v uint8
		v, err = lpwanDecode[uint8](e.Value)
		if err == nil {
			g.DODAGPreference = v
		}
	case 8:
		var v uint8
		v, err = lpwanDecode[uint8](e.Value)
		if err == nil {
			g.DODAGDestinationAdvertisementTriggerSequenceNumber = v
		}
	case 9:
		var v []byte
		v, err = lpwanDecode[[]byte](e.Value)
		if err == nil {
			g.DODAGID = v
		}
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return dlmserrors.ErrInvalidAttributeIndex
	}
	if err != nil {
		e.Error = enums.ErrorCodeUnmatchedType
	}
	return err
}

// Invoke executes supported local resets and denies device-dependent actions.
func (g *GXDLMSRplDiagnostic) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	if e.Index != 1 || !lpwanResetParameter(e.Parameters) {
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, nil
	}
	g.RPLInstanceID = 0
	g.DODAGVersionNumber = 0
	g.DODAGRank = 0
	g.Grounded = false
	g.ModeOfOperation = 0
	g.DODAGPreference = 0
	g.DODAGDestinationAdvertisementTriggerSequenceNumber = 0
	g.DODAGID = []byte{}
	return nil, nil
}

// Load restores C#-compatible XML attributes and propagates validation errors.
func (g *GXDLMSRplDiagnostic) Load(reader *GXXmlReader) error {
	{
		def, err := g.nativeValue(2)
		if err != nil {
			return err
		}
		v, err := reader.ReadElementContentAsObject("RplInstanceId", def, nil, 0)
		if err != nil {
			return err
		}
		e := &internal.ValueEventArgs{Index: 2, Value: v}
		if err = g.SetValue(nil, e); err != nil {
			return err
		}
	}
	{
		def, err := g.nativeValue(3)
		if err != nil {
			return err
		}
		v, err := reader.ReadElementContentAsObject("DodagVersionNumber", def, nil, 0)
		if err != nil {
			return err
		}
		e := &internal.ValueEventArgs{Index: 3, Value: v}
		if err = g.SetValue(nil, e); err != nil {
			return err
		}
	}
	{
		def, err := g.nativeValue(4)
		if err != nil {
			return err
		}
		v, err := reader.ReadElementContentAsObject("DodagRank", def, nil, 0)
		if err != nil {
			return err
		}
		e := &internal.ValueEventArgs{Index: 4, Value: v}
		if err = g.SetValue(nil, e); err != nil {
			return err
		}
	}
	{
		def, err := g.nativeValue(5)
		if err != nil {
			return err
		}
		v, err := reader.ReadElementContentAsObject("Grounded", def, nil, 0)
		if err != nil {
			return err
		}
		e := &internal.ValueEventArgs{Index: 5, Value: v}
		if err = g.SetValue(nil, e); err != nil {
			return err
		}
	}
	{
		def, err := g.nativeValue(6)
		if err != nil {
			return err
		}
		v, err := reader.ReadElementContentAsObject("ModeOfOperation", def, nil, 0)
		if err != nil {
			return err
		}
		e := &internal.ValueEventArgs{Index: 6, Value: v}
		if err = g.SetValue(nil, e); err != nil {
			return err
		}
	}
	{
		def, err := g.nativeValue(7)
		if err != nil {
			return err
		}
		v, err := reader.ReadElementContentAsObject("DodagPreference", def, nil, 0)
		if err != nil {
			return err
		}
		e := &internal.ValueEventArgs{Index: 7, Value: v}
		if err = g.SetValue(nil, e); err != nil {
			return err
		}
	}
	{
		def, err := g.nativeValue(8)
		if err != nil {
			return err
		}
		v, err := reader.ReadElementContentAsObject("DodagDestinationAdvertisementTriggerSequenceNumber", def, nil, 0)
		if err != nil {
			return err
		}
		e := &internal.ValueEventArgs{Index: 8, Value: v}
		if err = g.SetValue(nil, e); err != nil {
			return err
		}
	}
	{
		def, err := g.nativeValue(9)
		if err != nil {
			return err
		}
		v, err := reader.ReadElementContentAsObject("DodagId", def, nil, 0)
		if err != nil {
			return err
		}
		e := &internal.ValueEventArgs{Index: 9, Value: v}
		if err = g.SetValue(nil, e); err != nil {
			return err
		}
	}
	return nil
}

// Save writes C#-compatible typed XML attributes.
func (g *GXDLMSRplDiagnostic) Save(writer *GXXmlWriter) error {
	{
		v, err := g.nativeValue(2)
		if err != nil {
			return err
		}
		dt, err := g.GetDataType(2)
		if err != nil {
			return err
		}
		err = lpwanWriteXML(writer, "RplInstanceId", v, dt, dt)
		if err != nil {
			return err
		}
	}
	{
		v, err := g.nativeValue(3)
		if err != nil {
			return err
		}
		dt, err := g.GetDataType(3)
		if err != nil {
			return err
		}
		err = lpwanWriteXML(writer, "DodagVersionNumber", v, dt, dt)
		if err != nil {
			return err
		}
	}
	{
		v, err := g.nativeValue(4)
		if err != nil {
			return err
		}
		dt, err := g.GetDataType(4)
		if err != nil {
			return err
		}
		err = lpwanWriteXML(writer, "DodagRank", v, dt, dt)
		if err != nil {
			return err
		}
	}
	{
		v, err := g.nativeValue(5)
		if err != nil {
			return err
		}
		dt, err := g.GetDataType(5)
		if err != nil {
			return err
		}
		err = lpwanWriteXML(writer, "Grounded", v, dt, dt)
		if err != nil {
			return err
		}
	}
	{
		v, err := g.nativeValue(6)
		if err != nil {
			return err
		}
		dt, err := g.GetDataType(6)
		if err != nil {
			return err
		}
		err = lpwanWriteXML(writer, "ModeOfOperation", v, dt, dt)
		if err != nil {
			return err
		}
	}
	{
		v, err := g.nativeValue(7)
		if err != nil {
			return err
		}
		dt, err := g.GetDataType(7)
		if err != nil {
			return err
		}
		err = lpwanWriteXML(writer, "DodagPreference", v, dt, dt)
		if err != nil {
			return err
		}
	}
	{
		v, err := g.nativeValue(8)
		if err != nil {
			return err
		}
		dt, err := g.GetDataType(8)
		if err != nil {
			return err
		}
		err = lpwanWriteXML(writer, "DodagDestinationAdvertisementTriggerSequenceNumber", v, dt, dt)
		if err != nil {
			return err
		}
	}
	{
		v, err := g.nativeValue(9)
		if err != nil {
			return err
		}
		dt, err := g.GetDataType(9)
		if err != nil {
			return err
		}
		err = lpwanWriteXML(writer, "DodagId", v, dt, dt)
		if err != nil {
			return err
		}
	}
	return nil
}

// PostLoad completes loading; this interface has no object references to resolve.
func (g *GXDLMSRplDiagnostic) PostLoad(reader *GXXmlReader) error { return nil }

// Reset builds action request frames for the caller to send.
func (g *GXDLMSRplDiagnostic) Reset(client IGXDLMSClient) ([][]byte, error) {
	return client.Method(g, 1, int8(0), enums.DataTypeInt8)
}

// NewGXDLMSRplDiagnostic constructs the interface with validated identity and standard defaults.
func NewGXDLMSRplDiagnostic(ln string, sn int16) (*GXDLMSRplDiagnostic, error) {
	if ln == "" {
		ln = "0.0.34.2.0.255"
	}
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSRplDiagnostic{GXDLMSObject: GXDLMSObject{objectType: enums.ObjectTypeRplDiagnostic, logicalName: ln, ShortName: sn}, RPLInstanceID: 191, DODAGID: []byte{}}, nil
}

// NewGXDLMSRPLDiagnostic constructs an RPL diagnostic using Go initialism conventions.
func NewGXDLMSRPLDiagnostic(ln string, sn int16) (*GXDLMSRplDiagnostic, error) {
	return NewGXDLMSRplDiagnostic(ln, sn)
}

// GXDLMSRPLDiagnostic is the initialism-preserving spelling of the RPL interface.
type GXDLMSRPLDiagnostic = GXDLMSRplDiagnostic
