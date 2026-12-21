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
	"fmt"
	"time"

	"github.com/Gurux/gxdlms-go/dlmserrors"
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
)

// GXDLMSPushSetup models the COSEM scheduling or network interface.
type GXDLMSPushSetup struct {
	// Pending is transient delivery state owned by the push sender.
	Pending *PendingPush `json:"-" xml:"-"`

	GXDLMSObject
	// Service stores the service protocol value.
	Service enums.ServiceType

	// Destination stores the destination protocol value.
	Destination string

	// Message stores the message protocol value.
	Message enums.MessageType

	// PushObjectList defines the list of attributes or objects to be pushed.
	// Upon a call of the push (data) method the selected attributes are sent to the destination
	// defined in send_destination_and_method.
	PushObjectList []types.GXKeyValuePair[IGXDLMSBase, GXDLMSCaptureObject]

	// CommunicationWindow contains the start and end date/time
	// stamp when the communication window(s) for the push become active
	// (for the start instant), or inac-tive (for the end instant).
	CommunicationWindow []types.GXKeyValuePair[types.GXDateTime, types.GXDateTime]

	// RandomisationStartInterval to avoid simultaneous network connections of a lot of devices at ex-actly
	// the same point in time, a randomisation interval in seconds can be defined.
	// This means that the push operation is not started imme-diately at the
	// beginning of the first communication window but started randomly delayed.
	RandomisationStartInterval uint16

	// NumberOfRetries the maximum number of retrials in case of unsuccessful push at-tempts. After a successful push no further push attempts are made until the push setup is triggered again.
	// A value of 0 means no repetitions, i.e. only the initial connection at-tempt is made.
	NumberOfRetries uint8

	// RepetitionDelay repetition delay.
	// Version 2 is using RepetitionDelay2.
	RepetitionDelay uint16

	// RepetitionDelay2 repetition delay for Version2.
	// Version 0 and 1 use RepetitionDelay.
	RepetitionDelay2 GXRepetitionDelay

	// PortReference the logical name of a communication port setup object.
	PortReference IGXDLMSBase

	// PushClientSAP push client SAP.
	PushClientSAP int8

	// PushProtectionParameters push protection parameters.
	PushProtectionParameters []GXPushProtectionParameters

	// PushOperationMethod push operation method.
	PushOperationMethod enums.PushOperationMethod

	// ConfirmationParameters push confirmation parameter.
	ConfirmationParameters GXPushConfirmationParameter

	// LastConfirmationDateTime last confirmation date time.
	LastConfirmationDateTime types.GXDateTime
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSPushSetup) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// Invoke returns the invokes method.
//
// Parameters:
//
//	settings: DLMS settings.
//	e: Invoke parameters.
func (g *GXDLMSPushSetup) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	if e.Index == 1 {
		// Only TCP/IP push is allowed at the moment.
		if g.Service != enums.ServiceTypeTCP || g.Message != enums.MessageTypeCosemApdu || len(g.PushObjectList) == 0 {
			e.Error = enums.ErrorCodeHardwareFault
			return nil, nil
		}
		return nil, nil
	}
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
func (g *GXDLMSPushSetup) GetAttributeIndexToRead(all bool) []int {
	var attributes []int
	// LN is static and read only once.
	if all || g.LogicalName() == "" {
		attributes = append(attributes, 1)
	}
	// PushObjectList
	if all || g.CanRead(2) {
		attributes = append(attributes, 2)
	}
	// SendDestinationAndMethod
	if all || g.CanRead(3) {
		attributes = append(attributes, 3)
	}
	// CommunicationWindow
	if all || g.CanRead(4) {
		attributes = append(attributes, 4)
	}
	// RandomisationStartInterval
	if all || g.CanRead(5) {
		attributes = append(attributes, 5)
	}
	// NumberOfRetries
	if all || g.CanRead(6) {
		attributes = append(attributes, 6)
	}
	// RepetitionDelay
	if all || g.CanRead(7) {
		attributes = append(attributes, 7)
	}
	if g.Version > 0 {
		// PortReference
		if all || g.CanRead(8) {
			attributes = append(attributes, 8)
		}
		// PushClientSAP
		if all || g.CanRead(9) {
			attributes = append(attributes, 9)
		}
		// PushProtectionParameters
		if all || g.CanRead(10) {
			attributes = append(attributes, 10)
		}
		if g.Version > 1 {
			// PushOperationMethod
			if all || g.CanRead(11) {
				attributes = append(attributes, 11)
			}
			// ConfirmationParameters
			if all || g.CanRead(12) {
				attributes = append(attributes, 12)
			}
			// LastConfirmationDateTime
			if all || g.CanRead(13) {
				attributes = append(attributes, 13)
			}
		}
	}
	return attributes
}

// GetNames returns the names of attribute indexes.
func (g *GXDLMSPushSetup) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "AuditPushSetupAttributeLogicalName", "AuditPushSetupAttributeObjectList", "AuditPushSetupAttributeSendDestinationAndMethod", "AuditPushSetupAttributeCommunicationWindow", "AuditPushSetupAttributeRandomisationStartInterval", "AuditPushSetupAttributeNumberOfRetries", "AuditPushSetupAttributeRepetitionDelay", "AuditPushSetupAttributePortreference", "AuditPushSetupAttributePushclientSAP", "AuditPushSetupAttributePushprotectionparameters", "AuditPushSetupAttributePushoperationmethod", "AuditPushSetupAttributeConfirmationparameters", "AuditPushSetupAttributeLastconfirmationdatetime")
}

// GetMethodNames returns the names of method indexes.
func (g *GXDLMSPushSetup) GetMethodNames() []string {
	if g.Version < 2 {
		return cosemNames(&g.GXDLMSObject, "AuditPushSetupMethodPush")
	}
	return cosemNames(&g.GXDLMSObject, "AuditPushSetupMethodPush", "AuditPushSetupMethodReset")
}

// GetAttributeCount returns the amount of attributes.
//
// Returns:
//
//	Count of attributes.
func (g *GXDLMSPushSetup) GetAttributeCount() int {
	if g.Version == 0 {
		return 7
	}
	if g.Version == 1 {
		return 10
	}
	return 13
}

// GetMethodCount returns the amount of methods.
func (g *GXDLMSPushSetup) GetMethodCount() int {
	if g.Version < 2 {
		return 1
	}
	return 2
}

// getPushObjectList serializes PushObjectList to DLMS array data.
func (g *GXDLMSPushSetup) getPushObjectList(settings *settings.GXDLMSSettings) (any, error) {
	buff := types.NewGXByteBuffer()
	if err := buff.SetUint8(uint8(enums.DataTypeArray)); err != nil {
		return nil, err
	}
	if err := types.SetObjectCount(len(g.PushObjectList), buff); err != nil {
		return nil, err
	}
	for _, it := range g.PushObjectList {
		if err := buff.SetUint8(uint8(enums.DataTypeStructure)); err != nil {
			return nil, err
		}
		if g.Version < 1 {
			if err := buff.SetUint8(4); err != nil {
				return nil, err
			}
		} else {
			cnt := uint8(5)
			if g.Version > 1 {
				cnt = 6
			}
			if err := buff.SetUint8(cnt); err != nil {
				return nil, err
			}
		}
		if err := internal.SetData(settings, buff, enums.DataTypeUint16, uint16(it.Key.Base().ObjectType())); err != nil {
			return nil, err
		}
		ln, err := helpers.LogicalNameToBytes(it.Key.Base().LogicalName())
		if err != nil {
			return nil, err
		}
		if err = internal.SetData(settings, buff, enums.DataTypeOctetString, ln); err != nil {
			return nil, err
		}
		if err = internal.SetData(settings, buff, enums.DataTypeInt8, int8(it.Value.AttributeIndex)); err != nil {
			return nil, err
		}
		if err = internal.SetData(settings, buff, enums.DataTypeUint16, it.Value.DataIndex); err != nil {
			return nil, err
		}
		if g.Version > 0 {
			if err = buff.SetUint8(uint8(enums.DataTypeStructure)); err != nil {
				return nil, err
			}
			if err = buff.SetUint8(2); err != nil {
				return nil, err
			}
			if err = internal.SetData(settings, buff, enums.DataTypeEnum, uint8(it.Value.Restriction.Type)); err != nil {
				return nil, err
			}
			switch it.Value.Restriction.Type {
			case enums.RestrictionTypeNone:
				if err = internal.SetData(settings, buff, enums.DataTypeNone, nil); err != nil {
					return nil, err
				}
			case enums.RestrictionTypeDate:
				if err = buff.SetUint8(uint8(enums.DataTypeStructure)); err != nil {
					return nil, err
				}
				if err = buff.SetUint8(2); err != nil {
					return nil, err
				}
				if err = internal.SetData(settings, buff, enums.DataTypeOctetString, it.Value.Restriction.From); err != nil {
					return nil, err
				}
				if err = internal.SetData(settings, buff, enums.DataTypeOctetString, it.Value.Restriction.To); err != nil {
					return nil, err
				}
			case enums.RestrictionTypeEntry:
				if err = buff.SetUint8(uint8(enums.DataTypeStructure)); err != nil {
					return nil, err
				}
				if err = buff.SetUint8(2); err != nil {
					return nil, err
				}
				boundType := enums.DataType(enums.DataTypeUint16)
				if g.Version >= 3 {
					boundType = enums.DataTypeUint32
				}
				if err = internal.SetData(settings, buff, boundType, it.Value.Restriction.From); err != nil {
					return nil, err
				}
				if err = internal.SetData(settings, buff, boundType, it.Value.Restriction.To); err != nil {
					return nil, err
				}
			default:
				return nil, fmt.Errorf("invalid restriction type: %v", it.Value.Restriction.Type)
			}
			if g.Version > 1 {
				if err = buff.SetUint8(uint8(enums.DataTypeArray)); err != nil {
					return nil, err
				}
				if err = types.SetObjectCount(len(it.Value.Columns), buff); err != nil {
					return nil, err
				}
				for _, it2 := range it.Value.Columns {
					if err = buff.SetUint8(uint8(enums.DataTypeStructure)); err != nil {
						return nil, err
					}
					if err = buff.SetUint8(4); err != nil {
						return nil, err
					}
					if err = internal.SetData(settings, buff, enums.DataTypeUint16, uint16(it2.Key.Base().ObjectType())); err != nil {
						return nil, err
					}
					ln2, err := helpers.LogicalNameToBytes(it2.Key.Base().LogicalName())
					if err != nil {
						return nil, err
					}
					if err = internal.SetData(settings, buff, enums.DataTypeOctetString, ln2); err != nil {
						return nil, err
					}
					if err = internal.SetData(settings, buff, enums.DataTypeInt8, it2.Value.AttributeIndex); err != nil {
						return nil, err
					}
					if err = internal.SetData(settings, buff, enums.DataTypeUint16, it2.Value.DataIndex); err != nil {
						return nil, err
					}
				}
			}
		}
	}
	return buff.Array(), nil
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
func (g *GXDLMSPushSetup) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		return g.getPushObjectList(settings)
	case 3:
		buff := types.NewGXByteBuffer()
		if err := buff.SetUint8(uint8(enums.DataTypeStructure)); err != nil {
			return nil, err
		}
		if err := buff.SetUint8(3); err != nil {
			return nil, err
		}
		if err := internal.SetData(settings, buff, enums.DataTypeEnum, uint8(g.Service)); err != nil {
			return nil, err
		}
		if g.Destination != "" {
			if g.Service == enums.ServiceTypeHDLC {
				if ln, err := helpers.LogicalNameToBytes(g.Destination); err == nil && len(ln) == 6 && ln[5] == 0xFF {
					if err = internal.SetData(settings, buff, enums.DataTypeOctetString, ln); err != nil {
						return nil, err
					}
				} else if err = internal.SetData(settings, buff, enums.DataTypeOctetString, []byte(g.Destination)); err != nil {
					return nil, err
				}
			} else if err := internal.SetData(settings, buff, enums.DataTypeOctetString, []byte(g.Destination)); err != nil {
				return nil, err
			}
		} else if err := internal.SetData(settings, buff, enums.DataTypeOctetString, []byte{}); err != nil {
			return nil, err
		}
		if err := internal.SetData(settings, buff, enums.DataTypeEnum, uint8(g.Message)); err != nil {
			return nil, err
		}
		return buff.Array(), nil
	case 4:
		buff := types.NewGXByteBuffer()
		if err := buff.SetUint8(uint8(enums.DataTypeArray)); err != nil {
			return nil, err
		}
		if err := types.SetObjectCount(len(g.CommunicationWindow), buff); err != nil {
			return nil, err
		}
		for _, it := range g.CommunicationWindow {
			if err := buff.SetUint8(uint8(enums.DataTypeStructure)); err != nil {
				return nil, err
			}
			if err := buff.SetUint8(2); err != nil {
				return nil, err
			}
			if err := internal.SetData(settings, buff, enums.DataTypeOctetString, it.Key); err != nil {
				return nil, err
			}
			if err := internal.SetData(settings, buff, enums.DataTypeOctetString, it.Value); err != nil {
				return nil, err
			}
		}
		return buff.Array(), nil
	case 5:
		return g.RandomisationStartInterval, nil
	case 6:
		return g.NumberOfRetries, nil
	case 7:
		if g.Version < 2 {
			return g.RepetitionDelay, nil
		}
		buff := types.NewGXByteBuffer()
		if err := buff.SetUint8(uint8(enums.DataTypeStructure)); err != nil {
			return nil, err
		}
		if err := types.SetObjectCount(3, buff); err != nil {
			return nil, err
		}
		if err := internal.SetData(settings, buff, enums.DataTypeUint16, g.RepetitionDelay2.Min); err != nil {
			return nil, err
		}
		if err := internal.SetData(settings, buff, enums.DataTypeUint16, g.RepetitionDelay2.Exponent); err != nil {
			return nil, err
		}
		if err := internal.SetData(settings, buff, enums.DataTypeUint16, g.RepetitionDelay2.Max); err != nil {
			return nil, err
		}
		return buff.Array(), nil
	case 8:
		if g.PortReference == nil || g.PortReference.Base().LogicalName() == "" {
			return nil, nil
		}
		return helpers.LogicalNameToBytes(g.PortReference.Base().LogicalName())
	case 9:
		return g.PushClientSAP, nil
	case 10:
		buff := types.NewGXByteBuffer()
		if err := buff.SetUint8(uint8(enums.DataTypeArray)); err != nil {
			return nil, err
		}
		if err := types.SetObjectCount(len(g.PushProtectionParameters), buff); err != nil {
			return nil, err
		}
		for _, it := range g.PushProtectionParameters {
			if err := buff.SetUint8(uint8(enums.DataTypeStructure)); err != nil {
				return nil, err
			}
			if err := buff.SetUint8(2); err != nil {
				return nil, err
			}
			if err := internal.SetData(settings, buff, enums.DataTypeEnum, uint8(it.ProtectionType)); err != nil {
				return nil, err
			}
			if err := buff.SetUint8(uint8(enums.DataTypeStructure)); err != nil {
				return nil, err
			}
			if err := buff.SetUint8(5); err != nil {
				return nil, err
			}
			if err := internal.SetData(settings, buff, enums.DataTypeOctetString, it.TransactionId); err != nil {
				return nil, err
			}
			if err := internal.SetData(settings, buff, enums.DataTypeOctetString, it.OriginatorSystemTitle); err != nil {
				return nil, err
			}
			if err := internal.SetData(settings, buff, enums.DataTypeOctetString, it.RecipientSystemTitle); err != nil {
				return nil, err
			}
			if err := internal.SetData(settings, buff, enums.DataTypeOctetString, it.OtherInformation); err != nil {
				return nil, err
			}
			if err := buff.SetUint8(uint8(enums.DataTypeStructure)); err != nil {
				return nil, err
			}
			if err := buff.SetUint8(2); err != nil {
				return nil, err
			}
			if err := internal.SetData(settings, buff, enums.DataTypeEnum, uint8(it.KeyInfo.DataProtectionKeyType)); err != nil {
				return nil, err
			}
			if err := buff.SetUint8(uint8(enums.DataTypeStructure)); err != nil {
				return nil, err
			}
			switch it.KeyInfo.DataProtectionKeyType {
			case enums.DataProtectionKeyTypeIdentified:
				if err := buff.SetUint8(1); err != nil {
					return nil, err
				}
				if err := internal.SetData(settings, buff, enums.DataTypeEnum, it.KeyInfo.IdentifiedKey.KeyType); err != nil {
					return nil, err
				}
			case enums.DataProtectionKeyTypeWrapped:
				if err := buff.SetUint8(2); err != nil {
					return nil, err
				}
				if err := internal.SetData(settings, buff, enums.DataTypeEnum, it.KeyInfo.WrappedKey.KeyType); err != nil {
					return nil, err
				}
				if err := internal.SetData(settings, buff, enums.DataTypeOctetString, it.KeyInfo.WrappedKey.Key); err != nil {
					return nil, err
				}
			case enums.DataProtectionKeyTypeAgreed:
				if err := buff.SetUint8(2); err != nil {
					return nil, err
				}
				if err := internal.SetData(settings, buff, enums.DataTypeOctetString, it.KeyInfo.AgreedKey.Parameters); err != nil {
					return nil, err
				}
				if err := internal.SetData(settings, buff, enums.DataTypeOctetString, it.KeyInfo.AgreedKey.Data); err != nil {
					return nil, err
				}
			default:
				if err := buff.SetUint8(0); err != nil {
					return nil, err
				}
			}
		}
		return buff.Array(), nil
	case 11:
		return uint8(g.PushOperationMethod), nil
	case 12:
		buff := types.NewGXByteBuffer()
		if err := buff.SetUint8(uint8(enums.DataTypeStructure)); err != nil {
			return nil, err
		}
		if err := types.SetObjectCount(2, buff); err != nil {
			return nil, err
		}
		if err := internal.SetData(settings, buff, enums.DataTypeDateTime, g.ConfirmationParameters.StartDate); err != nil {
			return nil, err
		}
		if err := internal.SetData(settings, buff, enums.DataTypeUint32, g.ConfirmationParameters.Interval); err != nil {
			return nil, err
		}
		return buff.Array(), nil
	case 13:
		return g.LastConfirmationDateTime, nil
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, nil
	}
}

// setPushObject deserializes attribute 2 and updates PushObjectList.
func (g *GXDLMSPushSetup) setPushObject(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	rows, err := cosemArray(e.Value)
	if err != nil {
		return err
	}
	items := make([]types.GXKeyValuePair[IGXDLMSBase, GXDLMSCaptureObject], 0, len(rows))
	for _, row := range rows {
		a, err := cosemArray(row)
		if err != nil {
			return err
		}
		count := 4
		if g.Version > 0 {
			count = 5
		}
		if g.Version > 1 {
			count = 6
		}
		if len(a) != count {
			return errLPWANInvalidValue
		}
		pair, err := pushCaptureReference(settings, a[:4])
		if err != nil {
			return err
		}
		if count > 4 {
			r, err := cosemStructure(a[4], 2)
			if err != nil {
				return err
			}
			kind, err := cosemUint(r[0], 8)
			if err != nil {
				return err
			}
			pair.Value.Restriction.Type = enums.RestrictionType(kind)
			switch pair.Value.Restriction.Type {
			case enums.RestrictionTypeNone:
				if r[1] != nil {
					return errLPWANInvalidValue
				}
			case enums.RestrictionTypeDate:
				rangeFields, err := cosemStructure(r[1], 2)
				if err != nil {
					return err
				}
				from, err := calendarDateTime(settings, rangeFields[0])
				if err != nil {
					return err
				}
				to, err := calendarDateTime(settings, rangeFields[1])
				if err != nil {
					return err
				}
				pair.Value.Restriction.From = from
				pair.Value.Restriction.To = to
			case enums.RestrictionTypeEntry:
				rangeFields, err := cosemStructure(r[1], 2)
				if err != nil {
					return err
				}
				bits := 16
				if g.Version >= 3 {
					bits = 32
				}
				from, err := cosemUint(rangeFields[0], bits)
				if err != nil {
					return err
				}
				to, err := cosemUint(rangeFields[1], bits)
				if err != nil {
					return err
				}
				if g.Version >= 3 {
					pair.Value.Restriction.From = uint32(from)
					pair.Value.Restriction.To = uint32(to)
				} else {
					pair.Value.Restriction.From = uint16(from)
					pair.Value.Restriction.To = uint16(to)
				}
			default:
				return errLPWANInvalidValue
			}
		}
		if count > 5 {
			columns, err := cosemArray(a[5])
			if err != nil {
				return err
			}
			for _, column := range columns {
				f, err := cosemStructure(column, 4)
				if err != nil {
					return err
				}
				entry, err := pushCaptureReference(settings, f)
				if err != nil {
					return err
				}
				pair.Value.Columns = append(pair.Value.Columns, entry)
			}
		}
		items = append(items, pair)
	}
	g.PushObjectList = items
	return nil
}

// getPushProtectionParameters deserializes push protection settings from attribute data.
func (g *GXDLMSPushSetup) getPushProtectionParameters(e *internal.ValueEventArgs) error {
	parameters, err := decodeProtection(e.Value)
	if err != nil {
		return err
	}
	items := make([]GXPushProtectionParameters, len(parameters))
	for i, p := range parameters {
		items[i] = GXPushProtectionParameters{ProtectionType: p.ProtectionType, TransactionId: p.TransactionID, OriginatorSystemTitle: p.OriginatorSystemTitle, RecipientSystemTitle: p.RecipientSystemTitle, OtherInformation: p.OtherInformation, KeyInfo: p.KeyInfo}
	}
	g.PushProtectionParameters = items
	return nil
}

// SetValue returns the set value of given attribute.
// When raw parameter us not used example register multiplies value by scalar.
//
// Parameters:
//
//	settings: DLMS settings.
//	e: Set parameters.
func (g *GXDLMSPushSetup) setValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (retErr error) {
	defer func() {
		if retErr != nil && e.Error == 0 {
			e.Error = enums.ErrorCodeUnmatchedType
		}
	}()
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
		return g.setPushObject(settings, e)
	case 3:
		tmp, ok := e.Value.(types.GXStructure)
		if !ok || len(tmp) < 3 {
			return fmt.Errorf("invalid destination and method structure: %T", e.Value)
		}
		service := tmp[0].(types.GXEnum).Value
		g.Service = enums.ServiceType(service)
		if destinationBytes, ok := tmp[1].([]byte); ok {
			if g.Service == enums.ServiceTypeHDLC && len(destinationBytes) == 6 && destinationBytes[5] == 0xFF {
				g.Destination, err = helpers.ToLogicalName(destinationBytes)
				if err != nil {
					return err
				}
			} else {
				str, err := internal.ChangeTypeFromByteArray(settings, destinationBytes, enums.DataTypeString)
				if err != nil {
					g.Destination = types.ToHex(destinationBytes, true)
				} else if v, ok := str.(string); ok {
					g.Destination = v
				} else {
					g.Destination = types.ToHex(destinationBytes, true)
				}
			}
		} else if destinationText, ok := tmp[1].(string); ok {
			g.Destination = destinationText
		} else {
			return fmt.Errorf("invalid destination type: %T", tmp[1])
		}
		g.Message = enums.MessageType(tmp[2].(types.GXEnum).Value)
	case 4:
		g.CommunicationWindow = make([]types.GXKeyValuePair[types.GXDateTime, types.GXDateTime], 0)
		if e.Value == nil {
			return nil
		}
		items, ok := e.Value.(types.GXArray)
		if !ok {
			return fmt.Errorf("invalid communication window type: %T", e.Value)
		}
		for _, item := range items {
			it, ok := item.(types.GXStructure)
			if !ok || len(it) < 2 {
				return fmt.Errorf("invalid communication window item type: %T", item)
			}
			var start types.GXDateTime
			var end types.GXDateTime
			switch v := it[0].(type) {
			case []byte:
				tmp, err := internal.ChangeTypeFromByteArray(settings, v, enums.DataTypeDateTime)
				if err != nil {
					return err
				}
				start = tmp.(types.GXDateTime)
			case types.GXDateTime:
				start = v
			default:
				return fmt.Errorf("invalid communication window start type: %T", it[0])
			}
			switch v := it[1].(type) {
			case []byte:
				tmp, err := internal.ChangeTypeFromByteArray(settings, v, enums.DataTypeDateTime)
				if err != nil {
					return err
				}
				end = tmp.(types.GXDateTime)
			case types.GXDateTime:
				end = v
			default:
				return fmt.Errorf("invalid communication window end type: %T", it[1])
			}
			g.CommunicationWindow = append(g.CommunicationWindow, types.GXKeyValuePair[types.GXDateTime, types.GXDateTime]{Key: start, Value: end})
		}
	case 5:
		g.RandomisationStartInterval, err = toUint16(e.Value)
	case 6:
		g.NumberOfRetries, err = toUint8(e.Value)
	case 7:
		if g.Version < 2 {
			g.RepetitionDelay, err = toUint16(e.Value)
		} else {
			s, ok := e.Value.(types.GXStructure)
			if !ok || len(s) < 3 {
				return fmt.Errorf("invalid repetition delay structure: %T", e.Value)
			}
			min, err := toUint16(s[0])
			if err != nil {
				return err
			}
			exponent, err := toUint16(s[1])
			if err != nil {
				return err
			}
			max, err := toUint16(s[2])
			if err != nil {
				return err
			}
			g.RepetitionDelay2.Min = min
			g.RepetitionDelay2.Exponent = exponent
			g.RepetitionDelay2.Max = max
		}
	default:
		if g.Version > 0 && e.Index == 8 {
			g.PortReference = nil
			if bv, ok := e.Value.([]byte); ok {
				ln, err := helpers.ToLogicalName(bv)
				if err != nil {
					return err
				}
				g.PortReference = getObjectCollection(settings.Objects).FindByLN(enums.ObjectTypeNone, ln)
			}
			return nil
		}
		if g.Version > 0 && e.Index == 9 {
			value, err := toInt8(e.Value)
			if err != nil {
				return err
			}
			g.PushClientSAP = value
			return nil
		}
		if g.Version > 0 && e.Index == 10 {
			return g.getPushProtectionParameters(e)
		}
		if g.Version > 1 && e.Index == 11 {
			g.PushOperationMethod = enums.PushOperationMethod(e.Value.(types.GXEnum).Value)
			return nil
		}
		if g.Version > 1 && e.Index == 12 {
			s, ok := e.Value.(types.GXStructure)
			if !ok || len(s) < 2 {
				e.Error = enums.ErrorCodeReadWriteDenied
				return nil
			}
			g.ConfirmationParameters.StartDate = s[0].(types.GXDateTime)
			interval, err := toUint32(s[1])
			if err != nil {
				return err
			}
			g.ConfirmationParameters.Interval = interval
			return nil
		}
		if g.Version > 1 && e.Index == 13 {
			if dt, ok := e.Value.(types.GXDateTime); ok {
				g.LastConfirmationDateTime = dt
			} else {
				e.Error = enums.ErrorCodeReadWriteDenied
			}
			return nil
		}
		e.Error = enums.ErrorCodeReadWriteDenied
	}
	return err
}

// Load returns the load object content from XML.
//
// Parameters:
//
//	reader: XML reader.
func (g *GXDLMSPushSetup) Load(reader *GXXmlReader) error {
	var err error
	g.PushObjectList = g.PushObjectList[:0]
	// Unknown method data type List.Clear
	if ret, err := reader.IsStartElementNamed("ObjectList", true); ret && err == nil {
		for {
			ret, err = reader.IsStartElementNamed("Item", true)
			if err != nil {
				return err
			}
			if !ret {
				break
			}
			ret, err := reader.ReadElementContentAsInt("ObjectType", 0)
			if err != nil {
				return err
			}
			ot := enums.ObjectType(ret)
			ln, err := reader.ReadElementContentAsString("LN", "")
			if err != nil {
				return err
			}
			ai, err := reader.ReadElementContentAsInt("AI", 0)
			if err != nil {
				return err
			}
			di, err := reader.ReadElementContentAsUInt16("DI", 0)
			if err != nil {
				return err
			}
			if err := reader.ReadEndElement("Item"); err != nil {
				return err
			}
			co := *NewGXDLMSCaptureObject(ai, di)
			obj := reader.Objects.FindByLN(ot, ln)
			if obj == nil {
				obj, err = CreateObject(ot, ln, 0)
				if err != nil {
					return err
				}
			}
			g.PushObjectList = append(g.PushObjectList, *types.NewGXKeyValuePair(obj, co))
		}
		if err := reader.ReadEndElement("ObjectList"); err != nil {
			return err
		}
	}
	ret, err := reader.ReadElementContentAsInt("Service", 0)
	if err != nil {
		return err
	}
	g.Service = enums.ServiceType(ret)
	g.Destination, err = reader.ReadElementContentAsString("Destination", "")
	if err != nil {
		return err
	}
	ret, err = reader.ReadElementContentAsInt("Message", 0)
	if err != nil {
		return err
	}
	g.Message = enums.MessageType(ret)
	g.CommunicationWindow = g.CommunicationWindow[:0]
	if ret, err := reader.IsStartElementNamed("CommunicationWindow", true); ret && err == nil {
		for {
			ret, err = reader.IsStartElementNamed("Item", true)
			if err != nil {
				return err
			}
			if !ret {
				break
			}
			start, err := reader.ReadElementContentAsGXDateTime("Start")
			if err != nil {
				return err
			}
			end, err := reader.ReadElementContentAsGXDateTime("End")
			if err != nil {
				return err
			}
			g.CommunicationWindow = append(g.CommunicationWindow, *types.NewGXKeyValuePair(start, end))
		}
		if err := reader.ReadEndElement("CommunicationWindow"); err != nil {
			return err
		}
	}
	g.RandomisationStartInterval, err = reader.ReadElementContentAsUInt16("RandomisationStartInterval", 0)
	if err != nil {
		return err
	}
	g.NumberOfRetries, err = reader.ReadElementContentAsUInt8("NumberOfRetries", 0)
	if err != nil {
		return err
	}
	if g.Version < 2 {
		g.RepetitionDelay, err = reader.ReadElementContentAsUInt16("RepetitionDelay", 0)
		if err != nil {
			return err
		}
	} else {
		if ret, err := reader.IsStartElementNamed("RepetitionDelay", true); ret && err == nil {
			g.RepetitionDelay2.Min, err = reader.ReadElementContentAsUInt16("Min", 0)
			if err != nil {
				return err
			}
			g.RepetitionDelay2.Exponent, err = reader.ReadElementContentAsUInt16("Exponent", 0)
			if err != nil {
				return err
			}
			g.RepetitionDelay2.Max, err = reader.ReadElementContentAsUInt16("Max", 0)
			if err != nil {
				return err
			}
		}
		if err := reader.ReadEndElement("RepetitionDelay"); err != nil {
			return err
		}
	}
	if g.Version > 0 {
		g.PortReference = nil
		ln, err := reader.ReadElementContentAsString("PortReference", "")
		if err != nil {
			return err
		}
		g.PortReference = reader.Objects.FindByLN(enums.ObjectTypeNone, ln)
		if ln != "" && g.PortReference == nil {
			g.PortReference, err = CreateObject(enums.ObjectTypeIecHdlcSetup, ln, 0)
			if err != nil {
				return err
			}
		}
		g.PushClientSAP, err = reader.ReadElementContentAsInt8("PushClientSAP", 0)
		if err != nil {
			return err
		}
		if ret, err := reader.IsStartElementNamed("PushProtectionParameters", true); ret && err == nil {
			var list []GXPushProtectionParameters
			for {
				ret, err = reader.IsStartElementNamed("Item", true)
				if err != nil {
					return err
				}
				if !ret {
					break
				}
				it := GXPushProtectionParameters{}
				ret, err := reader.ReadElementContentAsInt("ProtectionType", 0)
				if err != nil {
					return err
				}
				it.ProtectionType = enums.ProtectionType(ret)
				ret2, err := reader.ReadElementContentAsString("TransactionId", "")
				if err != nil {
					return err
				}
				it.TransactionId = types.HexToBytes(ret2)
				ret2, err = reader.ReadElementContentAsString("OriginatorSystemTitle", "")
				if err != nil {
					return err
				}
				it.OriginatorSystemTitle = types.HexToBytes(ret2)
				ret2, err = reader.ReadElementContentAsString("RecipientSystemTitle", "")
				if err != nil {
					return err
				}
				it.RecipientSystemTitle = types.HexToBytes(ret2)
				ret2, err = reader.ReadElementContentAsString("OtherInformation", "")
				if err != nil {
					return err
				}
				it.OtherInformation = types.HexToBytes(ret2)
				ret, err = reader.ReadElementContentAsInt("DataProtectionKeyType", 0)
				if err != nil {
					return err
				}
				it.KeyInfo.DataProtectionKeyType = enums.DataProtectionKeyType(ret)
				ret, err = reader.ReadElementContentAsInt("IdentifiedKey", 0)
				if err != nil {
					return err
				}
				it.KeyInfo.IdentifiedKey.KeyType = enums.DataProtectionIdentifiedKeyType(ret)
				ret, err = reader.ReadElementContentAsInt("WrappedKeyType", 0)
				if err != nil {
					return err
				}
				it.KeyInfo.WrappedKey.KeyType = enums.DataProtectionWrappedKeyType(ret)
				ret2, err = reader.ReadElementContentAsString("WrappedKey", "")
				if err != nil {
					return err
				}
				it.KeyInfo.WrappedKey.Key = types.HexToBytes(ret2)
				ret2, err = reader.ReadElementContentAsString("WrappedKeyParameters", "")
				if err != nil {
					return err
				}
				it.KeyInfo.AgreedKey.Parameters = types.HexToBytes(ret2)
				ret2, err = reader.ReadElementContentAsString("AgreedKeyData", "")
				if err != nil {
					return err
				}
				it.KeyInfo.AgreedKey.Data = types.HexToBytes(ret2)
				list = append(list, it)
			}
			if err := reader.ReadEndElement("PushProtectionParameters"); err != nil {
				return err
			}
			g.PushProtectionParameters = list
		}
		if g.Version > 1 {
			ret, err = reader.ReadElementContentAsInt("PushOperationMethod", 0)
			if err != nil {
				return err
			}
			g.PushOperationMethod = enums.PushOperationMethod(ret)
			g.ConfirmationParameters.StartDate, err = reader.ReadElementContentAsDateTime("ConfirmationParametersStartDate", nil)
			if err != nil {
				return err
			}
			g.ConfirmationParameters.Interval, err = reader.ReadElementContentAsUInt32("ConfirmationParametersInterval", 0)
			if err != nil {
				return err
			}
			g.LastConfirmationDateTime, err = reader.ReadElementContentAsDateTime("LastConfirmationDateTime", nil)
			if err != nil {
				return err
			}
		}
	}
	return err
}

// Save returns the save object content to XML.
//
// Parameters:
//
//	writer: XML writer.
func (g *GXDLMSPushSetup) Save(writer *GXXmlWriter) error {
	var err error
	if g.PushObjectList != nil {
		if err := writer.WriteStartElement("ObjectList"); err != nil {
			return err
		}
		for _, it := range g.PushObjectList {
			if err := writer.WriteStartElement("Item"); err != nil {
				return err
			}
			if err := writer.WriteElementString("ObjectType", int(it.Key.Base().ObjectType())); err != nil {
				return err
			}
			if err := writer.WriteElementString("LN", it.Key.Base().LogicalName()); err != nil {
				return err
			}
			if err := writer.WriteElementString("AI", it.Value.AttributeIndex); err != nil {
				return err
			}
			if err := writer.WriteElementString("DI", it.Value.DataIndex); err != nil {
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
	err = writer.WriteElementString("Service", int(g.Service))
	if err != nil {
		return err
	}
	err = writer.WriteElementString("Destination", g.Destination)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("Message", int(g.Message))
	if err != nil {
		return err
	}
	if g.CommunicationWindow != nil {
		if err := writer.WriteStartElement("CommunicationWindow"); err != nil {
			return err
		}
		for k, v := range g.CommunicationWindow {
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
	err = writer.WriteElementString("RandomisationStartInterval", g.RandomisationStartInterval)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("NumberOfRetries", g.NumberOfRetries)
	if err != nil {
		return err
	}
	if g.Version < 2 {
		err = writer.WriteElementString("RepetitionDelay", g.RepetitionDelay)
		if err != nil {
			return err
		}
	} else {
		if err := writer.WriteStartElement("RepetitionDelay"); err != nil {
			return err
		}
		err = writer.WriteElementString("Min", g.RepetitionDelay2.Min)
		if err != nil {
			return err
		}
		err = writer.WriteElementString("Exponent", g.RepetitionDelay2.Exponent)
		if err != nil {
			return err
		}
		err = writer.WriteElementString("Max", g.RepetitionDelay2.Max)
		if err != nil {
			return err
		}
		if err := writer.WriteEndElement(); err != nil {
			return err
		}
	}
	if g.Version > 0 {
		if g.PortReference != nil {
			err = writer.WriteElementString("PortReference", g.PortReference.Base().LogicalName())
			if err != nil {
				return err
			}
		}
		err = writer.WriteElementString("PushClientSAP", g.PushClientSAP)
		if err != nil {
			return err
		}
		if g.PushProtectionParameters != nil {
			if err := writer.WriteStartElement("PushProtectionParameters"); err != nil {
				return err
			}
			for _, it := range g.PushProtectionParameters {
				if err := writer.WriteStartElement("Item"); err != nil {
					return err
				}
				err = writer.WriteElementString("ProtectionType", uint8(it.ProtectionType))
				if err != nil {
					return err
				}
				err = writer.WriteElementString("TransactionId", types.ToHex(it.TransactionId, false))
				if err != nil {
					return err
				}
				err = writer.WriteElementString("OriginatorSystemTitle", types.ToHex(it.OriginatorSystemTitle, false))
				if err != nil {
					return err
				}
				err = writer.WriteElementString("RecipientSystemTitle", types.ToHex(it.RecipientSystemTitle, false))
				if err != nil {
					return err
				}
				err = writer.WriteElementString("OtherInformation", types.ToHex(it.OtherInformation, false))
				if err != nil {
					return err
				}
				err = writer.WriteElementString("DataProtectionKeyType", int(it.KeyInfo.DataProtectionKeyType))
				if err != nil {
					return err
				}
				if err := writer.WriteElementString("IdentifiedKey", int(it.KeyInfo.IdentifiedKey.KeyType)); err != nil {
					return err
				}
				if err := writer.WriteElementString("WrappedKeyType", int(it.KeyInfo.WrappedKey.KeyType)); err != nil {
					return err
				}
				if err := writer.WriteElementString("WrappedKey", types.ToHex(it.KeyInfo.WrappedKey.Key, false)); err != nil {
					return err
				}
				if err := writer.WriteElementString("WrappedKeyParameters", types.ToHex(it.KeyInfo.AgreedKey.Parameters, false)); err != nil {
					return err
				}
				if err := writer.WriteElementString("AgreedKeyData", types.ToHex(it.KeyInfo.AgreedKey.Data, false)); err != nil {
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
		if g.Version > 1 {
			err = writer.WriteElementString("PushOperationMethod", int(g.PushOperationMethod))
			if err != nil {
				return err
			}
			err = writer.WriteElementString("ConfirmationParametersStartDate", g.ConfirmationParameters.StartDate)
			if err != nil {
				return err
			}
			err = writer.WriteElementString("ConfirmationParametersInterval", g.ConfirmationParameters.Interval)
			if err != nil {
				return err
			}
			err = writer.WriteElementString("LastConfirmationDateTime", g.LastConfirmationDateTime)
			if err != nil {
				return err
			}
		}
	}
	return err
}

// PostLoad returns the handle actions after Load.
//
// Parameters:
//
//	reader: XML reader.
func (g *GXDLMSPushSetup) PostLoad(reader *GXXmlReader) error {
	// Update port reference.
	if g.PortReference != nil {
		target := reader.Objects.FindByLN(enums.ObjectTypeNone, g.PortReference.Base().LogicalName())
		if target != nil && target != g.PortReference {
			g.PortReference = target
		}
		// Upload object list after load.
		if len(g.PushObjectList) != 0 {
			g.PushObjectList = g.PushObjectList[:0]
			for _, it := range g.PushObjectList {
				var obj = it.Key
				target = reader.Objects.FindByLN(obj.Base().ObjectType(), obj.Base().LogicalName())
				if target != nil && target != obj {
					obj = target
				}
				g.PushObjectList = append(g.PushObjectList, *types.NewGXKeyValuePair(obj, it.Value))
			}
		}
	}
	return nil
}

// GetValues returns an array containing the object's current attribute values.
func (g *GXDLMSPushSetup) GetValues() []any {
	if g.Version == 0 {
		return []any{g.LogicalName(), g.PushObjectList, []any{g.Service, g.Destination, g.Message},
			g.CommunicationWindow, g.RandomisationStartInterval, g.NumberOfRetries, g.RepetitionDelay}
	}
	if g.Version == 1 {
		return []any{g.LogicalName(), g.PushObjectList, []any{g.Service, g.Destination, g.Message},
			g.CommunicationWindow, g.RandomisationStartInterval, g.NumberOfRetries, g.RepetitionDelay, g.PortReference,
			g.PushClientSAP, g.PushProtectionParameters, g.PushOperationMethod, g.ConfirmationParameters, g.LastConfirmationDateTime}
	}
	return []any{g.LogicalName(), g.PushObjectList, []any{g.Service, g.Destination, g.Message},
		g.CommunicationWindow, g.RandomisationStartInterval, g.NumberOfRetries, g.RepetitionDelay2, g.PortReference,
		g.PushClientSAP, g.PushProtectionParameters, g.PushOperationMethod, g.ConfirmationParameters, g.LastConfirmationDateTime}
}

// GetPushValues maps received push values to target COSEM objects.
//
// Parameters:
//
//	values: Received values.
//
// Returns:
//
//	Clone of captured COSEM objects.
func (g *GXDLMSPushSetup) GetPushValues(client IGXDLMSClient, values []any) error {
	if len(values) != len(g.PushObjectList) {
		return errors.New("size of the push object list is different than values")
	}
	type pushValueUpdater interface {
		UpdateValue(target IGXDLMSBase, attributeIndex int, value any,
			columns *[]types.GXKeyValuePair[IGXDLMSBase, *GXDLMSCaptureObject]) (any, error)
	}
	updater, ok := any(client).(pushValueUpdater)
	if !ok {
		return errors.New("client does not support UpdateValue")
	}
	for pos, it := range g.PushObjectList {
		if it.Value.AttributeIndex == 0 {
			tmp, ok := values[pos].(types.GXStructure)
			if !ok {
				return fmt.Errorf("invalid push value type at index %d: %T", pos, values[pos])
			}
			attrCount := it.Key.GetAttributeCount()
			if len(tmp) < attrCount {
				return fmt.Errorf("push value count is too small at index %d: expected %d, got %d", pos, attrCount, len(tmp))
			}
			for index := 1; index <= attrCount; index++ {
				if _, err := updater.UpdateValue(it.Key, index, tmp[index-1], nil); err != nil {
					return err
				}
			}
		} else {
			if _, err := updater.UpdateValue(it.Key, it.Value.AttributeIndex, values[pos], nil); err != nil {
				return err
			}
		}
	}
	return nil
}

// Push invokes the push action (method 1).
//
// Parameters:
//
//	client: DLMS client.
//
// Returns:
//
//	Action bytes.
func (g *GXDLMSPushSetup) Push(client IGXDLMSClient) ([][]uint8, error) {
	return client.Method(g, 1, int8(0), enums.DataTypeInt8)
}

// Reset invokes the reset action (method 2).
//
// Parameters:
//
//	client: DLMS client.
//
// Returns:
//
//	Action bytes.
func (g *GXDLMSPushSetup) Reset(client IGXDLMSClient) ([][]uint8, error) {
	return client.Method(g, 2, int8(0), enums.DataTypeInt8)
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
func (g *GXDLMSPushSetup) GetDataType(index int) (enums.DataType, error) {
	if index == 1 {
		return enums.DataTypeOctetString, nil
	}
	if index == 2 {
		return enums.DataTypeArray, nil
	}
	if index == 3 {
		return enums.DataTypeStructure, nil
	}
	if index == 4 {
		return enums.DataTypeArray, nil
	}
	if index == 5 {
		return enums.DataTypeUint16, nil
	}
	if index == 6 {
		return enums.DataTypeUint8, nil
	}
	if index == 7 {
		if g.Version < 2 {
			return enums.DataTypeUint16, nil
		}
		return enums.DataTypeStructure, nil
	}
	if g.Version > 0 {
		// PortReference
		if index == 8 {
			return enums.DataTypeOctetString, nil
		}
		// PushClientSAP
		if index == 9 {
			return enums.DataTypeInt8, nil
		}
		// PushProtectionParameters
		if index == 10 {
			return enums.DataTypeArray, nil
		}
		if g.Version > 1 {
			// PushOperationMethod
			if index == 11 {
				return enums.DataTypeEnum, nil
			}
			// ConfirmationParameters
			if index == 12 {
				return enums.DataTypeStructure, nil
			}
			// LastConfirmationDateTime
			if index == 13 {
				return enums.DataTypeDateTime, nil
			}
		}
	}
	return 0, dlmserrors.ErrInvalidAttributeIndex
}

// NewGXDLMSPushSetup constructs push settings with a validated logical name and the default version zero.
func NewGXDLMSPushSetup(ln string, sn int16) (*GXDLMSPushSetup, error) {
	err := ValidateLogicalName(ln)
	if err != nil {
		return nil, err
	}
	return &GXDLMSPushSetup{
		GXDLMSObject: GXDLMSObject{
			objectType:  enums.ObjectTypePushSetup,
			logicalName: ln,
			ShortName:   sn,
		},
	}, nil
}

// GetMaxSupportedVersion returns the highest implemented interface version.
func (g *GXDLMSPushSetup) GetMaxSupportedVersion() int { return 3 }

// SetValue validates versioned push parameters and commits attribute updates atomically.
func (g *GXDLMSPushSetup) SetValue(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) (retErr error) {
	defer func() {
		if retErr != nil && e.Error == 0 {
			e.Error = enums.ErrorCodeUnmatchedType
		}
	}()
	if e.Index == 1 {
		return cosemSetLogicalName(&g.GXDLMSObject, e)
	}
	if e.Index < 2 || int(e.Index) > g.GetAttributeCount() {
		e.Error = enums.ErrorCodeReadWriteDenied
		return dlmserrors.ErrInvalidAttributeIndex
	}
	next := *g
	copy := *e
	switch e.Index {
	case 3:
		a, err := cosemStructure(e.Value, 3)
		if err != nil {
			return err
		}
		service, err := cosemUint(a[0], 8)
		if err != nil {
			return err
		}
		message, err := cosemUint(a[2], 8)
		if err != nil {
			return err
		}
		switch a[1].(type) {
		case string, []byte:
		default:
			return errLPWANInvalidValue
		}
		copy.Value = types.GXStructure{types.GXEnum{Value: uint8(service)}, a[1], types.GXEnum{Value: uint8(message)}}
	case 4:
		rows, err := cosemArray(e.Value)
		if err != nil {
			return err
		}
		windows := make(types.GXArray, len(rows))
		for i, row := range rows {
			a, err := cosemStructure(row, 2)
			if err != nil {
				return err
			}
			start, err := calendarDateTime(s, a[0])
			if err != nil {
				return err
			}
			end, err := calendarDateTime(s, a[1])
			if err != nil {
				return err
			}
			windows[i] = types.GXStructure{start, end}
		}
		copy.Value = windows
	case 5, 6:
		bits := 16
		if e.Index == 6 {
			bits = 8
		}
		n, err := cosemUint(e.Value, bits)
		if err != nil {
			return err
		}
		if e.Index == 5 {
			copy.Value = uint16(n)
		} else {
			copy.Value = uint8(n)
		}
	case 7:
		if g.Version < 2 {
			n, err := cosemUint(e.Value, 16)
			if err != nil {
				return err
			}
			copy.Value = uint16(n)
		} else {
			a, err := cosemStructure(e.Value, 3)
			if err != nil {
				return err
			}
			v := make(types.GXStructure, 3)
			for i, item := range a {
				n, err := cosemUint(item, 16)
				if err != nil {
					return err
				}
				v[i] = uint16(n)
			}
			copy.Value = v
		}
	case 8:
		ln, err := helpers.ToLogicalName(e.Value)
		if err != nil {
			return err
		}
		var target IGXDLMSBase
		if s != nil {
			target = getObjectCollection(s.Objects).FindByLN(enums.ObjectTypeNone, ln)
		}
		g.PortReference = target
		return nil
	case 9:
		n, err := cosemInt(e.Value, 8)
		if err != nil {
			return err
		}
		copy.Value = int8(n)
	case 11:
		n, err := cosemUint(e.Value, 8)
		if err != nil {
			return err
		}
		copy.Value = types.GXEnum{Value: uint8(n)}
	case 12:
		a, err := cosemStructure(e.Value, 2)
		if err != nil {
			return err
		}
		dt, err := calendarDateTime(s, a[0])
		if err != nil {
			return err
		}
		n, err := cosemUint(a[1], 32)
		if err != nil {
			return err
		}
		copy.Value = types.GXStructure{dt, uint32(n)}
	case 13:
		dt, err := calendarDateTime(s, e.Value)
		if err != nil {
			return err
		}
		g.LastConfirmationDateTime = dt
		return nil
	}
	next.PushObjectList = append(next.PushObjectList[:0:0], g.PushObjectList...)
	next.CommunicationWindow = append(next.CommunicationWindow[:0:0], g.CommunicationWindow...)
	next.PushProtectionParameters = append(next.PushProtectionParameters[:0:0], g.PushProtectionParameters...)
	err := next.setValue(s, &copy)
	if err != nil {
		e.Error = copy.Error
		return err
	}
	if copy.Error != 0 {
		e.Error = copy.Error
		return errLPWANInvalidValue
	}
	*g = next
	return nil
}

// pushCaptureReference validates a four-field captured attribute and resolves existing object identity.
func pushCaptureReference(s *settings.GXDLMSSettings, f []any) (types.GXKeyValuePair[IGXDLMSBase, GXDLMSCaptureObject], error) {
	var result types.GXKeyValuePair[IGXDLMSBase, GXDLMSCaptureObject]
	if len(f) != 4 {
		return result, errLPWANInvalidValue
	}
	class, err := cosemUint(f[0], 16)
	if err != nil {
		return result, err
	}
	ln, err := helpers.ToLogicalName(f[1])
	if err != nil {
		return result, err
	}
	attr, err := cosemInt(f[2], 8)
	if err != nil {
		return result, err
	}
	index, err := cosemUint(f[3], 16)
	if err != nil {
		return result, err
	}
	if s != nil {
		result.Key = getObjectCollection(s.Objects).FindByLN(enums.ObjectType(class), ln)
	}
	if result.Key == nil {
		result.Key, err = CreateObject(enums.ObjectType(class), ln, 0)
		if err != nil {
			return result, err
		}
	}
	result.Value = GXDLMSCaptureObject{AttributeIndex: int(attr), DataIndex: uint16(index)}
	return result, nil
}

// PendingPush holds the original captured values until acknowledged or expired.
type PendingPush struct {
	ID        uint32
	Body      []byte
	Date      *types.GXDateTime
	Sent      time.Time
	Retries   uint8
	Protected bool
}
