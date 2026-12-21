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
	"reflect"
	"strconv"

	"github.com/Gurux/gxdlms-go/dlmserrors"
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
)

// GXDLMSMBusClient configures M-Bus slave devices and exchanges their data.
// GXDLMSMBusClient models the COSEM M-Bus interface.
type GXDLMSMBusClient struct {
	// ConfigurationExtension is COSEM attribute 15 (version 2 and later).
	ConfigurationExtension uint8
	// InvocationStatus is COSEM attribute 16 (version 2 and later).
	InvocationStatus types.GXArray
	GXDLMSObject
	// MBusPortReference provides reference to an M-Bus master port setup object, used to configure
	// an M-Bus port, each interface allowing to exchange data with one or more
	// M-Bus slave devices
	MBusPortReference string

	// CaptureDefinition stores the capture definition value reported by this interface.
	CaptureDefinition []types.GXKeyValuePair[string, string]

	// CapturePeriod stores the capture period value reported by this interface.
	CapturePeriod uint32

	// PrimaryAddress stores the primary address value reported by this interface.
	PrimaryAddress uint8

	// IdentificationNumber stores the identification number value reported by this interface.
	IdentificationNumber uint32

	// ManufacturerID stores the manufacturer id value reported by this interface.
	ManufacturerID uint16

	// DataHeaderVersion carries the Version element of the data header as specified in
	// EN 13757-3 sub-clause 5.6.
	DataHeaderVersion uint8

	// DeviceType stores the device type value reported by this interface.
	DeviceType enums.MBusDeviceType

	// AccessNumber stores the access number value reported by this interface.
	AccessNumber uint8

	// Status stores the status value reported by this interface.
	Status uint8

	// Alarm stores the alarm value reported by this interface.
	Alarm uint8

	// Configuration stores the configuration value reported by this interface.
	Configuration uint16

	// EncryptionKeyStatus stores the encryption key status value reported by this interface.
	EncryptionKeyStatus enums.MBusEncryptionKeyStatus
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSMBusClient) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// Invoke returns the invokes method.
//
// Parameters:
//
//	settings: DLMS settings.
//	e: Invoke parameters.
func (g *GXDLMSMBusClient) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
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
func (g *GXDLMSMBusClient) GetAttributeIndexToRead(all bool) []int {
	var attributes []int
	// LN is static and read only once.
	if all || g.LogicalName() == "" {
		attributes = append(attributes, 1)
	}
	// MBusPortReference
	if all || g.CanRead(2) {
		attributes = append(attributes, 2)
	}
	// CaptureDefinition
	if all || g.CanRead(3) {
		attributes = append(attributes, 3)
	}
	// CapturePeriod
	if all || g.CanRead(4) {
		attributes = append(attributes, 4)
	}
	// PrimaryAddress
	if all || g.CanRead(5) {
		attributes = append(attributes, 5)
	}
	// IdentificationNumber
	if all || g.CanRead(6) {
		attributes = append(attributes, 6)
	}
	// ManufacturerID
	if all || g.CanRead(7) {
		attributes = append(attributes, 7)
	}
	// Version
	if all || g.CanRead(8) {
		attributes = append(attributes, 8)
	}
	// DeviceType
	if all || g.CanRead(9) {
		attributes = append(attributes, 9)
	}
	// AccessNumber
	if all || g.CanRead(10) {
		attributes = append(attributes, 10)
	}
	// Status
	if all || g.CanRead(11) {
		attributes = append(attributes, 11)
	}
	// Alarm
	if all || g.CanRead(12) {
		attributes = append(attributes, 12)
	}
	if g.Version > 0 {
		// Configuration
		if all || g.CanRead(13) {
			attributes = append(attributes, 13)
		}
		// EncryptionKeyStatus
		if all || g.CanRead(14) {
			attributes = append(attributes, 14)
		}
	}
	for i := 15; i <= g.GetAttributeCount(); i++ {
		if all || g.CanRead(i) {
			attributes = append(attributes, i)
		}
	}
	return attributes
}

// GetNames returns the names of attribute indexes.
func (g *GXDLMSMBusClient) GetNames() []string {
	if g.Version == 0 {
		return cosemNames(&g.GXDLMSObject, "AuditMBusClientAttributeLogicalName", "AuditMBusClientAttributeMBusPortReference", "AuditMBusClientAttributeCaptureDefinition", "AuditMBusClientAttributeCapturePeriod", "AuditMBusClientAttributePrimaryAddress", "AuditMBusClientAttributeIdentificationNumber", "AuditMBusClientAttributeManufacturerID", "AuditMBusClientAttributeVersion", "AuditMBusClientAttributeDeviceType", "AuditMBusClientAttributeAccessNumber", "AuditMBusClientAttributeStatus", "AuditMBusClientAttributeAlarm")
	}
	result := cosemNames(&g.GXDLMSObject, "AuditMBusClientAttributeLogicalName", "AuditMBusClientAttributeMBusPortReference", "AuditMBusClientAttributeCaptureDefinition", "AuditMBusClientAttributeCapturePeriod", "AuditMBusClientAttributePrimaryAddress", "AuditMBusClientAttributeIdentificationNumber", "AuditMBusClientAttributeManufacturerID", "AuditMBusClientAttributeVersion", "AuditMBusClientAttributeDeviceType", "AuditMBusClientAttributeAccessNumber", "AuditMBusClientAttributeStatus", "AuditMBusClientAttributeAlarm", "AuditMBusClientAttributeConfiguration", "AuditMBusClientAttributeEncryptionKeyStatus")
	if g.Version >= 2 {
		result = append(result, "Configuration extension", "Invocation status")
	}
	return result
}

// GetMethodNames returns the names of method indexes.
func (g *GXDLMSMBusClient) GetMethodNames() []string {
	result := cosemNames(&g.GXDLMSObject, "AuditMBusClientMethodSlaveinstall", "AuditMBusClientMethodSlavedeinstall", "AuditMBusClientMethodCapture", "AuditMBusClientMethodResetalarm", "AuditMBusClientMethodSynchronizeclock", "AuditMBusClientMethodDatasend", "AuditMBusClientMethodSetencryptionkey", "AuditMBusClientMethodTransferkey")
	if g.Version >= 2 {
		result = append(result, "Transfer security information", "Invocations reset")
	}
	return result
}

// GetAttributeCount returns the amount of attributes.
//
// Returns:
//
//	Count of attributes.
func (g *GXDLMSMBusClient) GetAttributeCount() int {
	if g.Version >= 2 {
		return 16
	}
	if g.Version == 0 {
		return 12
	}
	return 14
}

// GetMethodCount returns the amount of methods.
func (g *GXDLMSMBusClient) GetMethodCount() int {
	if g.Version >= 2 {
		return 10
	}
	return 8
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
func (g *GXDLMSMBusClient) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	if g.Version >= 2 {
		switch e.Index {
		case 15:
			return g.ConfigurationExtension, nil
		case 16:
			return g.InvocationStatus, nil
		}
	}
	var err error
	if e.Index == 1 {
		return helpers.LogicalNameToBytes(g.LogicalName())
	}
	if e.Index == 2 {
		return helpers.LogicalNameToBytes(g.MBusPortReference)
	}
	if e.Index == 3 {
		buff := types.NewGXByteBuffer()
		err = buff.SetUint8(uint8(enums.DataTypeArray))
		if err != nil {
			return nil, err
		}
		err = types.SetObjectCount(len(g.CaptureDefinition), buff)
		if err != nil {
			return nil, err
		}
		for _, it := range g.CaptureDefinition {
			err = buff.SetUint8(uint8(enums.DataTypeStructure))
			if err != nil {
				return nil, err
			}
			err = buff.SetUint8(2)
			if err != nil {
				return nil, err
			}
			err = func() error {
				n, err := strconv.ParseUint(it.Key, 10, 8)
				if err != nil {
					return err
				}
				return internal.SetData(settings, buff, enums.DataTypeUint8, uint8(n))
			}()
			if err != nil {
				return nil, err
			}
			err = internal.SetData(settings, buff, enums.DataTypeOctetString, []byte(it.Value))
			if err != nil {
				return nil, err
			}
		}
		return buff.Array(), nil
	}
	if e.Index == 4 {
		return g.CapturePeriod, nil
	}
	if e.Index == 5 {
		return g.PrimaryAddress, nil
	}
	if e.Index == 6 {
		return g.IdentificationNumber, nil
	}
	if e.Index == 7 {
		return g.ManufacturerID, nil
	}
	if e.Index == 8 {
		return g.DataHeaderVersion, nil
	}
	if e.Index == 9 {
		return uint8(g.DeviceType), nil
	}
	if e.Index == 10 {
		return g.AccessNumber, nil
	}
	if e.Index == 11 {
		return g.Status, nil
	}
	if e.Index == 12 {
		return g.Alarm, nil
	}
	if g.Version > 0 {
		if e.Index == 13 {
			return g.Configuration, nil
		}
		if e.Index == 14 {
			return uint8(g.EncryptionKeyStatus), nil
		}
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
func (g *GXDLMSMBusClient) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	if g.Version >= 2 {
		switch e.Index {
		case 15:
			value, ok := e.Value.(uint8)
			if !ok {
				e.Error = enums.ErrorCodeUnmatchedType
				return nil
			}
			g.ConfigurationExtension = value
			return nil
		case 16:
			value, ok := e.Value.(types.GXArray)
			if !ok {
				e.Error = enums.ErrorCodeUnmatchedType
				return nil
			}
			g.InvocationStatus = value
			return nil
		}
	}
	if e.Index == 1 {
		return cosemSetLogicalName(&g.GXDLMSObject, e)
	}
	var err error
	switch e.Index {
	case 2:
		var ln string
		ln, err = helpers.ToLogicalName(e.Value)
		if err == nil {
			g.MBusPortReference = ln
		}
	case 3:
		var rows []any
		rows, err = cosemArray(e.Value)
		items := make([]types.GXKeyValuePair[string, string], 0, len(rows))
		if err == nil {
			for _, row := range rows {
				a, x := cosemStructure(row, 2)
				if x != nil {
					err = x
					break
				}
				var key string
				switch v := a[0].(type) {
				case []byte:
					key = string(v)
				case string:
					key = v
				default:
					n, x := cosemUint(v, 8)
					if x != nil {
						err = x
						break
					}
					key = strconv.FormatUint(n, 10)
				}
				if err != nil {
					break
				}
				b, x := cosemBytes(a[1])
				if x != nil {
					err = x
					break
				}
				items = append(items, types.GXKeyValuePair[string, string]{Key: key, Value: string(b)})
			}
			if err == nil {
				g.CaptureDefinition = items
			}
		}
	case 4, 6:
		var n uint64
		n, err = cosemUint(e.Value, 32)
		if err == nil {
			if e.Index == 4 {
				g.CapturePeriod = uint32(n)
			} else {
				g.IdentificationNumber = uint32(n)
			}
		}
	case 5, 7, 8, 9, 10, 11, 12, 13, 14:
		if e.Index > 12 && g.Version == 0 {
			e.Error = enums.ErrorCodeReadWriteDenied
			return dlmserrors.ErrInvalidAttributeIndex
		}
		bits := 8
		if e.Index == 7 || e.Index == 13 {
			bits = 16
		}
		var n uint64
		n, err = cosemUint(e.Value, bits)
		if err == nil {
			switch e.Index {
			case 5:
				g.PrimaryAddress = uint8(n)
			case 7:
				g.ManufacturerID = uint16(n)
			case 8:
				g.DataHeaderVersion = uint8(n)
			case 9:
				g.DeviceType = enums.MBusDeviceType(n)
			case 10:
				g.AccessNumber = uint8(n)
			case 11:
				g.Status = uint8(n)
			case 12:
				g.Alarm = uint8(n)
			case 13:
				g.Configuration = uint16(n)
			case 14:
				g.EncryptionKeyStatus = enums.MBusEncryptionKeyStatus(n)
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

// Load returns the load object content from XML.
//
// Parameters:
//
//	reader: XML reader.
func (g *GXDLMSMBusClient) Load(reader *GXXmlReader) error {
	var err error
	var ret int
	g.MBusPortReference, err = reader.ReadElementContentAsString("MBusPortReference", "")
	if err != nil {
		return err
	}
	g.CaptureDefinition = g.CaptureDefinition[:0]
	b, err := reader.IsStartElementNamed("CaptureDefinition", true)
	if err != nil {
		return err
	}
	if b {
		b, err = reader.IsStartElementNamed("Item", true)
		if err != nil {
			return err
		}
		for b {
			d, err := reader.ReadElementContentAsString("Data", "")
			if err != nil {
				return err
			}
			v, err := reader.ReadElementContentAsString("Value", "")
			if err != nil {
				return err
			}
			g.CaptureDefinition = append(g.CaptureDefinition, *types.NewGXKeyValuePair[string, string](d, v))
			b, err = reader.IsStartElementNamed("Item", true)
			if err != nil {
				return err
			}
		}
		if err := reader.ReadEndElement("CaptureDefinition"); err != nil {
			return err
		}
	}
	ret, err = reader.ReadElementContentAsInt("CapturePeriod", 0)
	if err != nil {
		return err
	}
	g.CapturePeriod = uint32(ret)
	ret, err = reader.ReadElementContentAsInt("PrimaryAddress", 0)
	if err != nil {
		return err
	}
	g.PrimaryAddress = uint8(ret)
	ret, err = reader.ReadElementContentAsInt("IdentificationNumber", 0)
	if err != nil {
		return err
	}
	g.IdentificationNumber = uint32(ret)
	ret, err = reader.ReadElementContentAsInt("ManufacturerID", 0)
	if err != nil {
		return err
	}
	g.ManufacturerID = uint16(ret)
	ret, err = reader.ReadElementContentAsInt("DataHeaderVersion", 0)
	if err != nil {
		return err
	}
	g.DataHeaderVersion = uint8(ret)
	ret, err = reader.ReadElementContentAsInt("DeviceType", 0)
	if err != nil {
		return err
	}
	g.DeviceType = enums.MBusDeviceType(ret)
	ret, err = reader.ReadElementContentAsInt("AccessNumber", 0)
	if err != nil {
		return err
	}
	g.AccessNumber = uint8(ret)
	ret, err = reader.ReadElementContentAsInt("Status", 0)
	if err != nil {
		return err
	}
	g.Status = uint8(ret)
	ret, err = reader.ReadElementContentAsInt("Alarm", 0)
	if err != nil {
		return err
	}
	g.Alarm = uint8(ret)
	if g.Version > 0 {
		ret, err = reader.ReadElementContentAsInt("Configuration", 0)
		if err != nil {
			return err
		}
		g.Configuration = uint16(ret)
		ret, err = reader.ReadElementContentAsInt("EncryptionKeyStatus", 0)
		if err != nil {
			return err
		}
		g.EncryptionKeyStatus = enums.MBusEncryptionKeyStatus(ret)
	}
	return err
}

// Save returns the save object content to XML.
//
// Parameters:
//
//	writer: XML writer.
func (g *GXDLMSMBusClient) Save(writer *GXXmlWriter) error {
	err := writer.WriteElementString("MBusPortReference", g.MBusPortReference)
	if err != nil {
		return err
	}
	if err := writer.WriteStartElement("CaptureDefinition"); err != nil {
		return err
	}
	if g.CaptureDefinition != nil {
		for _, pair := range g.CaptureDefinition {
			if err := writer.WriteStartElement("Item"); err != nil {
				return err
			}
			err = writer.WriteElementString("Data", pair.Key)
			if err != nil {
				return err
			}
			err = writer.WriteElementString("Value", pair.Value)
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
	err = writer.WriteElementString("CapturePeriod", g.CapturePeriod)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("PrimaryAddress", g.PrimaryAddress)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("IdentificationNumber", g.IdentificationNumber)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("ManufacturerID", g.ManufacturerID)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("DataHeaderVersion", g.DataHeaderVersion)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("DeviceType", int(g.DeviceType))
	if err != nil {
		return err
	}
	err = writer.WriteElementString("AccessNumber", g.AccessNumber)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("Status", g.Status)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("Alarm", g.Alarm)
	if err != nil {
		return err
	}
	if g.Version > 0 {
		err = writer.WriteElementString("Configuration", g.Configuration)
		if err != nil {
			return err
		}
		err = writer.WriteElementString("EncryptionKeyStatus", int(g.EncryptionKeyStatus))
		if err != nil {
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
func (g *GXDLMSMBusClient) PostLoad(reader *GXXmlReader) error {
	return nil
}

// GetManufacturerName returns the EN 61107 manufacturer from the manufacturer ID
func (g *GXDLMSMBusClient) GetManufacturerName(value uint16) string {
	return internal.DecryptManufacturer(value)
}

// SlaveInstall returns the installs a slave device.
//
// Parameters:
//
//	client: DLMS client settings.
//	primaryAddress: Primary address.
//
// Returns:
//
//	Generated DLMS data.
func (g *GXDLMSMBusClient) SlaveInstall(client IGXDLMSClient, primaryAddress uint8) ([][]uint8, error) {
	return client.Method(g, 1, primaryAddress, enums.DataTypeInt8)
}

// SlaveDeInstall returns the de-installs a slave device.
//
// Parameters:
//
//	client: DLMS client settings.
//
// Returns:
//
//	Generated DLMS data.
func (g *GXDLMSMBusClient) SlaveDeInstall(client IGXDLMSClient) ([][]uint8, error) {
	return client.Method(g, 2, 0, enums.DataTypeInt8)
}

// Capture returns the captures values.
//
// Parameters:
//
//	client: DLMS client settings.
//
// Returns:
//
//	Generated DLMS data.
func (g *GXDLMSMBusClient) Capture(client IGXDLMSClient) ([][]uint8, error) {
	return client.Method(g, 3, 0, enums.DataTypeInt8)
}

// ResetAlarm returns the resets alarm state of the M-Bus slave device.
//
// Parameters:
//
//	client: DLMS client settings.
//
// Returns:
//
//	Generated DLMS data.
func (g *GXDLMSMBusClient) ResetAlarm(client IGXDLMSClient) ([][]uint8, error) {
	return client.Method(g, 4, 0, enums.DataTypeInt8)
}

// SynchronizeClock returns the synchronize the clock.
//
// Parameters:
//
//	client: DLMS client settings.
//
// Returns:
//
//	Generated DLMS data.
func (g *GXDLMSMBusClient) SynchronizeClock(client IGXDLMSClient) ([][]uint8, error) {
	return client.Method(g, 5, 0, enums.DataTypeInt8)
}

// SendData returns the sends data to the M-Bus slave device.
//
// Parameters:
//
//	client: DLMS client settings.
//	data: data to send
//
// Returns:
//
//	Generated DLMS data.
func (g *GXDLMSMBusClient) SendData(client IGXDLMSClient, data []GXMBusClientData) ([][]uint8, error) {
	bb := types.NewGXByteBuffer()
	err := bb.SetUint8(enums.DataTypeArray)
	if err != nil {
		return nil, err
	}
	if err := types.SetObjectCount(len(data), bb); err != nil {
		return nil, err
	}
	for _, it := range data {
		err = bb.SetUint8(enums.DataTypeStructure)
		if err != nil {
			return nil, err
		}
		err = bb.SetUint8(3)
		if err != nil {
			return nil, err
		}
		err = bb.SetUint8(enums.DataTypeOctetString)
		if err != nil {
			return nil, err
		}
		if err := types.SetObjectCount(len(it.DataInformation), bb); err != nil {
			return nil, err
		}
		err = bb.Set(it.DataInformation)
		if err != nil {
			return nil, err
		}
		err = bb.SetUint8(enums.DataTypeOctetString)
		if err != nil {
			return nil, err
		}
		if err := types.SetObjectCount(len(it.ValueInformation), bb); err != nil {
			return nil, err
		}
		err = bb.Set(it.ValueInformation)
		if err != nil {
			return nil, err
		}
		ret, err := internal.GetDLMSDataType(reflect.TypeOf(it.Data))
		if err != nil {
			return nil, err
		}
		err = internal.SetData(client.Settings(), bb, ret, it.Data)
		if err != nil {
			return nil, err
		}
	}
	return client.Method(g, 6, bb.Array(), enums.DataTypeArray)
}

// SetEncryptionKey returns the sets the encryption key in the M-Bus client and enables encrypted communication
// with the M-Bus slave device.
//
// Parameters:
//
//	client: DLMS client settings.
//	encryptionKey: encryption key
//
// Returns:
//
//	Generated DLMS data.
func (g *GXDLMSMBusClient) SetEncryptionKey(client IGXDLMSClient, encryptionKey []byte) ([][]uint8, error) {
	bb := types.NewGXByteBuffer()
	err := bb.SetUint8(enums.DataTypeOctetString)
	if err != nil {
		return nil, err
	}
	if encryptionKey == nil {
		err = bb.SetUint8(0)
		if err != nil {
			return nil, err
		}
	} else {
		if err := types.SetObjectCount(len(encryptionKey), bb); err != nil {
			return nil, err
		}
		err = bb.Set(encryptionKey)
		if err != nil {
			return nil, err
		}
	}
	return client.Method(g, 7, bb.Array(), enums.DataTypeArray)
}

// TransferKey returns the transfers an encryption key to the M-Bus slave device.
//
// Parameters:
//
//	client: DLMS client settings.
//	encryptionKey: encryption key
//
// Returns:
//
//	Generated DLMS data.
func (g *GXDLMSMBusClient) TransferKey(client IGXDLMSClient, encryptionKey []byte) ([][]uint8, error) {
	bb := types.NewGXByteBuffer()
	err := bb.SetUint8(enums.DataTypeOctetString)
	if err != nil {
		return nil, err
	}
	if encryptionKey == nil {
		err = bb.SetUint8(0)
		if err != nil {
			return nil, err
		}
	} else {
		if err := types.SetObjectCount(len(encryptionKey), bb); err != nil {
			return nil, err
		}
		err = bb.Set(encryptionKey)
		if err != nil {
			return nil, err
		}
	}
	return client.Method(g, 8, bb.Array(), enums.DataTypeArray)

}

// TransferSecurityInformation builds the version 2 SITP transfer request.
func (g *GXDLMSMBusClient) TransferSecurityInformation(client IGXDLMSClient, command []byte) ([][]byte, error) {
	if g.Version < 2 || command == nil {
		return nil, errors.New("invalid M-Bus version or command")
	}
	return client.Method(g, 9, command, enums.DataTypeOctetString)
}

// InvocationsReset selects all (0), successful (1), failed (2) or pending (3) invocations.
func (g *GXDLMSMBusClient) InvocationsReset(client IGXDLMSClient, selection int8) ([][]byte, error) {
	if g.Version < 2 || selection < 0 || selection > 3 {
		return nil, errors.New("invalid M-Bus version or selection")
	}
	return client.Method(g, 10, selection, enums.DataTypeInt8)
}

// GetValues returns an array containing the object's current attribute values.
func (g *GXDLMSMBusClient) GetValues() []any {
	if g.Version == 0 {
		return []any{g.LogicalName(), g.MBusPortReference, g.CaptureDefinition,
			g.CapturePeriod, g.PrimaryAddress, g.IdentificationNumber, g.ManufacturerID,
			g.DataHeaderVersion, g.DeviceType, g.AccessNumber, g.Status, g.Alarm}
	}
	result := []any{g.LogicalName(), g.MBusPortReference, g.CaptureDefinition, g.CapturePeriod,
		g.PrimaryAddress, g.IdentificationNumber, g.ManufacturerID, g.DataHeaderVersion,
		g.DeviceType, g.AccessNumber, g.Status, g.Alarm, g.Configuration, g.EncryptionKeyStatus}
	if g.Version >= 2 {
		result = append(result, g.ConfigurationExtension, g.InvocationStatus)
	}
	return result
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
func (g *GXDLMSMBusClient) GetDataType(index int) (enums.DataType, error) {
	if g.Version >= 2 {
		switch index {
		case 15:
			return enums.DataTypeUint8, nil
		case 16:
			return enums.DataTypeArray, nil
		}
	}
	if index == 1 {
		return enums.DataTypeOctetString, nil
	}
	if index == 2 {
		return enums.DataTypeOctetString, nil
	}
	if index == 3 {
		return enums.DataTypeArray, nil
	}
	if index == 4 {
		return enums.DataTypeUint32, nil
	}
	if index == 5 {
		return enums.DataTypeUint8, nil
	}
	if index == 6 {
		return enums.DataTypeUint32, nil
	}
	if index == 7 {
		return enums.DataTypeUint16, nil
	}
	if index == 8 {
		return enums.DataTypeUint8, nil
	}
	if index == 9 {
		return enums.DataTypeUint8, nil
	}
	if index == 10 {
		return enums.DataTypeUint8, nil
	}
	if index == 11 {
		return enums.DataTypeUint8, nil
	}
	if index == 12 {
		return enums.DataTypeUint8, nil
	}
	if g.Version > 0 {
		if index == 13 {
			return enums.DataTypeUint16, nil
		}
		if index == 14 {
			return enums.DataTypeEnum, nil
		}
	}
	return 0, dlmserrors.ErrInvalidAttributeIndex
}

// NewGXDLMSMBusClient creates a new M-Bus client object instance.
//
// The function validates `ln` before creating the object.
// `ln` is the Logical Name and `sn` is the Short Name of the object.
func NewGXDLMSMBusClient(ln string, sn int16) (*GXDLMSMBusClient, error) {
	err := ValidateLogicalName(ln)
	if err != nil {
		return nil, err
	}
	return &GXDLMSMBusClient{
		GXDLMSObject: GXDLMSObject{
			objectType:  enums.ObjectTypeMBusClient,
			Version:     1,
			logicalName: ln,
			ShortName:   sn,
		},
	}, nil
}

// GetMaxSupportedVersion returns the highest implemented M-Bus interface version.
func (g *GXDLMSMBusClient) GetMaxSupportedVersion() int { return 2 }
