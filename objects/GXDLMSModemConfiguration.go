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
	"strings"

	"github.com/Gurux/gxdlms-go/dlmserrors"
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
)

// GXDLMSModemConfiguration models the COSEM scheduling or network interface.
type GXDLMSModemConfiguration struct {
	GXDLMSObject
	// CommunicationSpeed stores the communication speed protocol value.
	CommunicationSpeed enums.BaudRate

	// InitialisationStrings stores the initialisation strings protocol value.
	InitialisationStrings []GXDLMSModemInitialisation

	// ModemProfile stores the modem profile protocol value.
	ModemProfile []string
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSModemConfiguration) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// DefaultProfiles returns a fresh copy of the standard modem response strings.
func (g *GXDLMSModemConfiguration) DefaultProfiles() []string {
	return []string{"OK", "CONNECT", "RING", "NO CARRIER", "ERROR", "CONNECT 1200", "NO DIAL TONE", "BUSY", "NO ANSWER", "CONNECT 600", "CONNECT 2400", "CONNECT 4800", "CONNECT 9600", "CONNECT 14 400", "CONNECT 28 800", "CONNECT 33 600", "CONNECT 56 000"}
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
func (g *GXDLMSModemConfiguration) GetAttributeIndexToRead(all bool) []int {
	var attributes []int
	// LN is static and read only once.
	if all || g.LogicalName() == "" {
		attributes = append(attributes, 1)
	}
	// CommunicationSpeed
	if all || !g.IsRead(2) {
		attributes = append(attributes, 2)
	}
	// InitialisationStrings
	if all || !g.IsRead(3) {
		attributes = append(attributes, 3)
	}
	// ModemProfile
	if all || !g.IsRead(4) {
		attributes = append(attributes, 4)
	}
	return attributes
}

// GetNames returns the names of attribute indexes.
func (g *GXDLMSModemConfiguration) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "AuditModemConfigurationAttributeLogicalName", "AuditModemConfigurationAttributeCommunicationSpeed", "AuditModemConfigurationAttributeInitialisationStrings", "AuditModemConfigurationAttributeModemProfile")
}

// GetMethodNames returns the names of method indexes.
func (g *GXDLMSModemConfiguration) GetMethodNames() []string {
	return cosemNames(&g.GXDLMSObject)
}

// GetAttributeCount returns the amount of attributes.
//
// Returns:
//
//	Count of attributes.
func (g *GXDLMSModemConfiguration) GetAttributeCount() int {
	return 4
}

// GetMethodCount returns the amount of methods.
func (g *GXDLMSModemConfiguration) GetMethodCount() int {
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
func (g *GXDLMSModemConfiguration) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	var err error
	var ret any
	switch e.Index {
	case 1:
		ret, err = helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		ret = uint8(g.CommunicationSpeed)
	case 3:
		data := types.NewGXByteBuffer()
		err = data.SetUint8(uint8(enums.DataTypeArray))
		if err != nil {
			return nil, err
		}
		// Add count
		cnt := 0
		if g.InitialisationStrings != nil {
			cnt = len(g.InitialisationStrings)
		}
		if err := types.SetObjectCount(cnt, data); err != nil {
			return nil, err
		}
		if cnt != 0 {
			for _, it := range g.InitialisationStrings {
				err = data.SetUint8(uint8(enums.DataTypeStructure))
				if err != nil {
					return nil, err
				}
				err = data.SetUint8(uint8(3))
				if err != nil {
					return nil, err
				}
				err = internal.SetData(settings, data, enums.DataTypeOctetString, []byte(it.Request))
				if err != nil {
					return nil, err
				}
				err = internal.SetData(settings, data, enums.DataTypeOctetString, []byte(it.Response))
				if err != nil {
					return nil, err
				}
				err = internal.SetData(settings, data, enums.DataTypeUint16, it.Delay)
				if err != nil {
					return nil, err
				}
			}
		}
		ret = data.Array()
	case 4:
		data := types.NewGXByteBuffer()
		err = data.SetUint8(uint8(enums.DataTypeArray))
		if err != nil {
			return nil, err
		}
		// Add count
		cnt := 0
		if g.ModemProfile != nil {
			cnt = len(g.ModemProfile)
		}
		if err := types.SetObjectCount(cnt, data); err != nil {
			return nil, err
		}
		if cnt != 0 {
			for _, it := range g.ModemProfile {
				err = internal.SetData(settings, data, enums.DataTypeOctetString, []byte(it))
				if err != nil {
					return nil, err
				}
			}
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
func (g *GXDLMSModemConfiguration) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (retErr error) {
	defer func() {
		if retErr != nil && e.Error == 0 {
			e.Error = enums.ErrorCodeUnmatchedType
		}
	}()
	if e.Index == 1 {
		return cosemSetLogicalName(&g.GXDLMSObject, e)
	}
	if e.Index == 2 {
		n, err := cosemUint(e.Value, 8)
		if err != nil {
			return err
		}
		g.CommunicationSpeed = enums.BaudRate(n)
		return nil
	}
	if e.Index != 3 && e.Index != 4 {
		e.Error = enums.ErrorCodeReadWriteDenied
		return dlmserrors.ErrInvalidAttributeIndex
	}
	rows, err := cosemArray(e.Value)
	if err != nil {
		return err
	}
	if e.Index == 4 {
		items := make([]string, 0, len(rows))
		for _, row := range rows {
			b, err := cosemBytes(row)
			if err != nil {
				return err
			}
			items = append(items, strings.TrimSpace(string(b)))
		}
		g.ModemProfile = items
		return nil
	}
	items := make([]GXDLMSModemInitialisation, 0, len(rows))
	for _, row := range rows {
		a, err := cosemArray(row)
		if err != nil {
			return err
		}
		if len(a) != 2 && len(a) != 3 {
			return errLPWANInvalidValue
		}
		req, err := cosemBytes(a[0])
		if err != nil {
			return err
		}
		response, err := cosemBytes(a[1])
		if err != nil {
			return err
		}
		delay := uint64(0)
		if len(a) == 3 {
			delay, err = cosemUint(a[2], 16)
			if err != nil {
				return err
			}
		}
		items = append(items, GXDLMSModemInitialisation{Request: string(req), Response: string(response), Delay: uint16(delay)})
	}
	g.InitialisationStrings = items
	return nil
}

// Invoke returns the invokes method.
//
// Parameters:
//
//	settings: DLMS settings.
//	e: Invoke parameters.
func (g *GXDLMSModemConfiguration) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// Load returns the load object content from XML.
//
// Parameters:
//
//	reader: XML reader.
func (g *GXDLMSModemConfiguration) Load(reader *GXXmlReader) error {
	ret, err := reader.ReadElementContentAsInt("CommunicationSpeed", 0)
	if err != nil {
		return err
	}
	g.CommunicationSpeed = enums.BaudRate(ret)
	g.InitialisationStrings = nil
	b, err := reader.IsStartElementNamed("InitialisationStrings", true)
	if err != nil {
		return err
	}
	if b {
		b, err = reader.IsStartElementNamed("Initialisation", true)
		if err != nil {
			return err
		}
		for b {
			it := GXDLMSModemInitialisation{}
			it.Request, err = reader.ReadElementContentAsString("Request", "")
			if err != nil {
				return err
			}
			it.Response, err = reader.ReadElementContentAsString("Response", "")
			if err != nil {
				return err
			}
			ret, err = reader.ReadElementContentAsInt("Delay", 0)
			if err != nil {
				return err
			}
			it.Delay = uint16(ret)
			// Add the initialisation string to the list
			g.InitialisationStrings = append(g.InitialisationStrings, it)
			if err = reader.ReadEndElement("Initialisation"); err != nil {
				return err
			}
			b, err = reader.IsStartElementNamed("Initialisation", true)
			if err != nil {
				return err
			}
		}
		if err := reader.ReadEndElement("InitialisationStrings"); err != nil {
			return err
		}
	}
	ret2, err := reader.ReadElementContentAsString("ModemProfile", "")
	if err != nil {
		return err
	}
	g.ModemProfile = strings.Split(ret2, ";")
	return err
}

// Save returns the save object content to XML.
//
// Parameters:
//
//	writer: XML writer.
func (g *GXDLMSModemConfiguration) Save(writer *GXXmlWriter) error {
	err := writer.WriteElementString("CommunicationSpeed", int(g.CommunicationSpeed))
	if err != nil {
		return err
	}
	if err := writer.WriteStartElement("InitialisationStrings"); err != nil {
		return err
	}
	if g.InitialisationStrings != nil {
		for _, it := range g.InitialisationStrings {
			if err := writer.WriteStartElement("Initialisation"); err != nil {
				return err
			}
			err = writer.WriteElementString("Request", it.Request)
			if err != nil {
				return err
			}
			err = writer.WriteElementString("Response", it.Response)
			if err != nil {
				return err
			}
			err = writer.WriteElementString("Delay", it.Delay)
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
	str := ""
	if g.ModemProfile != nil {
		str = strings.Join(g.ModemProfile, ";")
	}
	err = writer.WriteElementString("ModemProfile", str)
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
func (g *GXDLMSModemConfiguration) PostLoad(reader *GXXmlReader) error {
	return nil
}

// GetValues returns an array containing the object's current attribute values.
func (g *GXDLMSModemConfiguration) GetValues() []any {
	return []any{g.LogicalName(), g.CommunicationSpeed, g.InitialisationStrings, g.ModemProfile}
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
func (g *GXDLMSModemConfiguration) GetDataType(index int) (enums.DataType, error) {
	if index == 1 {
		return enums.DataTypeOctetString, nil
	}
	if index == 2 {
		return enums.DataTypeEnum, nil
	}
	if index == 3 {
		return enums.DataTypeArray, nil
	}
	if index == 4 {
		return enums.DataTypeArray, nil
	}
	return 0, dlmserrors.ErrInvalidAttributeIndex
}

// NewGXDLMSModemConfiguration creates a new modem configuration object instance.
//
// The function validates `ln` before creating the object.
// `ln` is the Logical Name and `sn` is the Short Name of the object.
func NewGXDLMSModemConfiguration(ln string, sn int16) (*GXDLMSModemConfiguration, error) {
	err := ValidateLogicalName(ln)
	if err != nil {
		return nil, err
	}
	return &GXDLMSModemConfiguration{
		InitialisationStrings: []GXDLMSModemInitialisation{}, ModemProfile: []string{"OK", "CONNECT", "RING", "NO CARRIER", "ERROR", "CONNECT 1200", "NO DIAL TONE", "BUSY", "NO ANSWER", "CONNECT 600", "CONNECT 2400", "CONNECT 4800", "CONNECT 9600", "CONNECT 14 400", "CONNECT 28 800", "CONNECT 33 600", "CONNECT 56 000"},
		GXDLMSObject: GXDLMSObject{
			objectType:  enums.ObjectTypeModemConfiguration,
			logicalName: ln,
			ShortName:   sn,
		},
	}, nil
}

// GetMaxSupportedVersion returns the highest implemented interface version.
func (g *GXDLMSModemConfiguration) GetMaxSupportedVersion() int { return 0 }
