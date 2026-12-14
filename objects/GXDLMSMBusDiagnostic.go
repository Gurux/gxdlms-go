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

// GXDLMSMBusDiagnostic models the COSEM M-Bus interface.
type GXDLMSMBusDiagnostic struct {
	GXDLMSObject

	// ReceivedSignalStrength received signal strength in dBm.
	ReceivedSignalStrength uint8

	// ChannelID currently used channel ID.
	ChannelID uint8

	// LinkStatus link status.
	LinkStatus enums.MBusLinkStatus

	// BroadcastFrames broadcast frame counters.
	BroadcastFrames []GXBroadcastFrameCounter

	// Transmissions transmitted frames.
	Transmissions uint32

	// ReceivedFrames received frames with a correct checksum.
	ReceivedFrames uint32

	// FailedReceivedFrames received frames with an incorrect checksum.
	FailedReceivedFrames uint32

	// CaptureTime last changed value.
	CaptureTime GXCaptureTime
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSMBusDiagnostic) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// Reset resets the diagnostic counters.
func (g *GXDLMSMBusDiagnostic) Reset(client IGXDLMSClient) ([][]byte, error) {
	return client.Method(g, 1, int8(0), enums.DataTypeInt8)
}

// Invoke invokes method.
func (g *GXDLMSMBusDiagnostic) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	if e.Index == 1 {
		g.ReceivedSignalStrength = 0
		g.Transmissions = 0
		g.ReceivedFrames = 0
		g.FailedReceivedFrames = 0
		g.CaptureTime = GXCaptureTime{}
		return nil, nil
	}
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// GetAttributeIndexToRead returns the collection of attributes to read.
func (g *GXDLMSMBusDiagnostic) GetAttributeIndexToRead(all bool) []int {
	var attributes []int
	if all || g.LogicalName() == "" {
		attributes = append(attributes, 1)
	}
	if all || g.CanRead(2) {
		attributes = append(attributes, 2)
	}
	if all || g.CanRead(3) {
		attributes = append(attributes, 3)
	}
	if all || g.CanRead(4) {
		attributes = append(attributes, 4)
	}
	if all || g.CanRead(5) {
		attributes = append(attributes, 5)
	}
	if all || g.CanRead(6) {
		attributes = append(attributes, 6)
	}
	if all || g.CanRead(7) {
		attributes = append(attributes, 7)
	}
	if all || g.CanRead(8) {
		attributes = append(attributes, 8)
	}
	if all || g.CanRead(9) {
		attributes = append(attributes, 9)
	}
	return attributes
}

// GetNames returns the names of attribute indexes.
func (g *GXDLMSMBusDiagnostic) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "AuditMBusDiagnosticAttributeLogicalName", "AuditMBusDiagnosticAttributeReceivedsignalstrength", "AuditMBusDiagnosticAttributeChannelId", "AuditMBusDiagnosticAttributeLinkstatus", "AuditMBusDiagnosticAttributeBroadcastframes", "AuditMBusDiagnosticAttributeTransmissions", "AuditMBusDiagnosticAttributeReceivedframes", "AuditMBusDiagnosticAttributeFailedreceivedframes", "AuditMBusDiagnosticAttributeCapturetime")
}

// GetMethodNames returns the names of method indexes.
func (g *GXDLMSMBusDiagnostic) GetMethodNames() []string {
	return cosemNames(&g.GXDLMSObject, "AuditMBusDiagnosticMethodReset")
}

// GetAttributeCount returns the amount of attributes.
func (g *GXDLMSMBusDiagnostic) GetAttributeCount() int {
	return 9
}

// GetMethodCount returns the amount of methods.
func (g *GXDLMSMBusDiagnostic) GetMethodCount() int {
	return 1
}

// GetDataType returns the device data type of selected attribute index.
func (g *GXDLMSMBusDiagnostic) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1:
		return enums.DataTypeOctetString, nil
	case 2:
		return enums.DataTypeUint8, nil
	case 3:
		return enums.DataTypeUint8, nil
	case 4:
		return enums.DataTypeEnum, nil
	case 5:
		return enums.DataTypeArray, nil
	case 6:
		return enums.DataTypeUint32, nil
	case 7:
		return enums.DataTypeUint32, nil
	case 8:
		return enums.DataTypeUint32, nil
	case 9:
		return enums.DataTypeStructure, nil
	default:
		return 0, dlmserrors.ErrInvalidAttributeIndex
	}
}

// GetValue returns the value of given attribute.
func (g *GXDLMSMBusDiagnostic) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		return g.ReceivedSignalStrength, nil
	case 3:
		return g.ChannelID, nil
	case 4:
		return uint8(g.LinkStatus), nil
	case 5:
		data := types.NewGXByteBuffer()
		if err := data.SetUint8(uint8(enums.DataTypeArray)); err != nil {
			return nil, err
		}
		if err := types.SetObjectCount(len(g.BroadcastFrames), data); err != nil {
			return nil, err
		}
		for _, it := range g.BroadcastFrames {
			if err := data.SetUint8(uint8(enums.DataTypeStructure)); err != nil {
				return nil, err
			}
			if err := data.SetUint8(3); err != nil {
				return nil, err
			}
			if err := internal.SetData(settings, data, enums.DataTypeUint8, it.ClientID); err != nil {
				return nil, err
			}
			if err := internal.SetData(settings, data, enums.DataTypeUint32, it.Counter); err != nil {
				return nil, err
			}
			if err := internal.SetData(settings, data, enums.DataTypeDateTime, it.TimeStamp); err != nil {
				return nil, err
			}
		}
		return data.Array(), nil
	case 6:
		return g.Transmissions, nil
	case 7:
		return g.ReceivedFrames, nil
	case 8:
		return g.FailedReceivedFrames, nil
	case 9:
		data := types.NewGXByteBuffer()
		if err := data.SetUint8(uint8(enums.DataTypeStructure)); err != nil {
			return nil, err
		}
		if err := types.SetObjectCount(2, data); err != nil {
			return nil, err
		}
		if err := internal.SetData(settings, data, enums.DataTypeUint8, g.CaptureTime.AttributeID); err != nil {
			return nil, err
		}
		if err := internal.SetData(settings, data, enums.DataTypeDateTime, g.CaptureTime.TimeStamp); err != nil {
			return nil, err
		}
		return data.Array(), nil
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, nil
	}
}

// SetValue sets value of given attribute.
func (g *GXDLMSMBusDiagnostic) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	if e.Index == 1 {
		return cosemSetLogicalName(&g.GXDLMSObject, e)
	}
	var err error
	switch e.Index {
	case 2, 3, 4, 6, 7, 8:
		bits := 8
		if e.Index >= 6 {
			bits = 32
		}
		var n uint64
		n, err = cosemUint(e.Value, bits)
		if err == nil {
			switch e.Index {
			case 2:
				g.ReceivedSignalStrength = uint8(n)
			case 3:
				g.ChannelID = uint8(n)
			case 4:
				g.LinkStatus = enums.MBusLinkStatus(n)
			case 6:
				g.Transmissions = uint32(n)
			case 7:
				g.ReceivedFrames = uint32(n)
			case 8:
				g.FailedReceivedFrames = uint32(n)
			}
		}
	case 5:
		var rows []any
		rows, err = cosemArray(e.Value)
		frames := make([]GXBroadcastFrameCounter, 0, len(rows))
		if err == nil {
			for _, row := range rows {
				a, x := cosemStructure(row, 3)
				if x != nil {
					err = x
					break
				}
				id, x := cosemUint(a[0], 8)
				if x != nil {
					err = x
					break
				}
				count, x := cosemUint(a[1], 32)
				if x != nil {
					err = x
					break
				}
				dt, x := calendarDateTime(settings, a[2])
				if x != nil {
					err = x
					break
				}
				frames = append(frames, GXBroadcastFrameCounter{ClientID: uint8(id), Counter: uint32(count), TimeStamp: dt})
			}
			if err == nil {
				g.BroadcastFrames = frames
			}
		}
	case 9:
		if e.Value == nil {
			g.CaptureTime = GXCaptureTime{}
			return nil
		}
		var a []any
		a, err = cosemStructure(e.Value, 2)
		if err == nil {
			var id uint64
			var dt types.GXDateTime
			id, err = cosemUint(a[0], 8)
			if err == nil {
				dt, err = calendarDateTime(settings, a[1])
			}
			if err == nil {
				g.CaptureTime = GXCaptureTime{AttributeID: uint8(id), TimeStamp: dt}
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

// Load loads object content from XML.
func (g *GXDLMSMBusDiagnostic) Load(reader *GXXmlReader) error {
	var err error
	g.ReceivedSignalStrength, err = reader.ReadElementContentAsUInt8("ReceivedSignalStrength", 0)
	if err != nil {
		return err
	}
	g.ChannelID, err = reader.ReadElementContentAsUInt8("ChannelId", 0)
	if err != nil {
		return err
	}
	ret, err := reader.ReadElementContentAsInt("LinkStatus", 0)
	if err != nil {
		return err
	}
	g.LinkStatus = enums.MBusLinkStatus(ret)
	g.BroadcastFrames = g.BroadcastFrames[:0]
	if ok, err := reader.IsStartElementNamed("BroadcastFrames", true); ok && err == nil {
		for {
			ok, err = reader.IsStartElementNamed("Item", true)
			if err != nil {
				return err
			}
			if !ok {
				break
			}
			clientID, err := reader.ReadElementContentAsUInt8("ClientId", 0)
			if err != nil {
				return err
			}
			counter, err := reader.ReadElementContentAsUInt32("Counter", 0)
			if err != nil {
				return err
			}
			timeStamp, err := reader.ReadElementContentAsDateTime("TimeStamp", nil)
			if err != nil {
				return err
			}
			g.BroadcastFrames = append(g.BroadcastFrames, GXBroadcastFrameCounter{
				ClientID:  clientID,
				Counter:   counter,
				TimeStamp: timeStamp,
			})
		}
		if err := reader.ReadEndElement("BroadcastFrames"); err != nil {
			return err
		}
	}
	g.Transmissions, err = reader.ReadElementContentAsUInt32("Transmissions", 0)
	if err != nil {
		return err
	}
	g.ReceivedFrames, err = reader.ReadElementContentAsUInt32("ReceivedFrames", 0)
	if err != nil {
		return err
	}
	g.FailedReceivedFrames, err = reader.ReadElementContentAsUInt32("FailedReceivedFrames", 0)
	if err != nil {
		return err
	}
	if ok, err := reader.IsStartElementNamed("CaptureTime", true); ok && err == nil {
		g.CaptureTime.AttributeID, err = reader.ReadElementContentAsUInt8("AttributeId", 0)
		if err != nil {
			return err
		}
		g.CaptureTime.TimeStamp, err = reader.ReadElementContentAsDateTime("TimeStamp", nil)
		if err != nil {
			return err
		}
		if err := reader.ReadEndElement("CaptureTime"); err != nil {
			return err
		}
	}
	return nil
}

// Save saves object content to XML.
func (g *GXDLMSMBusDiagnostic) Save(writer *GXXmlWriter) error {
	if err := writer.WriteElementString("ReceivedSignalStrength", g.ReceivedSignalStrength); err != nil {
		return err
	}
	if err := writer.WriteElementString("ChannelId", g.ChannelID); err != nil {
		return err
	}
	if err := writer.WriteElementString("LinkStatus", int(g.LinkStatus)); err != nil {
		return err
	}
	if err := writer.WriteStartElement("BroadcastFrames"); err != nil {
		return err
	}
	if g.BroadcastFrames != nil {
		for _, it := range g.BroadcastFrames {
			if err := writer.WriteStartElement("Item"); err != nil {
				return err
			}
			if err := writer.WriteElementString("ClientId", it.ClientID); err != nil {
				return err
			}
			if err := writer.WriteElementString("Counter", it.Counter); err != nil {
				return err
			}
			if err := writer.WriteElementString("TimeStamp", it.TimeStamp); err != nil {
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
	if err := writer.WriteElementString("Transmissions", g.Transmissions); err != nil {
		return err
	}
	if err := writer.WriteElementString("ReceivedFrames", g.ReceivedFrames); err != nil {
		return err
	}
	if err := writer.WriteElementString("FailedReceivedFrames", g.FailedReceivedFrames); err != nil {
		return err
	}
	if err := writer.WriteStartElement("CaptureTime"); err != nil {
		return err
	}
	if err := writer.WriteElementString("AttributeId", g.CaptureTime.AttributeID); err != nil {
		return err
	}
	if err := writer.WriteElementString("TimeStamp", g.CaptureTime.TimeStamp); err != nil {
		return err
	}
	if err := writer.WriteEndElement(); err != nil {
		return err
	}
	return nil
}

// PostLoad handles actions after Load.
func (g *GXDLMSMBusDiagnostic) PostLoad(reader *GXXmlReader) error {
	return nil
}

// GetValues returns the object attribute values.
func (g *GXDLMSMBusDiagnostic) GetValues() []any {
	return []any{
		g.LogicalName(),
		g.ReceivedSignalStrength,
		g.ChannelID,
		g.LinkStatus,
		g.BroadcastFrames,
		g.Transmissions,
		g.ReceivedFrames,
		g.FailedReceivedFrames,
		g.CaptureTime,
	}
}

// NewGXDLMSMBusDiagnostic creates a new M-Bus Diagnostic object instance.
func NewGXDLMSMBusDiagnostic(ln string, sn int16) (*GXDLMSMBusDiagnostic, error) {
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSMBusDiagnostic{
		GXDLMSObject: GXDLMSObject{
			objectType:  enums.ObjectTypeMBusDiagnostic,
			logicalName: ln,
			ShortName:   sn,
		},
		BroadcastFrames: make([]GXBroadcastFrameCounter, 0),
	}, nil
}

// GetMaxSupportedVersion returns the highest implemented M-Bus interface version.
func (g *GXDLMSMBusDiagnostic) GetMaxSupportedVersion() int { return 0 }
