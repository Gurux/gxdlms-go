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

// GXDLMSTcpUdpSetup represents the corresponding COSEM communication interface.
type GXDLMSTcpUdpSetup struct {
	GXDLMSObject
	// Port tCP/UDP port number on which the physical device is
	// listening for the DLMS/COSEM application.
	Port uint16

	// IPReference references an IP setup object by its logical name. The referenced object
	// contains information about the IP Address settings of the IP layer
	// supporting the TCP-UDP layer.
	IPReference string

	// MaximumSegmentSize tCP can indicate the maximum receive segment size to its partner.
	MaximumSegmentSize uint16

	// MaximumSimultaneousConnections the maximum number of simultaneous connections the COSEM
	// TCP/UDP based transport layer is able to support.
	MaximumSimultaneousConnections uint8

	// InactivityTimeout defines the time, expressed in seconds over which, if no frame is
	// received from the COSEM client, the inactive TCP connection shall be aborted.
	// When this value is set to 0, this means that the inactivity_time_out is
	// not operational. In other words, a TCP connection, once established,
	// in normal conditions no power failure, etc. will never be aborted by the COSEM server.
	InactivityTimeout uint16
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSTcpUdpSetup) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// Invoke returns the invokes method.
//
// Parameters:
//
//	settings: DLMS settings.
//	e: Invoke parameters.
func (g *GXDLMSTcpUdpSetup) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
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
func (g *GXDLMSTcpUdpSetup) GetAttributeIndexToRead(all bool) []int {
	var attributes []int
	// LN is static and read only once.
	if all || g.LogicalName() == "" {
		attributes = append(attributes, 1)
	}
	// Port
	if all || !g.IsRead(2) {
		attributes = append(attributes, 2)
	}
	// IPReference
	if all || !g.IsRead(3) {
		attributes = append(attributes, 3)
	}
	// MaximumSegmentSize
	if all || !g.IsRead(4) {
		attributes = append(attributes, 4)
	}
	// MaximumSimultaneousConnections
	if all || !g.IsRead(5) {
		attributes = append(attributes, 5)
	}
	// InactivityTimeout
	if all || !g.IsRead(6) {
		attributes = append(attributes, 6)
	}
	return attributes
}

// GetNames returns the names of attribute indexes.
func (g *GXDLMSTcpUdpSetup) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemPort", "CosemIPReference", "CosemMaximumSegmentSize", "CosemMaximumSimultaneousConnections", "CosemInactivityTimeout")
}

// GetMethodNames returns the names of method indexes.
func (g *GXDLMSTcpUdpSetup) GetMethodNames() []string {
	return cosemNames(&g.GXDLMSObject)
}

// GetAttributeCount returns the amount of attributes.
//
// Returns:
//
//	Count of attributes.
func (g *GXDLMSTcpUdpSetup) GetAttributeCount() int {
	return 6
}

// GetMethodCount returns the amount of methods.
func (g *GXDLMSTcpUdpSetup) GetMethodCount() int {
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
func (g *GXDLMSTcpUdpSetup) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		return g.Port, nil
	case 3:
		return helpers.LogicalNameToBytes(g.IPReference)
	case 4:
		return g.MaximumSegmentSize, nil
	case 5:
		return g.MaximumSimultaneousConnections, nil
	case 6:
		return g.InactivityTimeout, nil
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
	}
	return nil, nil
}

// SetValue returns the set value of given attribute.
// When raw parameter us not used example register multiplies value by scalar.
//
// Parameters:
//
//	settings: DLMS settings.
//	e: Set parameters.
func (g *GXDLMSTcpUdpSetup) SetValue(conf *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	if e.Index == 1 {
		return cosemSetLogicalName(&g.GXDLMSObject, e)
	}
	if e.Index == 3 {
		ln, err := helpers.ToLogicalName(e.Value)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.IPReference = ln
		return nil
	}
	if e.Index < 2 || e.Index > 6 {
		e.Error = enums.ErrorCodeReadWriteDenied
		return dlmserrors.ErrInvalidAttributeIndex
	}
	bits := 16
	if e.Index == 5 {
		bits = 8
	}
	v, err := cosemUint(e.Value, bits)
	if err != nil {
		e.Error = enums.ErrorCodeUnmatchedType
		return err
	}
	switch e.Index {
	case 2:
		g.Port = uint16(v)
	case 4:
		g.MaximumSegmentSize = uint16(v)
	case 5:
		g.MaximumSimultaneousConnections = uint8(v)
	case 6:
		g.InactivityTimeout = uint16(v)
	}
	return nil
}

// Load returns the load object content from XML.
//
// Parameters:
//
//	reader: XML reader.
func (g *GXDLMSTcpUdpSetup) Load(reader *GXXmlReader) error {
	var err error
	g.Port, err = reader.ReadElementContentAsUInt16("Port", 0)
	if err != nil {
		return err
	}
	g.IPReference, err = reader.ReadElementContentAsString("IPReference", "")
	if err != nil {
		return err
	}
	g.MaximumSegmentSize, err = reader.ReadElementContentAsUInt16("MaximumSegmentSize", 0)
	if err != nil {
		return err
	}
	g.MaximumSimultaneousConnections, err = reader.ReadElementContentAsUInt8("MaximumSimultaneousConnections", 0)
	if err != nil {
		return err
	}
	g.InactivityTimeout, err = reader.ReadElementContentAsUInt16("InactivityTimeout", 0)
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
func (g *GXDLMSTcpUdpSetup) Save(writer *GXXmlWriter) error {
	err := writer.WriteElementString("Port", g.Port)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("IPReference", g.IPReference)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("MaximumSegmentSize", g.MaximumSegmentSize)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("MaximumSimultaneousConnections", g.MaximumSimultaneousConnections)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("InactivityTimeout", g.InactivityTimeout)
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
func (g *GXDLMSTcpUdpSetup) PostLoad(reader *GXXmlReader) error {
	return nil
}

// GetValues returns an array containing the object's current attribute values.
func (g *GXDLMSTcpUdpSetup) GetValues() []any {
	return []any{g.LogicalName(), g.Port, g.IPReference, g.MaximumSegmentSize, g.MaximumSimultaneousConnections, g.InactivityTimeout}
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
func (g *GXDLMSTcpUdpSetup) GetDataType(index int) (enums.DataType, error) {
	var ret enums.DataType
	switch index {
	case 1:
		ret = enums.DataTypeOctetString
	case 2:
		ret = enums.DataTypeUint16
	case 3:
		ret = enums.DataTypeOctetString
	case 4:
		ret = enums.DataTypeUint16
	case 5:
		ret = enums.DataTypeUint8
	case 6:
		ret = enums.DataTypeUint16
	default:
		return 0, dlmserrors.ErrInvalidAttributeIndex
	}
	return ret, nil
}

// NewGXDLMSTcpUdpSetup creates a new TcpUdp setup object instance.
//
// The function validates `ln` before creating the object.
// `ln` is the Logical Name and `sn` is the Short Name of the object.
func NewGXDLMSTcpUdpSetup(ln string, sn int16) (*GXDLMSTcpUdpSetup, error) {
	err := ValidateLogicalName(ln)
	if err != nil {
		return nil, err
	}
	return &GXDLMSTcpUdpSetup{
		GXDLMSObject: GXDLMSObject{
			objectType:  enums.ObjectTypeTCPUDPSetup,
			logicalName: ln,
			ShortName:   sn,
		},
		Port: 4059, MaximumSegmentSize: 576, InactivityTimeout: 180,
	}, nil
}

// GetMaxSupportedVersion returns the highest supported COSEM class version.
func (g *GXDLMSTcpUdpSetup) GetMaxSupportedVersion() int { return 0 }
