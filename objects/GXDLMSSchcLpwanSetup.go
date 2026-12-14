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

// GXDLMSSchcLpwanSetup models the SchcLpwanSetup COSEM interface.
type GXDLMSSchcLpwanSetup struct {
	GXDLMSObject
	// LpwanReference is the six-component logical name of the technology-specific LPWAN setup object.
	LpwanReference string
	// CompressionDecompressionRules is the SCHC static-context header compression and decompression rules.
	CompressionDecompressionRules []GXSchcCompressionRule
	// FragmentationReassemblyParameters is the SCHC packet sizing, padding, window and reliability parameters.
	FragmentationReassemblyParameters GXSchcFragmentationParameters
}

// Base returns the common COSEM identity and access metadata.
func (g *GXDLMSSchcLpwanSetup) Base() *GXDLMSObject { return &g.GXDLMSObject }

// GetValues returns attributes in their normative order.
func (g *GXDLMSSchcLpwanSetup) GetValues() []any {
	return []any{g.LogicalName(), g.LpwanReference, g.CompressionDecompressionRules, g.FragmentationReassemblyParameters}
}

// GetNames returns localized attribute names.
func (g *GXDLMSSchcLpwanSetup) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemLpwanReference", "CosemCompressionDecompressionRules", "CosemFragmentationReassemblyParameters")
}

// GetMethodNames returns localized action names.
func (g *GXDLMSSchcLpwanSetup) GetMethodNames() []string { return cosemNames(&g.GXDLMSObject) }

// GetAttributeCount returns the supported attribute count.
func (g *GXDLMSSchcLpwanSetup) GetAttributeCount() int { return 4 }

// GetMethodCount returns the supported action count.
func (g *GXDLMSSchcLpwanSetup) GetMethodCount() int { return 0 }

// GetMaxSupportedVersion returns the highest implemented interface version.
func (g *GXDLMSSchcLpwanSetup) GetMaxSupportedVersion() int { return 0 }

// GetAttributeIndexToRead returns readable attributes that need refreshing.
func (g *GXDLMSSchcLpwanSetup) GetAttributeIndexToRead(all bool) []int {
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
func (g *GXDLMSSchcLpwanSetup) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1:
		return enums.DataTypeOctetString, nil
	case 2:
		return enums.DataTypeOctetString, nil
	case 3:
		return enums.DataTypeArray, nil
	case 4:
		return enums.DataTypeStructure, nil
	}
	return enums.DataTypeNone, dlmserrors.ErrInvalidAttributeIndex
}

// nativeValue returns a value with nested wire types retained.
func (g *GXDLMSSchcLpwanSetup) nativeValue(index int) (any, error) {
	switch index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		return helpers.LogicalNameToBytes(g.LpwanReference)
	case 3:
		return lpwanNative(g.CompressionDecompressionRules)
	case 4:
		return lpwanNative(g.FragmentationReassemblyParameters)
	}
	return nil, dlmserrors.ErrInvalidAttributeIndex
}

// GetValue reads an attribute, encoding complex values as complete A-XDR.
func (g *GXDLMSSchcLpwanSetup) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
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
func (g *GXDLMSSchcLpwanSetup) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	var err error
	switch e.Index {
	case 1:
		var ln string
		ln, err = helpers.ToLogicalName(e.Value)
		if err == nil {
			err = g.SetLogicalName(ln)
		}
	case 2:
		var v string
		v, err = helpers.ToLogicalName(e.Value)
		if err == nil {
			g.LpwanReference = v
		}
	case 3:
		var v []GXSchcCompressionRule
		v, err = lpwanDecode[[]GXSchcCompressionRule](e.Value)
		if err == nil {
			g.CompressionDecompressionRules = v
		}
	case 4:
		var v GXSchcFragmentationParameters
		v, err = lpwanDecode[GXSchcFragmentationParameters](e.Value)
		if err == nil {
			g.FragmentationReassemblyParameters = v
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
func (g *GXDLMSSchcLpwanSetup) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// Load restores C#-compatible XML attributes and propagates validation errors.
func (g *GXDLMSSchcLpwanSetup) Load(reader *GXXmlReader) error {
	{
		def, err := g.nativeValue(2)
		if err != nil {
			return err
		}
		v, err := reader.ReadElementContentAsObject("LpwanReference", def, nil, 0)
		if err != nil {
			return err
		}
		e := &internal.ValueEventArgs{Index: 2, Value: v}
		if err = g.SetValue(nil, e); err != nil {
			return err
		}
	}
	{
		v, err := lpwanReadChoiceXML(reader, "CompressionDecompressionRules")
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
		v, err := reader.ReadElementContentAsObject("FragmentationReassemblyParameters", def, nil, 0)
		if err != nil {
			return err
		}
		e := &internal.ValueEventArgs{Index: 4, Value: v}
		if err = g.SetValue(nil, e); err != nil {
			return err
		}
	}
	return nil
}

// Save writes C#-compatible typed XML attributes.
func (g *GXDLMSSchcLpwanSetup) Save(writer *GXXmlWriter) error {
	{
		v, err := g.nativeValue(2)
		if err != nil {
			return err
		}
		dt, err := g.GetDataType(2)
		if err != nil {
			return err
		}
		err = lpwanWriteXML(writer, "LpwanReference", v, dt, dt)
		if err != nil {
			return err
		}
	}
	{
		v, err := g.nativeValue(3)
		if err != nil {
			return err
		}
		err = lpwanWriteChoiceXML(writer, "CompressionDecompressionRules", v)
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
		err = lpwanWriteXML(writer, "FragmentationReassemblyParameters", v, dt, dt)
		if err != nil {
			return err
		}
	}
	return nil
}

// PostLoad completes loading; this interface has no object references to resolve.
func (g *GXDLMSSchcLpwanSetup) PostLoad(reader *GXXmlReader) error { return nil }

// NewGXDLMSSchcLpwanSetup constructs the interface with validated identity and standard defaults.
func NewGXDLMSSchcLpwanSetup(ln string, sn int16) (*GXDLMSSchcLpwanSetup, error) {
	if ln == "" {
		ln = "0.0.25.12.0.255"
	}
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSSchcLpwanSetup{GXDLMSObject: GXDLMSObject{objectType: enums.ObjectTypeSchcLpwanSetup, logicalName: ln, ShortName: sn}, LpwanReference: "0.0.0.0.0.0", CompressionDecompressionRules: []GXSchcCompressionRule{}, FragmentationReassemblyParameters: GXSchcFragmentationParameters{RuleParameters: []GXSchcFragmentationRule{}}}, nil
}
