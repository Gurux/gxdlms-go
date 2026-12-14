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

// GXCoapMessagesCounter contains CoAP message counters.
type GXCoapMessagesCounter struct {
	// Tx counts transmitted CoAP messages.
	Tx uint32
	// Rx counts received CoAP messages.
	Rx uint32
	// TxResend counts retransmitted messages.
	TxResend uint32
	// TxReset counts transmitted reset messages.
	TxReset uint32
	// RxReset counts received reset messages.
	RxReset uint32
	// TxAck counts transmitted acknowledgements.
	TxAck uint32
	// RxAck counts received acknowledgements.
	RxAck uint32
	// RxDrop counts discarded received messages.
	RxDrop uint32
	// TxNonPiggybacked counts transmitted separate responses.
	TxNonPiggybacked uint32
	// MaxRtxExceeded counts exchanges exceeding the retransmission limit.
	MaxRtxExceeded uint32
}

// GXCoapRequestResponseCounter contains CoAP request/response counters.
type GXCoapRequestResponseCounter struct {
	// RxRequests counts received requests.
	RxRequests uint32
	// TxRequests counts transmitted requests.
	TxRequests uint32
	// RxResponse counts received responses.
	RxResponse uint32
	// TxResponse counts transmitted responses.
	TxResponse uint32
	// TxClientError counts transmitted client error responses.
	TxClientError uint32
	// RxClientError counts received client error responses.
	RxClientError uint32
	// TxServerError counts transmitted server error responses.
	TxServerError uint32
	// RxServerError counts received server error responses.
	RxServerError uint32
}

// GXCoapBtCounter contains block transfer counters.
type GXCoapBtCounter struct {
	// BlockWiseTransferStarted counts initiated blockwise transfers.
	BlockWiseTransferStarted uint32
	// BlockWiseTransferCompleted counts completed blockwise transfers.
	BlockWiseTransferCompleted uint32
	// BlockWiseTransferTimeout counts timed-out blockwise transfers.
	BlockWiseTransferTimeout uint32
}

// GXCoapCaptureTime contains capture timestamp and source attribute ID.
type GXCoapCaptureTime struct {
	// AttributeID identifies the attribute associated with the capture.
	AttributeID uint8
	// TimeStamp is the capture date and time.
	TimeStamp types.GXDateTime
}

// GXDLMSCoAPDiagnostic contains CoAP diagnostic counters.
type GXDLMSCoAPDiagnostic struct {
	GXDLMSObject
	// MessagesCounter groups CoAP message traffic counters.
	MessagesCounter GXCoapMessagesCounter
	// RequestResponseCounter groups request, response, and error counters.
	RequestResponseCounter GXCoapRequestResponseCounter
	// BtCounter groups blockwise transfer counters.
	BtCounter GXCoapBtCounter
	// CaptureTime records the source attribute and capture timestamp.
	CaptureTime GXCoapCaptureTime
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSCoAPDiagnostic) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// Invoke denies local execution of the device-dependent reset.
func (g *GXDLMSCoAPDiagnostic) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// Reset resets diagnostic values in the server.
func (g *GXDLMSCoAPDiagnostic) Reset(client IGXDLMSClient) ([][]byte, error) {
	return client.Method(g, 1, int8(0), enums.DataTypeInt8)
}

// GetAttributeIndexToRead returns readable attributes that need refreshing.
func (g *GXDLMSCoAPDiagnostic) GetAttributeIndexToRead(all bool) []int {
	var a []int
	if all || g.LogicalName() == "" {
		a = append(a, 1)
	}
	for i := 2; i <= 5; i++ {
		if all || g.CanRead(i) {
			a = append(a, i)
		}
	}
	return a
}

// GetNames returns attribute display names.
func (g *GXDLMSCoAPDiagnostic) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "AuditCoAPDiagnosticAttributeLogicalName", "AuditCoAPDiagnosticAttributeMessagescounter", "AuditCoAPDiagnosticAttributeRequestresponsecounter", "AuditCoAPDiagnosticAttributeBTcounter", "AuditCoAPDiagnosticAttributeCapturetime")
}

// GetMethodNames returns action display names.
func (g *GXDLMSCoAPDiagnostic) GetMethodNames() []string {
	return cosemNames(&g.GXDLMSObject, "AuditCoAPDiagnosticMethodReset")
}

// GetAttributeCount returns the supported attribute count.
func (g *GXDLMSCoAPDiagnostic) GetAttributeCount() int { return 5 }

// GetMethodCount returns the supported action count.
func (g *GXDLMSCoAPDiagnostic) GetMethodCount() int { return 1 }

// GetDataType returns the normative wire type of an attribute.
func (g *GXDLMSCoAPDiagnostic) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1:
		return enums.DataTypeOctetString, nil
	case 2, 3, 4, 5:
		return enums.DataTypeStructure, nil
	default:
		return enums.DataTypeNone, dlmserrors.ErrInvalidAttributeIndex
	}
}

// GetValue returns counters with exact A-XDR field widths.
func (g *GXDLMSCoAPDiagnostic) GetValue(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	if e.Index == 1 {
		return helpers.LogicalNameToBytes(g.LogicalName())
	}
	var value any
	switch e.Index {
	case 2:
		value = g.MessagesCounter
	case 3:
		value = g.RequestResponseCounter
	case 4:
		value = g.BtCounter
	case 5:
		value = g.CaptureTime
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, dlmserrors.ErrInvalidAttributeIndex
	}
	native, err := lpwanNative(value)
	if err != nil {
		e.Error = enums.ErrorCodeUnmatchedType
		return nil, err
	}
	e.ByteArray = true
	return lpwanEncode(s, enums.DataTypeStructure, native)
}

// SetValue validates complete typed counters and capture-time structures before assignment.
func (g *GXDLMSCoAPDiagnostic) SetValue(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	var err error
	switch e.Index {
	case 1:
		return cosemSetLogicalName(&g.GXDLMSObject, e)
	case 2:
		var v GXCoapMessagesCounter
		v, err = lpwanDecode[GXCoapMessagesCounter](e.Value)
		if err == nil {
			g.MessagesCounter = v
		}
	case 3:
		var v GXCoapRequestResponseCounter
		v, err = lpwanDecode[GXCoapRequestResponseCounter](e.Value)
		if err == nil {
			g.RequestResponseCounter = v
		}
	case 4:
		var v GXCoapBtCounter
		v, err = lpwanDecode[GXCoapBtCounter](e.Value)
		if err == nil {
			g.BtCounter = v
		}
	case 5:
		var a []any
		a, err = cosemStructure(e.Value, 2)
		if err == nil {
			var id uint64
			var date *types.GXDateTime
			id, err = cosemUint(a[0], 8)
			if err == nil {
				date, err = lpwanDecode[*types.GXDateTime](a[1])
			}
			if err == nil {
				g.CaptureTime = GXCoapCaptureTime{AttributeID: uint8(id), TimeStamp: *date}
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

// Load restores the C# diagnostic XML representation.
func (g *GXDLMSCoAPDiagnostic) Load(reader *GXXmlReader) error {
	var err error
	g.MessagesCounter.Tx, err = reader.ReadElementContentAsUInt32("Tx", 0)
	if err != nil {
		return err
	}
	g.MessagesCounter.Rx, err = reader.ReadElementContentAsUInt32("Rx", 0)
	if err != nil {
		return err
	}
	g.MessagesCounter.TxResend, err = reader.ReadElementContentAsUInt32("TxResend", 0)
	if err != nil {
		return err
	}
	g.MessagesCounter.TxReset, err = reader.ReadElementContentAsUInt32("TxReset", 0)
	if err != nil {
		return err
	}
	g.MessagesCounter.RxReset, err = reader.ReadElementContentAsUInt32("RxReset", 0)
	if err != nil {
		return err
	}
	g.MessagesCounter.TxAck, err = reader.ReadElementContentAsUInt32("TxAck", 0)
	if err != nil {
		return err
	}
	g.MessagesCounter.RxAck, err = reader.ReadElementContentAsUInt32("RxAck", 0)
	if err != nil {
		return err
	}
	g.MessagesCounter.RxDrop, err = reader.ReadElementContentAsUInt32("RxDrop", 0)
	if err != nil {
		return err
	}
	g.MessagesCounter.TxNonPiggybacked, err = reader.ReadElementContentAsUInt32("TxNonPiggybacked", 0)
	if err != nil {
		return err
	}
	g.MessagesCounter.MaxRtxExceeded, err = reader.ReadElementContentAsUInt32("MaxRtxExceeded", 0)
	if err != nil {
		return err
	}
	g.RequestResponseCounter.RxRequests, err = reader.ReadElementContentAsUInt32("RxRequests", 0)
	if err != nil {
		return err
	}
	g.RequestResponseCounter.TxRequests, err = reader.ReadElementContentAsUInt32("TxRequests", 0)
	if err != nil {
		return err
	}
	g.RequestResponseCounter.RxResponse, err = reader.ReadElementContentAsUInt32("RxResponse", 0)
	if err != nil {
		return err
	}
	g.RequestResponseCounter.TxResponse, err = reader.ReadElementContentAsUInt32("TxResponse", 0)
	if err != nil {
		return err
	}
	g.RequestResponseCounter.TxClientError, err = reader.ReadElementContentAsUInt32("TxClientError", 0)
	if err != nil {
		return err
	}
	g.RequestResponseCounter.RxClientError, err = reader.ReadElementContentAsUInt32("RxClientError", 0)
	if err != nil {
		return err
	}
	g.RequestResponseCounter.TxServerError, err = reader.ReadElementContentAsUInt32("TxServerError", 0)
	if err != nil {
		return err
	}
	g.RequestResponseCounter.RxServerError, err = reader.ReadElementContentAsUInt32("RxServerError", 0)
	if err != nil {
		return err
	}
	g.BtCounter.BlockWiseTransferStarted, err = reader.ReadElementContentAsUInt32("TransferStarted", 0)
	if err != nil {
		return err
	}
	g.BtCounter.BlockWiseTransferCompleted, err = reader.ReadElementContentAsUInt32("TransferCompleted", 0)
	if err != nil {
		return err
	}
	g.BtCounter.BlockWiseTransferTimeout, err = reader.ReadElementContentAsUInt32("TransferTimeout", 0)
	if err != nil {
		return err
	}
	g.CaptureTime.AttributeID, err = reader.ReadElementContentAsUInt8("AttributeId", 0)
	if err != nil {
		return err
	}
	g.CaptureTime.TimeStamp, err = reader.ReadElementContentAsDateTime("TimeStamp", nil)
	return err
}

// Save persists diagnostic counters and capture metadata.
func (g *GXDLMSCoAPDiagnostic) Save(writer *GXXmlWriter) error {
	if err := writer.WriteElementString("Tx", g.MessagesCounter.Tx); err != nil {
		return err
	}
	if err := writer.WriteElementString("Rx", g.MessagesCounter.Rx); err != nil {
		return err
	}
	if err := writer.WriteElementString("TxResend", g.MessagesCounter.TxResend); err != nil {
		return err
	}
	if err := writer.WriteElementString("TxReset", g.MessagesCounter.TxReset); err != nil {
		return err
	}
	if err := writer.WriteElementString("RxReset", g.MessagesCounter.RxReset); err != nil {
		return err
	}
	if err := writer.WriteElementString("TxAck", g.MessagesCounter.TxAck); err != nil {
		return err
	}
	if err := writer.WriteElementString("RxAck", g.MessagesCounter.RxAck); err != nil {
		return err
	}
	if err := writer.WriteElementString("RxDrop", g.MessagesCounter.RxDrop); err != nil {
		return err
	}
	if err := writer.WriteElementString("TxNonPiggybacked", g.MessagesCounter.TxNonPiggybacked); err != nil {
		return err
	}
	if err := writer.WriteElementString("MaxRtxExceeded", g.MessagesCounter.MaxRtxExceeded); err != nil {
		return err
	}
	if err := writer.WriteElementString("RxRequests", g.RequestResponseCounter.RxRequests); err != nil {
		return err
	}
	if err := writer.WriteElementString("TxRequests", g.RequestResponseCounter.TxRequests); err != nil {
		return err
	}
	if err := writer.WriteElementString("RxResponse", g.RequestResponseCounter.RxResponse); err != nil {
		return err
	}
	if err := writer.WriteElementString("TxResponse", g.RequestResponseCounter.TxResponse); err != nil {
		return err
	}
	if err := writer.WriteElementString("TxClientError", g.RequestResponseCounter.TxClientError); err != nil {
		return err
	}
	if err := writer.WriteElementString("RxClientError", g.RequestResponseCounter.RxClientError); err != nil {
		return err
	}
	if err := writer.WriteElementString("TxServerError", g.RequestResponseCounter.TxServerError); err != nil {
		return err
	}
	if err := writer.WriteElementString("RxServerError", g.RequestResponseCounter.RxServerError); err != nil {
		return err
	}
	if err := writer.WriteElementString("TransferStarted", g.BtCounter.BlockWiseTransferStarted); err != nil {
		return err
	}
	if err := writer.WriteElementString("TransferCompleted", g.BtCounter.BlockWiseTransferCompleted); err != nil {
		return err
	}
	if err := writer.WriteElementString("TransferTimeout", g.BtCounter.BlockWiseTransferTimeout); err != nil {
		return err
	}
	if err := writer.WriteElementString("AttributeId", g.CaptureTime.AttributeID); err != nil {
		return err
	}
	return writer.WriteElementString("TimeStamp", g.CaptureTime.TimeStamp)
}

// PostLoad completes loading; this interface has no object references.
func (g *GXDLMSCoAPDiagnostic) PostLoad(reader *GXXmlReader) error { return nil }

// GetValues returns attributes in normative order.
func (g *GXDLMSCoAPDiagnostic) GetValues() []any {
	return []any{
		g.LogicalName(),
		g.MessagesCounter,
		g.RequestResponseCounter,
		g.BtCounter,
		g.CaptureTime,
	}
}

// NewGXDLMSCoAPDiagnostic creates a new CoAP diagnostic object instance.
func NewGXDLMSCoAPDiagnostic(ln string, sn int16) (*GXDLMSCoAPDiagnostic, error) {
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSCoAPDiagnostic{
		GXDLMSObject: GXDLMSObject{
			objectType:  enums.ObjectTypeCoAPDiagnostic,
			logicalName: ln,
			ShortName:   sn,
		},
	}, nil
}

// GetMaxSupportedVersion returns the highest supported CoAP diagnostic version.
func (g *GXDLMSCoAPDiagnostic) GetMaxSupportedVersion() int { return 0 }
