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

// GXDLMSMBusSlavePortSetup configures the M-Bus slave communication channel.
// GXDLMSMBusSlavePortSetup models the COSEM M-Bus interface.
type GXDLMSMBusSlavePortSetup struct {
	GXDLMSObject
	// DefaultBaud defines the baud rate for the opening sequence.
	DefaultBaud enums.BaudRate

	// AvailableBaud defines the baud rate for the opening sequence.
	AvailableBaud enums.BaudRate

	// AddressState defines whether or not the device has been assigned an address
	// since last power up of the device.
	AddressState enums.AddressState

	// BusAddress the currently assigned device address.
	BusAddress uint8
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSMBusSlavePortSetup) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// Invoke returns the invokes method.
//
// Parameters:
//
//	settings: DLMS settings.
//	e: Invoke parameters.
func (g *GXDLMSMBusSlavePortSetup) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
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
func (g *GXDLMSMBusSlavePortSetup) GetAttributeIndexToRead(all bool) []int {
	var attributes []int
	// LN is static and read only once.
	if all || g.LogicalName() == "" {
		attributes = append(attributes, 1)
	}
	// DefaultBaud
	if all || !g.IsRead(2) {
		attributes = append(attributes, 2)
	}
	// AvailableBaud
	if all || !g.IsRead(3) {
		attributes = append(attributes, 3)
	}
	// AddressState
	if all || !g.IsRead(4) {
		attributes = append(attributes, 4)
	}
	// BusAddress
	if all || !g.IsRead(5) {
		attributes = append(attributes, 5)
	}
	return attributes
}

// GetNames returns the names of attribute indexes.
func (g *GXDLMSMBusSlavePortSetup) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "AuditMBusSlavePortSetupAttributeLogicalName", "AuditMBusSlavePortSetupAttributeDefaultBaudRate", "AuditMBusSlavePortSetupAttributeAvailableBaudrate", "AuditMBusSlavePortSetupAttributeAddressState", "AuditMBusSlavePortSetupAttributeBusAddress")
}

// GetMethodNames returns the names of method indexes.
func (g *GXDLMSMBusSlavePortSetup) GetMethodNames() []string {
	return cosemNames(&g.GXDLMSObject)
}

// GetAttributeCount returns the amount of attributes.
//
// Returns:
//
//	Count of attributes.
func (g *GXDLMSMBusSlavePortSetup) GetAttributeCount() int {
	return 5
}

// GetMethodCount returns the amount of methods.
func (g *GXDLMSMBusSlavePortSetup) GetMethodCount() int {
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
func (g *GXDLMSMBusSlavePortSetup) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	var ret any
	switch e.Index {
	case 1:
		v, err := helpers.LogicalNameToBytes(g.LogicalName())
		if err != nil {
			e.Error = enums.ErrorCodeReadWriteDenied
		}
		return v, err
	case 2:
		ret = uint8(g.DefaultBaud)
	case 3:
		ret = uint8(g.AvailableBaud)
	case 4:
		ret = uint8(g.AddressState)
	case 5:
		ret = g.BusAddress
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
	}
	return ret, nil
}

// SetValue returns the set value of given attribute.
// When raw parameter us not used example register multiplies value by scalar.
//
// Parameters:
//
//	settings: DLMS settings.
//	e: Set parameters.
func (g *GXDLMSMBusSlavePortSetup) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	if e.Index == 1 {
		return cosemSetLogicalName(&g.GXDLMSObject, e)
	}
	if e.Index < 2 || e.Index > 5 {
		e.Error = enums.ErrorCodeReadWriteDenied
		return dlmserrors.ErrInvalidAttributeIndex
	}
	var n uint64
	var err error
	if e.Value != nil {
		n, err = cosemUint(e.Value, 8)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
	}
	switch e.Index {
	case 2:
		g.DefaultBaud = enums.BaudRate(n)
	case 3:
		g.AvailableBaud = enums.BaudRate(n)
	case 4:
		g.AddressState = enums.AddressState(n)
	case 5:
		g.BusAddress = uint8(n)
	}
	return nil
}

// Load returns the load object content from XML.
//
// Parameters:
//
//	reader: XML reader.
func (g *GXDLMSMBusSlavePortSetup) Load(reader *GXXmlReader) error {
	ret, err := reader.ReadElementContentAsInt("DefaultBaud", 0)
	if err != nil {
		return err
	}
	g.DefaultBaud = enums.BaudRate(ret)
	ret, err = reader.ReadElementContentAsInt("AvailableBaud", 0)
	if err != nil {
		return err
	}
	g.AvailableBaud = enums.BaudRate(ret)
	ret, err = reader.ReadElementContentAsInt("AddressState", 0)
	if err != nil {
		return err
	}
	g.AddressState = enums.AddressState(ret)
	ret, err = reader.ReadElementContentAsInt("BusAddress", 0)
	if err != nil {
		return err
	}
	g.BusAddress = uint8(ret)
	return nil
}

// Save returns the save object content to XML.
//
// Parameters:
//
//	writer: XML writer.
func (g *GXDLMSMBusSlavePortSetup) Save(writer *GXXmlWriter) error {
	err := writer.WriteElementString("DefaultBaud", int(g.DefaultBaud))
	if err != nil {
		return err
	}
	err = writer.WriteElementString("AvailableBaud", int(g.AvailableBaud))
	if err != nil {
		return err
	}
	err = writer.WriteElementString("AddressState", int(g.AddressState))
	if err != nil {
		return err
	}
	err = writer.WriteElementString("BusAddress", g.BusAddress)
	return err
}

// PostLoad returns the handle actions after Load.
//
// Parameters:
//
//	reader: XML reader.
func (g *GXDLMSMBusSlavePortSetup) PostLoad(reader *GXXmlReader) error {
	return nil
}

// GetValues returns an array containing the object's current attribute values.
func (g *GXDLMSMBusSlavePortSetup) GetValues() []any {
	return []any{g.LogicalName(), g.DefaultBaud, g.AvailableBaud, g.AddressState, g.BusAddress}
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
func (g *GXDLMSMBusSlavePortSetup) GetDataType(index int) (enums.DataType, error) {
	if index == 1 {
		return enums.DataTypeOctetString, nil
	}
	if index == 2 {
		return enums.DataTypeEnum, nil
	}
	if index == 3 {
		return enums.DataTypeEnum, nil
	}
	if index == 4 {
		return enums.DataTypeEnum, nil
	}
	if index == 5 {
		return enums.DataTypeUint8, nil
	}
	return 0, dlmserrors.ErrInvalidAttributeIndex
}

// NewGXDLMSMBusSlavePortSetup creates a new M-Bus slave port setup object instance.
//
// The function validates `ln` before creating the object.
// `ln` is the Logical Name and `sn` is the Short Name of the object.
func NewGXDLMSMBusSlavePortSetup(ln string, sn int16) (*GXDLMSMBusSlavePortSetup, error) {
	err := ValidateLogicalName(ln)
	if err != nil {
		return nil, err
	}
	return &GXDLMSMBusSlavePortSetup{
		GXDLMSObject: GXDLMSObject{
			objectType:  enums.ObjectTypeMBusSlavePortSetup,
			logicalName: ln,
			ShortName:   sn,
		},
	}, nil
}

// GetMaxSupportedVersion returns the highest implemented M-Bus interface version.
func (g *GXDLMSMBusSlavePortSetup) GetMaxSupportedVersion() int { return 0 }
