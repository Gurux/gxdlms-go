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
	"fmt"
	"strings"

	"github.com/Gurux/gxdlms-go/dlmserrors"
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
)

// GXDLMSAutoConnect implements data transfer from the device to one or several destinations.
// GXDLMSAutoConnect represents the corresponding COSEM communication interface.
type GXDLMSAutoConnect struct {
	GXDLMSObject
	destinationsAsString bool

	// Mode defines the mode controlling the auto dial functionality concerning the
	// timing, the message type to be sent and the infrastructure to be used.
	Mode enums.AutoConnectMode

	// Repetitions the maximum number of trials in the case of unsuccessful dialling attempts.
	Repetitions uint8

	// RepetitionDelay the time delay, expressed in seconds until an unsuccessful dial attempt can be repeated.
	RepetitionDelay uint16

	// CallingWindow contains the start and end date/time stamp when the window becomes active.
	CallingWindow []types.GXKeyValuePair[types.GXDateTime, types.GXDateTime]

	// Destinations contains the list of destinations (for example phone numbers, email
	// addresses or their combinations) where the message(s) have to be sent
	// under certain conditions. The conditions and their link to the elements of
	// the array are not defined here.
	Destinations []string
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSAutoConnect) Base() *GXDLMSObject {
	return &g.GXDLMSObject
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
func (g *GXDLMSAutoConnect) GetAttributeIndexToRead(all bool) []int {
	var attributes []int
	// LN is static and read only once.
	if all || g.LogicalName() == "" {
		attributes = append(attributes, 1)
	}
	// Mode
	if all || g.CanRead(2) {
		attributes = append(attributes, 2)
	}
	// Repetitions
	if all || g.CanRead(3) {
		attributes = append(attributes, 3)
	}
	// RepetitionDelay
	if all || g.CanRead(4) {
		attributes = append(attributes, 4)
	}
	// CallingWindow
	if all || g.CanRead(5) {
		attributes = append(attributes, 5)
	}
	// Destinations
	if all || g.CanRead(6) {
		attributes = append(attributes, 6)
	}
	return attributes
}

// GetNames returns the names of attribute indexes.
func (g *GXDLMSAutoConnect) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemMode", "CosemRepetitions", "CosemRepetitionDelay", "CosemCallingWindow", "CosemDestinations")
}

// GetMethodNames returns the names of method indexes.
func (g *GXDLMSAutoConnect) GetMethodNames() []string {
	if g.Version == 0 {
		return cosemNames(&g.GXDLMSObject)
	}
	return cosemNames(&g.GXDLMSObject, "CosemConnect")
}

// GetAttributeCount returns the amount of attributes.
//
// Returns:
//
//	Count of attributes.
func (g *GXDLMSAutoConnect) GetAttributeCount() int {
	return 6
}

// GetMethodCount returns the amount of methods.
func (g *GXDLMSAutoConnect) GetMethodCount() int {
	if g.Version == 0 {
		return 0
	}
	return 1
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
func (g *GXDLMSAutoConnect) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	var err error
	var ret any
	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		ret = uint8(g.Mode)
	case 3:
		ret = g.Repetitions
	case 4:
		ret = g.RepetitionDelay
	case 5:
		cnt := len(g.CallingWindow)
		data := types.NewGXByteBuffer()
		err = data.SetUint8(uint8(enums.DataTypeArray))
		if err != nil {
			return nil, err
		}
		err = types.SetObjectCount(cnt, data)
		if err != nil {
			return nil, err
		}
		if cnt != 0 {
			for _, it := range g.CallingWindow {
				err = data.SetUint8(uint8(enums.DataTypeStructure))
				if err != nil {
					return nil, err
				}
				err = data.SetUint8(uint8(2))
				if err != nil {
					return nil, err
				}
				err = internal.SetData(settings, data, enums.DataTypeOctetString, it.Key)
				if err != nil {
					return nil, err
				}
				err = internal.SetData(settings, data, enums.DataTypeOctetString, it.Value)
				if err != nil {
					return nil, err
				}
			}
		}
		ret = data.Array()
	case 6:
		data := types.NewGXByteBuffer()
		err = data.SetUint8(uint8(enums.DataTypeArray))
		if err != nil {
			return nil, err
		}
		if g.Destinations == nil {
			err = types.SetObjectCount(0, data)
			if err != nil {
				return nil, err
			}
		} else {
			cnt := len(g.Destinations)
			err = types.SetObjectCount(cnt, data)
			if err != nil {
				return nil, err
			}
			for _, it := range g.Destinations {
				if g.destinationsAsString {
					err = internal.SetData(settings, data, enums.DataTypeString, it)
				} else {
					err = internal.SetData(settings, data, enums.DataTypeOctetString, []byte(it))
				}
				if err != nil {
					return nil, err
				}
			}
		}
		ret = data.Array()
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
func (g *GXDLMSAutoConnect) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	var err error
	switch e.Index {
	case 1:
		ln, err := helpers.ToLogicalName(e.Value)
		if err != nil {
			e.Error = enums.ErrorCodeReadWriteDenied
		}
		return g.SetLogicalName(ln)
	case 2:
		g.Mode = enums.AutoConnectMode(e.Value.(types.GXEnum).Value)
	case 3:
		g.Repetitions = e.Value.(uint8)
	case 4:
		g.RepetitionDelay = e.Value.(uint16)
	case 5:
		g.CallingWindow = g.CallingWindow[:0]
		if e.Value != nil {
			for _, tmp := range e.Value.(types.GXArray) {
				item := tmp.(types.GXStructure)
				start, err := internal.ChangeTypeFromByteArray(settings, item[0].([]byte), enums.DataTypeDateTime)
				if err != nil {
					return err
				}
				end, err := internal.ChangeTypeFromByteArray(settings, item[1].([]byte), enums.DataTypeDateTime)
				if err != nil {
					return err
				}
				g.CallingWindow = append(g.CallingWindow, *types.NewGXKeyValuePair(start.(types.GXDateTime), end.(types.GXDateTime)))
			}
		}
	case 6:
		g.Destinations = nil
		if e.Value != nil {
			arr := e.Value.(types.GXArray)
			items := []string{}
			for _, item := range arr {
				var it string
				if _, ok := item.([]byte); ok {
					ret, err := internal.ChangeTypeFromByteArray(settings, item.([]byte), enums.DataTypeString)
					if err != nil {
						return err
					}
					it = ret.(string)
				} else {
					it = fmt.Sprint(item)
					g.destinationsAsString = true
				}
				items = append(items, it)
			}
			g.Destinations = items
		}
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
	}
	return err
}

// Invoke returns the invokes method.
//
// Parameters:
//
//	settings: DLMS settings.
//	e: Invoke parameters.
func (g *GXDLMSAutoConnect) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	if e.Index != 1 {
		e.Error = enums.ErrorCodeReadWriteDenied
	}
	return nil, nil
}

// Load returns the load object content from XML.
//
// Parameters:
//
//	reader: XML reader.
func (g *GXDLMSAutoConnect) Load(reader *GXXmlReader) error {
	ret, err := reader.ReadElementContentAsInt("Mode", 1)
	if err != nil {
		return err
	}
	g.Mode = enums.AutoConnectMode(ret)
	ret, err = reader.ReadElementContentAsInt("Repetitions", 1)
	if err != nil {
		return err
	}
	g.Repetitions = uint8(ret)
	ret, err = reader.ReadElementContentAsInt("RepetitionDelay", 1)
	if err != nil {
		return err
	}
	g.RepetitionDelay = uint16(ret)
	g.CallingWindow = g.CallingWindow[:0]
	if ret, err := reader.IsStartElementNamed("CallingWindow", true); ret && err == nil {
		for {
			ret, err = reader.IsStartElementNamed("Item", true)
			if err != nil {
				return err
			}
			if !ret {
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
			g.CallingWindow = append(g.CallingWindow, *types.NewGXKeyValuePair(start, end))
		}
		if err := reader.ReadEndElement("CallingWindow"); err != nil {
			return err
		}
	}
	ret2, err := reader.ReadElementContentAsString("Destinations", "")
	if err != nil {
		return err
	}
	g.Destinations = strings.Split(ret2, ";")
	return err
}

// Save returns the save object content to XML.
//
// Parameters:
//
//	writer: XML writer.
func (g *GXDLMSAutoConnect) Save(writer *GXXmlWriter) error {
	err := writer.WriteElementString("Mode", int(g.Mode))
	if err != nil {
		return err
	}
	err = writer.WriteElementString("Repetitions", g.Repetitions)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("RepetitionDelay", g.RepetitionDelay)
	if err != nil {
		return err
	}
	if err := writer.WriteStartElement("CallingWindow"); err != nil {
		return err
	}
	if g.CallingWindow != nil {
		for _, it := range g.CallingWindow {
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
	if g.Destinations != nil {
		if err := writer.WriteElementString("Destinations", strings.Join(g.Destinations, ";")); err != nil {
			return err
		}
	}
	return err
}

// PostLoad returns the handle actions after Load.
//
// Parameters:
//
//	reader: XML reader.
func (g *GXDLMSAutoConnect) PostLoad(reader *GXXmlReader) error {
	return nil
}

// GetValues returns an array containing the object's current attribute values.
func (g *GXDLMSAutoConnect) GetValues() []any {
	return []any{g.LogicalName(), g.Mode, g.Repetitions, g.RepetitionDelay, g.CallingWindow, g.Destinations}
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
func (g *GXDLMSAutoConnect) GetDataType(index int) (enums.DataType, error) {
	var ret enums.DataType
	switch index {
	case 1:
		ret = enums.DataTypeOctetString
	case 2:
		ret = enums.DataTypeEnum
	case 3:
		ret = enums.DataTypeUint8
	case 4:
		ret = enums.DataTypeUint16
	case 5:
		ret = enums.DataTypeArray
	case 6:
		ret = enums.DataTypeArray
	default:
		return enums.DataTypeNone, dlmserrors.ErrInvalidAttributeIndex
	}
	return ret, nil
}

// Connect returns the initiates the connection process.
//
// Parameters:
//
//	client: DLMS client.
//
// Returns:
//
//	Action bytes.
func (g *GXDLMSAutoConnect) Connect(client IGXDLMSClient) ([][]byte, error) {
	return client.Method(g, 1, int8(0), enums.DataTypeInt8)
}

// NewGXDLMSAutoConnect creates a new auto connect object instance.
//
// The function validates `ln` before creating the object.
// `ln` is the Logical Name and `sn` is the Short Name of the object.
func NewGXDLMSAutoConnect(ln string, sn int16) (*GXDLMSAutoConnect, error) {
	err := ValidateLogicalName(ln)
	if err != nil {
		return nil, err
	}
	return &GXDLMSAutoConnect{
		GXDLMSObject: GXDLMSObject{
			objectType:  enums.ObjectTypeAutoConnect,
			logicalName: ln,
			ShortName:   sn,
			Version:     2,
		},
		CallingWindow: []types.GXKeyValuePair[types.GXDateTime, types.GXDateTime]{},
	}, nil
}

// GetMaxSupportedVersion returns the highest supported COSEM class version.
func (g *GXDLMSAutoConnect) GetMaxSupportedVersion() int { return 2 }
