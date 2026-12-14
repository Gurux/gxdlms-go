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
	"time"

	"github.com/Gurux/gxdlms-go/dlmserrors"
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
)

// GXDLMSGSMDiagnostic represents the corresponding COSEM communication interface.
type GXDLMSGSMDiagnostic struct {
	GXDLMSObject
	// Operator name of network operator.
	Operator string

	// Status registration status of the modem.
	Status enums.GsmStatus

	// CircuitSwitchStatus registration status of the modem.
	CircuitSwitchStatus enums.GsmCircuitSwitchStatus

	// PacketSwitchStatus registration status of the modem.
	PacketSwitchStatus enums.GsmPacketSwitchStatus

	// CellInfo registration status of the modem.
	CellInfo GXDLMSGSMCellInfo

	// AdjacentCells registration status of the modem.
	AdjacentCells []AdjacentCell

	// CaptureTime date and time when the data have been last captured.
	CaptureTime types.GXDateTime
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSGSMDiagnostic) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// Invoke returns the invokes method.
//
// Parameters:
//
//	settings: DLMS settings.
//	e: Invoke parameters.
func (g *GXDLMSGSMDiagnostic) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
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
func (g *GXDLMSGSMDiagnostic) GetAttributeIndexToRead(all bool) []int {
	var attributes []int
	// LN is static and read only once.
	if all || g.LogicalName() == "" {
		attributes = append(attributes, 1)
	}
	// Operator
	if all || g.CanRead(2) {
		attributes = append(attributes, 2)
	}
	// Status
	if all || g.CanRead(3) {
		attributes = append(attributes, 3)
	}
	// CircuitSwitchStatus
	if all || g.CanRead(4) {
		attributes = append(attributes, 4)
	}
	// PacketSwitchStatus
	if all || g.CanRead(5) {
		attributes = append(attributes, 5)
	}
	// CellInfo
	if all || g.CanRead(6) {
		attributes = append(attributes, 6)
	}
	// AdjacentCells
	if all || g.CanRead(7) {
		attributes = append(attributes, 7)
	}
	// CaptureTime
	if all || g.CanRead(8) {
		attributes = append(attributes, 8)
	}
	return attributes
}

// GetNames returns the names of attribute indexes.
func (g *GXDLMSGSMDiagnostic) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemOperator", "CosemStatus", "CosemCircuitSwitchStatus", "CosemPacketSwitchStatus", "CosemCellInfo", "CosemAdjacentCells", "CosemCaptureTime")
}

// GetMethodNames returns the names of method indexes.
func (g *GXDLMSGSMDiagnostic) GetMethodNames() []string {
	return cosemNames(&g.GXDLMSObject)
}

// GetAttributeCount returns the amount of attributes.
//
// Returns:
//
//	Count of attributes.
func (g *GXDLMSGSMDiagnostic) GetAttributeCount() int {
	return 8
}

// GetMethodCount returns the amount of methods.
func (g *GXDLMSGSMDiagnostic) GetMethodCount() int {
	return 0
}

// GetValue returns the value of given attribute.
// When raw parameter us not used example register multiplies value by scalar.
//
// Parameters:
//
//	settings: DLMS settings.
//	e: Get parameters.
//
// Returns:
//
//	Value of the attribute index.
func (g *GXDLMSGSMDiagnostic) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		if g.Operator == "" {
			return nil, nil
		}
		return []byte(g.Operator), nil
	case 3:
		return uint8(g.Status), nil
	case 4:
		return uint8(g.CircuitSwitchStatus), nil
	case 5:
		return uint8(g.PacketSwitchStatus), nil
	case 6:
		bb := types.NewGXByteBuffer()
		if err := bb.SetUint8(uint8(enums.DataTypeStructure)); err != nil {
			return nil, err
		}
		if g.Version == 0 {
			if err := bb.SetUint8(4); err != nil {
				return nil, err
			}
			if err := internal.SetData(settings, bb, enums.DataTypeUint16, uint16(g.CellInfo.CellId)); err != nil {
				return nil, err
			}
		} else {
			if err := bb.SetUint8(7); err != nil {
				return nil, err
			}
			if err := internal.SetData(settings, bb, enums.DataTypeUint32, g.CellInfo.CellId); err != nil {
				return nil, err
			}
		}
		if err := internal.SetData(settings, bb, enums.DataTypeUint16, g.CellInfo.LocationId); err != nil {
			return nil, err
		}
		if err := internal.SetData(settings, bb, enums.DataTypeUint8, g.CellInfo.SignalQuality); err != nil {
			return nil, err
		}
		if err := internal.SetData(settings, bb, enums.DataTypeUint8, g.CellInfo.Ber); err != nil {
			return nil, err
		}
		if g.Version > 0 {
			if err := internal.SetData(settings, bb, enums.DataTypeUint16, g.CellInfo.MobileCountryCode); err != nil {
				return nil, err
			}
			if err := internal.SetData(settings, bb, enums.DataTypeUint16, g.CellInfo.MobileNetworkCode); err != nil {
				return nil, err
			}
			if err := internal.SetData(settings, bb, enums.DataTypeUint32, g.CellInfo.ChannelNumber); err != nil {
				return nil, err
			}
		}
		return bb.Array(), nil
	case 7:
		bb := types.NewGXByteBuffer()
		if err := bb.SetUint8(uint8(enums.DataTypeArray)); err != nil {
			return nil, err
		}
		if err := types.SetObjectCount(len(g.AdjacentCells), bb); err != nil {
			return nil, err
		}
		cellIDType := enums.DataType(enums.DataTypeUint32)
		for _, it := range g.AdjacentCells {
			if err := bb.SetUint8(uint8(enums.DataTypeStructure)); err != nil {
				return nil, err
			}
			if err := bb.SetUint8(2); err != nil {
				return nil, err
			}
			if g.Version == 0 {
				cellIDType = enums.DataTypeUint16
				if err := internal.SetData(settings, bb, cellIDType, uint16(it.CellID)); err != nil {
					return nil, err
				}
			} else {
				if err := internal.SetData(settings, bb, cellIDType, it.CellID); err != nil {
					return nil, err
				}
			}
			if err := internal.SetData(settings, bb, enums.DataTypeUint8, it.SignalQuality); err != nil {
				return nil, err
			}
		}
		return bb.Array(), nil
	case 8:
		return g.CaptureTime, nil
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, nil
	}
}

// SetValue returns the set value of given attribute.
// When raw parameter us not used example register multiplies value by scalar.
//
// Parameters:
//
//	settings: DLMS settings.
//	e: Set parameters.
func (g *GXDLMSGSMDiagnostic) SetValue(conf *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	err := g.setGSMValue(conf, e)
	if err != nil && e.Error == enums.ErrorCodeOk {
		e.Error = enums.ErrorCodeUnmatchedType
	}
	return err
}
func (g *GXDLMSGSMDiagnostic) setGSMValue(conf *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	switch e.Index {
	case 1:
		return cosemSetLogicalName(&g.GXDLMSObject, e)
	case 2:
		switch v := e.Value.(type) {
		case nil:
			g.Operator = ""
		case []byte:
			g.Operator = string(v)
		case string:
			g.Operator = v
		default:
			return enums.ErrorCodeUnmatchedType
		}
	case 3, 4, 5:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			return err
		}
		switch e.Index {
		case 3:
			g.Status = enums.GsmStatus(v)
		case 4:
			g.CircuitSwitchStatus = enums.GsmCircuitSwitchStatus(v)
		case 5:
			g.PacketSwitchStatus = enums.GsmPacketSwitchStatus(v)
		}
	case 6:
		if e.Value == nil {
			return nil
		}
		f, err := cosemArray(e.Value)
		if err != nil {
			return err
		}
		count := 4
		if g.Version > 0 {
			count = 7
		}
		if len(f) != count {
			return enums.ErrorCodeUnmatchedType
		}
		widths := []int{32, 16, 8, 8, 16, 16, 32}
		if g.Version == 0 {
			widths[0] = 16
		}
		nums := make([]uint64, count)
		for i, v := range f {
			nums[i], err = cosemUint(v, widths[i])
			if err != nil {
				return err
			}
		}
		cell := g.CellInfo
		cell.CellId = uint32(nums[0])
		cell.LocationId = uint16(nums[1])
		cell.SignalQuality = uint8(nums[2])
		cell.Ber = uint8(nums[3])
		if g.Version > 0 {
			cell.MobileCountryCode = uint16(nums[4])
			cell.MobileNetworkCode = uint16(nums[5])
			cell.ChannelNumber = uint32(nums[6])
		}
		g.CellInfo = cell
	case 7:
		var rows []any
		if e.Value != nil {
			var err error
			rows, err = cosemArray(e.Value)
			if err != nil {
				return err
			}
		}
		cells := make([]AdjacentCell, 0, len(rows))
		width := 32
		if g.Version == 0 {
			width = 16
		}
		for _, row := range rows {
			f, err := cosemArray(row)
			if err != nil {
				return err
			}
			if len(f) != 2 {
				return enums.ErrorCodeUnmatchedType
			}
			id, err := cosemUint(f[0], width)
			if err != nil {
				return err
			}
			quality, err := cosemUint(f[1], 8)
			if err != nil {
				return err
			}
			cells = append(cells, AdjacentCell{CellID: uint32(id), SignalQuality: uint8(quality)})
		}
		g.AdjacentCells = cells
	case 8:
		switch v := e.Value.(type) {
		case nil:
			g.CaptureTime = types.GXDateTime{}
		case []byte:
			if len(v) != 12 {
				return enums.ErrorCodeUnmatchedType
			}
			parsed, err := internal.ChangeTypeFromByteArray(conf, v, enums.DataTypeDateTime)
			if err != nil {
				return err
			}
			switch dt := parsed.(type) {
			case types.GXDateTime:
				g.CaptureTime = dt
			case *types.GXDateTime:
				if dt == nil {
					return enums.ErrorCodeUnmatchedType
				}
				g.CaptureTime = *dt
			default:
				return enums.ErrorCodeUnmatchedType
			}
		case string:
			dt, err := types.NewGXDateTimeFromString(v, nil)
			if err != nil {
				return err
			}
			g.CaptureTime = *dt
		case time.Time:
			g.CaptureTime = *types.NewGXDateTimeFromTime(v)
		case types.GXDateTime:
			g.CaptureTime = v
		case *types.GXDateTime:
			if v == nil {
				return enums.ErrorCodeUnmatchedType
			}
			g.CaptureTime = *v
		default:
			return enums.ErrorCodeUnmatchedType
		}
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return dlmserrors.ErrInvalidAttributeIndex
	}
	return nil
}

// Load returns the load object content from XML.
//
// Parameters:
//
//	reader: XML reader.
func (g *GXDLMSGSMDiagnostic) Load(reader *GXXmlReader) error {
	var err error
	g.Operator, err = reader.ReadElementContentAsString("Operator", "")
	if err != nil {
		return err
	}
	ret, err := reader.ReadElementContentAsInt("Status", 0)
	if err != nil {
		return err
	}
	g.Status = enums.GsmStatus(ret)
	ret, err = reader.ReadElementContentAsInt("CircuitSwitchStatus", 0)
	if err != nil {
		return err
	}
	g.CircuitSwitchStatus = enums.GsmCircuitSwitchStatus(ret)
	ret, err = reader.ReadElementContentAsInt("PacketSwitchStatus", 0)
	if err != nil {
		return err
	}
	g.PacketSwitchStatus = enums.GsmPacketSwitchStatus(ret)
	if ret, err := reader.IsStartElementNamed("CellInfo", true); ret && err == nil {
		g.CellInfo.CellId, err = reader.ReadElementContentAsUInt32("CellId", 0)
		if err != nil {
			return err
		}
		g.CellInfo.LocationId, err = reader.ReadElementContentAsUInt16("LocationId", 0)
		if err != nil {
			return err
		}
		g.CellInfo.SignalQuality, err = reader.ReadElementContentAsUInt8("SignalQuality", 0)
		if err != nil {
			return err
		}
		g.CellInfo.Ber, err = reader.ReadElementContentAsUInt8("Ber", 0)
		if err != nil {
			return err
		}
		if err := reader.ReadEndElement("CellInfo"); err != nil {
			return err
		}
	}
	g.AdjacentCells = g.AdjacentCells[:0]
	if ret, err := reader.IsStartElementNamed("AdjacentCells", true); ret && err == nil {
		for {
			ret, err = reader.IsStartElementNamed("Item", true)
			if err != nil {
				return err
			}
			if !ret {
				break
			}
			it := AdjacentCell{}
			it.CellID, err = reader.ReadElementContentAsUInt32("CellId", 0)
			if err != nil {
				return err
			}
			it.SignalQuality, err = reader.ReadElementContentAsUInt8("SignalQuality", 0)
			if err != nil {
				return err
			}
			g.AdjacentCells = append(g.AdjacentCells, it)
		}
		if err := reader.ReadEndElement("AdjacentCells"); err != nil {
			return err
		}
	}
	g.CaptureTime, err = reader.ReadElementContentAsDateTime("CaptureTime", nil)
	if err != nil {
		return err
	}
	return err
}

// Save returns the save object content to XML.
//
// Parameters:
//
//	writer: XML writer.
func (g *GXDLMSGSMDiagnostic) Save(writer *GXXmlWriter) error {
	err := writer.WriteElementString("Operator", g.Operator)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("Status", int(g.Status))
	if err != nil {
		return err
	}
	err = writer.WriteElementString("CircuitSwitchStatus", int(g.CircuitSwitchStatus))
	if err != nil {
		return err
	}
	err = writer.WriteElementString("PacketSwitchStatus", int(g.PacketSwitchStatus))
	if err != nil {
		return err
	}
	if err := writer.WriteStartElement("CellInfo"); err != nil {
		return err
	}
	err = writer.WriteElementString("CellId", g.CellInfo.CellId)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("LocationId", g.CellInfo.LocationId)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("SignalQuality", g.CellInfo.SignalQuality)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("Ber", g.CellInfo.Ber)
	if err != nil {
		return err
	}
	if err := writer.WriteEndElement(); err != nil {
		return err
	}
	if err := writer.WriteStartElement("AdjacentCells"); err != nil {
		return err
	}
	if g.AdjacentCells != nil {
		for _, it := range g.AdjacentCells {
			if err := writer.WriteStartElement("Item"); err != nil {
				return err
			}
			err = writer.WriteElementString("CellId", it.CellID)
			if err != nil {
				return err
			}
			err = writer.WriteElementString("SignalQuality", it.SignalQuality)
			if err != nil {
				return err
			}
			if err := writer.WriteEndElement(); err != nil {
				return err
			}
		}
	}
	if err := writer.WriteEndElement(); err != nil {
		return err
	}
	err = writer.WriteElementString("CaptureTime", g.CaptureTime)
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
func (g *GXDLMSGSMDiagnostic) PostLoad(reader *GXXmlReader) error {
	return nil
}

// GetValues returns an array containing the object's current attribute values.
func (g *GXDLMSGSMDiagnostic) GetValues() []any {
	return []any{g.LogicalName(), g.Operator, g.Status,
		g.CircuitSwitchStatus, g.PacketSwitchStatus,
		g.CellInfo, g.AdjacentCells, g.CaptureTime}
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
func (g *GXDLMSGSMDiagnostic) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1:
		return enums.DataTypeOctetString, nil
	case 2:
		return enums.DataTypeString, nil
	case 3:
		return enums.DataTypeEnum, nil
	case 4:
		return enums.DataTypeEnum, nil
	case 5:
		return enums.DataTypeEnum, nil
	case 6:
		return enums.DataTypeStructure, nil
	case 7:
		return enums.DataTypeArray, nil
	case 8:
		return enums.DataTypeDateTime, nil
	}
	return 0, dlmserrors.ErrInvalidAttributeIndex
}

// NewGXDLMSGSMDiagnostic creates a new G S M Diagnostic object instance.
//
// The function validates `ln` before creating the object.
// `ln` is the Logical Name and `sn` is the Short Name of the object.
func NewGXDLMSGSMDiagnostic(ln string, sn int16) (*GXDLMSGSMDiagnostic, error) {
	err := ValidateLogicalName(ln)
	if err != nil {
		return nil, err
	}
	return &GXDLMSGSMDiagnostic{
		GXDLMSObject: GXDLMSObject{
			objectType:  enums.ObjectTypeGSMDiagnostic,
			logicalName: ln,
			ShortName:   sn,
			Version:     2,
		},
		AdjacentCells: []AdjacentCell{},
	}, nil
}

// GetMaxSupportedVersion returns the highest supported COSEM class version.
func (g *GXDLMSGSMDiagnostic) GetMaxSupportedVersion() int { return 2 }
