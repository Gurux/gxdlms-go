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

// GXDLMSGprsSetup represents the corresponding COSEM communication interface.
type GXDLMSGprsSetup struct {
	GXDLMSObject
	// APN stores the APN protocol attribute.
	APN string

	// PINCode stores the PINCode protocol attribute.
	PINCode uint16

	// DefaultQualityOfService stores the DefaultQualityOfService protocol attribute.
	DefaultQualityOfService GXDLMSQosElement

	// RequestedQualityOfService stores the RequestedQualityOfService protocol attribute.
	RequestedQualityOfService GXDLMSQosElement
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSGprsSetup) Base() *GXDLMSObject {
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
func (g *GXDLMSGprsSetup) GetAttributeIndexToRead(all bool) []int {
	var attributes []int
	// LN is static and read only once.
	if all || g.LogicalName() == "" {
		attributes = append(attributes, 1)
	}
	// APN
	if all || !g.IsRead(2) {
		attributes = append(attributes, 2)
	}
	// PINCode
	if all || !g.IsRead(3) {
		attributes = append(attributes, 3)
	}
	// DefaultQualityOfService + RequestedQualityOfService
	if all || !g.IsRead(4) {
		attributes = append(attributes, 4)
	}
	return attributes
}

// GetNames returns the names of attribute indexes.
func (g *GXDLMSGprsSetup) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemAPN", "CosemPINCode", "CosemDefaultQualityOfServiceandRequestedQualityOfService")
}

// GetMethodNames returns the names of method indexes.
func (g *GXDLMSGprsSetup) GetMethodNames() []string {
	return cosemNames(&g.GXDLMSObject)
}

// GetAttributeCount returns the amount of attributes.
//
// Returns:
//
//	Count of attributes.
func (g *GXDLMSGprsSetup) GetAttributeCount() int {
	return 4
}

// GetMethodCount returns the amount of methods.
func (g *GXDLMSGprsSetup) GetMethodCount() int {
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
func (g *GXDLMSGprsSetup) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	var ret any
	var err error
	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		if g.APN != "" {
			ret = []byte(g.APN)
		}
	case 3:
		ret = g.PINCode
	case 4:
		data := types.NewGXByteBuffer()
		err = data.SetUint8(uint8(enums.DataTypeStructure))
		if err != nil {
			return nil, err
		}
		err = data.SetUint8(uint8(2))
		if err != nil {
			return nil, err
		}
		err = data.SetUint8(uint8(enums.DataTypeStructure))
		if err != nil {
			return nil, err
		}
		err = data.SetUint8(uint8(5))
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, data, enums.DataTypeUint8, g.DefaultQualityOfService.Precedence)
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, data, enums.DataTypeUint8, g.DefaultQualityOfService.Delay)
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, data, enums.DataTypeUint8, g.DefaultQualityOfService.Reliability)
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, data, enums.DataTypeUint8, g.DefaultQualityOfService.PeakThroughput)
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, data, enums.DataTypeUint8, g.DefaultQualityOfService.MeanThroughput)
		if err != nil {
			return nil, err
		}
		err = data.SetUint8(uint8(enums.DataTypeStructure))
		if err != nil {
			return nil, err
		}
		err = data.SetUint8(uint8(5))
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, data, enums.DataTypeUint8, g.RequestedQualityOfService.Precedence)
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, data, enums.DataTypeUint8, g.RequestedQualityOfService.Delay)
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, data, enums.DataTypeUint8, g.RequestedQualityOfService.Reliability)
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, data, enums.DataTypeUint8, g.RequestedQualityOfService.PeakThroughput)
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, data, enums.DataTypeUint8, g.RequestedQualityOfService.MeanThroughput)
		if err != nil {
			return nil, err
		}
		ret = data.Array()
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
func (g *GXDLMSGprsSetup) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	var err error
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
		if v, ok := e.Value.(string); ok {
			g.APN = v
		} else {
			apn, err := cosemBytes(e.Value)
			if err != nil {
				return err
			}
			g.APN = string(apn)
		}
	case 3:
		g.PINCode = e.Value.(uint16)
	case 4:
		g.DefaultQualityOfService.Precedence = 0
		g.DefaultQualityOfService.Delay = 0
		g.DefaultQualityOfService.Reliability = 0
		g.DefaultQualityOfService.PeakThroughput = 0
		g.DefaultQualityOfService.MeanThroughput = 0
		g.RequestedQualityOfService.Precedence = 0
		g.RequestedQualityOfService.Delay = 0
		g.RequestedQualityOfService.Reliability = 0
		g.RequestedQualityOfService.PeakThroughput = 0
		g.RequestedQualityOfService.MeanThroughput = 0
		if e.Value != nil {
			tmp := e.Value.(types.GXStructure)
			t := tmp[0].(types.GXStructure)
			g.DefaultQualityOfService.Precedence = t[0].(uint8)
			g.DefaultQualityOfService.Delay = t[1].(uint8)
			g.DefaultQualityOfService.Reliability = t[2].(uint8)
			g.DefaultQualityOfService.PeakThroughput = t[3].(uint8)
			g.DefaultQualityOfService.MeanThroughput = t[4].(uint8)
			t = tmp[1].(types.GXStructure)
			g.RequestedQualityOfService.Precedence = t[0].(uint8)
			g.RequestedQualityOfService.Delay = t[1].(uint8)
			g.RequestedQualityOfService.Reliability = t[2].(uint8)
			g.RequestedQualityOfService.PeakThroughput = t[3].(uint8)
			g.RequestedQualityOfService.MeanThroughput = t[4].(uint8)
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
func (g *GXDLMSGprsSetup) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// Load returns the load object content from XML.
//
// Parameters:
//
//	reader: XML reader.
func (g *GXDLMSGprsSetup) Load(reader *GXXmlReader) error {
	var err error
	g.APN, err = reader.ReadElementContentAsString("APN", "")
	if err != nil {
		return err
	}
	ret, err := reader.ReadElementContentAsInt("PINCode", 0)
	if err != nil {
		return err
	}
	g.PINCode = uint16(ret)
	if ret, err := reader.IsStartElementNamed("DefaultQualityOfService", true); ret && err == nil {
		ret, err := reader.ReadElementContentAsInt("Precedence", 0)
		if err != nil {
			return err
		}
		g.DefaultQualityOfService.Precedence = uint8(ret)
		ret, err = reader.ReadElementContentAsInt("Delay", 0)
		if err != nil {
			return err
		}
		g.DefaultQualityOfService.Delay = uint8(ret)
		ret, err = reader.ReadElementContentAsInt("Reliability", 0)
		if err != nil {
			return err
		}
		g.DefaultQualityOfService.Reliability = uint8(ret)
		ret, err = reader.ReadElementContentAsInt("PeakThroughput", 0)
		if err != nil {
			return err
		}
		g.DefaultQualityOfService.PeakThroughput = uint8(ret)
		ret, err = reader.ReadElementContentAsInt("MeanThroughput", 0)
		if err != nil {
			return err
		}
		g.DefaultQualityOfService.MeanThroughput = uint8(ret)
		if err := reader.ReadEndElement("DefaultQualityOfService"); err != nil {
			return err
		}
	}
	if ret, err := reader.IsStartElementNamed("RequestedQualityOfService", true); ret && err == nil {
		g.RequestedQualityOfService.Precedence, err = reader.ReadElementContentAsUInt8("Precedence", 0)
		if err != nil {
			return err
		}
		g.RequestedQualityOfService.Delay, err = reader.ReadElementContentAsUInt8("Delay", 0)
		if err != nil {
			return err
		}
		g.RequestedQualityOfService.Reliability, err = reader.ReadElementContentAsUInt8("Reliability", 0)
		if err != nil {
			return err
		}
		g.RequestedQualityOfService.PeakThroughput, err = reader.ReadElementContentAsUInt8("PeakThroughput", 0)
		if err != nil {
			return err
		}
		g.RequestedQualityOfService.MeanThroughput, err = reader.ReadElementContentAsUInt8("MeanThroughput", 0)
		if err != nil {
			return err
		}
		if err := reader.ReadEndElement("RequestedQualityOfService"); err != nil {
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
func (g *GXDLMSGprsSetup) Save(writer *GXXmlWriter) error {
	err := writer.WriteElementString("APN", g.APN)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("PINCode", g.PINCode)
	if err != nil {
		return err
	}
	if err := writer.WriteStartElement("DefaultQualityOfService"); err != nil {
		return err
	}
	err = writer.WriteElementString("Precedence", g.DefaultQualityOfService.Precedence)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("Delay", g.DefaultQualityOfService.Delay)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("Reliability", g.DefaultQualityOfService.Reliability)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("PeakThroughput", g.DefaultQualityOfService.PeakThroughput)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("MeanThroughput", g.DefaultQualityOfService.MeanThroughput)
	if err != nil {
		return err
	}
	if err := writer.WriteEndElement(); err != nil {
		return err
	}
	if err := writer.WriteStartElement("RequestedQualityOfService"); err != nil {
		return err
	}
	err = writer.WriteElementString("Precedence", g.RequestedQualityOfService.Precedence)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("Delay", g.RequestedQualityOfService.Delay)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("Reliability", g.RequestedQualityOfService.Reliability)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("PeakThroughput", g.RequestedQualityOfService.PeakThroughput)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("MeanThroughput", g.RequestedQualityOfService.MeanThroughput)
	if err != nil {
		return err
	}
	if err := writer.WriteEndElement(); err != nil {
		return err
	}
	return err
}

// PostLoad returns the handle actions after Load.
//
// Parameters:
//
//	reader: XML reader.
func (g *GXDLMSGprsSetup) PostLoad(reader *GXXmlReader) error {
	return nil
}

// GetValues returns an array containing the object's current attribute values.
func (g *GXDLMSGprsSetup) GetValues() []any {
	return []any{g.LogicalName(), g.APN, g.PINCode, []any{g.DefaultQualityOfService, g.RequestedQualityOfService}}
}

// GetUIDataType returns the UI data type of selected index.
//
// Parameters:
//
//	index: Attribute index of the object.
//
// Returns:
//
//	UI data type of the object.
func (g *GXDLMSGprsSetup) GetUIDataType(index int) enums.DataType {
	if index == 2 {
		return enums.DataTypeString
	}
	return g.Base().GetUIDataType(index)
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
func (g *GXDLMSGprsSetup) GetDataType(index int) (enums.DataType, error) {
	if index == 1 {
		return enums.DataTypeOctetString, nil
	}
	if index == 2 {
		return enums.DataTypeOctetString, nil
	}
	if index == 3 {
		return enums.DataTypeUint16, nil
	}
	if index == 4 {
		return enums.DataTypeArray, nil
	}
	return enums.DataTypeNone, dlmserrors.ErrInvalidAttributeIndex
}

// NewGXDLMSGprsSetup creates a new GPRS setup object instance.
//
// The function validates `ln` before creating the object.
// `ln` is the Logical Name and `sn` is the Short Name of the object.
func NewGXDLMSGprsSetup(ln string, sn int16) (*GXDLMSGprsSetup, error) {
	err := ValidateLogicalName(ln)
	if err != nil {
		return nil, err
	}
	return &GXDLMSGprsSetup{
		GXDLMSObject: GXDLMSObject{
			objectType:  enums.ObjectTypeGprsSetup,
			logicalName: ln,
			ShortName:   sn,
		},
	}, nil
}

// GetMaxSupportedVersion returns the highest supported COSEM class version.
func (g *GXDLMSGprsSetup) GetMaxSupportedVersion() int { return 0 }
