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

// GXDLMSSFSKMacSynchronizationTimeouts contains s-FSK MAC synchronization timeouts.
type GXDLMSSFSKMacSynchronizationTimeouts struct {
	GXDLMSObject
	SearchInitiatorTimeout             uint16
	SynchronizationConfirmationTimeout uint16
	TimeOutNotAddressed                uint16
	TimeOutFrameNotOK                  uint16
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSSFSKMacSynchronizationTimeouts) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// Invoke executes the reference server action or reports denied access.
func (g *GXDLMSSFSKMacSynchronizationTimeouts) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// GetAttributeIndexToRead selects attributes using the reference read rules.
func (g *GXDLMSSFSKMacSynchronizationTimeouts) GetAttributeIndexToRead(all bool) []int {
	var a []int
	if all || g.LogicalName() == "" {
		a = append(a, 1)
	}
	for i := 2; i <= 5; i++ {
		if all || g.CanRead(i) {
			a = append(a, i)
		}
	}
	return a
}

// GetNames returns localized attribute labels with English fallback.
func (g *GXDLMSSFSKMacSynchronizationTimeouts) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemPlcLegacySearchInitiatorTimeout", "CosemPlcLegacySynchronizationConfirmationTimeout", "CosemPlcLegacyTimeOutNotAddressed", "CosemPlcLegacyTimeOutFrameNotOK")
}

// GetMethodNames returns localized method labels with English fallback.
func (g *GXDLMSSFSKMacSynchronizationTimeouts) GetMethodNames() []string { return []string{} }

// GetAttributeCount returns the number of attributes in class version zero.
func (g *GXDLMSSFSKMacSynchronizationTimeouts) GetAttributeCount() int { return 5 }

// GetMethodCount returns the number of actions in class version zero.
func (g *GXDLMSSFSKMacSynchronizationTimeouts) GetMethodCount() int { return 0 }

// GetDataType returns the attribute wire type or ErrInvalidAttributeIndex.
func (g *GXDLMSSFSKMacSynchronizationTimeouts) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1:
		return enums.DataTypeOctetString, nil
	case 2, 3, 4, 5:
		return enums.DataTypeUint16, nil
	default:
		return 0, dlmserrors.ErrInvalidAttributeIndex
	}
}

// GetValue reads a scalar or a complete A-XDR composite value.
func (g *GXDLMSSFSKMacSynchronizationTimeouts) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	dt, _ := g.GetDataType(int(e.Index))
	e.ByteArray = dt == enums.DataTypeArray || dt == enums.DataTypeStructure

	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		return g.SearchInitiatorTimeout, nil
	case 3:
		return g.SynchronizationConfirmationTimeout, nil
	case 4:
		return g.TimeOutNotAddressed, nil
	case 5:
		return g.TimeOutFrameNotOK, nil
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, nil
	}
}

func (g *GXDLMSSFSKMacSynchronizationTimeouts) setLegacyValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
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
		g.SearchInitiatorTimeout, err = plcU16(e.Value)
	case 3:
		g.SynchronizationConfirmationTimeout, err = plcU16(e.Value)
	case 4:
		g.TimeOutNotAddressed, err = plcU16(e.Value)
	case 5:
		g.TimeOutFrameNotOK, err = plcU16(e.Value)
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
	}
	return err
}

// Load loads the reference XML fields and returns parsing errors.
func (g *GXDLMSSFSKMacSynchronizationTimeouts) Load(reader *GXXmlReader) error {
	var err error
	g.SearchInitiatorTimeout, err = plcLegacyReadU16(reader, "SearchInitiatorTimeout", 0)
	if err != nil {
		return err
	}
	g.SynchronizationConfirmationTimeout, err = plcLegacyReadU16(reader, "SynchronizationConfirmationTimeout", 0)
	if err != nil {
		return err
	}
	g.TimeOutNotAddressed, err = plcLegacyReadU16(reader, "TimeOutNotAddressed", 0)
	if err != nil {
		return err
	}
	g.TimeOutFrameNotOK, err = plcLegacyReadU16(reader, "TimeOutFrameNotOK", 0)
	return err
}

// Save writes the reference XML fields and returns writer errors.
func (g *GXDLMSSFSKMacSynchronizationTimeouts) Save(writer *GXXmlWriter) error {
	if err := writer.WriteElementString("SearchInitiatorTimeout", g.SearchInitiatorTimeout); err != nil {
		return err
	}
	if err := writer.WriteElementString("SynchronizationConfirmationTimeout", g.SynchronizationConfirmationTimeout); err != nil {
		return err
	}
	if err := writer.WriteElementString("TimeOutNotAddressed", g.TimeOutNotAddressed); err != nil {
		return err
	}
	return writer.WriteElementString("TimeOutFrameNotOK", g.TimeOutFrameNotOK)
}

// PostLoad completes loading this self-contained object.
func (g *GXDLMSSFSKMacSynchronizationTimeouts) PostLoad(reader *GXXmlReader) error { return nil }

// GetValues returns the current typed attributes in protocol order.
func (g *GXDLMSSFSKMacSynchronizationTimeouts) GetValues() []any {
	return []any{
		g.LogicalName(),
		g.SearchInitiatorTimeout,
		g.SynchronizationConfirmationTimeout,
		g.TimeOutNotAddressed,
		g.TimeOutFrameNotOK,
	}
}

// NewGXDLMSSFSKMacSynchronizationTimeouts creates a new s-FSK MAC synchronization timeouts object instance.
//
// The function validates `ln` before creating the object.
// `ln` is the Logical Name and `sn` is the Short Name of the object.
func NewGXDLMSSFSKMacSynchronizationTimeouts(ln string, sn int16) (*GXDLMSSFSKMacSynchronizationTimeouts, error) {
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSSFSKMacSynchronizationTimeouts{
		GXDLMSObject: GXDLMSObject{
			objectType:  enums.ObjectTypeSFSKMacSynchronizationTimeouts,
			logicalName: ln,
			ShortName:   sn,
		},
	}, nil
}

// SetValue validates the complete decoded value before replacing an attribute.
// Unsupported indexes set ReadWriteDenied; malformed values set UnmatchedType.
func (g *GXDLMSSFSKMacSynchronizationTimeouts) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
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
func (g *GXDLMSSFSKMacSynchronizationTimeouts) GetMaxSupportedVersion() int { return 0 }
