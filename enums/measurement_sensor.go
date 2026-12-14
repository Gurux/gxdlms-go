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

package enums

// SensorOutputType identifies a normative measurement value.
type SensorOutputType uint8

const (
	// SensorOutputTypeNotSpecified selects NotSpecified.
	SensorOutputTypeNotSpecified SensorOutputType = 0
	// SensorOutputTypeCurrent4To20Milliampere selects Current4To20Milliampere.
	SensorOutputTypeCurrent4To20Milliampere SensorOutputType = 1
	// SensorOutputTypeCurrent0To20Milliampere selects Current0To20Milliampere.
	SensorOutputTypeCurrent0To20Milliampere SensorOutputType = 2
	// SensorOutputTypeVoltage0To5Volt selects Voltage0To5Volt.
	SensorOutputTypeVoltage0To5Volt SensorOutputType = 3
	// SensorOutputTypeVoltage0To10Volt selects Voltage0To10Volt.
	SensorOutputTypeVoltage0To10Volt SensorOutputType = 4
	// SensorOutputTypePt100 selects Pt100.
	SensorOutputTypePt100 SensorOutputType = 5
	// SensorOutputTypePt500 selects Pt500.
	SensorOutputTypePt500 SensorOutputType = 6
	// SensorOutputTypePt1000 selects Pt1000.
	SensorOutputTypePt1000 SensorOutputType = 7
	// SensorOutputTypeHart selects Hart.
	SensorOutputTypeHart SensorOutputType = 8
	// SensorOutputTypeManufacturerSpecific selects ManufacturerSpecific.
	SensorOutputTypeManufacturerSpecific SensorOutputType = 128
)

// SensorSealingMethod identifies a normative measurement value.
type SensorSealingMethod uint8

const (
	// SensorSealingMethodNone selects None.
	SensorSealingMethodNone SensorSealingMethod = 0
	// SensorSealingMethodMechanical selects Mechanical.
	SensorSealingMethodMechanical SensorSealingMethod = 1
	// SensorSealingMethodElectronic selects Electronic.
	SensorSealingMethodElectronic SensorSealingMethod = 2
	// SensorSealingMethodSoftware selects Software.
	SensorSealingMethodSoftware SensorSealingMethod = 3
)

// MeasurementTriggerOrigin identifies a normative measurement value.
type MeasurementTriggerOrigin uint8

const (
	// MeasurementTriggerOriginRemote selects Remote.
	MeasurementTriggerOriginRemote MeasurementTriggerOrigin = 0
	// MeasurementTriggerOriginLocalScript selects LocalScript.
	MeasurementTriggerOriginLocalScript MeasurementTriggerOrigin = 1
)
