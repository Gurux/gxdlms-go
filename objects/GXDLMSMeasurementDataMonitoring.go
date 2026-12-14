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
	"strconv"

	"github.com/Gurux/gxdlms-go/dlmserrors"
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
)

// GXDLMSMeasurementDataMonitoring models the version-zero COSEM measurement interface.
type GXDLMSMeasurementDataMonitoring struct {
	GXDLMSObject
	// WaveformData holds homogeneous numeric samples in acquisition order.
	WaveformData types.GXArray
	// WaveformDataType preserves the numeric type of an empty compact array.
	WaveformDataType enums.DataType
	// TriggerTime is the unsigned microseconds-clock capture timestamp.
	TriggerTime uint64
	// TriggerSource identifies the capture origin and event cause.
	TriggerSource GXDLMSMeasurementTriggerSource
	// Status holds the companion-profile waveform status code.
	Status uint8
	// SamplingRate is the number of measurements per cycle.
	SamplingRate uint32
	// NumberOfSamplesBeforeTrigger is the retained sample count before capture.
	NumberOfSamplesBeforeTrigger uint32
	// NumberOfSamplesAfterTrigger is the retained sample count after capture.
	NumberOfSamplesAfterTrigger uint32
	// Unit identifies the engineering unit of scaled samples.
	Unit   enums.Unit
	scaler int8
	// ResetCapture lets a hosting application abort physical acquisition.
	ResetCapture func() bool
	// TriggerCapture lets a hosting application start physical acquisition.
	TriggerCapture func() bool
}

// Base returns common identity and access metadata.
func (g *GXDLMSMeasurementDataMonitoring) Base() *GXDLMSObject { return &g.GXDLMSObject }

// GetAttributeCount returns the supported attribute count.
func (g *GXDLMSMeasurementDataMonitoring) GetAttributeCount() int { return 9 }

// GetMethodCount returns the supported action count.
func (g *GXDLMSMeasurementDataMonitoring) GetMethodCount() int { return 2 }

// GetMaxSupportedVersion returns the highest implemented interface version.
func (g *GXDLMSMeasurementDataMonitoring) GetMaxSupportedVersion() int { return 0 }

// GetNames returns localized attribute names.
func (g *GXDLMSMeasurementDataMonitoring) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemMeasurementWaveformData", "CosemMeasurementTriggerTime", "CosemMeasurementTriggerSource", "CosemMeasurementStatus", "CosemMeasurementSamplingRate", "CosemMeasurementSamplesBefore", "CosemMeasurementSamplesAfter", "ScalerAndUnitLabel")
}

// GetMethodNames returns localized action names.
func (g *GXDLMSMeasurementDataMonitoring) GetMethodNames() []string {
	return cosemNames(&g.GXDLMSObject, "ResetLabel", "CosemMeasurementTrigger")
}

// GetAttributeIndexToRead selects readable attributes that need refreshing.
func (g *GXDLMSMeasurementDataMonitoring) GetAttributeIndexToRead(all bool) []int {
	return cosemReadIndices(g, all)
}

// PostLoad completes XML restoration; attribute references retain their class and logical name.
func (g *GXDLMSMeasurementDataMonitoring) PostLoad(r *GXXmlReader) error { return nil }

// Reset builds request frames for the remote device action.
func (g *GXDLMSMeasurementDataMonitoring) Reset(client IGXDLMSClient) ([][]byte, error) {
	return client.Method(g, 1, int8(0), enums.DataTypeInt8)
}

// Trigger builds request frames for the remote device action.
func (g *GXDLMSMeasurementDataMonitoring) Trigger(client IGXDLMSClient) ([][]byte, error) {
	return client.Method(g, 2, int8(0), enums.DataTypeInt8)
}

// NewGXDLMSMeasurementDataMonitoring constructs a measurement interface with validated identity and protocol defaults.
func NewGXDLMSMeasurementDataMonitoring(ln string, sn int16) (*GXDLMSMeasurementDataMonitoring, error) {
	if ln == "" {
		ln = "0.0.0.0.0.0"
	}
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSMeasurementDataMonitoring{GXDLMSObject: GXDLMSObject{objectType: enums.ObjectTypeMeasurementDataMonitoring, logicalName: ln, ShortName: sn}, WaveformData: types.GXArray{}, WaveformDataType: enums.DataTypeInt16}, nil
}

// GXDLMSMeasurementTriggerSource identifies the origin and companion-profile cause.
type GXDLMSMeasurementTriggerSource struct {
	// Origin distinguishes a remote request from a local script.
	Origin enums.MeasurementTriggerOrigin
	// Cause is zero for remote requests and profile-defined for local scripts.
	Cause uint16
}

// GetValues returns typed attributes in normative order.
func (g *GXDLMSMeasurementDataMonitoring) GetValues() []any {
	return []any{g.LogicalName(), g.WaveformData, g.TriggerTime, g.TriggerSource, g.Status, g.SamplingRate, g.NumberOfSamplesBeforeTrigger, g.NumberOfSamplesAfterTrigger, []any{g.Scaler(), g.Unit}}
}

// Scaler returns the engineering multiplier represented by the signed exponent.
func (g *GXDLMSMeasurementDataMonitoring) Scaler() float64 { return math.Pow10(int(g.scaler)) }

// SetScaler validates a positive integral power of ten and preserves state on failure.
func (g *GXDLMSMeasurementDataMonitoring) SetScaler(value float64) error {
	x := math.Log10(value)
	if math.IsNaN(x) || math.IsInf(x, 0) || x < -128 || x > 127 || math.Abs(x-math.Round(x)) > 1e-10 {
		return errLPWANInvalidValue
	}
	g.scaler = int8(math.Round(x))
	return nil
}

// SetWaveformDataType validates the numeric type retained for an empty waveform.
func (g *GXDLMSMeasurementDataMonitoring) SetWaveformDataType(dt enums.DataType) error {
	if !measurementSampleType(dt) {
		return errLPWANInvalidValue
	}
	g.WaveformDataType = dt
	return nil
}

// measurementSampleType recognizes the ten normative numeric alternatives.
func measurementSampleType(dt enums.DataType) bool {
	switch dt {
	case enums.DataTypeInt8, enums.DataTypeInt16, enums.DataTypeInt32, enums.DataTypeInt64, enums.DataTypeUint8, enums.DataTypeUint16, enums.DataTypeUint32, enums.DataTypeUint64, enums.DataTypeFloat32, enums.DataTypeFloat64:
		return true
	}
	return false
}

// GetDataType returns the normative A-XDR attribute type.
func (g *GXDLMSMeasurementDataMonitoring) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1:
		return enums.DataTypeOctetString, nil
	case 2:
		return enums.DataTypeCompactArray, nil
	case 3:
		return enums.DataTypeUint64, nil
	case 4, 9:
		return enums.DataTypeStructure, nil
	case 5:
		return enums.DataTypeEnum, nil
	case 6, 7, 8:
		return enums.DataTypeUint32, nil
	}
	return enums.DataTypeNone, dlmserrors.ErrInvalidAttributeIndex
}

// GetValue encodes waveform compact arrays and preserves numeric sample widths.
func (g *GXDLMSMeasurementDataMonitoring) GetValue(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		if !measurementSampleType(g.WaveformDataType) {
			e.Error = enums.ErrorCodeUnmatchedType
			return nil, errLPWANInvalidValue
		}
		contents := types.NewGXByteBuffer()
		for _, sample := range g.WaveformData {
			dt, err := lpwanType(sample)
			if err != nil || dt != g.WaveformDataType {
				e.Error = enums.ErrorCodeUnmatchedType
				return nil, errLPWANInvalidValue
			}
			v, err := lpwanEncode(s, dt, sample)
			if err != nil {
				return nil, err
			}
			if err = contents.Set(v[1:]); err != nil {
				return nil, err
			}
		}
		b := types.NewGXByteBuffer()
		if err := b.SetUint8(uint8(enums.DataTypeCompactArray)); err != nil {
			return nil, err
		}
		if err := b.SetUint8(uint8(g.WaveformDataType)); err != nil {
			return nil, err
		}
		if err := types.SetObjectCount(contents.Size(), b); err != nil {
			return nil, err
		}
		if err := b.Set(contents.Array()); err != nil {
			return nil, err
		}
		e.ByteArray = true
		return b.Array(), nil
	case 3:
		return g.TriggerTime, nil
	case 4:
		if g.TriggerSource.Origin > 1 {
			e.Error = enums.ErrorCodeUnmatchedType
			return nil, errLPWANInvalidValue
		}
		e.ByteArray = true
		return lpwanEncode(s, enums.DataTypeStructure, types.GXStructure{types.GXEnum{Value: uint8(g.TriggerSource.Origin)}, g.TriggerSource.Cause})
	case 5:
		return g.Status, nil
	case 6:
		return g.SamplingRate, nil
	case 7:
		return g.NumberOfSamplesBeforeTrigger, nil
	case 8:
		return g.NumberOfSamplesAfterTrigger, nil
	case 9:
		e.ByteArray = true
		return lpwanEncode(s, enums.DataTypeStructure, types.GXStructure{g.scaler, types.GXEnum{Value: uint8(g.Unit)}})
	}
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, dlmserrors.ErrInvalidAttributeIndex
}

// SetValue validates complete waveform and source structures before assignment.
func (g *GXDLMSMeasurementDataMonitoring) SetValue(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	var err error
	switch e.Index {
	case 1:
		return cosemSetLogicalName(&g.GXDLMSObject, e)
	case 2:
		var a []any
		a, err = cosemArray(e.Value)
		dt := g.WaveformDataType
		if err == nil {
			copy := make(types.GXArray, len(a))
			for i, sample := range a {
				var t enums.DataType
				t, err = lpwanType(sample)
				if err != nil || !measurementSampleType(t) {
					err = errLPWANInvalidValue
					break
				}
				if i == 0 {
					dt = t
				}
				if t != dt {
					err = errLPWANInvalidValue
					break
				}
				copy[i] = sample
			}
			if err == nil {
				g.WaveformData = copy
				g.WaveformDataType = dt
			}
		}
	case 3:
		var v uint64
		v, err = cosemUint(e.Value, 64)
		if err == nil {
			g.TriggerTime = v
		}
	case 4:
		var a []any
		a, err = cosemStructure(e.Value, 2)
		if err == nil {
			var origin, cause uint64
			origin, err = cosemUint(a[0], 8)
			if err == nil {
				cause, err = cosemUint(a[1], 16)
			}
			if err == nil && (origin > 1 || origin == 0 && cause != 0) {
				err = errLPWANInvalidValue
			}
			if err == nil {
				g.TriggerSource = GXDLMSMeasurementTriggerSource{enums.MeasurementTriggerOrigin(origin), uint16(cause)}
			}
		}
	case 5:
		var v uint64
		v, err = cosemUint(e.Value, 8)
		if err == nil {
			g.Status = uint8(v)
		}
	case 6, 7, 8:
		var v uint64
		v, err = cosemUint(e.Value, 32)
		if err == nil {
			switch e.Index {
			case 6:
				g.SamplingRate = uint32(v)
			case 7:
				g.NumberOfSamplesBeforeTrigger = uint32(v)
			case 8:
				g.NumberOfSamplesAfterTrigger = uint32(v)
			}
		}
	case 9:
		var a []any
		a, err = cosemStructure(e.Value, 2)
		if err == nil {
			var scaler int64
			var unit uint64
			scaler, err = cosemInt(a[0], 8)
			if err == nil {
				unit, err = cosemUint(a[1], 8)
			}
			if err == nil {
				g.scaler = int8(scaler)
				g.Unit = enums.Unit(unit)
			}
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

// Invoke delegates physical acquisition to configured host hooks.
func (g *GXDLMSMeasurementDataMonitoring) Invoke(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	accepted := false
	switch e.Index {
	case 1:
		accepted = g.ResetCapture != nil && g.ResetCapture()
	case 2:
		accepted = g.NumberOfSamplesBeforeTrigger != 0 && g.NumberOfSamplesAfterTrigger != 0 && g.TriggerCapture != nil && g.TriggerCapture()
	}
	if !accepted {
		e.Error = enums.ErrorCodeReadWriteDenied
	}
	return nil, nil
}

// Load restores numeric sample type, trigger metadata, and scale from C# XML.
func (g *GXDLMSMeasurementDataMonitoring) Load(r *GXXmlReader) error {
	dt, err := r.ReadElementContentAsInt("WaveformDataType", int(enums.DataTypeInt16))
	if err != nil {
		return err
	}
	if err = g.SetWaveformDataType(enums.DataType(dt)); err != nil {
		return err
	}
	v, err := r.ReadElementContentAsObject("WaveformData", types.GXArray{}, nil, 0)
	if err != nil {
		return err
	}
	if err = g.SetValue(nil, &internal.ValueEventArgs{Index: 2, Value: v}); err != nil {
		return err
	}
	s, err := r.ReadElementContentAsString("TriggerTime", "0")
	if err != nil {
		return err
	}
	g.TriggerTime, err = strconv.ParseUint(s, 10, 64)
	if err != nil {
		return err
	}
	origin, err := r.ReadElementContentAsInt("TriggerOrigin", 0)
	if err != nil {
		return err
	}
	cause, err := r.ReadElementContentAsInt("TriggerCause", 0)
	if err != nil {
		return err
	}
	if err = g.SetValue(nil, &internal.ValueEventArgs{Index: 4, Value: types.GXStructure{origin, cause}}); err != nil {
		return err
	}
	for _, p := range []struct {
		name  string
		index uint8
	}{{"Status", 5}, {"SamplingRate", 6}, {"NumberOfSamplesBeforeTrigger", 7}, {"NumberOfSamplesAfterTrigger", 8}} {
		n, err := r.ReadElementContentAsString(p.name, "0")
		if err != nil {
			return err
		}
		v, err := strconv.ParseUint(n, 10, 32)
		if err != nil {
			return err
		}
		if err = g.SetValue(nil, &internal.ValueEventArgs{Index: p.index, Value: v}); err != nil {
			return err
		}
	}
	sc, err := r.ReadElementContentAsInt("Scaler", 0)
	if err != nil {
		return err
	}
	unit, err := r.ReadElementContentAsInt("Unit", 0)
	if err != nil {
		return err
	}
	return g.SetValue(nil, &internal.ValueEventArgs{Index: 9, Value: types.GXStructure{sc, unit}})
}

// Save writes the C# XML representation, using an array for persisted samples.
func (g *GXDLMSMeasurementDataMonitoring) Save(w *GXXmlWriter) error {
	if !measurementSampleType(g.WaveformDataType) {
		return errLPWANInvalidValue
	}
	if err := w.WriteElementString("WaveformDataType", int(g.WaveformDataType)); err != nil {
		return err
	}
	if err := lpwanWriteXML(w, "WaveformData", g.WaveformData, enums.DataTypeArray, enums.DataTypeNone); err != nil {
		return err
	}
	for _, p := range []struct {
		name  string
		value any
	}{{"TriggerTime", g.TriggerTime}, {"TriggerOrigin", uint8(g.TriggerSource.Origin)}, {"TriggerCause", g.TriggerSource.Cause}, {"Status", g.Status}, {"SamplingRate", g.SamplingRate}, {"NumberOfSamplesBeforeTrigger", g.NumberOfSamplesBeforeTrigger}, {"NumberOfSamplesAfterTrigger", g.NumberOfSamplesAfterTrigger}, {"Scaler", g.scaler}, {"Unit", uint8(g.Unit)}} {
		if err := w.WriteElementString(p.name, p.value); err != nil {
			return err
		}
	}
	return nil
}
