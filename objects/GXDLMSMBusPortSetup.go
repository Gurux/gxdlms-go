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

// GXDLMSMBusPortSetup models the COSEM M-Bus interface.
type GXDLMSMBusPortSetup struct {
	GXDLMSObject

	// ProfileSelection reference to M-Bus communication port setup object.
	ProfileSelection string

	// PortCommunicationStatus communication status of the M-Bus node.
	PortCommunicationStatus enums.MBusPortCommunicationState

	// DataHeaderType m-Bus data header type.
	DataHeaderType enums.MBusDataHeaderType

	// PrimaryAddress the primary address of the M-Bus slave device.
	PrimaryAddress uint8

	// IdentificationNumber identification Number element of the data header.
	IdentificationNumber uint32

	// ManufacturerID manufacturer Identification element.
	ManufacturerID uint16

	// MBusVersion m-Bus version.
	MBusVersion uint8

	// DeviceType device type.
	DeviceType enums.MBusDeviceType

	// MaxPduSize max PDU size.
	MaxPduSize uint16

	// ListeningWindow listening windows.
	ListeningWindow []types.GXKeyValuePair[types.GXDateTime, types.GXDateTime]
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSMBusPortSetup) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// Invoke invokes method.
func (g *GXDLMSMBusPortSetup) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// GetAttributeIndexToRead returns the collection of attributes to read.
func (g *GXDLMSMBusPortSetup) GetAttributeIndexToRead(all bool) []int {
	var attributes []int
	if all || g.LogicalName() == "" {
		attributes = append(attributes, 1)
	}
	if all || g.CanRead(2) {
		attributes = append(attributes, 2)
	}
	if all || g.CanRead(3) {
		attributes = append(attributes, 3)
	}
	if all || g.CanRead(4) {
		attributes = append(attributes, 4)
	}
	if all || g.CanRead(5) {
		attributes = append(attributes, 5)
	}
	if all || g.CanRead(6) {
		attributes = append(attributes, 6)
	}
	if all || g.CanRead(7) {
		attributes = append(attributes, 7)
	}
	if all || g.CanRead(8) {
		attributes = append(attributes, 8)
	}
	if all || g.CanRead(9) {
		attributes = append(attributes, 9)
	}
	if all || g.CanRead(10) {
		attributes = append(attributes, 10)
	}
	if all || g.CanRead(11) {
		attributes = append(attributes, 11)
	}
	return attributes
}

// GetNames returns the names of attribute indexes.
func (g *GXDLMSMBusPortSetup) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "AuditMBusPortSetupAttributeLogicalName", "AuditMBusPortSetupAttributeProfileselection", "AuditMBusPortSetupAttributePortcommunicationstatus", "AuditMBusPortSetupAttributeDataheadertype", "AuditMBusPortSetupAttributePrimaryaddress", "AuditMBusPortSetupAttributeIdentificationnumber", "AuditMBusPortSetupAttributeManufacturerId", "AuditMBusPortSetupAttributeMBusversion", "AuditMBusPortSetupAttributeDevicetype", "AuditMBusPortSetupAttributeMaxPDUsize", "AuditMBusPortSetupAttributeListeningwindow")
}

// GetMethodNames returns the names of method indexes.
func (g *GXDLMSMBusPortSetup) GetMethodNames() []string {
	return cosemNames(&g.GXDLMSObject)
}

// GetAttributeCount returns the amount of attributes.
func (g *GXDLMSMBusPortSetup) GetAttributeCount() int {
	return 11
}

// GetMethodCount returns the amount of methods.
func (g *GXDLMSMBusPortSetup) GetMethodCount() int {
	return 0
}

// GetDataType returns the device data type of selected attribute index.
func (g *GXDLMSMBusPortSetup) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1:
		return enums.DataTypeOctetString, nil
	case 2:
		return enums.DataTypeOctetString, nil
	case 3:
		return enums.DataTypeEnum, nil
	case 4:
		return enums.DataTypeEnum, nil
	case 5:
		return enums.DataTypeUint8, nil
	case 6:
		return enums.DataTypeUint32, nil
	case 7:
		return enums.DataTypeUint16, nil
	case 8:
		return enums.DataTypeUint8, nil
	case 9:
		return enums.DataTypeUint8, nil
	case 10:
		return enums.DataTypeUint16, nil
	case 11:
		return enums.DataTypeArray, nil
	default:
		return 0, dlmserrors.ErrInvalidAttributeIndex
	}
}

// GetValue returns the value of given attribute.
func (g *GXDLMSMBusPortSetup) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	var ret any
	var err error
	switch e.Index {
	case 1:
		ret, err = helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		ret, err = helpers.LogicalNameToBytes(g.ProfileSelection)
	case 3:
		ret = uint8(g.PortCommunicationStatus)
	case 4:
		ret = uint8(g.DataHeaderType)
	case 5:
		ret = g.PrimaryAddress
	case 6:
		ret = g.IdentificationNumber
	case 7:
		ret = g.ManufacturerID
	case 8:
		ret = g.MBusVersion
	case 9:
		ret = uint8(g.DeviceType)
	case 10:
		ret = g.MaxPduSize
	case 11:
		data := types.NewGXByteBuffer()
		if err := data.SetUint8(uint8(enums.DataTypeArray)); err != nil {
			return nil, err
		}
		if err := types.SetObjectCount(len(g.ListeningWindow), data); err != nil {
			return nil, err
		}
		for _, it := range g.ListeningWindow {
			if err := data.SetUint8(uint8(enums.DataTypeStructure)); err != nil {
				return nil, err
			}
			if err := data.SetUint8(2); err != nil {
				return nil, err
			}
			if err := internal.SetData(settings, data, enums.DataTypeOctetString, it.Key); err != nil {
				return nil, err
			}
			if err := internal.SetData(settings, data, enums.DataTypeOctetString, it.Value); err != nil {
				return nil, err
			}
		}
		ret = data.Array()
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
	}
	return ret, err
}

// SetValue sets value of given attribute.
func (g *GXDLMSMBusPortSetup) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	if e.Index == 1 {
		return cosemSetLogicalName(&g.GXDLMSObject, e)
	}
	var err error
	switch e.Index {
	case 2:
		var ln string
		ln, err = helpers.ToLogicalName(e.Value)
		if err == nil {
			g.ProfileSelection = ln
		}
	case 3, 4, 5, 6, 7, 8, 9, 10:
		bits := 8
		switch e.Index {
		case 6:
			bits = 32
		case 7, 10:
			bits = 16
		}
		var n uint64
		n, err = cosemUint(e.Value, bits)
		if err == nil {
			switch e.Index {
			case 3:
				g.PortCommunicationStatus = enums.MBusPortCommunicationState(n)
			case 4:
				g.DataHeaderType = enums.MBusDataHeaderType(n)
			case 5:
				g.PrimaryAddress = uint8(n)
			case 6:
				g.IdentificationNumber = uint32(n)
			case 7:
				g.ManufacturerID = uint16(n)
			case 8:
				g.MBusVersion = uint8(n)
			case 9:
				g.DeviceType = enums.MBusDeviceType(n)
			case 10:
				g.MaxPduSize = uint16(n)
			}
		}
	case 11:
		var rows []any
		rows, err = cosemArray(e.Value)
		windows := make([]types.GXKeyValuePair[types.GXDateTime, types.GXDateTime], 0, len(rows))
		if err == nil {
			for _, row := range rows {
				a, x := cosemStructure(row, 2)
				if x != nil {
					err = x
					break
				}
				start, x := calendarDateTime(settings, a[0])
				if x != nil {
					err = x
					break
				}
				end, x := calendarDateTime(settings, a[1])
				if x != nil {
					err = x
					break
				}
				windows = append(windows, types.GXKeyValuePair[types.GXDateTime, types.GXDateTime]{Key: start, Value: end})
			}
			if err == nil {
				g.ListeningWindow = windows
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

// Load loads object content from XML.
func (g *GXDLMSMBusPortSetup) Load(reader *GXXmlReader) error {
	var err error
	g.ProfileSelection, err = reader.ReadElementContentAsString("ProfileSelection", "")
	if err != nil {
		return err
	}
	ret, err := reader.ReadElementContentAsInt("Status", 0)
	if err != nil {
		return err
	}
	g.PortCommunicationStatus = enums.MBusPortCommunicationState(ret)
	ret, err = reader.ReadElementContentAsInt("DataHeaderType", 0)
	if err != nil {
		return err
	}
	g.DataHeaderType = enums.MBusDataHeaderType(ret)
	g.PrimaryAddress, err = reader.ReadElementContentAsUInt8("PrimaryAddress", 0)
	if err != nil {
		return err
	}
	g.IdentificationNumber, err = reader.ReadElementContentAsUInt32("IdentificationNumber", 0)
	if err != nil {
		return err
	}
	g.ManufacturerID, err = reader.ReadElementContentAsUInt16("ManufacturerId", 0)
	if err != nil {
		return err
	}
	g.MBusVersion, err = reader.ReadElementContentAsUInt8("MBusVersion", 0)
	if err != nil {
		return err
	}
	ret, err = reader.ReadElementContentAsInt("DeviceType", 0)
	if err != nil {
		return err
	}
	g.DeviceType = enums.MBusDeviceType(ret)
	g.MaxPduSize, err = reader.ReadElementContentAsUInt16("MaxPduSize", 0)
	if err != nil {
		return err
	}
	g.ListeningWindow = g.ListeningWindow[:0]
	if ok, err := reader.IsStartElementNamed("ListeningWindow", true); ok && err == nil {
		for {
			ok, err = reader.IsStartElementNamed("Item", true)
			if err != nil {
				return err
			}
			if !ok {
				break
			}
			start, err := reader.ReadElementContentAsDateTime("Start", nil)
			if err != nil {
				return err
			}
			end, err := reader.ReadElementContentAsDateTime("End", nil)
			if err != nil {
				return err
			}
			g.ListeningWindow = append(g.ListeningWindow, *types.NewGXKeyValuePair(start, end))
		}
		if err := reader.ReadEndElement("ListeningWindow"); err != nil {
			return err
		}
	}
	return nil
}

// Save saves object content to XML.
func (g *GXDLMSMBusPortSetup) Save(writer *GXXmlWriter) error {
	if err := writer.WriteElementString("ProfileSelection", g.ProfileSelection); err != nil {
		return err
	}
	if err := writer.WriteElementString("Status", int(g.PortCommunicationStatus)); err != nil {
		return err
	}
	if err := writer.WriteElementString("DataHeaderType", int(g.DataHeaderType)); err != nil {
		return err
	}
	if err := writer.WriteElementString("PrimaryAddress", g.PrimaryAddress); err != nil {
		return err
	}
	if err := writer.WriteElementString("IdentificationNumber", g.IdentificationNumber); err != nil {
		return err
	}
	if err := writer.WriteElementString("ManufacturerId", g.ManufacturerID); err != nil {
		return err
	}
	if err := writer.WriteElementString("MBusVersion", g.MBusVersion); err != nil {
		return err
	}
	if err := writer.WriteElementString("DeviceType", int(g.DeviceType)); err != nil {
		return err
	}
	if err := writer.WriteElementString("MaxPduSize", g.MaxPduSize); err != nil {
		return err
	}
	if err := writer.WriteStartElement("ListeningWindow"); err != nil {
		return err
	}
	if g.ListeningWindow != nil {
		for _, it := range g.ListeningWindow {
			if err := writer.WriteStartElement("Item"); err != nil {
				return err
			}
			if err := writer.WriteElementString("Start", it.Key); err != nil {
				return err
			}
			if err := writer.WriteElementString("End", it.Value); err != nil {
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
	return nil
}

// PostLoad handles actions after Load.
func (g *GXDLMSMBusPortSetup) PostLoad(reader *GXXmlReader) error {
	return nil
}

// GetValues returns the object attribute values.
func (g *GXDLMSMBusPortSetup) GetValues() []any {
	return []any{
		g.LogicalName(),
		g.ProfileSelection,
		g.PortCommunicationStatus,
		g.DataHeaderType,
		g.PrimaryAddress,
		g.IdentificationNumber,
		g.ManufacturerID,
		g.MBusVersion,
		g.DeviceType,
		g.MaxPduSize,
		g.ListeningWindow,
	}
}

// NewGXDLMSMBusPortSetup creates a new M-Bus Port Setup object instance.
func NewGXDLMSMBusPortSetup(ln string, sn int16) (*GXDLMSMBusPortSetup, error) {
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSMBusPortSetup{
		GXDLMSObject: GXDLMSObject{
			objectType:  enums.ObjectTypeMBusPortSetup,
			logicalName: ln,
			ShortName:   sn,
		},
		ListeningWindow: make([]types.GXKeyValuePair[types.GXDateTime, types.GXDateTime], 0),
	}, nil
}

// GetMaxSupportedVersion returns the highest implemented M-Bus interface version.
func (g *GXDLMSMBusPortSetup) GetMaxSupportedVersion() int { return 0 }
