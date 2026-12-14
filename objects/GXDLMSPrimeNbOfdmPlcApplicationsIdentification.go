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
	"fmt"

	"github.com/Gurux/gxdlms-go/dlmserrors"
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/settings"
)

// GXDLMSPrimeNbOfdmPlcApplicationsIdentification stores PRIME application identification.
type GXDLMSPrimeNbOfdmPlcApplicationsIdentification struct {
	GXDLMSObject
	FirmwareVersion string
	VendorID        uint16
	ProductID       uint16
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSPrimeNbOfdmPlcApplicationsIdentification) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// Invoke executes the reference server action or reports denied access.
func (g *GXDLMSPrimeNbOfdmPlcApplicationsIdentification) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// GetAttributeIndexToRead selects attributes using the reference read rules.
func (g *GXDLMSPrimeNbOfdmPlcApplicationsIdentification) GetAttributeIndexToRead(all bool) []int {
	var attributes []int
	if all || g.LogicalName() == "" {
		attributes = append(attributes, 1)
	}
	for i := 2; i <= 4; i++ {
		if all || g.CanRead(i) {
			attributes = append(attributes, i)
		}
	}
	return attributes
}

// GetNames returns localized attribute labels with English fallback.
func (g *GXDLMSPrimeNbOfdmPlcApplicationsIdentification) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemPlcLegacyFirmwareVersion", "CosemPlcLegacyVendorId", "CosemPlcLegacyProductId")
}

// GetMethodNames returns localized method labels with English fallback.
func (g *GXDLMSPrimeNbOfdmPlcApplicationsIdentification) GetMethodNames() []string { return []string{} }

// GetAttributeCount returns the number of attributes in class version zero.
func (g *GXDLMSPrimeNbOfdmPlcApplicationsIdentification) GetAttributeCount() int { return 4 }

// GetMethodCount returns the number of actions in class version zero.
func (g *GXDLMSPrimeNbOfdmPlcApplicationsIdentification) GetMethodCount() int { return 0 }

// GetDataType returns the attribute wire type or ErrInvalidAttributeIndex.
func (g *GXDLMSPrimeNbOfdmPlcApplicationsIdentification) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1, 2:
		return enums.DataTypeOctetString, nil
	case 3, 4:
		return enums.DataTypeUint16, nil
	default:
		return 0, dlmserrors.ErrInvalidAttributeIndex
	}
}

// GetValue reads a scalar or a complete A-XDR composite value.
func (g *GXDLMSPrimeNbOfdmPlcApplicationsIdentification) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	dt, _ := g.GetDataType(int(e.Index))
	e.ByteArray = dt == enums.DataTypeArray || dt == enums.DataTypeStructure

	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		if g.FirmwareVersion == "" {
			return nil, nil
		}
		return plcLegacyASCII(g.FirmwareVersion), nil
	case 3:
		return g.VendorID, nil
	case 4:
		return g.ProductID, nil
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, nil
	}
}
func (g *GXDLMSPrimeNbOfdmPlcApplicationsIdentification) setLegacyValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	var err error
	switch e.Index {
	case 1:
		ln, err := helpers.ToLogicalName(e.Value)
		if err != nil {
			e.Error = enums.ErrorCodeReadWriteDenied
			return err
		}
		return g.SetLogicalName(ln)
	case 2:
		if b, ok := e.Value.([]byte); ok {
			g.FirmwareVersion = string(plcLegacyASCIIBytes(b))
		} else if e.Value == nil {
			g.FirmwareVersion = ""
		} else {
			return fmt.Errorf("invalid firmware octets: %T", e.Value)
		}
	case 3:
		g.VendorID, err = plcU16(e.Value)
	case 4:
		g.ProductID, err = plcU16(e.Value)
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
	}
	return err
}

// Load loads the reference XML fields and returns parsing errors.
func (g *GXDLMSPrimeNbOfdmPlcApplicationsIdentification) Load(reader *GXXmlReader) error {
	var err error
	g.FirmwareVersion, err = reader.ReadElementContentAsString("FirmwareVersion", "")
	if err != nil {
		return err
	}
	g.VendorID, err = plcLegacyReadU16(reader, "VendorId", 0)
	if err != nil {
		return err
	}
	g.ProductID, err = plcLegacyReadU16(reader, "ProductId", 0)
	return err
}

// Save writes the reference XML fields and returns writer errors.
func (g *GXDLMSPrimeNbOfdmPlcApplicationsIdentification) Save(writer *GXXmlWriter) error {
	if err := writer.WriteElementString("FirmwareVersion", g.FirmwareVersion); err != nil {
		return err
	}
	if err := writer.WriteElementString("VendorId", g.VendorID); err != nil {
		return err
	}
	return writer.WriteElementString("ProductId", g.ProductID)
}

// PostLoad completes loading this self-contained object.
func (g *GXDLMSPrimeNbOfdmPlcApplicationsIdentification) PostLoad(reader *GXXmlReader) error {
	return nil
}

// GetValues returns the current typed attributes in protocol order.
func (g *GXDLMSPrimeNbOfdmPlcApplicationsIdentification) GetValues() []any {
	return []any{g.LogicalName(), g.FirmwareVersion, g.VendorID, g.ProductID}
}

// NewGXDLMSPrimeNbOfdmPlcApplicationsIdentification validates the logical name and creates the reference class defaults.
func NewGXDLMSPrimeNbOfdmPlcApplicationsIdentification(ln string, sn int16) (*GXDLMSPrimeNbOfdmPlcApplicationsIdentification, error) {
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSPrimeNbOfdmPlcApplicationsIdentification{GXDLMSObject: GXDLMSObject{objectType: enums.ObjectTypePrimeNbOfdmPlcApplicationsIdentification, logicalName: ln, ShortName: sn}}, nil
}

// SetValue validates the complete decoded value before replacing an attribute.
// Unsupported indexes set ReadWriteDenied; malformed values set UnmatchedType.
func (g *GXDLMSPrimeNbOfdmPlcApplicationsIdentification) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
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
func (g *GXDLMSPrimeNbOfdmPlcApplicationsIdentification) GetMaxSupportedVersion() int { return 0 }
