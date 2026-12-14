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
	"sort"

	"github.com/Gurux/gxdlms-go/dlmserrors"
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
)

// GXDLMSNtpSetup contains NTP setup parameters used for time synchronization.
type GXDLMSNtpSetup struct {
	GXDLMSObject
	// Activated stores the activated protocol value.
	Activated bool
	// ServerAddress stores the server address protocol value.
	ServerAddress string
	// Port stores the port protocol value.
	Port uint16
	// Authentication stores the authentication protocol value.
	Authentication enums.NtpAuthenticationMethod
	// Keys stores the keys protocol value.
	Keys map[uint32][]byte
	// ClientKey stores the client key protocol value.
	ClientKey []byte
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSNtpSetup) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// GetUIDataType returns the attribute presentation type.
func (g *GXDLMSNtpSetup) GetUIDataType(index int) enums.DataType {
	if index == 3 {
		return enums.DataTypeString
	}
	return g.Base().GetUIDataType(index)
}

// Invoke executes supported server actions.
func (g *GXDLMSNtpSetup) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	switch e.Index {
	case 1:
		// Server synchronizes time.
	case 2:
		tmp, ok := e.Parameters.(types.GXStructure)
		if !ok || len(tmp) < 2 {
			e.Error = enums.ErrorCodeInconsistentClass
			return nil, nil
		}
		id, err := toUint32(tmp[0])
		if err != nil {
			e.Error = enums.ErrorCodeInconsistentClass
			return nil, nil
		}
		key, ok := tmp[1].([]byte)
		if !ok {
			e.Error = enums.ErrorCodeInconsistentClass
			return nil, nil
		}
		if g.Keys == nil {
			g.Keys = make(map[uint32][]byte)
		}
		g.Keys[id] = append([]byte(nil), key...)
	case 3:
		id, err := toUint32(e.Parameters)
		if err != nil {
			e.Error = enums.ErrorCodeInconsistentClass
			return nil, nil
		}
		delete(g.Keys, id)
	default:
		e.Error = enums.ErrorCodeInconsistentClass
	}
	return nil, nil
}

// GetAttributeIndexToRead returns readable attributes needing refresh.
func (g *GXDLMSNtpSetup) GetAttributeIndexToRead(all bool) []int {
	var a []int
	if all || g.LogicalName() == "" {
		a = append(a, 1)
	}
	for i := 2; i <= 7; i++ {
		if all || g.CanRead(i) {
			a = append(a, i)
		}
	}
	return a
}

// GetNames returns localized attribute names.
func (g *GXDLMSNtpSetup) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "AuditNtpSetupAttributeLogicalName", "AuditNtpSetupAttributeActivated", "AuditNtpSetupAttributeServerAddress", "AuditNtpSetupAttributePort", "AuditNtpSetupAttributeAuthentication", "AuditNtpSetupAttributeKeys", "AuditNtpSetupAttributeClientKey")
}

// GetMethodNames returns localized action names.
func (g *GXDLMSNtpSetup) GetMethodNames() []string {
	return cosemNames(&g.GXDLMSObject, "AuditNtpSetupMethodSynchronize", "AuditNtpSetupMethodAddauthenticationkey", "AuditNtpSetupMethodDeleteauthenticationkey")
}

// GetAttributeCount returns the supported attribute count.
func (g *GXDLMSNtpSetup) GetAttributeCount() int { return 7 }

// GetMethodCount returns the supported method count.
func (g *GXDLMSNtpSetup) GetMethodCount() int { return 3 }

// GetDataType returns the protocol attribute type.
func (g *GXDLMSNtpSetup) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1:
		return enums.DataTypeOctetString, nil
	case 2:
		return enums.DataTypeBoolean, nil
	case 3:
		return enums.DataTypeOctetString, nil
	case 4:
		return enums.DataTypeUint16, nil
	case 5:
		return enums.DataTypeEnum, nil
	case 6:
		return enums.DataTypeArray, nil
	case 7:
		return enums.DataTypeOctetString, nil
	default:
		return enums.DataTypeNone, dlmserrors.ErrInvalidAttributeIndex
	}
}

// GetValue reads a protocol attribute.
func (g *GXDLMSNtpSetup) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		return g.Activated, nil
	case 3:
		return g.ServerAddress, nil
	case 4:
		return g.Port, nil
	case 5:
		return uint8(g.Authentication), nil
	case 6:
		bb := types.NewGXByteBuffer()
		if err := bb.SetUint8(uint8(enums.DataTypeArray)); err != nil {
			return nil, err
		}
		keys := make([]uint32, 0, len(g.Keys))
		for k := range g.Keys {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
		if err := types.SetObjectCount(len(keys), bb); err != nil {
			return nil, err
		}
		for _, id := range keys {
			key := g.Keys[id]
			if err := bb.SetUint8(uint8(enums.DataTypeStructure)); err != nil {
				return nil, err
			}
			if err := bb.SetUint8(2); err != nil {
				return nil, err
			}
			if err := bb.SetUint8(uint8(enums.DataTypeUint32)); err != nil {
				return nil, err
			}
			if err := bb.SetUint32(id); err != nil {
				return nil, err
			}
			if err := bb.SetUint8(uint8(enums.DataTypeOctetString)); err != nil {
				return nil, err
			}
			if err := types.SetObjectCount(len(key), bb); err != nil {
				return nil, err
			}
			if err := bb.Set(key); err != nil {
				return nil, err
			}
		}
		return bb.Array(), nil
	case 7:
		return g.ClientKey, nil
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, nil
	}
}

// SetValue validates and assigns an attribute.
func (g *GXDLMSNtpSetup) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (retErr error) {
	defer func() {
		if retErr != nil && e.Error == 0 {
			e.Error = enums.ErrorCodeUnmatchedType
		}
	}()
	if e.Index == 1 {
		return cosemSetLogicalName(&g.GXDLMSObject, e)
	}
	var err error
	switch e.Index {
	case 2:
		var v bool
		v, err = lpwanDecode[bool](e.Value)
		if err == nil {
			g.Activated = v
		}
	case 3:
		switch v := e.Value.(type) {
		case nil:
			g.ServerAddress = ""
		case string:
			g.ServerAddress = v
		case []byte:
			g.ServerAddress = string(v)
		default:
			err = errLPWANInvalidValue
		}
	case 4, 5:
		bits := 8
		if e.Index == 4 {
			bits = 16
		}
		var n uint64
		n, err = cosemUint(e.Value, bits)
		if err == nil {
			if e.Index == 4 {
				g.Port = uint16(n)
			} else {
				g.Authentication = enums.NtpAuthenticationMethod(n)
			}
		}
	case 6:
		var rows []any
		rows, err = cosemArray(e.Value)
		keys := make(map[uint32][]byte, len(rows))
		if err == nil {
			for _, row := range rows {
				a, x := cosemStructure(row, 2)
				if x != nil {
					err = x
					break
				}
				id, x := cosemUint(a[0], 32)
				if x != nil {
					err = x
					break
				}
				key, x := cosemBytes(a[1])
				if x != nil {
					err = x
					break
				}
				keys[uint32(id)] = key
			}
			if err == nil {
				g.Keys = keys
			}
		}
	case 7:
		var key []byte
		key, err = cosemBytes(e.Value)
		if err == nil {
			g.ClientKey = key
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

// Load restores the C# XML state.
func (g *GXDLMSNtpSetup) Load(reader *GXXmlReader) error {
	var err error
	activated, err := reader.ReadElementContentAsInt("Activated", 1)
	if err != nil {
		return err
	}
	g.Activated = activated != 0
	g.ServerAddress, err = reader.ReadElementContentAsString("ServerAddress", "")
	if err != nil {
		return err
	}
	g.Port, err = reader.ReadElementContentAsUInt16("Port", 0)
	if err != nil {
		return err
	}
	auth, err := reader.ReadElementContentAsInt("Authentication", 0)
	if err != nil {
		return err
	}
	g.Authentication = enums.NtpAuthenticationMethod(auth)
	g.Keys = map[uint32][]byte{}
	ok, err := reader.IsStartElementNamed("Keys", true)
	if err != nil {
		return err
	}
	if ok {
		for {
			ok, err = reader.IsStartElementNamed("Item", true)
			if err != nil {
				return err
			}
			if !ok {
				break
			}
			id, err := reader.ReadElementContentAsUInt32("ID", 0)
			if err != nil {
				return err
			}
			keyHex, err := reader.ReadElementContentAsString("Key", "")
			if err != nil {
				return err
			}
			g.Keys[id] = types.HexToBytes(keyHex)
		}
		if err = reader.ReadEndElement("Keys"); err != nil {
			return err
		}
	}
	clientKeyHex, err := reader.ReadElementContentAsString("ClientKey", "")
	if err != nil {
		return err
	}
	g.ClientKey = types.HexToBytes(clientKeyHex)
	return nil
}

// Save persists the C# XML state.
func (g *GXDLMSNtpSetup) Save(writer *GXXmlWriter) error {
	if err := writer.WriteElementStringBool("Activated", g.Activated); err != nil {
		return err
	}
	if err := writer.WriteElementString("ServerAddress", g.ServerAddress); err != nil {
		return err
	}
	if err := writer.WriteElementString("Port", g.Port); err != nil {
		return err
	}
	if err := writer.WriteElementString("Authentication", int(g.Authentication)); err != nil {
		return err
	}
	if err := writer.WriteStartElement("Keys"); err != nil {
		return err
	}
	keys := make([]uint32, 0, len(g.Keys))
	for k := range g.Keys {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	for _, id := range keys {
		if err := writer.WriteStartElement("Item"); err != nil {
			return err
		}
		if err := writer.WriteElementString("ID", id); err != nil {
			return err
		}
		if err := writer.WriteElementString("Key", types.ToHex(g.Keys[id], false)); err != nil {
			return err
		}
		if err := writer.WriteEndElement(); err != nil {
			return err
		}
	}
	if err := writer.WriteEndElement(); err != nil {
		return err
	}
	return writer.WriteElementString("ClientKey", types.ToHex(g.ClientKey, false))
}

// PostLoad resolves loaded object references.
func (g *GXDLMSNtpSetup) PostLoad(reader *GXXmlReader) error { return nil }

// GetValues returns attributes in normative order.
func (g *GXDLMSNtpSetup) GetValues() []any {
	return []any{
		g.LogicalName(),
		g.Activated,
		g.ServerAddress,
		g.Port,
		g.Authentication,
		g.Keys,
		g.ClientKey,
	}
}

// Synchronize synchronizes time of the server with NTP server.
func (g *GXDLMSNtpSetup) Synchronize(client IGXDLMSClient) ([][]byte, error) {
	return client.Method(g, 1, int8(0), enums.DataTypeInt8)
}

// AddAuthenticationKey adds a symmetric authentication key.
func (g *GXDLMSNtpSetup) AddAuthenticationKey(client IGXDLMSClient, id uint32, key []byte) ([][]byte, error) {
	bb := types.NewGXByteBuffer()
	if err := bb.SetUint8(uint8(enums.DataTypeStructure)); err != nil {
		return nil, err
	}
	if err := bb.SetUint8(2); err != nil {
		return nil, err
	}
	if err := bb.SetUint8(uint8(enums.DataTypeUint32)); err != nil {
		return nil, err
	}
	if err := bb.SetUint32(id); err != nil {
		return nil, err
	}
	if err := bb.SetUint8(uint8(enums.DataTypeOctetString)); err != nil {
		return nil, err
	}
	if err := types.SetObjectCount(len(key), bb); err != nil {
		return nil, err
	}
	if err := bb.Set(key); err != nil {
		return nil, err
	}
	return client.Method(g, 2, bb.Array(), enums.DataTypeStructure)
}

// DeleteAuthenticationKey removes a symmetric authentication key.
func (g *GXDLMSNtpSetup) DeleteAuthenticationKey(client IGXDLMSClient, id uint32) ([][]byte, error) {
	return client.Method(g, 3, id, enums.DataTypeUint32)
}

// GetDataTypeByValue infers the protocol type of an authentication-key value.
func (g *GXDLMSNtpSetup) GetDataTypeByValue(value any) (enums.DataType, error) {
	if value == nil {
		return enums.DataTypeNone, nil
	}
	return internal.GetDLMSDataType(reflect.TypeOf(value))
}

// NewGXDLMSNtpSetup creates a new NTP setup object instance.
func NewGXDLMSNtpSetup(ln string, sn int16) (*GXDLMSNtpSetup, error) {
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSNtpSetup{
		GXDLMSObject: GXDLMSObject{
			objectType:  enums.ObjectTypeNtpSetup,
			logicalName: ln,
			ShortName:   sn,
		},
		Port: 123,
		Keys: map[uint32][]byte{},
	}, nil
}

// GetMaxSupportedVersion returns the highest implemented interface version.
func (g *GXDLMSNtpSetup) GetMaxSupportedVersion() int { return 0 }
