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

	"github.com/Gurux/gxdlms-go/dlmserrors"
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
)

// GXDLMSAutoAnswer represents the corresponding COSEM communication interface.
type GXDLMSAutoAnswer struct {
	GXDLMSObject
	// Mode stores the Mode protocol attribute.
	Mode enums.AutoAnswerMode

	// ListeningWindow stores the ListeningWindow protocol attribute.
	ListeningWindow []types.GXKeyValuePair[types.GXDateTime, types.GXDateTime]

	// Status stores the Status protocol attribute.
	Status enums.AutoAnswerStatus

	// NumberOfCalls stores the NumberOfCalls protocol attribute.
	NumberOfCalls uint8

	// NumberOfRingsInListeningWindow number of rings within the window defined by ListeningWindow.
	NumberOfRingsInListeningWindow uint8

	// NumberOfRingsOutListeningWindow number of rings outside the window defined by ListeningWindow.
	NumberOfRingsOutListeningWindow uint8

	// AllowedCallers number of rings outside the window defined by ListeningWindow.
	AllowedCallers []types.GXKeyValuePair[string, enums.CallType]
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSAutoAnswer) Base() *GXDLMSObject {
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
func (g *GXDLMSAutoAnswer) GetAttributeIndexToRead(all bool) []int {
	var attributes []int
	// LN is static and read only once.
	if all || g.LogicalName() == "" {
		attributes = append(attributes, 1)
	}
	// Mode is static and read only once.
	if all || !g.IsRead(2) {
		attributes = append(attributes, 2)
	}
	// ListeningWindow is static and read only once.
	if all || !g.IsRead(3) {
		attributes = append(attributes, 3)
	}
	// Status is not static.
	if all || g.CanRead(4) {
		attributes = append(attributes, 4)
	}
	// NumberOfCalls is static and read only once.
	if all || !g.IsRead(5) {
		attributes = append(attributes, 5)
	}
	// NumberOfRingsInListeningWindow is static and read only once.
	if all || !g.IsRead(6) {
		attributes = append(attributes, 6)
	}
	if g.Version > 1 {
		// Allowed callers.
		if all || !g.IsRead(7) {
			attributes = append(attributes, 7)
		}
	}
	return attributes
}

// GetNames returns the names of attribute indexes.
func (g *GXDLMSAutoAnswer) GetNames() []string {
	if g.Version > 1 {
		return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemMode", "CosemListeningWindow", "CosemStatus", "CosemNumberOfCalls", "CosemNumberOfRingsInListeningWindow", "CosemAllowedcallers")
	}
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemMode", "CosemListeningWindow", "CosemStatus", "CosemNumberOfCalls", "CosemNumberOfRingsInListeningWindow")
}

// GetMethodNames returns the names of method indexes.
func (g *GXDLMSAutoAnswer) GetMethodNames() []string {
	return cosemNames(&g.GXDLMSObject)
}

// GetAttributeCount returns the amount of attributes.
//
// Returns:
//
//	Count of attributes.
func (g *GXDLMSAutoAnswer) GetAttributeCount() int {
	if g.Version > 1 {
		return 7
	}
	return 6
}

// GetMethodCount returns the amount of methods.
func (g *GXDLMSAutoAnswer) GetMethodCount() int {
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
func (g *GXDLMSAutoAnswer) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	var err error
	if e.Index == 1 {
		return helpers.LogicalNameToBytes(g.LogicalName())
	}
	if e.Index == 2 {
		return uint8(g.Mode), nil
	}
	if e.Index == 3 {
		cnt := len(g.ListeningWindow)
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
			for _, it := range g.ListeningWindow {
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
		return data.Array(), nil
	}
	if e.Index == 4 {
		return uint8(g.Status), nil
	}
	if e.Index == 5 {
		return g.NumberOfCalls, nil
	}
	if e.Index == 6 {
		data := types.NewGXByteBuffer()
		err = data.SetUint8(uint8(enums.DataTypeStructure))
		if err != nil {
			return nil, err
		}
		err = types.SetObjectCount(2, data)
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, data, enums.DataTypeUint8, g.NumberOfRingsInListeningWindow)
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, data, enums.DataTypeUint8, g.NumberOfRingsOutListeningWindow)
		if err != nil {
			return nil, err
		}
		return data.Array(), nil
	}
	if e.Index == 7 && g.Version > 1 {
		cnt := len(g.AllowedCallers)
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
			for _, it := range g.AllowedCallers {
				err = data.SetUint8(uint8(enums.DataTypeStructure))
				if err != nil {
					return nil, err
				}
				err = data.SetUint8(uint8(2))
				if err != nil {
					return nil, err
				}
				err = internal.SetData(settings, data, enums.DataTypeOctetString, []byte(it.Key))
				if err != nil {
					return nil, err
				}
				err = internal.SetData(settings, data, enums.DataTypeEnum, byte(it.Value))
				if err != nil {
					return nil, err
				}
			}
		}
		return data.Array(), nil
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
func (g *GXDLMSAutoAnswer) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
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
		g.Mode = enums.AutoAnswerMode(e.Value.(types.GXEnum).Value)
	case 3:
		g.ListeningWindow = g.ListeningWindow[:0]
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
				g.ListeningWindow = append(g.ListeningWindow, *types.NewGXKeyValuePair(start.(types.GXDateTime), end.(types.GXDateTime)))
			}
		}
	case 4:
		g.Status = enums.AutoAnswerStatus(e.Value.(types.GXEnum).Value)
	case 5:
		g.NumberOfCalls = e.Value.(uint8)
	case 6:
		g.NumberOfRingsInListeningWindow = 0
		g.NumberOfRingsOutListeningWindow = 0

		if e.Value != nil {
			arr := e.Value.(types.GXStructure)
			g.NumberOfRingsInListeningWindow = arr[0].(uint8)
			g.NumberOfRingsOutListeningWindow = arr[1].(uint8)
		}
	case 7:
		g.AllowedCallers = g.AllowedCallers[:0]
		if e.Value != nil {
			for _, tmp := range e.Value.(types.GXArray) {
				item := tmp.(types.GXStructure)
				callerID := string(item[0].([]uint8))
				callType := enums.CallType(item[1].(types.GXEnum).Value)
				g.AllowedCallers = append(g.AllowedCallers, *types.NewGXKeyValuePair(callerID, callType))
			}
		}
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
	}
	return nil
}

// Invoke returns the invokes method.
//
// Parameters:
//
//	settings: DLMS settings.
//	e: Invoke parameters.
func (g *GXDLMSAutoAnswer) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// Load returns the load object content from XML.
//
// Parameters:
//
//	reader: XML reader.
func (g *GXDLMSAutoAnswer) Load(reader *GXXmlReader) error {
	ret, err := reader.ReadElementContentAsInt("Mode", 0)
	if err != nil {
		return err
	}
	g.Mode = enums.AutoAnswerMode(ret)
	g.ListeningWindow = g.ListeningWindow[:0]
	if ret, err := reader.IsStartElementNamed("ListeningWindow", true); ret && err == nil {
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
			g.ListeningWindow = append(g.ListeningWindow, *types.NewGXKeyValuePair(start, end))
		}
		if err := reader.ReadEndElement("ListeningWindow"); err != nil {
			return err
		}
	}
	ret, err = reader.ReadElementContentAsInt("Status", 0)
	if err != nil {
		return err
	}
	g.Status = enums.AutoAnswerStatus(ret)
	ret, err = reader.ReadElementContentAsInt("NumberOfCalls", 0)
	if err != nil {
		return err
	}
	g.NumberOfCalls = uint8(ret)
	ret, err = reader.ReadElementContentAsInt("NumberOfRingsInListeningWindow", 0)
	if err != nil {
		return err
	}
	g.NumberOfRingsInListeningWindow = uint8(ret)
	ret, err = reader.ReadElementContentAsInt("NumberOfRingsOutListeningWindow", 0)
	if err != nil {
		return err
	}
	g.NumberOfRingsOutListeningWindow = uint8(ret)
	if ret, err := reader.IsStartElementNamed("AllowedCallers", true); ret && err == nil {
		for {
			ret, err = reader.IsStartElementNamed("Item", true)
			if err != nil {
				return err
			}
			if !ret {
				break
			}

			callerID, err := reader.ReadElementContentAsString("Id", "")
			if err != nil {
				return err
			}
			ret, err := reader.ReadElementContentAsInt("Type", 0)
			if err != nil {
				return err
			}
			callType := enums.CallType(ret)
			g.AllowedCallers = append(g.AllowedCallers, *types.NewGXKeyValuePair(callerID, callType))
		}
		if err := reader.ReadEndElement("AllowedCallers"); err != nil {
			return err
		}
	}
	return err
}

// Save returns the save object content to XML.
//
// Parameters:
//
//	writer: XML writer.
func (g *GXDLMSAutoAnswer) Save(writer *GXXmlWriter) error {
	err := writer.WriteElementString("Mode", int(g.Mode))
	if err != nil {
		return err
	}
	if g.ListeningWindow != nil {
		if err := writer.WriteStartElement("ListeningWindow"); err != nil {
			return err
		}
		for k, v := range g.ListeningWindow {
			if err := writer.WriteStartElement("Item"); err != nil {
				return err
			}
			err = writer.WriteElementString("Start", k)
			if err != nil {
				return err
			}
			err = writer.WriteElementString("End", v)
			if err != nil {
				return err
			}
			if err := writer.WriteEndElement(); err != nil {
				return err
			}
		}
		if err := writer.WriteEndElement(); err != nil {
			return err
		}
	}
	err = writer.WriteElementString("Status", int(g.Status))
	if err != nil {
		return err
	}
	err = writer.WriteElementString("NumberOfCalls", g.NumberOfCalls)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("NumberOfRingsInListeningWindow", g.NumberOfRingsInListeningWindow)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("NumberOfRingsOutListeningWindow", g.NumberOfRingsOutListeningWindow)
	if err != nil {
		return err
	}
	if g.AllowedCallers != nil {
		if err := writer.WriteStartElement("AllowedCallers"); err != nil {
			return err
		}
		for _, it := range g.AllowedCallers {
			if err := writer.WriteStartElement("Item"); err != nil {
				return err
			}
			err = writer.WriteElementString("Id", it.Key)
			if err != nil {
				return err
			}
			err = writer.WriteElementString("Type", int(it.Value))
			if err != nil {
				return err
			}
			if err := writer.WriteEndElement(); err != nil {
				return err
			}
		}
		if err := writer.WriteEndElement(); err != nil {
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
func (g *GXDLMSAutoAnswer) PostLoad(reader *GXXmlReader) error {
	return nil
}

// GetValues returns an array containing the object's current attribute values.
func (g *GXDLMSAutoAnswer) GetValues() []any {
	return []any{g.LogicalName(), g.Mode, g.ListeningWindow, g.Status, g.NumberOfCalls,
		fmt.Sprintf("%d/%d", g.NumberOfRingsInListeningWindow, g.NumberOfRingsOutListeningWindow), g.AllowedCallers}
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
func (g *GXDLMSAutoAnswer) GetDataType(index int) (enums.DataType, error) {
	ret := enums.DataTypeNone
	switch index {
	case 1:
		ret = enums.DataTypeOctetString
	case 2:
		ret = enums.DataTypeEnum
	case 3:
		ret = enums.DataTypeArray
	case 4:
		ret = enums.DataTypeEnum
	case 5:
		ret = enums.DataTypeUint8
	case 6:
		ret = enums.DataTypeArray
	case 7:
		if g.Version > 1 {
			ret = enums.DataTypeArray
		}
	}
	if ret == enums.DataTypeNone {
		return enums.DataTypeNone, dlmserrors.ErrInvalidAttributeIndex
	}
	return ret, nil
}

// NewGXDLMSAutoAnswer creates a new auto answer object instance.
//
// The function validates `ln` before creating the object.
// `ln` is the Logical Name and `sn` is the Short Name of the object.
func NewGXDLMSAutoAnswer(ln string, sn int16) (*GXDLMSAutoAnswer, error) {
	err := ValidateLogicalName(ln)
	if err != nil {
		return nil, err
	}
	return &GXDLMSAutoAnswer{
		GXDLMSObject: GXDLMSObject{
			objectType:  enums.ObjectTypeAutoAnswer,
			logicalName: ln,
			ShortName:   sn,
			Version:     2,
		},
		ListeningWindow: []types.GXKeyValuePair[types.GXDateTime, types.GXDateTime]{}, AllowedCallers: []types.GXKeyValuePair[string, enums.CallType]{},
	}, nil
}

// GetMaxSupportedVersion returns the highest supported COSEM class version.
func (g *GXDLMSAutoAnswer) GetMaxSupportedVersion() int { return 2 }
