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

// GXDLMSWiSunDiagnostic models the WiSunDiagnostic COSEM interface.
type GXDLMSWiSunDiagnostic struct {
	GXDLMSObject
	// SystemDescription is the printable ASCII description of the system hardware, operating system and networking software.
	SystemDescription []byte
	// InterfaceNumber is the number of physical-device interfaces represented by the interface table.
	InterfaceNumber int8
	// InterfaceTable is the RFC 1213 network-interface descriptions, addresses and traffic counters.
	InterfaceTable []GXWiSunInterface
	// NeighbourTableInformation one-hop neighbours, with the preferred parent first and secondary parents thereafter.
	NeighbourTableInformation []GXWiSunNeighbour
	// TransmissionInformation is the per-interface reception and acknowledged transmission counters.
	TransmissionInformation []GXWiSunTransmission
}

// Base returns the common COSEM identity and access metadata.
func (g *GXDLMSWiSunDiagnostic) Base() *GXDLMSObject { return &g.GXDLMSObject }

// GetValues returns attributes in their normative order.
func (g *GXDLMSWiSunDiagnostic) GetValues() []any {
	return []any{g.LogicalName(), g.SystemDescription, g.InterfaceNumber, g.InterfaceTable, g.NeighbourTableInformation, g.TransmissionInformation}
}

// GetNames returns localized attribute names.
func (g *GXDLMSWiSunDiagnostic) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemSystemDescription", "CosemInterfaceNumber", "CosemInterfaceTable", "CosemNeighbourTableInformation", "CosemTransmissionInformation")
}

// GetMethodNames returns localized action names.
func (g *GXDLMSWiSunDiagnostic) GetMethodNames() []string {
	return cosemNames(&g.GXDLMSObject, "ResetLabel")
}

// GetAttributeCount returns the supported attribute count.
func (g *GXDLMSWiSunDiagnostic) GetAttributeCount() int { return 6 }

// GetMethodCount returns the supported action count.
func (g *GXDLMSWiSunDiagnostic) GetMethodCount() int { return 1 }

// GetMaxSupportedVersion returns the highest implemented interface version.
func (g *GXDLMSWiSunDiagnostic) GetMaxSupportedVersion() int { return 0 }

// GetAttributeIndexToRead returns readable attributes that need refreshing.
func (g *GXDLMSWiSunDiagnostic) GetAttributeIndexToRead(all bool) []int {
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
func (g *GXDLMSWiSunDiagnostic) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1:
		return enums.DataTypeOctetString, nil
	case 2:
		return enums.DataTypeOctetString, nil
	case 3:
		return enums.DataTypeInt8, nil
	case 4:
		return enums.DataTypeArray, nil
	case 5:
		return enums.DataTypeArray, nil
	case 6:
		return enums.DataTypeArray, nil
	}
	return enums.DataTypeNone, dlmserrors.ErrInvalidAttributeIndex
}

// nativeValue returns a value with nested wire types retained.
func (g *GXDLMSWiSunDiagnostic) nativeValue(index int) (any, error) {
	switch index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		return lpwanNative(g.SystemDescription)
	case 3:
		return lpwanNative(g.InterfaceNumber)
	case 4:
		return lpwanNative(g.InterfaceTable)
	case 5:
		return lpwanNative(g.NeighbourTableInformation)
	case 6:
		return lpwanNative(g.TransmissionInformation)
	}
	return nil, dlmserrors.ErrInvalidAttributeIndex
}

// GetValue reads an attribute, encoding complex values as complete A-XDR.
func (g *GXDLMSWiSunDiagnostic) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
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
func (g *GXDLMSWiSunDiagnostic) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	var err error
	switch e.Index {
	case 1:
		var ln string
		ln, err = helpers.ToLogicalName(e.Value)
		if err == nil {
			err = g.SetLogicalName(ln)
		}
	case 2:
		var v []byte
		v, err = lpwanDecode[[]byte](e.Value)
		if err == nil {
			g.SystemDescription = v
		}
	case 3:
		var v int8
		v, err = lpwanDecode[int8](e.Value)
		if err == nil {
			g.InterfaceNumber = v
		}
	case 4:
		var v []GXWiSunInterface
		v, err = lpwanDecode[[]GXWiSunInterface](e.Value)
		if err == nil {
			g.InterfaceTable = v
		}
	case 5:
		var v []GXWiSunNeighbour
		v, err = lpwanDecode[[]GXWiSunNeighbour](e.Value)
		if err == nil {
			g.NeighbourTableInformation = v
		}
	case 6:
		var v []GXWiSunTransmission
		v, err = lpwanDecode[[]GXWiSunTransmission](e.Value)
		if err == nil {
			g.TransmissionInformation = v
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
func (g *GXDLMSWiSunDiagnostic) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	if e.Index != 1 || !lpwanResetParameter(e.Parameters) {
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, nil
	}
	g.SystemDescription = []byte{}
	g.InterfaceNumber = 0
	g.InterfaceTable = []GXWiSunInterface{}
	return nil, nil
}

// Load restores C#-compatible XML attributes and propagates validation errors.
func (g *GXDLMSWiSunDiagnostic) Load(reader *GXXmlReader) error {
	{
		def, err := g.nativeValue(2)
		if err != nil {
			return err
		}
		v, err := reader.ReadElementContentAsObject("SystemDescription", def, nil, 0)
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
		v, err := reader.ReadElementContentAsObject("InterfaceNumber", def, nil, 0)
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
		v, err := reader.ReadElementContentAsObject("InterfaceTable", def, nil, 0)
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
		v, err := reader.ReadElementContentAsObject("NeighbourTableInformation", def, nil, 0)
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
		v, err := reader.ReadElementContentAsObject("TransmissionInformation", def, nil, 0)
		if err != nil {
			return err
		}
		e := &internal.ValueEventArgs{Index: 6, Value: v}
		if err = g.SetValue(nil, e); err != nil {
			return err
		}
	}
	return nil
}

// Save writes C#-compatible typed XML attributes.
func (g *GXDLMSWiSunDiagnostic) Save(writer *GXXmlWriter) error {
	{
		v, err := g.nativeValue(2)
		if err != nil {
			return err
		}
		dt, err := g.GetDataType(2)
		if err != nil {
			return err
		}
		err = lpwanWriteXML(writer, "SystemDescription", v, dt, dt)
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
		err = lpwanWriteXML(writer, "InterfaceNumber", v, dt, dt)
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
		err = lpwanWriteXML(writer, "InterfaceTable", v, dt, dt)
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
		err = lpwanWriteXML(writer, "NeighbourTableInformation", v, dt, dt)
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
		err = lpwanWriteXML(writer, "TransmissionInformation", v, dt, dt)
		if err != nil {
			return err
		}
	}
	return nil
}

// PostLoad completes loading; this interface has no object references to resolve.
func (g *GXDLMSWiSunDiagnostic) PostLoad(reader *GXXmlReader) error { return nil }

// Reset builds action request frames for the caller to send.
func (g *GXDLMSWiSunDiagnostic) Reset(client IGXDLMSClient) ([][]byte, error) {
	return client.Method(g, 1, int8(0), enums.DataTypeInt8)
}

// NewGXDLMSWiSunDiagnostic constructs the interface with validated identity and standard defaults.
func NewGXDLMSWiSunDiagnostic(ln string, sn int16) (*GXDLMSWiSunDiagnostic, error) {
	if ln == "" {
		ln = "0.0.34.1.0.255"
	}
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSWiSunDiagnostic{GXDLMSObject: GXDLMSObject{objectType: enums.ObjectTypeWiSunDiagnostic, logicalName: ln, ShortName: sn}, SystemDescription: []byte{}, InterfaceNumber: 1, InterfaceTable: []GXWiSunInterface{}, NeighbourTableInformation: []GXWiSunNeighbour{}, TransmissionInformation: []GXWiSunTransmission{}}, nil
}
