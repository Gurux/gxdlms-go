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

// GXDLMSHdlcSetup represents the corresponding COSEM communication interface.
type GXDLMSHdlcSetup struct {
	GXDLMSObject
	windowSizeTransmit        uint8
	windowSizeReceive         uint8
	maximumInfoLengthTransmit uint16
	maximumInfoLengthReceive  uint16
	// CommunicationSpeed selects the serial baud rate.
	CommunicationSpeed enums.BaudRate
	// InterCharachterTimeout is the maximum interval between frame characters.
	InterCharachterTimeout uint16
	// InactivityTimeout is the connection inactivity interval.
	InactivityTimeout uint16
	// DeviceAddress is the HDLC physical address.
	DeviceAddress uint16
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSHdlcSetup) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// WindowSizeTransmit returns the negotiated transmit window size.
func (g *GXDLMSHdlcSetup) WindowSizeTransmit() uint8 {
	return g.windowSizeTransmit
}

// SetWindowSizeTransmit sets the transmit window, rejecting values above seven.
func (g *GXDLMSHdlcSetup) SetWindowSizeTransmit(value uint8) error {
	if value > 7 {
		return enums.ErrorCodeUnmatchedType
	}
	g.windowSizeTransmit = value
	return nil
}

// WindowSizeReceive returns the negotiated receive window size.
func (g *GXDLMSHdlcSetup) WindowSizeReceive() uint8 {
	return g.windowSizeReceive
}

// SetWindowSizeReceive sets the receive window, rejecting values above seven.
func (g *GXDLMSHdlcSetup) SetWindowSizeReceive(value uint8) error {
	if value > 7 {
		return enums.ErrorCodeUnmatchedType
	}
	g.windowSizeReceive = value
	return nil
}

// MaximumInfoLengthTransmit returns the maximum transmitted information field length.
func (g *GXDLMSHdlcSetup) MaximumInfoLengthTransmit() uint16 {
	return g.maximumInfoLengthTransmit
}

// SetMaximumInfoLengthTransmit sets the transmit information length, rejecting values above 2030.
func (g *GXDLMSHdlcSetup) SetMaximumInfoLengthTransmit(value uint16) error {
	if value > 2030 {
		return enums.ErrorCodeUnmatchedType
	}
	g.maximumInfoLengthTransmit = value
	return nil
}

// MaximumInfoLengthReceive returns the maximum received information field length.
func (g *GXDLMSHdlcSetup) MaximumInfoLengthReceive() uint16 {
	return g.maximumInfoLengthReceive
}

// SetMaximumInfoLengthReceive sets the receive information length, rejecting values above 2030.
func (g *GXDLMSHdlcSetup) SetMaximumInfoLengthReceive(value uint16) error {
	if value > 2030 {
		return enums.ErrorCodeUnmatchedType
	}
	g.maximumInfoLengthReceive = value
	return nil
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
func (g *GXDLMSHdlcSetup) GetAttributeIndexToRead(all bool) []int {
	var attributes []int
	// LN is static and read only once.
	if all || g.LogicalName() == "" {
		attributes = append(attributes, 1)
	}
	// CommunicationSpeed
	if all || !g.CanRead(2) {
		attributes = append(attributes, 2)
	}
	// WindowSizeTransmit
	if all || !g.CanRead(3) {
		attributes = append(attributes, 3)
	}
	// WindowSizeReceive
	if all || !g.CanRead(4) {
		attributes = append(attributes, 4)
	}
	// MaximumInfoLengthTransmit
	if all || !g.CanRead(5) {
		attributes = append(attributes, 5)
	}
	// MaximumInfoLengthReceive
	if all || !g.CanRead(6) {
		attributes = append(attributes, 6)
	}
	// InterCharachterTimeout
	if all || !g.CanRead(7) {
		attributes = append(attributes, 7)
	}
	// InactivityTimeout
	if all || !g.CanRead(8) {
		attributes = append(attributes, 8)
	}
	// DeviceAddress
	if all || !g.CanRead(9) {
		attributes = append(attributes, 9)
	}
	return attributes
}

// GetNames returns the names of attribute indexes.
func (g *GXDLMSHdlcSetup) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemCommunicationSpeed", "CosemWindowSizeTransmit", "CosemWindowSizeReceive", "CosemMaximumInfoLengthTransmit", "CosemMaximumInfoLengthReceive", "CosemInterCharachterTimeout", "CosemInactivityTimeout", "CosemDeviceAddress")
}

// GetMethodNames returns the names of method indexes.
func (g *GXDLMSHdlcSetup) GetMethodNames() []string {
	return cosemNames(&g.GXDLMSObject)
}

// GetAttributeCount returns the amount of attributes.
//
// Returns:
//
//	Count of attributes.
func (g *GXDLMSHdlcSetup) GetAttributeCount() int {
	return 9
}

// GetMethodCount returns the amount of methods.
func (g *GXDLMSHdlcSetup) GetMethodCount() int {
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
func (g *GXDLMSHdlcSetup) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	var ret any
	var err error
	switch e.Index {
	case 1:
		ret, err = helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		ret = byte(g.CommunicationSpeed)
	case 3:
		ret = g.windowSizeTransmit
	case 4:
		ret = g.windowSizeReceive
	case 5:
		ret = g.maximumInfoLengthTransmit
	case 6:
		ret = g.maximumInfoLengthReceive
	case 7:
		ret = g.InterCharachterTimeout
	case 8:
		ret = g.InactivityTimeout
	case 9:
		ret = g.DeviceAddress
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
func (g *GXDLMSHdlcSetup) SetValue(conf *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	if e.Index == 1 {
		return cosemSetLogicalName(&g.GXDLMSObject, e)
	}
	if e.Index < 2 || e.Index > 9 {
		e.Error = enums.ErrorCodeReadWriteDenied
		return dlmserrors.ErrInvalidAttributeIndex
	}
	bits := 16
	if e.Index <= 4 {
		bits = 8
	}
	v, err := cosemUint(e.Value, bits)
	if err != nil {
		e.Error = enums.ErrorCodeUnmatchedType
		return err
	}
	switch e.Index {
	case 2:
		g.CommunicationSpeed = enums.BaudRate(v)
	case 3:
		err = g.SetWindowSizeTransmit(uint8(v))
	case 4:
		err = g.SetWindowSizeReceive(uint8(v))
	case 5:
		err = g.SetMaximumInfoLengthTransmit(uint16(v))
	case 6:
		err = g.SetMaximumInfoLengthReceive(uint16(v))
	case 7:
		g.InterCharachterTimeout = uint16(v)
	case 8:
		g.InactivityTimeout = uint16(v)
	case 9:
		g.DeviceAddress = uint16(v)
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
func (g *GXDLMSHdlcSetup) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// Load returns the load object content from XML.
//
// Parameters:
//
//	reader: XML reader.
func (g *GXDLMSHdlcSetup) Load(reader *GXXmlReader) error {
	ret, err := reader.ReadElementContentAsInt("Speed", 0)
	if err != nil {
		return err
	}
	g.CommunicationSpeed = enums.BaudRate(ret)
	ret, err = reader.ReadElementContentAsInt("WindowSizeTx", 0)
	if err != nil {
		return err
	}
	g.windowSizeTransmit = uint8(ret)
	ret, err = reader.ReadElementContentAsInt("WindowSizeRx", 0)
	if err != nil {
		return err
	}
	g.windowSizeReceive = uint8(ret)
	ret, err = reader.ReadElementContentAsInt("MaximumInfoLengthTx", 0)
	if err != nil {
		return err
	}
	g.maximumInfoLengthTransmit = uint16(ret)
	ret, err = reader.ReadElementContentAsInt("MaximumInfoLengthRx", 0)
	if err != nil {
		return err
	}
	g.maximumInfoLengthReceive = uint16(ret)
	ret, err = reader.ReadElementContentAsInt("InterCharachterTimeout", 0)
	if err != nil {
		return err
	}
	g.InterCharachterTimeout = uint16(ret)
	ret, err = reader.ReadElementContentAsInt("InactivityTimeout", 0)
	if err != nil {
		return err
	}
	g.InactivityTimeout = uint16(ret)
	ret, err = reader.ReadElementContentAsInt("DeviceAddress", 0)
	if err != nil {
		return err
	}
	g.DeviceAddress = uint16(ret)
	return err
}

// Save returns the save object content to XML.
//
// Parameters:
//
//	writer: XML writer.
func (g *GXDLMSHdlcSetup) Save(writer *GXXmlWriter) error {
	err := writer.WriteElementString("Speed", int(g.CommunicationSpeed))
	if err != nil {
		return err
	}
	err = writer.WriteElementString("WindowSizeTx", g.windowSizeTransmit)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("WindowSizeRx", g.windowSizeReceive)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("MaximumInfoLengthTx", g.maximumInfoLengthTransmit)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("MaximumInfoLengthRx", g.maximumInfoLengthReceive)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("InterCharachterTimeout", g.InterCharachterTimeout)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("InactivityTimeout", g.InactivityTimeout)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("DeviceAddress", g.DeviceAddress)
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
func (g *GXDLMSHdlcSetup) PostLoad(reader *GXXmlReader) error {
	return nil
}

// GetValues returns an array containing the object's current attribute values.
func (g *GXDLMSHdlcSetup) GetValues() []any {
	return []any{g.LogicalName(), g.CommunicationSpeed, g.windowSizeTransmit, g.windowSizeReceive,
		g.maximumInfoLengthTransmit, g.maximumInfoLengthReceive,
		g.InterCharachterTimeout, g.InactivityTimeout, g.DeviceAddress}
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
func (g *GXDLMSHdlcSetup) GetDataType(index int) (enums.DataType, error) {
	var dt enums.DataType
	switch index {
	case 1:
		dt = enums.DataTypeOctetString
	case 2:
		dt = enums.DataTypeEnum
	case 3:
		dt = enums.DataTypeUint8
	case 4:
		dt = enums.DataTypeUint8
	case 5:
		dt = enums.DataTypeUint16
	case 6:
		dt = enums.DataTypeUint16
	case 7:
		dt = enums.DataTypeUint16
	case 8:
		dt = enums.DataTypeUint16
	case 9:
		dt = enums.DataTypeUint16
	default:
		return enums.DataTypeNone, dlmserrors.ErrInvalidAttributeIndex
	}
	return dt, nil
}

// NewGXDLMSHdlcSetup creates a new HDLC setup object instance.
//
// The function validates `ln` before creating the object.
// `ln` is the Logical Name and `sn` is the Short Name of the object.
func NewGXDLMSHdlcSetup(ln string, sn int16) (*GXDLMSHdlcSetup, error) {
	err := ValidateLogicalName(ln)
	if err != nil {
		return nil, err
	}
	return &GXDLMSHdlcSetup{
		GXDLMSObject: GXDLMSObject{
			objectType:  enums.ObjectTypeIecHdlcSetup,
			logicalName: ln,
			ShortName:   sn,
			Version:     1,
		},
		CommunicationSpeed: enums.BaudRate9600, windowSizeTransmit: 1, windowSizeReceive: 1, maximumInfoLengthTransmit: 128, maximumInfoLengthReceive: 128, InterCharachterTimeout: 30, InactivityTimeout: 120,
	}, nil
}

// GetMaxSupportedVersion returns the highest supported COSEM class version.
func (g *GXDLMSHdlcSetup) GetMaxSupportedVersion() int { return 1 }
