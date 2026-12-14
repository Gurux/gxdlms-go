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
	"github.com/Gurux/gxdlms-go/types"
)

// GXDLMSSFSKActiveInitiator contains active initiator information.
type GXDLMSSFSKActiveInitiator struct {
	GXDLMSObject
	SystemTitle  []byte
	MacAddress   uint16
	LSapSelector uint8
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSSFSKActiveInitiator) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// Invoke executes the reference server action or reports denied access.
func (g *GXDLMSSFSKActiveInitiator) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// GetAttributeIndexToRead selects attributes using the reference read rules.
func (g *GXDLMSSFSKActiveInitiator) GetAttributeIndexToRead(all bool) []int {
	var a []int
	if all || g.LogicalName() == "" {
		a = append(a, 1)
	}
	// Active initiator value is dynamic and should always be read.
	a = append(a, 2)
	return a
}

// GetNames returns localized attribute labels with English fallback.
func (g *GXDLMSSFSKActiveInitiator) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemPlcLegacyActiveInitiator")
}

// GetMethodNames returns localized method labels with English fallback.
func (g *GXDLMSSFSKActiveInitiator) GetMethodNames() []string {
	return cosemNames(&g.GXDLMSObject, "CosemPlcLegacyResetNEWnotsynchronized")
}

// GetAttributeCount returns the number of attributes in class version zero.
func (g *GXDLMSSFSKActiveInitiator) GetAttributeCount() int { return 2 }

// GetMethodCount returns the number of actions in class version zero.
func (g *GXDLMSSFSKActiveInitiator) GetMethodCount() int { return 1 }

// GetDataType returns the attribute wire type or ErrInvalidAttributeIndex.
func (g *GXDLMSSFSKActiveInitiator) GetDataType(index int) (enums.DataType, error) {
	if index == 1 {
		return enums.DataTypeOctetString, nil
	}
	if index == 2 {
		return enums.DataTypeStructure, nil
	}
	return 0, dlmserrors.ErrInvalidAttributeIndex
}

// GetValue reads a scalar or a complete A-XDR composite value.
func (g *GXDLMSSFSKActiveInitiator) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	dt, _ := g.GetDataType(int(e.Index))
	e.ByteArray = dt == enums.DataTypeArray || dt == enums.DataTypeStructure

	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		bb := types.NewGXByteBuffer()
		if err := bb.SetUint8(uint8(enums.DataTypeStructure)); err != nil {
			return nil, err
		}
		if err := bb.SetUint8(3); err != nil {
			return nil, err
		}
		if err := internal.SetData(settings, bb, enums.DataTypeOctetString, g.SystemTitle); err != nil {
			return nil, err
		}
		if err := internal.SetData(settings, bb, enums.DataTypeUint16, g.MacAddress); err != nil {
			return nil, err
		}
		if err := internal.SetData(settings, bb, enums.DataTypeUint8, g.LSapSelector); err != nil {
			return nil, err
		}
		return bb.Array(), nil
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, nil
	}
}

func (g *GXDLMSSFSKActiveInitiator) setLegacyValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	switch e.Index {
	case 1:
		return cosemSetLogicalName(&g.GXDLMSObject, e)
	case 2:
		if e.Value == nil {
			g.SystemTitle = nil
			g.MacAddress = 0
			g.LSapSelector = 0
			return nil
		}
		row, err := cosemStructure(e.Value, 3)
		if err != nil {
			return err
		}
		title, err := cosemBytes(row[0])
		if err != nil {
			return err
		}
		mac, err := plcU16(row[1])
		if err != nil {
			return err
		}
		selector, err := plcU8(row[2])
		if err != nil {
			return err
		}
		g.SystemTitle = title
		g.MacAddress = mac
		g.LSapSelector = selector
		return nil
	}
	return dlmserrors.ErrInvalidAttributeIndex
}

// Load loads the reference XML fields and returns parsing errors.
func (g *GXDLMSSFSKActiveInitiator) Load(reader *GXXmlReader) error {
	v, err := reader.ReadElementContentAsString("SystemTitle", "")
	if err != nil {
		return err
	}
	decoded, err := plcHex(v)
	if err != nil {
		return err
	}
	g.SystemTitle = decoded
	g.MacAddress, err = plcLegacyReadU16(reader, "MacAddress", 0)
	if err != nil {
		return err
	}
	g.LSapSelector, err = plcLegacyReadU8(reader, "LSapSelector", 0)
	return err
}

// Save writes the reference XML fields and returns writer errors.
func (g *GXDLMSSFSKActiveInitiator) Save(writer *GXXmlWriter) error {
	if err := writer.WriteElementString("SystemTitle", types.ToHex(g.SystemTitle, false)); err != nil {
		return err
	}
	if err := writer.WriteElementString("MacAddress", g.MacAddress); err != nil {
		return err
	}
	return writer.WriteElementString("LSapSelector", g.LSapSelector)
}

// PostLoad completes loading this self-contained object.
func (g *GXDLMSSFSKActiveInitiator) PostLoad(reader *GXXmlReader) error { return nil }

// GetValues returns the current typed attributes in protocol order.
func (g *GXDLMSSFSKActiveInitiator) GetValues() []any {
	return []any{g.LogicalName(), []any{g.SystemTitle, g.MacAddress, g.LSapSelector}}
}

// NewGXDLMSSFSKActiveInitiator creates a new S-FSK active initiator object instance.
//
// The function validates `ln` before creating the object.
// `ln` is the Logical Name and `sn` is the Short Name of the object.
func NewGXDLMSSFSKActiveInitiator(ln string, sn int16) (*GXDLMSSFSKActiveInitiator, error) {
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSSFSKActiveInitiator{
		GXDLMSObject: GXDLMSObject{
			objectType:  enums.ObjectTypeSFSKActiveInitiator,
			logicalName: ln,
			ShortName:   sn,
		},
	}, nil
}

// SetValue validates the complete decoded value before replacing an attribute.
// Unsupported indexes set ReadWriteDenied; malformed values set UnmatchedType.
func (g *GXDLMSSFSKActiveInitiator) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	if e.Index < 1 || int(e.Index) > g.GetAttributeCount() {
		e.Error = enums.ErrorCodeReadWriteDenied
		return dlmserrors.ErrInvalidAttributeIndex
	}
	next := *g
	if err := next.setLegacyValue(settings, e); err != nil {
		e.Error = enums.ErrorCodeUnmatchedType
		return err
	}
	*g = next
	return nil
}

// GetMaxSupportedVersion returns the sole supported class version.
func (g *GXDLMSSFSKActiveInitiator) GetMaxSupportedVersion() int { return 0 }
