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

package dlms

import (
	"errors"
	"io"

	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/objects"
	"github.com/Gurux/gxdlms-go/secure"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
)

// NotificationAttribute identifies a COSEM object and its one-based attribute index.
type NotificationAttribute = types.GXKeyValuePair[objects.IGXDLMSBase, int]

// GXDLMSNotify encodes and receives unsolicited DLMS messages. Use one instance
// per session and serialize access to its settings, objects and frame counters.
type GXDLMSNotify struct {
	// Settings controls framing, negotiated conformance, priority and ciphering.
	Settings *settings.GXDLMSSettings
	// Objects holds the targets resolved by ParsePush.
	Objects objects.GXDLMSObjectCollection
}

// NewGXDLMSNotify creates a server-side notification session with the given addresses.
func NewGXDLMSNotify(ln bool, clientAddress, serverAddress int, iface enums.InterfaceType) *GXDLMSNotify {
	n := new(GXDLMSNotify)
	n.Settings = settings.NewGXDLMSSettingsWithParams(true, ln, iface, &n.Objects)
	n.Settings.ClientAddress = clientAddress
	n.Settings.ServerAddress = serverAddress
	return n
}

// GetData consumes available frame bytes. Keep reply and data for subsequent
// fragments when the result is false. Invalid frames return a protocol error.
func (n *GXDLMSNotify) GetData(reply *types.GXByteBuffer, data *GXReplyData) (bool, error) {
	return getData(n.Settings, reply, data, nil)
}

// AddData appends a typed A-XDR value to dst and returns any encoding error.
func (n *GXDLMSNotify) AddData(dst *types.GXByteBuffer, value any, dt enums.DataType) error {
	return internal.SetData(n.Settings, dst, dt, value)
}

func validAttribute(a NotificationAttribute) bool {
	return a.Key != nil && a.Value > 0 && a.Value <= 255 && a.Value <= a.Key.GetAttributeCount()
}

// AddAttribute reads one attribute into dst, preserving pre-encoded arrays
// and structures. Access and encoding errors are returned to the caller.
func (n *GXDLMSNotify) AddAttribute(dst *types.GXByteBuffer, a NotificationAttribute) error {
	if !validAttribute(a) {
		return enums.ErrorCodeReadWriteDenied
	}
	e := internal.NewValueEventArgs(n.Settings, a.Key, uint8(a.Value))
	v, err := a.Key.GetValue(n.Settings, e)
	if err != nil {
		return err
	}
	if e.Error != 0 {
		return e.Error
	}
	if e.ByteArray {
		b, ok := v.([]byte)
		if !ok {
			return enums.ErrorCodeUnmatchedType
		}
		return dst.Set(b)
	}
	if v == nil {
		return dst.SetUint8(0)
	}
	return appendData(n.Settings, a.Key, uint8(a.Value), dst, v)
}

// GenerateDataNotificationMessages frames an already encoded A-XDR value.
// A nil timestamp omits the optional date. Short-name notifications omit it
// unconditionally. Oversized messages require general block transfer.
func (n *GXDLMSNotify) GenerateDataNotificationMessages(t *types.GXDateTime, data []byte) ([][]byte, error) {
	if len(data) == 0 {
		return nil, io.ErrUnexpectedEOF
	}
	return n.frames(t, types.NewGXByteBufferWithData(data), 0)
}

// GenerateNotification encodes attributes in order as a single structure.
// It returns the first attribute or framing error.
func (n *GXDLMSNotify) GenerateNotification(t *types.GXDateTime, list []NotificationAttribute) ([][]byte, error) {
	b := types.NewGXByteBuffer()
	if err := b.SetUint8(byte(enums.DataTypeStructure)); err != nil {
		return nil, err
	}
	if err := types.SetObjectCount(len(list), b); err != nil {
		return nil, err
	}
	for _, a := range list {
		if err := n.AddAttribute(b, a); err != nil {
			return nil, err
		}
	}
	return n.frames(t, b, 0)
}

// GeneratePushSetupMessages encodes the capture list in push order.
// Invalid attributes and framing errors are returned without sending data.
func (n *GXDLMSNotify) GeneratePushSetupMessages(t *types.GXDateTime, push *objects.GXDLMSPushSetup) ([][]byte, error) {
	if push == nil {
		return nil, enums.ErrorCodeUnmatchedType
	}
	list := make([]NotificationAttribute, len(push.PushObjectList))
	for i, a := range push.PushObjectList {
		list[i] = NotificationAttribute{Key: a.Key, Value: a.Value.AttributeIndex}
	}
	return n.GenerateNotification(t, list)
}

// GenerateReport builds a logical-name event for one attribute or a short-name
// information report for one or more attributes. Invalid lists return an error.
func (n *GXDLMSNotify) GenerateReport(t *types.GXDateTime, list []NotificationAttribute) ([][]byte, error) {
	ln := n.Settings.UseLogicalNameReferencing()
	if len(list) == 0 || ln && len(list) != 1 {
		return nil, enums.ErrorCodeUnmatchedType
	}
	b := types.NewGXByteBuffer()
	for _, a := range list {
		if !validAttribute(a) {
			return nil, enums.ErrorCodeReadWriteDenied
		}
		obj := a.Key.Base()
		if ln {
			name, err := helpers.LogicalNameToBytes(obj.LogicalName())
			if err != nil {
				return nil, err
			}
			if err = b.SetUint16(uint16(obj.ObjectType())); err != nil {
				return nil, err
			}
			if err = b.Set(name); err != nil {
				return nil, err
			}
			if err = b.SetUint8(byte(a.Value)); err != nil {
				return nil, err
			}
		} else {
			if err := b.SetUint8(2); err != nil {
				return nil, err
			}
			if err := b.SetUint16(uint16(obj.ShortName) + uint16(a.Value-1)*8); err != nil {
				return nil, err
			}
		}
	}
	if !ln {
		if err := types.SetObjectCount(len(list), b); err != nil {
			return nil, err
		}
	}
	for _, a := range list {
		if err := n.AddAttribute(b, a); err != nil {
			return nil, err
		}
	}
	return n.frames(t, b, len(list))
}

// A zero report count selects data notification framing.
func (n *GXDLMSNotify) frames(t *types.GXDateTime, b *types.GXByteBuffer, count int) ([][]byte, error) {
	s := n.Settings
	switch s.InterfaceType {
	case enums.InterfaceTypePDU, enums.InterfaceTypeWRAPPER, enums.InterfaceTypeHDLC, enums.InterfaceTypeHdlcWithModeE, enums.InterfaceTypePlc:
	default:
		return nil, errors.ErrUnsupported
	}
	if s.MaxPduSize() == 0 {
		return nil, io.ErrShortBuffer
	}
	if s.UseLogicalNameReferencing() && s.NegotiatedConformance&enums.ConformanceGeneralBlockTransfer == 0 {
		overhead := 6
		if count != 0 {
			overhead = 2
		}
		if t != nil {
			overhead += 12
			if count != 0 {
				overhead++
			}
		}
		if b.Size()+overhead > int(s.MaxPduSize()) {
			return nil, io.ErrShortBuffer
		}
	}
	var frames [][]byte
	var err error
	if s.UseLogicalNameReferencing() {
		cmd := enums.Command(enums.CommandDataNotification)
		if count != 0 {
			cmd = enums.CommandEventNotification
		}
		p := NewGXDLMSLNParameters(s, 0, cmd, 0, nil, b, 0xff, enums.CommandNone)
		p.time = t
		frames, err = getLnMessages(p)
	} else if count == 0 {
		frames, err = getSnMessages(NewGXDLMSSNParameters(s, enums.CommandDataNotification, 1, 0, b, nil))
	} else {
		frames, err = getSnMessages(NewGXDLMSSNParameters(s, enums.CommandInformationReport, count, 0xff, nil, b))
	}
	if err != nil {
		return nil, err
	}
	if count == 0 && len(frames) != 1 && s.NegotiatedConformance&enums.ConformanceGeneralBlockTransfer == 0 {
		return nil, io.ErrShortBuffer
	}
	return frames, nil
}

// ApplyPush updates known targets in wire order. A count mismatch or invalid
// index is rejected before any writes. A later conversion or setter error
// leaves previously applied attributes in place.
func (n *GXDLMSNotify) ApplyPush(list []NotificationAttribute, data []any) error {
	if data == nil || len(list) != len(data) {
		return enums.ErrorCodeUnmatchedType
	}
	for _, a := range list {
		if !validAttribute(a) {
			return enums.ErrorCodeReadWriteDenied
		}
	}
	client := GXDLMSClient{settings: n.Settings}
	return client.UpdateValues(list, data)
}

// ParsePush resolves a self-describing push, reusing objects by class and
// logical name. The first value must contain the capture descriptors.
// It returns the targets in wire order or a decoding or update error.
func (n *GXDLMSNotify) ParsePush(data []any) ([]NotificationAttribute, error) {
	if len(data) == 0 {
		return nil, io.ErrUnexpectedEOF
	}
	var rows []any
	switch v := data[0].(type) {
	case types.GXArray:
		rows = v
	case []any:
		rows = v
	}
	if len(rows) != len(data) {
		return nil, enums.ErrorCodeUnmatchedType
	}
	items, added, err := resolvePushObjects(rows, n.Objects, n.Settings.Standard)
	if err != nil {
		return nil, err
	}
	n.Objects = append(n.Objects, added...)
	if err = n.ApplyPush(items, data); err != nil {
		return nil, err
	}
	return items, nil
}

func resolvePushObjects(rows []any, known objects.GXDLMSObjectCollection, standard enums.Standard) ([]NotificationAttribute, objects.GXDLMSObjectCollection, error) {
	items := make([]NotificationAttribute, len(rows))
	var added objects.GXDLMSObjectCollection
	converter := NewGXDLMSConverter(standard)
	for i, row := range rows {
		var fields []any
		switch v := row.(type) {
		case types.GXStructure:
			fields = v
		case []any:
			fields = v
		}
		if len(fields) < 3 {
			return nil, nil, enums.ErrorCodeUnmatchedType
		}
		id, ok := fields[0].(uint16)
		name, valid := fields[1].([]byte)
		if !ok || id == 0 || !valid || len(name) != 6 {
			return nil, nil, enums.ErrorCodeUnmatchedType
		}
		var index int
		switch v := fields[2].(type) {
		case int8:
			index = int(v)
		case uint8:
			index = int(v)
		case int:
			index = v
		default:
			return nil, nil, enums.ErrorCodeUnmatchedType
		}
		ln, err := helpers.ToLogicalName(name)
		if err != nil {
			return nil, nil, err
		}
		class := enums.ObjectType(id)
		obj := known.FindByLN(class, ln)
		if obj == nil {
			obj = added.FindByLN(class, ln)
		}
		if obj == nil {
			obj, err = objects.CreateObject(class, ln, 0)
			if err != nil {
				return nil, nil, err
			}
			if obj == nil {
				return nil, nil, errors.ErrUnsupported
			}
			if err = converter.UpdateOBISCodeInformation(obj); err != nil {
				return nil, nil, err
			}
			added.Add(obj)
		}
		items[i] = NotificationAttribute{Key: obj, Value: index}
		if !validAttribute(items[i]) {
			return nil, nil, enums.ErrorCodeReadWriteDenied
		}
	}
	return items, added, nil
}

// GXDLMSSecureNotify binds a notification session to its cipher configuration.
type GXDLMSSecureNotify struct {
	*GXDLMSNotify
	// Ciphering controls protection and the invocation counter for this session.
	Ciphering *secure.GXCiphering
}

// NewGXDLMSSecureNotify creates a notification session with protection disabled.
// Set a device-specific system title, keys, invocation counter and security
// mode before sending protected messages.
func NewGXDLMSSecureNotify(ln bool, clientAddress, serverAddress int, iface enums.InterfaceType) *GXDLMSSecureNotify {
	n := NewGXDLMSNotify(ln, clientAddress, serverAddress, iface)
	cipher := new(secure.GXCiphering)
	n.Settings.Cipher = cipher
	return &GXDLMSSecureNotify{n, cipher}
}
