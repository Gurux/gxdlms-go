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

	"github.com/Gurux/gxdlms-go/dlmserrors"
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
)

// GXDLMSDataProtectionParameter describes protection and key options for one
// exchange. It contains key material and should not be logged by applications.
type GXDLMSDataProtectionParameter struct {
	// ProtectionType selects authentication, encryption or signature protection.
	ProtectionType enums.ProtectionType
	// TransactionID binds the exchange to its transaction.
	TransactionID []byte
	// OriginatorSystemTitle identifies the sender.
	OriginatorSystemTitle []byte
	// RecipientSystemTitle identifies the recipient.
	RecipientSystemTitle []byte
	// OtherInformation carries application-specific protection information.
	OtherInformation []byte
	// KeyInfo describes the identified, wrapped or agreed key choice.
	KeyInfo GXDLMSDataProtectionKey
}

// GXDLMSDataProtection represents class 30 protected attribute exchanges.
// This object stores protocol configuration; actual protected operations are
// unsupported by the reference implementation and return errors.ErrUnsupported.
type GXDLMSDataProtection struct {
	GXDLMSObject
	// Buffer contains the protected payload.
	Buffer []byte
	// Objects selects source attributes, data indexes and restrictions.
	Objects []types.GXKeyValuePair[IGXDLMSBase, *GXDLMSCaptureObject]
	// GetParameters configures protection for returned values.
	GetParameters []GXDLMSDataProtectionParameter
	// SetParameters configures validation of incoming values.
	SetParameters []GXDLMSDataProtectionParameter
	// RequiredProtection is the request/response protection bit mask.
	RequiredProtection enums.RequiredProtection
}

// NewGXDLMSDataProtection validates ln and creates an empty class-30 object.
func NewGXDLMSDataProtection(ln string, sn int16) (*GXDLMSDataProtection, error) {
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSDataProtection{GXDLMSObject: GXDLMSObject{objectType: enums.ObjectTypeDataProtection, logicalName: ln, ShortName: sn}, Objects: []types.GXKeyValuePair[IGXDLMSBase, *GXDLMSCaptureObject]{}, GetParameters: []GXDLMSDataProtectionParameter{}, SetParameters: []GXDLMSDataProtectionParameter{}}, nil
}

// Base returns the common object metadata.
func (g *GXDLMSDataProtection) Base() *GXDLMSObject { return &g.GXDLMSObject }

// GetValues returns attributes in protocol order.
func (g *GXDLMSDataProtection) GetValues() []any {
	return []any{g.LogicalName(), g.Buffer, g.Objects, g.GetParameters, g.SetParameters, g.RequiredProtection}
}

// GetAttributeCount returns the six class attributes.
func (g *GXDLMSDataProtection) GetAttributeCount() int { return 6 }

// GetMethodCount returns the three protected actions.
func (g *GXDLMSDataProtection) GetMethodCount() int { return 3 }

// GetMaxSupportedVersion returns the implemented class version.
func (g *GXDLMSDataProtection) GetMaxSupportedVersion() int { return 0 }

// GetAttributeIndexToRead applies the reference's static and dynamic read rules.
func (g *GXDLMSDataProtection) GetAttributeIndexToRead(all bool) []int {
	var ret []int
	for i := 1; i <= 6; i++ {
		read := false
		switch i {
		case 1:
			read = g.LogicalName() == ""
		case 2, 4:
			read = g.CanRead(i)
		default:
			read = !g.IsRead(i)
		}
		if all || read {
			ret = append(ret, i)
		}
	}
	return ret
}

// GetNames returns localized attribute labels.
func (g *GXDLMSDataProtection) GetNames() []string {
	return cosemNames(g.Base(), "LogicalNameTxt", "CosemBuffer", "CosemObjectList", "CosemGetParameters", "CosemSetParameters", "CosemRequiredProtection")
}

// GetMethodNames returns localized protected-action labels.
func (g *GXDLMSDataProtection) GetMethodNames() []string {
	return cosemNames(g.Base(), "CosemGetProtectedAttributes", "CosemSetProtectedAttributes", "CosemInvokeProtectedMethod")
}

// GetDataType returns the protocol type or ErrInvalidAttributeIndex.
func (g *GXDLMSDataProtection) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1, 2:
		return enums.DataTypeOctetString, nil
	case 3, 4, 5:
		return enums.DataTypeArray, nil
	case 6:
		return enums.DataTypeEnum, nil
	}
	return enums.DataTypeNone, dlmserrors.ErrInvalidAttributeIndex
}

// GetValue returns scalar attributes or complete encoded composite values.
func (g *GXDLMSDataProtection) GetValue(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		return g.Buffer, nil
	case 3:
		v, err := g.objectValues(s)
		if err != nil {
			return nil, err
		}
		e.ByteArray = true
		return cosemEncode(s, enums.DataTypeArray, v)
	case 4, 5:
		list := g.GetParameters
		if e.Index == 5 {
			list = g.SetParameters
		}
		v, err := protectionValues(list)
		if err != nil {
			return nil, err
		}
		e.ByteArray = true
		return cosemEncode(s, enums.DataTypeArray, v)
	case 6:
		return g.RequiredProtection, nil
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, nil
	}
}

func protectionValues(list []GXDLMSDataProtectionParameter) (types.GXArray, error) {
	ret := make(types.GXArray, 0, len(list))
	for _, p := range list {
		k := p.KeyInfo
		var choice any
		switch k.DataProtectionKeyType {
		case enums.DataProtectionKeyTypeIdentified:
			choice = types.GXEnum{Value: uint8(k.IdentifiedKey.KeyType)}
		case enums.DataProtectionKeyTypeWrapped:
			choice = types.GXStructure{types.GXEnum{Value: uint8(k.WrappedKey.KeyType)}, k.WrappedKey.Key}
		case enums.DataProtectionKeyTypeAgreed:
			choice = types.GXStructure{k.AgreedKey.Parameters, k.AgreedKey.Data}
		default:
			return nil, fmt.Errorf("invalid protection key choice: %d", k.DataProtectionKeyType)
		}
		ret = append(ret, types.GXStructure{types.GXEnum{Value: uint8(p.ProtectionType)}, types.GXStructure{p.TransactionID, p.OriginatorSystemTitle, p.RecipientSystemTitle, p.OtherInformation, types.GXStructure{types.GXEnum{Value: uint8(k.DataProtectionKeyType)}, choice}}})
	}
	return ret, nil
}

func decodeProtection(value any) ([]GXDLMSDataProtectionParameter, error) {
	rows, err := cosemArray(value)
	if err != nil {
		return nil, err
	}
	ret := make([]GXDLMSDataProtectionParameter, 0, len(rows))
	for _, row := range rows {
		f, err := cosemStructure(row, 2)
		if err != nil {
			return nil, err
		}
		pt, err := cosemUint(f[0], 8)
		if err != nil {
			return nil, err
		}
		o, err := cosemStructure(f[1], 5)
		if err != nil {
			return nil, err
		}
		p := GXDLMSDataProtectionParameter{ProtectionType: enums.ProtectionType(pt)}
		dst := []*[]byte{&p.TransactionID, &p.OriginatorSystemTitle, &p.RecipientSystemTitle, &p.OtherInformation}
		for i, d := range dst {
			*d, err = cosemBytes(o[i])
			if err != nil {
				return nil, err
			}
		}
		k, err := cosemStructure(o[4], 2)
		if err != nil {
			return nil, err
		}
		kt, err := cosemUint(k[0], 8)
		if err != nil {
			return nil, err
		}
		p.KeyInfo.DataProtectionKeyType = enums.DataProtectionKeyType(kt)
		switch p.KeyInfo.DataProtectionKeyType {
		case enums.DataProtectionKeyTypeIdentified:
			choice := k[1]
			if legacy, ok := choice.(types.GXStructure); ok {
				if len(legacy) != 1 {
					return nil, fmt.Errorf("invalid identified key structure length: %d", len(legacy))
				}
				choice = legacy[0]
			}
			n, err := cosemUint(choice, 8)
			if err != nil {
				return nil, err
			}
			p.KeyInfo.IdentifiedKey.KeyType = enums.DataProtectionIdentifiedKeyType(n)
		case enums.DataProtectionKeyTypeWrapped:
			v, err := cosemStructure(k[1], 2)
			if err != nil {
				return nil, err
			}
			n, err := cosemUint(v[0], 8)
			if err != nil {
				return nil, err
			}
			p.KeyInfo.WrappedKey.KeyType = enums.DataProtectionWrappedKeyType(n)
			p.KeyInfo.WrappedKey.Key, err = cosemBytes(v[1])
			if err != nil {
				return nil, err
			}
		case enums.DataProtectionKeyTypeAgreed:
			v, err := cosemStructure(k[1], 2)
			if err != nil {
				return nil, err
			}
			p.KeyInfo.AgreedKey.Parameters, err = cosemBytes(v[0])
			if err != nil {
				return nil, err
			}
			p.KeyInfo.AgreedKey.Data, err = cosemBytes(v[1])
			if err != nil {
				return nil, err
			}
		default:
			return nil, fmt.Errorf("invalid protection key choice: %d", kt)
		}
		ret = append(ret, p)
	}
	return ret, nil
}

func (g *GXDLMSDataProtection) objectValues(s *settings.GXDLMSSettings) (types.GXArray, error) {
	ret := make(types.GXArray, 0, len(g.Objects))
	for _, entry := range g.Objects {
		if entry.Key == nil || entry.Value == nil {
			return nil, fmt.Errorf("nil protected-object descriptor")
		}
		ln, err := helpers.LogicalNameToBytes(entry.Key.Base().LogicalName())
		if err != nil {
			return nil, err
		}
		c := entry.Value
		r := c.Restriction
		var choice any
		switch r.Type {
		case enums.RestrictionTypeNone:
		case enums.RestrictionTypeDate:
			var from, to []byte
			var err error
			if raw, ok := r.From.([]byte); ok {
				from = raw
			} else {
				from, err = cosemDateOctets(s, r.From)
				if err != nil {
					return nil, err
				}
			}
			if raw, ok := r.To.([]byte); ok {
				to = raw
			} else {
				to, err = cosemDateOctets(s, r.To)
				if err != nil {
					return nil, err
				}
			}
			if len(from) != 12 || len(to) != 12 {
				return nil, fmt.Errorf("invalid date restriction lengths: %d/%d", len(from), len(to))
			}
			choice = types.GXStructure{from, to}
		case enums.RestrictionTypeEntry:
			from, err := cosemUint(r.From, 32)
			if err != nil {
				return nil, err
			}
			to, err := cosemUint(r.To, 32)
			if err != nil {
				return nil, err
			}
			choice = types.GXStructure{uint32(from), uint32(to)}
		default:
			return nil, fmt.Errorf("invalid restriction choice: %d", r.Type)
		}
		if c.AttributeIndex < -128 || c.AttributeIndex > 127 {
			return nil, fmt.Errorf("invalid capture attribute: %d", c.AttributeIndex)
		}
		ret = append(ret, types.GXStructure{uint16(entry.Key.Base().ObjectType()), ln, int8(c.AttributeIndex), c.DataIndex, types.GXStructure{types.GXEnum{Value: uint8(r.Type)}, choice}})
	}
	return ret, nil
}

func cosemResolveObject(s *settings.GXDLMSSettings, ot enums.ObjectType, ln string) (IGXDLMSBase, error) {
	if s != nil {
		switch objects := s.Objects.(type) {
		case GXDLMSObjectCollection:
			if v := objects.FindByLN(ot, ln); v != nil {
				return v, nil
			}
		case *GXDLMSObjectCollection:
			if objects != nil {
				if v := objects.FindByLN(ot, ln); v != nil {
					return v, nil
				}
			}
		}
	}
	obj, err := CreateObject(ot, ln, 0)
	if err != nil {
		return nil, err
	}
	if obj == nil {
		return nil, errors.ErrUnsupported
	}
	return obj, nil
}

func decodeProtectedObjects(s *settings.GXDLMSSettings, value any) ([]types.GXKeyValuePair[IGXDLMSBase, *GXDLMSCaptureObject], error) {
	rows, err := cosemArray(value)
	if err != nil {
		return nil, err
	}
	ret := make([]types.GXKeyValuePair[IGXDLMSBase, *GXDLMSCaptureObject], 0, len(rows))
	for _, row := range rows {
		f, err := cosemStructure(row, 5)
		if err != nil {
			return nil, err
		}
		ot, err := cosemUint(f[0], 16)
		if err != nil {
			return nil, err
		}
		ln, err := helpers.ToLogicalName(f[1])
		if err != nil {
			return nil, err
		}
		ai, err := cosemInt(f[2], 8)
		if err != nil {
			return nil, err
		}
		di, err := cosemUint(f[3], 16)
		if err != nil {
			return nil, err
		}
		r, err := cosemStructure(f[4], 2)
		if err != nil {
			return nil, err
		}
		rt, err := cosemUint(r[0], 8)
		if err != nil {
			return nil, err
		}
		co := NewGXDLMSCaptureObject(int(ai), uint16(di))
		co.Restriction.Type = enums.RestrictionType(rt)
		switch co.Restriction.Type {
		case enums.RestrictionTypeNone:
		case enums.RestrictionTypeDate, enums.RestrictionTypeEntry:
			bounds, err := cosemStructure(r[1], 2)
			if err != nil {
				return nil, err
			}
			if co.Restriction.Type == enums.RestrictionTypeEntry {
				from, err := cosemUint(bounds[0], 32)
				if err != nil {
					return nil, err
				}
				to, err := cosemUint(bounds[1], 32)
				if err != nil {
					return nil, err
				}
				co.Restriction.From = uint32(from)
				co.Restriction.To = uint32(to)
			} else {
				for i, d := range []*any{&co.Restriction.From, &co.Restriction.To} {
					v := bounds[i]
					if raw, ok := v.([]byte); ok {
						if len(raw) != 12 {
							return nil, fmt.Errorf("invalid date restriction length: %d", len(raw))
						}
						v, err = internal.ChangeTypeFromByteArray(s, raw, enums.DataTypeDateTime)
						if err != nil {
							return nil, err
						}
					} else {
						switch dt := v.(type) {
						case types.GXDateTime:
						case *types.GXDateTime:
							if dt == nil {
								return nil, fmt.Errorf("nil date restriction")
							}
						default:
							return nil, fmt.Errorf("invalid date restriction type: %T", v)
						}
					}
					*d = v
				}
			}
		default:
			return nil, fmt.Errorf("invalid restriction choice: %d", rt)
		}
		target, err := cosemResolveObject(s, enums.ObjectType(ot), ln)
		if err != nil {
			return nil, err
		}
		ret = append(ret, types.GXKeyValuePair[IGXDLMSBase, *GXDLMSCaptureObject]{Key: target, Value: co})
	}
	return ret, nil
}

// SetValue validates complete composite values before replacing attributes.
func (g *GXDLMSDataProtection) SetValue(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	var err error
	switch e.Index {
	case 1:
		return cosemSetLogicalName(g.Base(), e)
	case 2:
		var v []byte
		v, err = cosemBytes(e.Value)
		if err == nil {
			g.Buffer = v
		}
	case 3:
		var v []types.GXKeyValuePair[IGXDLMSBase, *GXDLMSCaptureObject]
		v, err = decodeProtectedObjects(s, e.Value)
		if err == nil {
			g.Objects = v
		}
	case 4, 5:
		var v []GXDLMSDataProtectionParameter
		v, err = decodeProtection(e.Value)
		if err == nil {
			if e.Index == 4 {
				g.GetParameters = v
			} else {
				g.SetParameters = v
			}
		}
	case 6:
		var v uint64
		v, err = cosemUint(e.Value, 8)
		if err == nil {
			g.RequiredProtection = enums.RequiredProtection(v)
		}
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil
	}
	if err != nil {
		e.Error = enums.ErrorCodeUnmatchedType
	}
	return err
}

// Invoke denies local protected actions, matching the reference implementation.
func (g *GXDLMSDataProtection) Invoke(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// GetProtectedAttributes returns errors.ErrUnsupported, as the reference does
// not implement protected exchange generation.
func (g *GXDLMSDataProtection) GetProtectedAttributes(client IGXDLMSClient, objects []IGXDLMSBase, parameters []GXDLMSDataProtectionParameter) ([][]byte, error) {
	return nil, errors.ErrUnsupported
}

// SetProtectedAttributes returns errors.ErrUnsupported, matching the reference.
func (g *GXDLMSDataProtection) SetProtectedAttributes(client IGXDLMSClient, objects []IGXDLMSBase, parameters []GXDLMSDataProtectionParameter, attributes []byte) ([][]byte, error) {
	return nil, errors.ErrUnsupported
}

// InvokeProtectedMethod returns errors.ErrUnsupported, matching the reference.
func (g *GXDLMSDataProtection) InvokeProtectedMethod(client IGXDLMSClient, objects []IGXDLMSBase, parameters []GXDLMSDataProtectionParameter, attributes []byte) ([][]byte, error) {
	return nil, errors.ErrUnsupported
}

// ParseGetProtectedAttributes returns errors.ErrUnsupported, matching the reference.
func (g *GXDLMSDataProtection) ParseGetProtectedAttributes(data []byte, objects []IGXDLMSBase, parameters []GXDLMSDataProtectionParameter) error {
	return errors.ErrUnsupported
}

func protectionSaveParameters(w *GXXmlWriter, name string, list []GXDLMSDataProtectionParameter) error {
	if err := w.WriteStartElement(name); err != nil {
		return err
	}
	for _, p := range list {
		if err := w.WriteStartElement("Item"); err != nil {
			return err
		}
		fields := []struct {
			name  string
			value any
			hex   bool
		}{{"ProtectionType", uint8(p.ProtectionType), false}, {"TransactionId", p.TransactionID, true}, {"OriginatorSystemTitle", p.OriginatorSystemTitle, true}, {"RecipientSystemTitle", p.RecipientSystemTitle, true}, {"OtherInformation", p.OtherInformation, true}, {"DataProtectionKeyType", int(p.KeyInfo.DataProtectionKeyType), false}, {"IdentifiedKey", int(p.KeyInfo.IdentifiedKey.KeyType), false}, {"WrappedKeyType", int(p.KeyInfo.WrappedKey.KeyType), false}, {"WrappedKey", p.KeyInfo.WrappedKey.Key, true}, {"WrappedKeyParameters", p.KeyInfo.AgreedKey.Parameters, true}, {"AgreedKeyData", p.KeyInfo.AgreedKey.Data, true}}
		for _, f := range fields {
			var err error
			if f.hex {
				err = cosemWriteHex(w, f.name, f.value.([]byte))
			} else {
				err = w.WriteElementString(f.name, f.value)
			}
			if err != nil {
				return err
			}
		}
		if err := w.WriteEndElement(); err != nil {
			return err
		}
	}
	return w.WriteEndElement()
}

func protectionLoadParameters(r *GXXmlReader, name string) ([]GXDLMSDataProtectionParameter, error) {
	ret := []GXDLMSDataProtectionParameter{}
	ok, err := r.IsStartElementNamed(name, true)
	if err != nil || !ok {
		return ret, err
	}
	for {
		ok, err := r.IsStartElementNamed("Item", true)
		if err != nil {
			return nil, err
		}
		if !ok {
			break
		}
		p := GXDLMSDataProtectionParameter{}
		pt, err := r.ReadElementContentAsUInt8("ProtectionType", 0)
		if err != nil {
			return nil, err
		}
		p.ProtectionType = enums.ProtectionType(pt)
		for _, f := range []struct {
			name string
			dst  *[]byte
		}{{"TransactionId", &p.TransactionID}, {"OriginatorSystemTitle", &p.OriginatorSystemTitle}, {"RecipientSystemTitle", &p.RecipientSystemTitle}, {"OtherInformation", &p.OtherInformation}} {
			*f.dst, err = cosemReadHex(r, f.name)
			if err != nil {
				return nil, err
			}
		}
		kt, err := r.ReadElementContentAsInt("DataProtectionKeyType", 0)
		if err != nil {
			return nil, err
		}
		p.KeyInfo.DataProtectionKeyType = enums.DataProtectionKeyType(kt)
		ik, err := r.ReadElementContentAsInt("IdentifiedKey", 0)
		if err != nil {
			return nil, err
		}
		p.KeyInfo.IdentifiedKey.KeyType = enums.DataProtectionIdentifiedKeyType(ik)
		wk, err := r.ReadElementContentAsInt("WrappedKeyType", 0)
		if err != nil {
			return nil, err
		}
		p.KeyInfo.WrappedKey.KeyType = enums.DataProtectionWrappedKeyType(wk)
		for _, f := range []struct {
			name string
			dst  *[]byte
		}{{"WrappedKey", &p.KeyInfo.WrappedKey.Key}, {"WrappedKeyParameters", &p.KeyInfo.AgreedKey.Parameters}, {"AgreedKeyData", &p.KeyInfo.AgreedKey.Data}} {
			*f.dst, err = cosemReadHex(r, f.name)
			if err != nil {
				return nil, err
			}
		}
		if err := r.ReadEndElement("Item"); err != nil {
			return nil, err
		}
		ret = append(ret, p)
	}
	if err := r.ReadEndElement(name); err != nil {
		return nil, err
	}
	return ret, nil
}

// Save writes reference-compatible object descriptors and protection parameters.
// As in the reference XML, object restrictions are not persisted.
func (g *GXDLMSDataProtection) Save(w *GXXmlWriter) error {
	if err := cosemWriteHex(w, "Buffer", g.Buffer); err != nil {
		return err
	}
	if err := w.WriteStartElement("Objects"); err != nil {
		return err
	}
	for _, p := range g.Objects {
		if p.Key == nil || p.Value == nil {
			return fmt.Errorf("nil protected-object descriptor")
		}
		if err := w.WriteStartElement("Item"); err != nil {
			return err
		}
		for _, f := range []struct {
			name  string
			value any
		}{{"ObjectType", int(p.Key.Base().ObjectType())}, {"LN", p.Key.Base().LogicalName()}, {"AI", p.Value.AttributeIndex}, {"DI", p.Value.DataIndex}} {
			if err := w.WriteElementString(f.name, f.value); err != nil {
				return err
			}
		}
		if err := w.WriteEndElement(); err != nil {
			return err
		}
	}
	if err := w.WriteEndElement(); err != nil {
		return err
	}
	if err := protectionSaveParameters(w, "GetParameters", g.GetParameters); err != nil {
		return err
	}
	if err := protectionSaveParameters(w, "SetParameters", g.SetParameters); err != nil {
		return err
	}
	return w.WriteElementStringInt("RequiredProtection", int(g.RequiredProtection))
}

// Load restores reference XML and resolves existing object instances when possible.
func (g *GXDLMSDataProtection) Load(r *GXXmlReader) error {
	buffer, err := cosemReadHex(r, "Buffer")
	if err != nil {
		return err
	}
	objects := []types.GXKeyValuePair[IGXDLMSBase, *GXDLMSCaptureObject]{}
	ok, err := r.IsStartElementNamed("Objects", true)
	if err != nil {
		return err
	}
	if ok {
		for {
			ok, err := r.IsStartElementNamed("Item", true)
			if err != nil {
				return err
			}
			if !ok {
				break
			}
			ot, err := r.ReadElementContentAsInt("ObjectType", 0)
			if err != nil {
				return err
			}
			ln, err := r.ReadElementContentAsString("LN", "")
			if err != nil {
				return err
			}
			ai, err := r.ReadElementContentAsInt("AI", 0)
			if err != nil {
				return err
			}
			di, err := r.ReadElementContentAsUInt16("DI", 0)
			if err != nil {
				return err
			}
			if err := r.ReadEndElement("Item"); err != nil {
				return err
			}
			var target IGXDLMSBase
			if r.Objects != nil {
				target = r.Objects.FindByLN(enums.ObjectType(ot), ln)
			}
			if target == nil {
				target, err = cosemResolveObject(nil, enums.ObjectType(ot), ln)
				if err != nil {
					return err
				}
			}
			objects = append(objects, types.GXKeyValuePair[IGXDLMSBase, *GXDLMSCaptureObject]{Key: target, Value: NewGXDLMSCaptureObject(ai, di)})
		}
		if err := r.ReadEndElement("Objects"); err != nil {
			return err
		}
	}
	get, err := protectionLoadParameters(r, "GetParameters")
	if err != nil {
		return err
	}
	set, err := protectionLoadParameters(r, "SetParameters")
	if err != nil {
		return err
	}
	required, err := r.ReadElementContentAsUInt8("RequiredProtection", 0)
	if err != nil {
		return err
	}
	g.Buffer = buffer
	g.Objects = objects
	g.GetParameters = get
	g.SetParameters = set
	g.RequiredProtection = enums.RequiredProtection(required)
	return nil
}

// PostLoad replaces temporary capture targets with collection-owned instances.
func (g *GXDLMSDataProtection) PostLoad(r *GXXmlReader) error {
	if r.Objects != nil {
		for i, p := range g.Objects {
			if target := r.Objects.FindByLN(p.Key.Base().ObjectType(), p.Key.Base().LogicalName()); target != nil {
				g.Objects[i].Key = target
			}
		}
	}
	return nil
}

var _ IGXDLMSBase = (*GXDLMSDataProtection)(nil)
