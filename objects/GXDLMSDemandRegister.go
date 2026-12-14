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
	"golang.org/x/text/language"
)

// GXDLMSDemandRegister represents the corresponding COSEM account or register interface.
type GXDLMSDemandRegister struct {
	GXDLMSObject
	scaler int8

	// CurrentAverageValue current average value of COSEM Data object.
	CurrentAverageValue any

	// LastAverageValue last average value of COSEM Data object.
	LastAverageValue any

	// Unit unit of COSEM Register object.
	Unit enums.Unit

	// Status provides Demand register specific status information.
	Status any

	// Capture time of COSEM Register object.
	CaptureTime *types.GXDateTime

	// Current start time of COSEM Register object.
	StartTimeCurrent *types.GXDateTime

	// Period period is the interval between two successive updates of the Last Average Value.
	// (NumberOfPeriods * Period is the denominator for the calculation of the demand).
	Period uint32

	// NumberOfPeriods the number of periods used to calculate the LastAverageValue.
	// NumberOfPeriods >= 1 NumberOfPeriods > 1 indicates that the LastAverageValue represents �sliding demand�.
	// NumberOfPeriods = 1 indicates that the LastAverageValue represents "block demand".
	// The behaviour of the meter after writing a new value to this attribute shall be
	// specified by the manufacturer.
	NumberOfPeriods uint16
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSDemandRegister) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// Scaler returns the scaler of COSEM Register object.
func (g *GXDLMSDemandRegister) Scaler() float64 {
	return math.Pow(10, float64(g.scaler))
}

// SetScaler sets the scaler of COSEM Register object.
func (g *GXDLMSDemandRegister) SetScaler(value float64) {
	g.scaler = int8(math.Round(math.Log10(value)))
}

// GetAttributeIndexToRead returns the collection of attributes to read.
// If attribute is static and already read or device is returned HW error it is not returned.
//
// Parameters:
//
//	all: All items are returned even if they are read already.
//
// Returns:
//
//	Collection of attributes to read.
func (g *GXDLMSDemandRegister) GetAttributeIndexToRead(all bool) []int {
	var attributes []int
	// LN is static and read only once.
	if all || g.LogicalName() == "" {
		attributes = append(attributes, 1)
	}
	// Scaler and Unit
	if all || !g.IsRead(4) {
		attributes = append(attributes, 4)
	}
	// CurrentAverageValue
	if all || g.CanRead(2) {
		attributes = append(attributes, 2)
	}
	// LastAverageValue
	if all || g.CanRead(3) {
		attributes = append(attributes, 3)
	}
	// Status
	if all || g.CanRead(5) {
		attributes = append(attributes, 5)
	}
	// CaptureTime
	if all || g.CanRead(6) {
		attributes = append(attributes, 6)
	}
	// StartTimeCurrent
	if all || g.CanRead(7) {
		attributes = append(attributes, 7)
	}
	// Period
	if all || g.CanRead(8) {
		attributes = append(attributes, 8)
	}
	// NumberOfPeriods
	if all || g.CanRead(9) {
		attributes = append(attributes, 9)
	}
	return attributes
}

// GetNames returns the names of attribute indexes.
func (g *GXDLMSDemandRegister) GetNames() []string {
	return cosemNames(g.Base(), "LogicalNameTxt", "CosemAccountRegisterCurrentAverageValue", "CosemAccountRegisterLastAverageValue", "CosemAccountRegisterScalerandUnit", "CosemAccountRegisterStatus", "CosemAccountRegisterCaptureTime", "CosemAccountRegisterStartTimeCurrent", "CosemAccountRegisterPeriod", "CosemAccountRegisterNumberOfPeriods")
}

// GetMethodNames returns the names of method indexes.
func (g *GXDLMSDemandRegister) GetMethodNames() []string {
	return cosemNames(g.Base(), "CosemAccountRegisterReset", "CosemAccountRegisterNextperiod")
}

// GetAttributeCount returns the amount of attributes.
//
// Returns:
//
//	Count of attributes.
func (g *GXDLMSDemandRegister) GetAttributeCount() int {
	return 9
}

// GetMethodCount returns the amount of methods.
func (g *GXDLMSDemandRegister) GetMethodCount() int {
	return 2
}

// GetValue returns the returns value of given attribute.
// settings: DLMS settings.
// e: Get parameters.
//
//	Returns:
//	    Value of the attribute index.
func (g *GXDLMSDemandRegister) GetValue(settings *settings.GXDLMSSettings,
	e *internal.ValueEventArgs) (any, error) {
	var ret any
	var err error
	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		// If client set new value.
		if (settings == nil || !settings.IsServer()) && g.scaler != 0 && g.CurrentAverageValue != nil {
			dt, _ := g.Base().GetDataType(2)
			if dt == enums.DataTypeNone {
				dt, _ = internal.GetDLMSDataType(reflect.TypeOf(g.CurrentAverageValue))
				// If user has set initial value.
				if dt == enums.DataTypeString {
					dt = enums.DataTypeNone
				}
			}
			tmp := internal.AnyToDouble(g.CurrentAverageValue) / g.Scaler()
			if dt != enums.DataTypeNone {
				return internal.Convert(tmp, dt)
			}
			return tmp, nil
		}
		ret = g.CurrentAverageValue
	case 3:
		//If client set new value.
		if (settings == nil || !settings.IsServer()) && g.Scaler() != 1 && g.LastAverageValue != nil {
			dt, _ := g.Base().GetDataType(3)
			if dt == enums.DataTypeNone && g.LastAverageValue != nil {
				dt, _ = internal.GetDLMSDataType(reflect.TypeOf(g.LastAverageValue))
				// If user has set initial value.
				if dt == enums.DataTypeString {
					dt = enums.DataTypeNone
				}
			}
			ret = internal.AnyToDouble(g.LastAverageValue) / g.Scaler()
			if dt != enums.DataTypeNone {
				ret, err = internal.Convert(ret, dt)
			}
		} else {
			ret = g.LastAverageValue
		}
	case 4:
		var err error
		e.ByteArray = true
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
		err = internal.SetData(settings, data, enums.DataTypeEnum, uint8(g.Unit))
		if err != nil {
			return nil, err
		}
		ret = data.Array()
	case 5:
		ret = g.Status
	case 6:
		if g.CaptureTime == nil {
			ret = []byte{}
		} else {
			ret = *g.CaptureTime
		}
	case 7:
		if g.StartTimeCurrent == nil {
			ret = []byte{}
		} else {
			ret = *g.StartTimeCurrent
		}
	case 8:
		ret = g.Period
	case 9:
		ret = g.NumberOfPeriods
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
	}
	return ret, err
}

// SetValue returns the set value of given attribute.
// When raw parameter us not used example register multiplies value by scalar.
//
// Parameters:
//
//	settings: DLMS settings.
//	e: Set parameters.
func (g *GXDLMSDemandRegister) SetValue(conf *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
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
		g.CurrentAverageValue = v
	case 3:
		v := e.Value
		if !e.User && (conf == nil || !conf.IsServer()) {
			v, err = registerScaledValue(v, g.Scaler())
			if err != nil {
				break
			}
		}
		g.LastAverageValue = v
	case 4:
		var exponent int8
		var unit enums.Unit
		exponent, unit, err = registerScalerUnit(e.Value)
		if err == nil {
			g.scaler = exponent
			g.Unit = unit
		}
	case 5:
		g.Status = e.Value
	case 6, 7:
		var dt types.GXDateTime
		dt, err = registerAccountDate(conf, e.Value)
		if err == nil {
			if e.Index == 6 {
				g.CaptureTime = &dt
			} else {
				g.StartTimeCurrent = &dt
			}
		}
	case 8:
		var v uint64
		v, err = cosemUint(e.Value, 32)
		if err == nil {
			g.Period = uint32(v)
		}
	case 9:
		var v uint64
		v, err = cosemUint(e.Value, 16)
		if err == nil {
			g.NumberOfPeriods = uint16(v)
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

// Invoke returns the invokes method.
//
// Parameters:
//
//	settings: DLMS settings.
//	e: Invoke parameters.
func (g *GXDLMSDemandRegister) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	// Resets the value to the default value. The default value is an instance specific constant.
	switch e.Index {
	case 1:
		g.CurrentAverageValue = nil
		g.LastAverageValue = nil
		g.CaptureTime = types.NewGXDateTimeFromTime(time.Now())
		g.StartTimeCurrent = g.CaptureTime

	case 2:
		g.LastAverageValue = g.CurrentAverageValue
		g.CurrentAverageValue = nil
		g.CaptureTime = types.NewGXDateTimeFromTime(time.Now())
		g.StartTimeCurrent = g.CaptureTime

	default:
		e.Error = enums.ErrorCodeReadWriteDenied
	}
	return nil, nil
}

// Load returns the load object content from XML.
//
// Parameters:
//
//	reader: XML reader.
func (g *GXDLMSDemandRegister) Load(reader *GXXmlReader) error {
	var err error
	g.CurrentAverageValue, err = reader.ReadElementContentAsObject("CurrentAverageValue", nil, g, 2)
	if err != nil {
		return err
	}
	g.LastAverageValue, err = reader.ReadElementContentAsObject("LastAverageValue", nil, g, 3)
	if err != nil {
		return err
	}
	multiplier, err := reader.ReadElementContentAsDouble("Scaler", 1)
	if err != nil {
		return err
	}
	g.SetScaler(multiplier)
	ret, err := reader.ReadElementContentAsInt("Unit", 0)
	if err != nil {
		return err
	}
	g.Unit = enums.Unit(ret)
	g.Status, err = reader.ReadElementContentAsObject("Status", nil, g, 5)
	if err != nil {
		return err
	}
	str, err := reader.ReadElementContentAsString("CaptureTime", "")
	if err != nil {
		return err
	}
	if str == "" {
		g.CaptureTime = nil
	} else {
		g.CaptureTime, err = types.NewGXDateTimeFromString(str, &language.AmericanEnglish)
		if err != nil {
			return err
		}
	}
	str, err = reader.ReadElementContentAsString("StartTimeCurrent", "")
	if err != nil {
		return err
	}
	if str == "" {
		g.StartTimeCurrent = nil
	} else {
		g.StartTimeCurrent, err = types.NewGXDateTimeFromString(str, &language.AmericanEnglish)
		if err != nil {
			return err
		}
	}
	ret, err = reader.ReadElementContentAsInt("Period", 0)
	if err != nil {
		return err
	}
	g.Period = uint32(ret)
	ret, err = reader.ReadElementContentAsInt("NumberOfPeriods", 0)
	if err != nil {
		return err
	}
	g.NumberOfPeriods = uint16(ret)
	return err
}

// Save returns the save object content to XML.
//
// Parameters:
//
//	writer: XML writer.
func (g *GXDLMSDemandRegister) Save(writer *GXXmlWriter) error {
	dt, err := g.GetDataType(2)
	if err != nil {
		return err
	}
	err = writer.WriteElementObject("CurrentAverageValue", g.CurrentAverageValue, dt, enums.DataTypeNone)
	if err != nil {
		return err
	}
	dt, err = internal.GetDLMSDataType(reflect.TypeOf(g.LastAverageValue))
	if err != nil {
		return err
	}
	err = writer.WriteElementObject("LastAverageValue", g.LastAverageValue, dt, enums.DataTypeNone)
	if err != nil {
		return err
	}
	err = writer.WriteElementStringDouble("Scaler", g.Scaler(), 1)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("Unit", int(g.Unit))
	if err != nil {
		return err
	}
	dt, err = internal.GetDLMSDataType(reflect.TypeOf(g.Status))
	if err != nil {
		return err
	}
	err = writer.WriteElementObject("Status", g.Status, dt, enums.DataTypeNone)
	if err != nil {
		return err
	}
	err = registerAccountWriteDate(writer, "CaptureTime", g.CaptureTime)
	if err != nil {
		return err
	}
	err = registerAccountWriteDate(writer, "StartTimeCurrent", g.StartTimeCurrent)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("Period", g.Period)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("NumberOfPeriods", g.NumberOfPeriods)
	if err != nil {
		return err
	}
	return err
}

// PostLoad returns the handle actions after Load.
//
// Parameters:
//
//	reader: XML reader.
func (g *GXDLMSDemandRegister) PostLoad(reader *GXXmlReader) error {
	return nil
}

// IsRead returns the is attribute read.
//
// Parameters:
//
//	index: Attribute index to read.
//
// Returns:
//
//	Returns true if attribute is read.
func (g *GXDLMSDemandRegister) IsRead(index int) bool {
	if index == 4 {
		return g.Unit != enums.UnitNone
	}
	return g.Base().IsRead(index)
}

// GetValues returns an array containing the object's current attribute values.
func (g *GXDLMSDemandRegister) GetValues() []any {
	return []any{g.LogicalName(), g.CurrentAverageValue, g.LastAverageValue, types.GXStructure{g.Scaler(), g.Unit},
		g.Status, g.CaptureTime, g.StartTimeCurrent, g.Period, g.NumberOfPeriods,
	}
}

// GetUIDataType returns the UI data type of selected index.
//
// Parameters:
//
//	index: Attribute index of the object.
//
// Returns:
//
//	UI data type of the object.
func (g *GXDLMSDemandRegister) GetUIDataType(index int) enums.DataType {
	if index == 6 || index == 7 {
		return enums.DataTypeDateTime
	}
	return g.Base().GetUIDataType(index)
}

// GetDataType returns the device data type of selected attribute index.
//
// Parameters:
//
//	index: Attribute index of the object.
//
// Returns:
//
//	Device data type of the object.
func (g *GXDLMSDemandRegister) GetDataType(index int) (enums.DataType, error) {
	var err error
	var dt enums.DataType
	switch index {
	case 1:
		dt = enums.DataTypeOctetString
	case 2:
		dt, err = g.Base().GetDataType(index)
		if err != nil {
			return enums.DataTypeNone, err
		}
		if dt == enums.DataTypeNone && g.CurrentAverageValue != nil {
			dt, err = internal.GetDLMSDataType(reflect.TypeOf(g.CurrentAverageValue))
			if err != nil {
				return enums.DataTypeNone, err
			}
		}
	case 3:
		dt, err = g.Base().GetDataType(index)
		if err != nil {
			return enums.DataTypeNone, err
		}
		if dt == enums.DataTypeNone && g.LastAverageValue != nil {
			dt, err = internal.GetDLMSDataType(reflect.TypeOf(g.LastAverageValue))
			if err != nil {
				return enums.DataTypeNone, err
			}
		}
	case 4:
		dt = enums.DataTypeArray
	case 5:
		dt, err = g.Base().GetDataType(index)
		if err != nil {
			return enums.DataTypeNone, err
		}
		if dt == enums.DataTypeNone && g.Status != nil {
			dt, err = internal.GetDLMSDataType(reflect.TypeOf(g.Status))
			if err != nil {
				return enums.DataTypeNone, err
			}
		}
	case 6:
		dt = enums.DataTypeOctetString
	case 7:
		dt = enums.DataTypeOctetString
	case 8:
		dt = enums.DataTypeUint32
	case 9:
		dt = enums.DataTypeUint16
	default:
		return 0, dlmserrors.ErrInvalidAttributeIndex
	}
	return dt, nil
}

// Reset returns the reset value.
//
// Parameters:
//
//	client: DLMS client.
//
// Returns:
//
//	Action bytes.
func (g *GXDLMSDemandRegister) Reset(client IGXDLMSClient) ([][]uint8, error) {
	return client.Method(g, 1, int8(0), enums.DataTypeInt8)
}

// NextPeriod returns the closes the current period and starts a new one.
//
// Parameters:
//
//	client: DLMS client.
//
// Returns:
//
//	Action bytes.
func (g *GXDLMSDemandRegister) NextPeriod(client IGXDLMSClient) ([][]uint8, error) {
	return client.Method(g, 2, int8(0), enums.DataTypeInt8)
}

// NewGXDLMSDemandRegister creates a new demand register object instance.
//
// The function validates `ln` before creating the object.
// `ln` is the Logical Name and `sn` is the Short Name of the object.
func NewGXDLMSDemandRegister(ln string, sn int16) (*GXDLMSDemandRegister, error) {
	err := ValidateLogicalName(ln)
	if err != nil {
		return nil, err
	}
	return &GXDLMSDemandRegister{
		GXDLMSObject: GXDLMSObject{
			objectType:  enums.ObjectTypeDemandRegister,
			logicalName: ln,
			ShortName:   sn,
		},
	}, nil
}

// GetMaxSupportedVersion returns the supported COSEM class version.
func (g *GXDLMSDemandRegister) GetMaxSupportedVersion() int { return 0 }
