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

	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
)

// GXDLMSTokenGateway represents the corresponding COSEM account or register interface.
type GXDLMSTokenGateway struct {
	GXDLMSObject
	// Token token.
	// Online help:
	// https://www.gurux.fi/Gurux.DLMS.Objects.GXDLMSTokenGateway
	Token []byte

	// Time time
	// Online help:
	// https://www.gurux.fi/Gurux.DLMS.Objects.GXDLMSTokenGateway
	Time types.GXDateTime

	// Descriptions descriptions.
	// Online help:
	// https://www.gurux.fi/Gurux.DLMS.Objects.GXDLMSTokenGateway
	Descriptions []string

	// DeliveryMethod token Delivery method.
	// Online help:
	// https://www.gurux.fi/Gurux.DLMS.Objects.GXDLMSTokenGateway
	DeliveryMethod enums.TokenDelivery

	// StatusCode token status code.
	// Online help:
	// https://www.gurux.fi/Gurux.DLMS.Objects.GXDLMSTokenGateway
	StatusCode enums.TokenStatusCode

	// DataValue token data value.
	// Online help:
	// https://www.gurux.fi/Gurux.DLMS.Objects.GXDLMSTokenGateway
	DataValue string
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSTokenGateway) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// Invoke returns the invokes method.
//
// Parameters:
//
//	settings: DLMS settings.
//	e: Invoke parameters.
func (g *GXDLMSTokenGateway) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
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
func (g *GXDLMSTokenGateway) GetAttributeIndexToRead(all bool) []int {
	var attributes []int
	// LN is static and read only once.
	if all || g.LogicalName() == "" {
		attributes = append(attributes, 1)
	}
	// Token
	if all || g.CanRead(2) {
		attributes = append(attributes, 2)
	}
	// Time
	if all || g.CanRead(3) {
		attributes = append(attributes, 3)
	}
	// Description
	if all || g.CanRead(4) {
		attributes = append(attributes, 4)
	}
	// DeliveryMethod
	if all || g.CanRead(5) {
		attributes = append(attributes, 5)
	}
	// Status
	if all || g.CanRead(6) {
		attributes = append(attributes, 6)
	}
	return attributes
}

// GetNames returns the names of attribute indexes.
func (g *GXDLMSTokenGateway) GetNames() []string {
	return cosemNames(g.Base(), "LogicalNameTxt", "CosemAccountRegisterToken", "CosemAccountRegisterTime", "CosemAccountRegisterDescription", "CosemAccountRegisterDeliveryMethod", "CosemAccountRegisterStatus")
}

// GetMethodNames returns the names of method indexes.
func (g *GXDLMSTokenGateway) GetMethodNames() []string {
	return cosemNames(g.Base(), "CosemAccountRegisterEnter")
}

// GetAttributeCount returns the amount of attributes.
//
// Returns:
//
//	Count of attributes.
func (g *GXDLMSTokenGateway) GetAttributeCount() int {
	return 6
}

// GetMethodCount returns the amount of methods.
func (g *GXDLMSTokenGateway) GetMethodCount() int {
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
func (g *GXDLMSTokenGateway) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	var ret any
	var err error
	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		ret = g.Token
	case 3:
		ret = g.Time
	case 4:
		bb := types.GXByteBuffer{}
		err = bb.SetUint8(enums.DataTypeArray)
		if err != nil {
			return nil, err
		}
		err = bb.SetUint8(byte(len(g.Descriptions)))
		if err != nil {
			return nil, err
		}
		for _, it := range g.Descriptions {
			err = bb.SetUint8(byte(enums.DataTypeOctetString))
			if err != nil {
				return nil, err
			}
			err = bb.SetUint8(byte(len(it)))
			if err != nil {
				return nil, err
			}
			err = bb.Set([]byte(it))
			if err != nil {
				return nil, err
			}
		}
		ret = bb.Array()
	case 5:
		ret = uint8(g.DeliveryMethod)
	case 6:
		bb := types.GXByteBuffer{}
		err = bb.SetUint8(byte(enums.DataTypeStructure))
		if err != nil {
			return nil, err
		}
		err = bb.SetUint8(2)
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, &bb, enums.DataTypeEnum, uint8(g.StatusCode))
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, &bb, enums.DataTypeBitString, g.DataValue)
		if err != nil {
			return nil, err
		}
		ret = bb.Array()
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
func (g *GXDLMSTokenGateway) SetValue(conf *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	err := g.setAccountRegisterValue(conf, e)
	if err != nil && e.Error == enums.ErrorCodeOk {
		e.Error = enums.ErrorCodeUnmatchedType
	}
	return err
}
func (g *GXDLMSTokenGateway) setAccountRegisterValue(conf *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	switch e.Index {
	case 1:
		return cosemSetLogicalName(g.Base(), e)
	case 2:
		v, err := cosemBytes(e.Value)
		if err != nil {
			return err
		}
		g.Token = v
	case 3:
		v, err := registerAccountDate(conf, e.Value)
		if err != nil {
			return err
		}
		g.Time = v
	case 4:
		rows, err := cosemArray(e.Value)
		if err != nil {
			return err
		}
		items := make([]string, 0, len(rows))
		for _, row := range rows {
			switch v := row.(type) {
			case []byte:
				items = append(items, string(v))
			case string:
				items = append(items, v)
			default:
				return enums.ErrorCodeUnmatchedType
			}
		}
		g.Descriptions = items
	case 6:
		if e.Value == nil {
			g.StatusCode = enums.TokenStatusCodeFormatOk
			g.DataValue = ""
			return nil
		}
		f, err := cosemStructure(e.Value, 2)
		if err != nil {
			return err
		}
		code, err := cosemUint(f[0], 8)
		if err != nil {
			return err
		}
		bits, err := registerAccountBits(f[1])
		if err != nil {
			return err
		}
		g.StatusCode = enums.TokenStatusCode(code)
		g.DataValue = bits.String()
	case 5:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			return err
		}
		g.DeliveryMethod = enums.TokenDelivery(v)
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return enums.ErrorCodeReadWriteDenied
	}
	return nil
}

// Load returns the load object content from XML.
//
// Parameters:
//
//	reader: XML reader.
func (g *GXDLMSTokenGateway) Load(reader *GXXmlReader) error {
	tmp, err := reader.ReadElementContentAsString("Token", "")
	if err != nil {
		return err
	}
	g.Token = types.HexToBytes(tmp)
	g.Time, err = reader.ReadElementContentAsGXDateTime("Time")
	if err != nil {
		return err
	}
	g.Descriptions = g.Descriptions[:0]
	if ret, err := reader.IsStartElementNamed("Descriptions", true); ret && err == nil {
		for {
			ret, err = reader.IsStartElementNamed("Item", true)
			if err != nil {
				return err
			}
			if !ret {
				break
			}
			ret, err := reader.ReadElementContentAsString("Name", "")
			if err != nil {
				return err
			}
			g.Descriptions = append(g.Descriptions, ret)
		}
		if err := reader.ReadEndElement("Descriptions"); err != nil {
			return err
		}
	}
	ret, err := reader.ReadElementContentAsInt("DeliveryMethod", 0)
	if err != nil {
		return err
	}
	g.DeliveryMethod = enums.TokenDelivery(ret)
	ret, err = reader.ReadElementContentAsInt("Status", 0)
	if err != nil {
		return err
	}
	g.StatusCode = enums.TokenStatusCode(ret)
	g.DataValue, err = reader.ReadElementContentAsString("Data", "")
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
func (g *GXDLMSTokenGateway) Save(writer *GXXmlWriter) error {
	err := writer.WriteElementString("Token", types.ToHex(g.Token, false))
	if err != nil {
		return err
	}
	err = writer.WriteElementString("Time", g.Time)
	if err != nil {
		return err
	}
	if err := writer.WriteStartElement("Descriptions"); err != nil {
		return err
	}
	if g.Descriptions != nil {
		for _, it := range g.Descriptions {
			if err := writer.WriteStartElement("Item"); err != nil {
				return err
			}
			err = writer.WriteElementString("Name", it)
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
	err = writer.WriteElementString("DeliveryMethod", int(g.DeliveryMethod))
	if err != nil {
		return err
	}
	err = writer.WriteElementString("Status", int(g.StatusCode))
	if err != nil {
		return err
	}
	err = writer.WriteElementString("Data", g.DataValue)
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
func (g *GXDLMSTokenGateway) PostLoad(reader *GXXmlReader) error {
	return nil
}

// GetValues returns an array containing the object's current attribute values.
func (g *GXDLMSTokenGateway) GetValues() []any {
	return []any{g.LogicalName(), g.Token, g.Time, g.Descriptions, g.DeliveryMethod, []any{g.StatusCode, g.DataValue}}
}

// Enter returns the transfer a token to the server.
//
// Parameters:
//
//	client: DLMS client.
//	token: The token to send.
//
// Returns:
//
//	Action bytes.
func (g *GXDLMSTokenGateway) Enter(client IGXDLMSClient, token []byte) ([][]uint8, error) {
	return client.Method(g, 1, token, enums.DataTypeOctetString)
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
func (g *GXDLMSTokenGateway) GetUIDataType(index int) enums.DataType {
	if index == 3 {
		return enums.DataTypeDateTime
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
func (g *GXDLMSTokenGateway) GetDataType(index int) (enums.DataType, error) {
	var ret enums.DataType
	var err error
	switch index {
	case 1:
		ret = enums.DataTypeOctetString
	case 2:
		ret = enums.DataTypeOctetString
	case 3:
		ret = enums.DataTypeOctetString
	case 4:
		ret = enums.DataTypeArray
	case 5:
		ret = enums.DataTypeEnum
	case 6:
		ret = enums.DataTypeStructure
	default:
		err = errors.New("getDataType failed. Invalid attribute index")
	}
	return ret, err
}

// NewGXDLMSTokenGateway creates a new Token Gateway object instance.
//
// The function validates `ln` before creating the object.
// `ln` is the Logical Name and `sn` is the Short Name of the object.
func NewGXDLMSTokenGateway(ln string, sn int16) (*GXDLMSTokenGateway, error) {
	err := ValidateLogicalName(ln)
	if err != nil {
		return nil, err
	}
	return &GXDLMSTokenGateway{
		GXDLMSObject: GXDLMSObject{
			objectType:  enums.ObjectTypeTokenGateway,
			logicalName: ln,
			ShortName:   sn,
		},
		Descriptions: []string{},
	}, nil
}

// GetMaxSupportedVersion returns the supported COSEM class version.
func (g *GXDLMSTokenGateway) GetMaxSupportedVersion() int { return 0 }
