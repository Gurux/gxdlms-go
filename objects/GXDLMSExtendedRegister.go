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
	"math"
	"reflect"
	"time"

	"github.com/Gurux/gxdlms-go/dlmserrors"
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
)

// GXDLMSExtendedRegister represents the corresponding COSEM account or register interface.
type GXDLMSExtendedRegister struct {
	GXDLMSObject
	scaler int8

	// Unit unit of COSEM Register object.
	Unit enums.Unit

	// Value value of COSEM Register object.
	Value any
	// Status status
	Status any

	// CaptureTime capture time.
	CaptureTime time.Time
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSExtendedRegister) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// Scaler returns the scaler of COSEM Register object.
func (g *GXDLMSExtendedRegister) Scaler() float64 {
	return math.Pow(10, float64(g.scaler))
}

// SetScaler sets the scaler of COSEM Register object.
func (g *GXDLMSExtendedRegister) SetScaler(value float64) {
	g.scaler = int8(math.Round(math.Log10(value)))
}

// Invoke executes supported server actions and reports protocol errors.
func (g *GXDLMSExtendedRegister) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	// Resets the value to the default value. The default value is an instance specific constant.
	if e.Index == 1 {
		g.Value = nil
		g.CaptureTime = time.Now()
	} else {
		e.Error = enums.ErrorCodeReadWriteDenied
	}
	return nil, nil
}

// GetAttributeIndexToRead returns readable attributes in their required read order.
func (g *GXDLMSExtendedRegister) GetAttributeIndexToRead(all bool) []int {
	var attributes []int
	// LN is static and read only once.
	if all || g.LogicalName() == "" {
		attributes = append(attributes, 1)
	}
	// ScalerUnit
	if all || !g.IsRead(3) {
		attributes = append(attributes, 3)
	}
	// Value
	if all || g.CanRead(2) {
		attributes = append(attributes, 2)
	}
	// Status
	if all || g.CanRead(4) {
		attributes = append(attributes, 4)
	}
	// CaptureTime
	if all || g.CanRead(5) {
		attributes = append(attributes, 5)
	}
	return attributes
}

// GetNames returns localized attribute labels.
func (g *GXDLMSExtendedRegister) GetNames() []string {
	return cosemNames(g.Base(), "LogicalNameTxt", "CosemAccountRegisterValue", "CosemAccountRegisterScalerandUnit", "CosemAccountRegisterStatus", "CosemAccountRegisterCaptureTime")
}

// GetMethodNames returns the returns names of method indexes.
func (g *GXDLMSExtendedRegister) GetMethodNames() []string {
	return cosemNames(g.Base(), "CosemAccountRegisterReset")
}

// GetAttributeCount returns the COSEM attribute count.
func (g *GXDLMSExtendedRegister) GetAttributeCount() int {
	return 5
}

// GetMethodCount returns the returns amount of methods.
func (g *GXDLMSExtendedRegister) GetMethodCount() int {
	return 1
}

// GetValue returns a value in its COSEM protocol representation.
func (g *GXDLMSExtendedRegister) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	var ret any
	var err error
	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		// If client set new value.
		if (settings == nil || !settings.IsServer()) && g.scaler != 0 && g.Value != nil {
			dt, err := g.Base().GetDataType(2)
			if err != nil {
				return nil, err
			}
			if dt == enums.DataTypeNone && g.Value != nil {
				dt, err = internal.GetDLMSDataType(reflect.TypeOf(g.Value))
				if err != nil {
					return nil, err
				}
				// If user has set initial value.
				if dt == enums.DataTypeString {
					dt = enums.DataTypeNone
				}
			}
			tmp := internal.AnyToDouble(g.Value) / g.Scaler()
			if dt != enums.DataTypeNone {
				return internal.Convert(tmp, dt)
			}
			return tmp, nil
		}
		return g.Value, nil
	case 3:
		data := types.NewGXByteBuffer()
		err = data.SetUint8(uint8(enums.DataTypeStructure))
		if err != nil {
			return nil, err
		}
		err = data.SetUint8(2)
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, data, enums.DataTypeInt8, g.scaler)
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, data, enums.DataTypeEnum, byte(g.Unit))
		if err != nil {
			return nil, err
		}
		return data.Array(), nil
	case 4:
		return g.Status, nil
	case 5:
		return *types.NewGXDateTimeFromTime(g.CaptureTime), nil
	}
	e.Error = enums.ErrorCodeReadWriteDenied
	return ret, err
}

// SetValue validates a complete protocol value before updating object state.
func (g *GXDLMSExtendedRegister) SetValue(conf *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	var err error
	switch e.Index {
	case 1:
		return cosemSetLogicalName(g.Base(), e)
	case 2:
		v := e.Value
		if !e.User && (conf == nil || !conf.IsServer()) {
			v, err = registerScaledValue(v, g.Scaler())
			if err != nil {
				break
			}
		}
		g.Value = v
	case 3:
		var exponent int8
		var unit enums.Unit
		exponent, unit, err = registerScalerUnit(e.Value)
		if err == nil {
			g.scaler = exponent
			g.Unit = unit
		}
	case 4:
		g.Status = e.Value
	case 5:
		var dt types.GXDateTime
		dt, err = registerAccountDate(conf, e.Value)
		if err == nil {
			g.CaptureTime = dt.Value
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

// Load restores the reference-compatible XML fields.
func (g *GXDLMSExtendedRegister) Load(reader *GXXmlReader) error {
	var err error
	ret, err := reader.ReadElementContentAsInt("Unit", 0)
	if err != nil {
		return err
	}
	g.Unit = enums.Unit(ret)
	multiplier, err := reader.ReadElementContentAsDouble("Scaler", 1)
	if err != nil {
		return err
	}
	g.SetScaler(multiplier)
	g.Value, err = reader.ReadElementContentAsObject("Value", nil, g, 2)
	if err != nil {
		return err
	}
	g.Status, err = reader.ReadElementContentAsObject("Status", nil, g, 4)
	if err != nil {
		return err
	}
	dt, err := reader.ReadElementContentAsDateTime("CaptureTime", nil)
	if err != nil {
		return err
	}
	g.CaptureTime = dt.Value
	return err
}

// Save writes the reference-compatible XML fields.
func (g *GXDLMSExtendedRegister) Save(writer *GXXmlWriter) error {
	err := writer.WriteElementString("Unit", int(g.Unit))
	if err != nil {
		return err
	}
	err = writer.WriteElementStringDouble("Scaler", g.Scaler(), 1)
	if err != nil {
		return err
	}
	dt, err := g.GetDataType(2)
	if err != nil {
		return err
	}
	udt := g.GetUIDataType(2)
	err = writer.WriteElementObject("Value", g.Value, dt, udt)
	if err != nil {
		return err
	}
	dt, err = g.GetDataType(4)
	if err != nil {
		return err
	}
	udt = g.GetUIDataType(4)
	err = writer.WriteElementObject("Status", g.Status, dt, udt)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("CaptureTime", *types.NewGXDateTimeFromTime(g.CaptureTime))
	if err != nil {
		return err
	}
	return err
}

// PostLoad resolves references after XML loading.
func (g *GXDLMSExtendedRegister) PostLoad(reader *GXXmlReader) error {
	return nil
}

// GetUIDataType returns the presentation type for an attribute.
func (g *GXDLMSExtendedRegister) GetUIDataType(index int) enums.DataType {
	if index == 5 {
		return enums.DataTypeDateTime
	}
	return g.Base().GetUIDataType(index)
}

// GetValues returns the current attributes in protocol order.
func (g *GXDLMSExtendedRegister) GetValues() []any {
	return []any{g.LogicalName(), g.Value, []any{g.Scaler(), g.Unit}, g.Status, g.CaptureTime}
}

// IsRead reports whether a readable attribute has already been retrieved.
func (g *GXDLMSExtendedRegister) IsRead(index int) bool {
	if index == 3 {
		return g.Unit != 0
	}
	return g.Base().IsRead(index)
}

// GetDataType returns the wire type or an invalid-index error.
func (g *GXDLMSExtendedRegister) GetDataType(index int) (enums.DataType, error) {
	if index == 1 {
		return enums.DataTypeOctetString, nil
	}
	if index == 2 {
		return registerInferredType(g.Base(), 2, g.Value)
	}
	if index == 3 {
		return enums.DataTypeArray, nil
	}
	if index == 4 {
		return registerInferredType(g.Base(), index, g.Status)
	}
	if index == 5 {
		return enums.DataTypeOctetString, nil
	}
	return enums.DataTypeNone, dlmserrors.ErrInvalidAttributeIndex
}

// NewGXDLMSExtendedRegister creates a new extended register object instance.
//
// The function validates `ln` before creating the object.
// `ln` is the Logical Name and `sn` is the Short Name of the object.
func NewGXDLMSExtendedRegister(ln string, sn int16) (*GXDLMSExtendedRegister, error) {
	err := ValidateLogicalName(ln)
	if err != nil {
		return nil, err
	}
	return &GXDLMSExtendedRegister{
		GXDLMSObject: GXDLMSObject{
			objectType:  enums.ObjectTypeExtendedRegister,
			logicalName: ln,
			ShortName:   sn,
		},
	}, nil
}

// GetMaxSupportedVersion returns the supported COSEM class version.
func (g *GXDLMSExtendedRegister) GetMaxSupportedVersion() int { return 0 }
