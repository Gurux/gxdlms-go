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
	"reflect"

	"github.com/Gurux/gxdlms-go/dlmserrors"
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
)

// GXDLMSCoAPSetup contains CoAP setup parameters.
type GXDLMSCoAPSetup struct {
	GXDLMSObject
	// UdpReference identifies the UDP transport setup used by CoAP.
	UdpReference *GXDLMSTcpUdpSetup
	// AckTimeout is the acknowledgement timeout in milliseconds.
	AckTimeout uint16
	// AckRandomFactor is the configured acknowledgement timeout randomization factor.
	AckRandomFactor uint16
	// MaxRetransmit limits retransmissions of a confirmable message.
	MaxRetransmit uint16
	// NStart limits simultaneous outstanding CoAP interactions.
	NStart uint16
	// DelayAckTimeout is the delayed acknowledgement timeout.
	DelayAckTimeout uint16
	// ExponentialBackOff controls retransmission timeout growth.
	ExponentialBackOff uint16
	// ProbingRate is the allowed probing rate for unresponsive peers.
	ProbingRate uint16
	// CoAPUriPath is the resource path represented as UTF-8 octets on the wire.
	CoAPUriPath string
	// TransportMode selects the CoAP transport mode.
	TransportMode enums.TransportMode
	// WrapperVersion retains the instance-specific wrapper version CHOICE.
	WrapperVersion any
	// TokenLength is the generated CoAP token length.
	TokenLength uint8
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSCoAPSetup) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// Invoke denies local execution because this interface has no actions.
func (g *GXDLMSCoAPSetup) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// GetAttributeIndexToRead returns readable attributes that need refreshing.
func (g *GXDLMSCoAPSetup) GetAttributeIndexToRead(all bool) []int {
	var a []int
	if all || g.LogicalName() == "" {
		a = append(a, 1)
	}
	for i := 2; i <= 13; i++ {
		if all || g.CanRead(i) {
			a = append(a, i)
		}
	}
	return a
}

// GetNames returns attribute display names.
func (g *GXDLMSCoAPSetup) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "AuditCoAPSetupAttributeLogicalName", "AuditCoAPSetupAttributeUdpReference", "AuditCoAPSetupAttributeAckTimeout", "AuditCoAPSetupAttributeAckRandomFactor", "AuditCoAPSetupAttributeMaxRetransmit", "AuditCoAPSetupAttributeNStart", "AuditCoAPSetupAttributeDelayAckTimeout", "AuditCoAPSetupAttributeExponentialBackOff", "AuditCoAPSetupAttributeProbingRate", "AuditCoAPSetupAttributeCoAPUriPath", "AuditCoAPSetupAttributeTransportMode", "AuditCoAPSetupAttributeWrapperVersion", "AuditCoAPSetupAttributeTokenLength")
}

// GetMethodNames returns action display names.
func (g *GXDLMSCoAPSetup) GetMethodNames() []string { return cosemNames(&g.GXDLMSObject) }

// GetAttributeCount returns the supported attribute count.
func (g *GXDLMSCoAPSetup) GetAttributeCount() int { return 13 }

// GetMethodCount returns the supported action count.
func (g *GXDLMSCoAPSetup) GetMethodCount() int { return 0 }

// GetDataType returns the normative wire type of an attribute.
func (g *GXDLMSCoAPSetup) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1, 2, 10:
		return enums.DataTypeOctetString, nil
	case 3, 4, 5, 6, 7, 8, 9:
		return enums.DataTypeUint16, nil
	case 11:
		return enums.DataTypeEnum, nil
	case 12:
		dt, err := g.GXDLMSObject.GetDataType(index)
		if err == nil && dt == enums.DataTypeNone && g.WrapperVersion != nil {
			dt, err = internal.GetDLMSDataType(reflect.TypeOf(g.WrapperVersion))
			if err != nil {
				return enums.DataTypeNone, err
			}
		}
		return dt, err
	case 13:
		return enums.DataTypeUint8, nil
	default:
		return enums.DataTypeNone, dlmserrors.ErrInvalidAttributeIndex
	}
}

// GetValue returns attribute values with protocol wire representations.
func (g *GXDLMSCoAPSetup) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		if g.UdpReference == nil {
			return nil, nil
		}
		return helpers.LogicalNameToBytes(g.UdpReference.LogicalName())
	case 3:
		return g.AckTimeout, nil
	case 4:
		return g.AckRandomFactor, nil
	case 5:
		return g.MaxRetransmit, nil
	case 6:
		return g.NStart, nil
	case 7:
		return g.DelayAckTimeout, nil
	case 8:
		return g.ExponentialBackOff, nil
	case 9:
		return g.ProbingRate, nil
	case 10:
		return []byte(g.CoAPUriPath), nil
	case 11:
		return uint8(g.TransportMode), nil
	case 12:
		return g.WrapperVersion, nil
	case 13:
		return g.TokenLength, nil
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, nil
	}
}

// setValue resolves references and assigns a previously validated value to a temporary object.
func (g *GXDLMSCoAPSetup) setValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	var err error
	switch e.Index {
	case 1:
		ln, err := helpers.ToLogicalName(e.Value)
		if err != nil {
			e.Error = enums.ErrorCodeReadWriteDenied
			return err
		}
		return g.SetLogicalName(ln)
	case 2:
		ln, err := helpers.ToLogicalName(e.Value)
		if err != nil {
			return err
		}
		g.UdpReference = nil
		if settings != nil && settings.Objects != nil {
			switch objects := settings.Objects.(type) {
			case GXDLMSObjectCollection:
				if tmp := objects.FindByLN(enums.ObjectTypeTCPUDPSetup, ln); tmp != nil {
					if udp, ok := tmp.(*GXDLMSTcpUdpSetup); ok {
						g.UdpReference = udp
					}
				}
			case *GXDLMSObjectCollection:
				if tmp := objects.FindByLN(enums.ObjectTypeTCPUDPSetup, ln); tmp != nil {
					if udp, ok := tmp.(*GXDLMSTcpUdpSetup); ok {
						g.UdpReference = udp
					}
				}
			}
		}
		if g.UdpReference == nil {
			udp, err := NewGXDLMSTcpUdpSetup(ln, 0)
			if err != nil {
				return err
			}
			g.UdpReference = udp
		}
	case 3:
		g.AckTimeout, err = toUint16(e.Value)
	case 4:
		g.AckRandomFactor, err = toUint16(e.Value)
	case 5:
		g.MaxRetransmit, err = toUint16(e.Value)
	case 6:
		g.NStart, err = toUint16(e.Value)
	case 7:
		g.DelayAckTimeout, err = toUint16(e.Value)
	case 8:
		g.ExponentialBackOff, err = toUint16(e.Value)
	case 9:
		g.ProbingRate, err = toUint16(e.Value)
	case 10:
		if e.Value == nil {
			g.CoAPUriPath = ""
		} else if b, ok := e.Value.([]byte); ok {
			g.CoAPUriPath = string(b)
		} else {
			g.CoAPUriPath = ""
		}
	case 11:
		g.TransportMode = enums.TransportMode(e.Value.(types.GXEnum).Value)
	case 12:
		g.WrapperVersion = e.Value
	case 13:
		g.TokenLength = e.Value.(uint8)
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
	}
	return err
}

// Load restores the C# XML representation.
func (g *GXDLMSCoAPSetup) Load(reader *GXXmlReader) error {
	var err error
	ln, err := reader.ReadElementContentAsString("UdpReference", "")
	if err != nil {
		return err
	}
	if ln != "" && reader.Objects != nil {
		if tmp := reader.Objects.FindByLN(enums.ObjectTypeTCPUDPSetup, ln); tmp != nil {
			if udp, ok := tmp.(*GXDLMSTcpUdpSetup); ok {
				g.UdpReference = udp
			}
		}
	}
	if g.UdpReference == nil && ln != "" {
		udp, err := NewGXDLMSTcpUdpSetup(ln, 0)
		if err != nil {
			return err
		}
		g.UdpReference = udp
	}
	g.AckTimeout, err = reader.ReadElementContentAsUInt16("AckTimeout", 0)
	if err != nil {
		return err
	}
	g.AckRandomFactor, err = reader.ReadElementContentAsUInt16("AckRandomFactor", 0)
	if err != nil {
		return err
	}
	g.MaxRetransmit, err = reader.ReadElementContentAsUInt16("MaxRetransmit", 0)
	if err != nil {
		return err
	}
	g.NStart, err = reader.ReadElementContentAsUInt16("NStart", 0)
	if err != nil {
		return err
	}
	g.DelayAckTimeout, err = reader.ReadElementContentAsUInt16("DelayAckTimeout", 0)
	if err != nil {
		return err
	}
	g.ExponentialBackOff, err = reader.ReadElementContentAsUInt16("ExponentialBackOff", 0)
	if err != nil {
		return err
	}
	g.ProbingRate, err = reader.ReadElementContentAsUInt16("ProbingRate", 0)
	if err != nil {
		return err
	}
	g.CoAPUriPath, err = reader.ReadElementContentAsString("CoAPUriPath", "")
	if err != nil {
		return err
	}
	mode, err := reader.ReadElementContentAsInt("TransportMode", 0)
	if err != nil {
		return err
	}
	g.TransportMode = enums.TransportMode(mode)
	g.WrapperVersion, err = reader.ReadElementContentAsObject("WrapperVersion", nil, g, 12)
	if err != nil {
		return err
	}
	g.TokenLength, err = reader.ReadElementContentAsUInt8("TokenLength", 0)
	return err
}

// Save persists attributes and the underlying UDP reference.
func (g *GXDLMSCoAPSetup) Save(writer *GXXmlWriter) error {
	if g.UdpReference != nil {
		if err := writer.WriteElementString("UdpReference", g.UdpReference.LogicalName()); err != nil {
			return err
		}
	}
	if err := writer.WriteElementString("AckTimeout", g.AckTimeout); err != nil {
		return err
	}
	if err := writer.WriteElementString("AckRandomFactor", g.AckRandomFactor); err != nil {
		return err
	}
	if err := writer.WriteElementString("MaxRetransmit", g.MaxRetransmit); err != nil {
		return err
	}
	if err := writer.WriteElementString("NStart", g.NStart); err != nil {
		return err
	}
	if err := writer.WriteElementString("DelayAckTimeout", g.DelayAckTimeout); err != nil {
		return err
	}
	if err := writer.WriteElementString("ExponentialBackOff", g.ExponentialBackOff); err != nil {
		return err
	}
	if err := writer.WriteElementString("ProbingRate", g.ProbingRate); err != nil {
		return err
	}
	if err := writer.WriteElementString("CoAPUriPath", g.CoAPUriPath); err != nil {
		return err
	}
	if err := writer.WriteElementString("TransportMode", int(g.TransportMode)); err != nil {
		return err
	}
	dt, err := g.GetDataType(12)
	if err != nil {
		return err
	}
	if err = writer.WriteElementObject("WrapperVersion", g.WrapperVersion, dt, g.GetUIDataType(12)); err != nil {
		return err
	}
	return writer.WriteElementString("TokenLength", g.TokenLength)
}

// PostLoad resolves the underlying UDP setup from the loaded collection.
func (g *GXDLMSCoAPSetup) PostLoad(reader *GXXmlReader) error {
	if g.UdpReference == nil || reader.Objects == nil {
		return nil
	}
	if target := reader.Objects.FindByLN(enums.ObjectTypeTCPUDPSetup, g.UdpReference.LogicalName()); target != nil {
		if udp, ok := target.(*GXDLMSTcpUdpSetup); ok {
			g.UdpReference = udp
		}
	}
	return nil
}

// GetValues returns attributes in normative order.
func (g *GXDLMSCoAPSetup) GetValues() []any {
	return []any{
		g.LogicalName(),
		g.UdpReference,
		g.AckTimeout,
		g.AckRandomFactor,
		g.MaxRetransmit,
		g.NStart,
		g.DelayAckTimeout,
		g.ExponentialBackOff,
		g.ProbingRate,
		g.CoAPUriPath,
		g.TransportMode,
		g.WrapperVersion,
		g.TokenLength,
	}
}

// NewGXDLMSCoAPSetup creates a new CoAP setup object instance.
func NewGXDLMSCoAPSetup(ln string, sn int16) (*GXDLMSCoAPSetup, error) {
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSCoAPSetup{
		GXDLMSObject: GXDLMSObject{
			objectType:  enums.ObjectTypeCoAPSetup,
			logicalName: ln,
			ShortName:   sn,
		},
	}, nil
}

// GetMaxSupportedVersion returns the highest implemented CoAP setup version.
func (g *GXDLMSCoAPSetup) GetMaxSupportedVersion() int { return 0 }

// SetValue validates scalar widths and reference values before assignment.
func (g *GXDLMSCoAPSetup) SetValue(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	if e.Index == 1 {
		return cosemSetLogicalName(&g.GXDLMSObject, e)
	}
	next := *g
	switch e.Index {
	case 3, 4, 5, 6, 7, 8, 9:
		n, err := cosemUint(e.Value, 16)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		switch e.Index {
		case 3:
			next.AckTimeout = uint16(n)
		case 4:
			next.AckRandomFactor = uint16(n)
		case 5:
			next.MaxRetransmit = uint16(n)
		case 6:
			next.NStart = uint16(n)
		case 7:
			next.DelayAckTimeout = uint16(n)
		case 8:
			next.ExponentialBackOff = uint16(n)
		case 9:
			next.ProbingRate = uint16(n)
		}
	case 11, 13:
		n, err := cosemUint(e.Value, 8)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		if e.Index == 11 {
			next.TransportMode = enums.TransportMode(n)
		} else {
			next.TokenLength = uint8(n)
		}
	case 10:
		if e.Value != nil {
			if _, ok := e.Value.([]byte); !ok {
				e.Error = enums.ErrorCodeUnmatchedType
				return errLPWANInvalidValue
			}
		}
		if err := next.setValue(s, e); err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
	case 2, 12:
		if err := next.setValue(s, e); err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return dlmserrors.ErrInvalidAttributeIndex
	}
	*g = next
	return nil
}
