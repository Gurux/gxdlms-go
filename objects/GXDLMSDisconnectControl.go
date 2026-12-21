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
	"errors"
	"github.com/Gurux/gxdlms-go/dlmserrors"
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
)

// GXDLMSDisconnectControl represents the corresponding COSEM communication interface.
type GXDLMSDisconnectControl struct {
	GXDLMSObject
	// OutputState output state of COSEM Disconnect Control object.
	OutputState bool

	// ControlState output state of COSEM Disconnect Control object.
	ControlState enums.ControlState

	// ControlMode control mode of COSEM Disconnect Control object.
	ControlMode enums.ControlMode
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSDisconnectControl) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// Invoke returns the invokes method.
//
// Parameters:
//
//	settings: DLMS settings.
//	e: Invoke parameters.
func (g *GXDLMSDisconnectControl) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	if g.Version < 2 || e.Index < 1 || e.Index > 4 {
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, nil
	}
	mode := g.ControlMode
	switch {
	case mode == 0:
		g.ControlState = 1
	case e.Index == 1:
		g.ControlState = 0
	case e.Index == 2 && g.ControlState == 0:
		g.ControlState = 2
		if mode == 2 || mode == 4 || mode == 7 {
			g.ControlState = 1
		}
	case e.Index == 2 && g.ControlState == 2 && mode == 7:
		g.ControlState = 1
	case e.Index == 3 && g.ControlState == 1 && (mode == 1 || mode == 2 || mode == 5):
		g.ControlState = 2
	case e.Index == 4 && g.ControlState == 2:
		g.ControlState = 1
	}
	g.OutputState = g.ControlState == 1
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
func (g *GXDLMSDisconnectControl) GetAttributeIndexToRead(all bool) []int {
	var attributes []int
	// LN is static and read only once.
	if all || g.LogicalName() == "" {
		attributes = append(attributes, 1)
	}
	// OutputState
	if all || g.CanRead(2) {
		attributes = append(attributes, 2)
	}
	// ControlState
	if all || g.CanRead(3) {
		attributes = append(attributes, 3)
	}
	// ControlMode
	if all || g.CanRead(4) {
		attributes = append(attributes, 4)
	}
	return attributes
}

// GetNames returns the names of attribute indexes.
func (g *GXDLMSDisconnectControl) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemOutputState", "CosemControlState", "CosemControlMode")
}

// GetMethodNames returns the names of method indexes.
func (g *GXDLMSDisconnectControl) GetMethodNames() []string {
	if g.Version >= 2 {
		return cosemNames(&g.GXDLMSObject, "CosemRemotedisconnect", "CosemRemotereconnect", "Manual disconnect", "Manual reconnect")
	}
	return cosemNames(&g.GXDLMSObject, "CosemRemotedisconnect", "CosemRemotereconnect")
}

// GetAttributeCount returns the amount of attributes.
//
// Returns:
//
//	Count of attributes.
func (g *GXDLMSDisconnectControl) GetAttributeCount() int {
	return 4
}

// GetMethodCount returns the amount of methods.
func (g *GXDLMSDisconnectControl) GetMethodCount() int {
	if g.Version >= 2 {
		return 4
	}
	return 2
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
func (g *GXDLMSDisconnectControl) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	if e.Index == 1 {
		return helpers.LogicalNameToBytes(g.LogicalName())
	}
	if e.Index == 2 {
		return g.OutputState, nil
	}
	if e.Index == 3 {
		return uint8(g.ControlState), nil
	}
	if e.Index == 4 {
		return uint8(g.ControlMode), nil
	}
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// SetValue returns the set value of given attribute.
// When raw parameter us not used example register multiplies value by scalar.
//
// Parameters:
//
//	settings: DLMS settings.
//	e: Set parameters.
func (g *GXDLMSDisconnectControl) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	switch e.Index {
	case 1:
		ln, err := helpers.ToLogicalName(e.Value)
		if err != nil {
			e.Error = enums.ErrorCodeReadWriteDenied
		}
		err = g.SetLogicalName(ln)
		if err != nil {
			return err
		}
	case 2:
		g.OutputState = e.Value.(bool)
	case 3:
		g.ControlState = enums.ControlState(e.Value.(types.GXEnum).Value)
	case 4:
		g.ControlMode = enums.ControlMode(e.Value.(types.GXEnum).Value)
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
	}
	return nil
}

// Load returns the load object content from XML.
//
// Parameters:
//
//	reader: XML reader.
func (g *GXDLMSDisconnectControl) Load(reader *GXXmlReader) error {
	var err error
	outputState, err := reader.ReadElementContentAsBool("OutputState", false)
	if err != nil {
		return err
	}
	g.OutputState = outputState
	ret, err := reader.ReadElementContentAsInt("ControlState", 0)
	if err != nil {
		return err
	}
	g.ControlState = enums.ControlState(ret)
	ret, err = reader.ReadElementContentAsInt("ControlMode", 0)
	if err != nil {
		return err
	}
	g.ControlMode = enums.ControlMode(ret)
	return err
}

// Save returns the save object content to XML.
//
// Parameters:
//
//	writer: XML writer.
func (g *GXDLMSDisconnectControl) Save(writer *GXXmlWriter) error {
	err := writer.WriteElementString("OutputState", g.OutputState)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("ControlState", int(g.ControlState))
	if err != nil {
		return err
	}
	return writer.WriteElementString("ControlMode", int(g.ControlMode))
}

// PostLoad returns the handle actions after Load.
//
// Parameters:
//
//	reader: XML reader.
func (g *GXDLMSDisconnectControl) PostLoad(reader *GXXmlReader) error {
	return nil
}

// RemoteDisconnect returns the forces the disconnect control object into 'disconnected' state
// if remote disconnection is enabled(control mode > 0).
//
// Parameters:
//
//	client: DLMS client.
//
// Returns:
//
//	Action bytes.
func (g *GXDLMSDisconnectControl) RemoteDisconnect(client IGXDLMSClient) ([][]uint8, error) {
	return client.Method(g, 1, int8(0), enums.DataTypeInt8)
}

// RemoteReconnect returns the forces the disconnect control object into the 'ready_for_reconnection'
// state if a direct remote reconnection is disabled(control_mode = 1, 3, 5, 6).
// Forces the disconnect control object into the 'connected' state if
// a direct remote reconnection is enabled(control_mode = 2, 4).
//
// Parameters:
//
//	client: DLMS client.
//
// Returns:
//
//	Action bytes.
func (g *GXDLMSDisconnectControl) RemoteReconnect(client IGXDLMSClient) ([][]uint8, error) {
	return client.Method(g, 2, int8(0), enums.DataTypeInt8)
}

// ManualDisconnect builds a version 2 manual disconnect request.
func (g *GXDLMSDisconnectControl) ManualDisconnect(client IGXDLMSClient) ([][]uint8, error) {
	if g.Version < 2 {
		return nil, errors.New("manual actions require Disconnect Control version 2")
	}
	return client.Method(g, 3, int8(0), enums.DataTypeInt8)
}

// ManualReconnect builds a version 2 manual reconnect request.
func (g *GXDLMSDisconnectControl) ManualReconnect(client IGXDLMSClient) ([][]uint8, error) {
	if g.Version < 2 {
		return nil, errors.New("manual actions require Disconnect Control version 2")
	}
	return client.Method(g, 4, int8(0), enums.DataTypeInt8)
}

// GetValues returns an array containing the object's current attribute values.
func (g *GXDLMSDisconnectControl) GetValues() []any {
	return []any{g.LogicalName(), g.OutputState, g.ControlState, g.ControlMode}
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
func (g *GXDLMSDisconnectControl) GetDataType(index int) (enums.DataType, error) {
	if index == 1 {
		return enums.DataTypeOctetString, nil
	}
	if index == 2 {
		return enums.DataTypeBoolean, nil
	}
	if index == 3 {
		return enums.DataTypeEnum, nil
	}
	if index == 4 {
		return enums.DataTypeEnum, nil
	}
	return 0, dlmserrors.ErrInvalidAttributeIndex
}

// NewGXDLMSDisconnectControl creates a new disconnect control object instance.
//
// The function validates `ln` before creating the object.
// `ln` is the Logical Name and `sn` is the Short Name of the object.
func NewGXDLMSDisconnectControl(ln string, sn int16) (*GXDLMSDisconnectControl, error) {
	err := ValidateLogicalName(ln)
	if err != nil {
		return nil, err
	}
	return &GXDLMSDisconnectControl{
		GXDLMSObject: GXDLMSObject{
			objectType:  enums.ObjectTypeDisconnectControl,
			logicalName: ln,
			ShortName:   sn,
			Version:     1,
		},
	}, nil
}

// GetMaxSupportedVersion returns the highest supported COSEM class version.
func (g *GXDLMSDisconnectControl) GetMaxSupportedVersion() int { return 2 }
