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
	"encoding/hex"
	"strconv"
	"strings"
	"time"

	"github.com/Gurux/gxdlms-go/dlmserrors"
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
)

// GXDLMSSensorManager models the version-zero COSEM measurement interface.
type GXDLMSSensorManager struct {
	GXDLMSObject
	// SerialNumber identifies the sensor as octets.
	SerialNumber []byte
	// MetrologicalIDentification contains calibration identification octets.
	MetrologicalIDentification []byte
	// OutputType identifies the sensor electrical output.
	OutputType enums.SensorOutputType
	// AdjustmentMethod describes adjustment as octets.
	AdjustmentMethod []byte
	// SealingMethod identifies the physical or electronic seal.
	SealingMethod enums.SensorSealingMethod
	// RawValue is the most recently captured physical value.
	RawValue any
	// Scaler is the signed base-ten exponent for RawValue.
	Scaler int8
	// Unit identifies the engineering unit of RawValue.
	Unit enums.Unit
	// Status is the instance-specific capture status.
	Status any
	// CaptureTime records when RawValue was captured.
	CaptureTime *types.GXDateTime
	// RawValueThresholds defines thresholds for the unprocessed value.
	RawValueThresholds []any
	// RawValueActions pairs up/down scripts for raw thresholds.
	RawValueActions []GXDLMSActionSet
	// ProcessedValue identifies the object attribute containing the processed value.
	ProcessedValue GXDLMSMonitoredValue
	// ProcessedValueThresholds defines thresholds for the processed value.
	ProcessedValueThresholds []any
	// ProcessedValueActions pairs up/down scripts for processed thresholds.
	ProcessedValueActions []GXDLMSActionSet
	// DefaultRawValue is restored by the reset action.
	DefaultRawValue any
}

// Base returns common identity and access metadata.
func (g *GXDLMSSensorManager) Base() *GXDLMSObject { return &g.GXDLMSObject }

// GetAttributeCount returns the supported attribute count.
func (g *GXDLMSSensorManager) GetAttributeCount() int { return 15 }

// GetMethodCount returns the supported action count.
func (g *GXDLMSSensorManager) GetMethodCount() int { return 1 }

// GetMaxSupportedVersion returns the highest implemented interface version.
func (g *GXDLMSSensorManager) GetMaxSupportedVersion() int { return 0 }

// GetNames returns localized attribute names.
func (g *GXDLMSSensorManager) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemSerialNumber", "CosemMetrologicalIdentification", "CosemOutputType", "CosemAdjustmentMethod", "CosemSealingMethod", "CosemRawValue", "CosemScalerUnit", "CosemMeasurementStatus", "CosemCaptureTime", "CosemRawValueThresholds", "CosemRawValueActions", "CosemProcessedValue", "CosemProcessedValueThresholds", "CosemProcessedValueActions")
}

// GetMethodNames returns localized action names.
func (g *GXDLMSSensorManager) GetMethodNames() []string {
	return cosemNames(&g.GXDLMSObject, "ResetLabel")
}

// GetAttributeIndexToRead selects readable attributes that need refreshing.
func (g *GXDLMSSensorManager) GetAttributeIndexToRead(all bool) []int {
	return cosemReadIndices(g, all)
}

// PostLoad completes XML restoration; attribute references retain their class and logical name.
func (g *GXDLMSSensorManager) PostLoad(r *GXXmlReader) error { return nil }

// Reset builds request frames for the remote device action.
func (g *GXDLMSSensorManager) Reset(client IGXDLMSClient) ([][]byte, error) {
	return client.Method(g, 1, int8(0), enums.DataTypeInt8)
}

// NewGXDLMSSensorManager constructs a measurement interface with validated identity and protocol defaults.
func NewGXDLMSSensorManager(ln string, sn int16) (*GXDLMSSensorManager, error) {
	if ln == "" {
		ln = "0.0.0.0.0.0"
	}
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSSensorManager{GXDLMSObject: GXDLMSObject{objectType: enums.ObjectTypeSensorManager, logicalName: ln, ShortName: sn}, SerialNumber: []byte{}, MetrologicalIDentification: []byte{}, AdjustmentMethod: []byte{}, Unit: enums.UnitNone, CaptureTime: &types.GXDateTime{}, RawValueThresholds: []any{}, RawValueActions: []GXDLMSActionSet{}, ProcessedValue: GXDLMSMonitoredValue{LogicalName: "0.0.0.0.0.0"}, ProcessedValueThresholds: []any{}, ProcessedValueActions: []GXDLMSActionSet{}}, nil
}

// GetValues returns typed attributes in normative order.
func (g *GXDLMSSensorManager) GetValues() []any {
	return []any{g.LogicalName(), g.SerialNumber, g.MetrologicalIDentification, g.OutputType, g.AdjustmentMethod, g.SealingMethod, g.RawValue, []any{g.Scaler, g.Unit}, g.Status, g.CaptureTime, g.RawValueThresholds, g.RawValueActions, g.ProcessedValue, g.ProcessedValueThresholds, g.ProcessedValueActions}
}

// GetDataType returns fixed or instance-configured CHOICE wire types.
func (g *GXDLMSSensorManager) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1, 2, 3, 5:
		return enums.DataTypeOctetString, nil
	case 4, 6:
		return enums.DataTypeEnum, nil
	case 7, 9:
		dt, err := g.GXDLMSObject.GetDataType(index)
		if err != nil {
			return dt, err
		}
		if dt != enums.DataTypeNone {
			return dt, nil
		}
		if index == 7 {
			return lpwanType(g.RawValue)
		}
		return lpwanType(g.Status)
	case 8, 13:
		return enums.DataTypeStructure, nil
	case 10:
		return enums.DataTypeDateTime, nil
	case 11, 12, 14, 15:
		return enums.DataTypeArray, nil
	}
	return enums.DataTypeNone, dlmserrors.ErrInvalidAttributeIndex
}

// sensorActionValues preserves the two nested script structures in each action row.
func sensorActionValues(actions []GXDLMSActionSet) (types.GXArray, error) {
	values := make(types.GXArray, len(actions))
	for i, action := range actions {
		up, err := helpers.LogicalNameToBytes(action.ActionUp.LogicalName)
		if err != nil {
			return nil, err
		}
		down, err := helpers.LogicalNameToBytes(action.ActionDown.LogicalName)
		if err != nil {
			return nil, err
		}
		values[i] = types.GXStructure{types.GXStructure{up, action.ActionUp.ScriptSelector}, types.GXStructure{down, action.ActionDown.ScriptSelector}}
	}
	return values, nil
}
func sensorDecodeActions(value any) ([]GXDLMSActionSet, error) {
	a, err := cosemArray(value)
	if err != nil {
		return nil, err
	}
	actions := make([]GXDLMSActionSet, len(a))
	for i, row := range a {
		fields, err := cosemStructure(row, 2)
		if err != nil {
			return nil, err
		}
		for j, dst := range []*GXDLMSActionItem{&actions[i].ActionUp, &actions[i].ActionDown} {
			f, err := cosemStructure(fields[j], 2)
			if err != nil {
				return nil, err
			}
			ln, err := helpers.ToLogicalName(f[0])
			if err != nil {
				return nil, err
			}
			n, err := cosemUint(f[1], 16)
			if err != nil {
				return nil, err
			}
			dst.LogicalName = ln
			dst.ScriptSelector = uint16(n)
		}
	}
	return actions, nil
}

// processedValues preserves the unsigned class ID and signed attribute index.
func (g *GXDLMSSensorManager) processedValues() (types.GXStructure, error) {
	b, err := helpers.LogicalNameToBytes(g.ProcessedValue.LogicalName)
	if err != nil {
		return nil, err
	}
	return types.GXStructure{uint16(g.ProcessedValue.ObjectType), b, g.ProcessedValue.AttributeIndex}, nil
}
func sensorDecodeProcessed(value any) (GXDLMSMonitoredValue, error) {
	result := GXDLMSMonitoredValue{LogicalName: "0.0.0.0.0.0"}
	if value == nil {
		return result, nil
	}
	a, err := cosemStructure(value, 3)
	if err != nil {
		return result, err
	}
	id, err := cosemUint(a[0], 16)
	if err != nil {
		return result, err
	}
	ln, err := helpers.ToLogicalName(a[1])
	if err != nil {
		return result, err
	}
	index, err := cosemInt(a[2], 8)
	if err != nil {
		return result, err
	}
	return GXDLMSMonitoredValue{ObjectType: enums.ObjectType(id), LogicalName: ln, AttributeIndex: int8(index)}, nil
}

// nativeValue returns nested typed values for wire and XML encoders.
func (g *GXDLMSSensorManager) nativeValue(index int) (any, error) {
	switch index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		return g.SerialNumber, nil
	case 3:
		return g.MetrologicalIDentification, nil
	case 4:
		return types.GXEnum{Value: uint8(g.OutputType)}, nil
	case 5:
		return g.AdjustmentMethod, nil
	case 6:
		return types.GXEnum{Value: uint8(g.SealingMethod)}, nil
	case 7:
		return g.RawValue, nil
	case 8:
		return types.GXStructure{g.Scaler, types.GXEnum{Value: uint8(g.Unit)}}, nil
	case 9:
		return g.Status, nil
	case 10:
		return g.CaptureTime, nil
	case 11:
		return types.GXArray(g.RawValueThresholds), nil
	case 12:
		return sensorActionValues(g.RawValueActions)
	case 13:
		return g.processedValues()
	case 14:
		return types.GXArray(g.ProcessedValueThresholds), nil
	case 15:
		return sensorActionValues(g.ProcessedValueActions)
	}
	return nil, dlmserrors.ErrInvalidAttributeIndex
}

// GetValue reads scalar attributes and encodes exact nested action/reference structures.
func (g *GXDLMSSensorManager) GetValue(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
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
		return lpwanEncode(s, dt, v)
	}
	return v, nil
}

// SetValue validates composite rows atomically before committing an attribute.
func (g *GXDLMSSensorManager) SetValue(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	var err error
	switch e.Index {
	case 1:
		return cosemSetLogicalName(&g.GXDLMSObject, e)
	case 2, 3, 5:
		var v []byte
		v, err = cosemBytes(e.Value)
		if err == nil {
			switch e.Index {
			case 2:
				g.SerialNumber = v
			case 3:
				g.MetrologicalIDentification = v
			case 5:
				g.AdjustmentMethod = v
			}
		}
	case 4, 6:
		var v uint64
		v, err = cosemUint(e.Value, 8)
		if err == nil {
			if e.Index == 4 {
				g.OutputType = enums.SensorOutputType(v)
			} else {
				g.SealingMethod = enums.SensorSealingMethod(v)
			}
		}
	case 7:
		g.RawValue = e.Value
	case 8:
		var a []any
		a, err = cosemStructure(e.Value, 2)
		if err == nil {
			var sc int64
			var unit uint64
			sc, err = cosemInt(a[0], 8)
			if err == nil {
				unit, err = cosemUint(a[1], 8)
			}
			if err == nil {
				g.Scaler = int8(sc)
				g.Unit = enums.Unit(unit)
			}
		}
	case 9:
		g.Status = e.Value
	case 10:
		var v *types.GXDateTime
		value := e.Value
		if data, ok := value.([]byte); ok {
			value, err = internal.ChangeTypeFromByteArray(s, data, enums.DataTypeDateTime)
		}
		if err == nil {
			v, err = lpwanDecode[*types.GXDateTime](value)
		}
		if err == nil {
			g.CaptureTime = v
		}
	case 11, 14:
		var a []any
		a, err = cosemArray(e.Value)
		if err == nil {
			v := append([]any{}, a...)
			if e.Index == 11 {
				g.RawValueThresholds = v
			} else {
				g.ProcessedValueThresholds = v
			}
		}
	case 12, 15:
		var v []GXDLMSActionSet
		v, err = sensorDecodeActions(e.Value)
		if err == nil {
			if e.Index == 12 {
				g.RawValueActions = v
			} else {
				g.ProcessedValueActions = v
			}
		}
	case 13:
		var v GXDLMSMonitoredValue
		v, err = sensorDecodeProcessed(e.Value)
		if err == nil {
			g.ProcessedValue = v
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

// Invoke restores the configured default raw value and records the local capture time.
func (g *GXDLMSSensorManager) Invoke(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	if e.Index == 1 {
		g.RawValue = g.DefaultRawValue
		g.CaptureTime = types.NewGXDateTimeFromTime(time.Now())
	} else {
		e.Error = enums.ErrorCodeReadWriteDenied
	}
	return nil, nil
}

// Save writes C#-compatible XML including CHOICE thresholds and nested scripts.
func (g *GXDLMSSensorManager) Save(w *GXXmlWriter) error {
	dt, err := lpwanType(g.DefaultRawValue)
	if err != nil {
		return err
	}
	if err = lpwanWriteXML(w, "DefaultRawValue", g.DefaultRawValue, dt, dt); err != nil {
		return err
	}
	for _, p := range []struct {
		name  string
		value any
	}{{"SerialNumber", types.ToHex(g.SerialNumber, false)}, {"MetrologicalIdentification", types.ToHex(g.MetrologicalIDentification, false)}, {"OutputType", uint8(g.OutputType)}, {"AdjustmentMethod", types.ToHex(g.AdjustmentMethod, false)}, {"SealingMethod", uint8(g.SealingMethod)}} {
		if err = w.WriteElementString(p.name, p.value); err != nil {
			return err
		}
	}
	dt, err = g.GetDataType(7)
	if err != nil {
		return err
	}
	if err = lpwanWriteXML(w, "RawValue", g.RawValue, dt, g.GetUIDataType(7)); err != nil {
		return err
	}
	if err = w.WriteElementString("Scaler", g.Scaler); err != nil {
		return err
	}
	if err = w.WriteElementString("Unit", uint8(g.Unit)); err != nil {
		return err
	}
	for _, p := range []struct {
		name  string
		index int
	}{{"Status", 9}, {"CaptureTime", 10}, {"RawValueThresholds", 11}, {"RawValueActions", 12}, {"ProcessedValue", 13}, {"ProcessedValueThresholds", 14}, {"ProcessedValueActions", 15}} {
		v, err := g.nativeValue(p.index)
		if err != nil {
			return err
		}
		dt, err := g.GetDataType(p.index)
		if err != nil {
			return err
		}
		if err = lpwanWriteXML(w, p.name, v, dt, g.GetUIDataType(p.index)); err != nil {
			return err
		}
	}
	return nil
}

// Load validates C# XML state and preserves instance-specific raw/status types.
func (g *GXDLMSSensorManager) Load(r *GXXmlReader) error {
	v, err := r.ReadElementContentAsObject("DefaultRawValue", nil, nil, 0)
	if err != nil {
		return err
	}
	g.DefaultRawValue = v
	for _, p := range []struct {
		name  string
		index uint8
		bytes bool
	}{{"SerialNumber", 2, true}, {"MetrologicalIdentification", 3, true}, {"OutputType", 4, false}, {"AdjustmentMethod", 5, true}, {"SealingMethod", 6, false}} {
		s, err := r.ReadElementContentAsString(p.name, "")
		if err != nil {
			return err
		}
		var value any
		if p.bytes {
			b, err := hex.DecodeString(strings.ReplaceAll(s, " ", ""))
			if err != nil {
				return err
			}
			value = b
		} else {
			n, err := strconv.ParseUint(s, 10, 8)
			if err != nil {
				return err
			}
			value = n
		}
		if err = g.SetValue(nil, &internal.ValueEventArgs{Index: p.index, Value: value}); err != nil {
			return err
		}
	}
	v, err = r.ReadElementContentAsObject("RawValue", nil, g, 7)
	if err != nil {
		return err
	}
	g.RawValue = v
	sc, err := r.ReadElementContentAsInt("Scaler", 0)
	if err != nil {
		return err
	}
	unit, err := r.ReadElementContentAsInt("Unit", 0)
	if err != nil {
		return err
	}
	if err = g.SetValue(nil, &internal.ValueEventArgs{Index: 8, Value: types.GXStructure{sc, unit}}); err != nil {
		return err
	}
	for _, p := range []struct {
		name  string
		index uint8
	}{{"Status", 9}, {"CaptureTime", 10}, {"RawValueThresholds", 11}, {"RawValueActions", 12}, {"ProcessedValue", 13}, {"ProcessedValueThresholds", 14}, {"ProcessedValueActions", 15}} {
		def, err := g.nativeValue(int(p.index))
		if err != nil {
			return err
		}
		v, err := r.ReadElementContentAsObject(p.name, def, g, int(p.index))
		if err != nil {
			return err
		}
		if err = g.SetValue(nil, &internal.ValueEventArgs{Index: p.index, Value: v}); err != nil {
			return err
		}
	}
	return nil
}
