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

package manufacturersettings

import (
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/Gurux/gxdlms-go/enums"
)

// HDLCAddressType identifies the addressing scheme stored in an OBX profile.
type HDLCAddressType uint8

const (
	// HDLCAddressDefault uses fixed logical and physical addresses.
	HDLCAddressDefault HDLCAddressType = iota
	// HDLCAddressSerialNumber derives an address from the meter serial number.
	HDLCAddressSerialNumber
	// HDLCAddressCustom selects the manufacturer formula.
	HDLCAddressCustom
)

// GXServerAddress holds one server addressing option. Formula is kept as
// metadata and is never executed while reading a profile.
type GXServerAddress struct {
	Selected                              bool
	HDLCAddress                           HDLCAddressType
	Formula                               string
	Size, PhysicalAddress, LogicalAddress int
}

// GXAuthentication associates a client address with an authentication mode.
// Password contains decoded bytes and should be treated as confidential.
type GXAuthentication struct {
	Name          string
	Selected      bool
	Type          enums.Authentication
	ClientAddress int
	Password      []byte
}

// GXManufacturer stores connection defaults and OBIS overrides for one meter
// manufacturer. Keys and system titles are decoded from OBX base64 fields.
type GXManufacturer struct {
	Identification, Name, WebAddress, Info               string
	UseLogicalNameReferencing, UseIEC47, ForceInactivity bool
	StartProtocol, InactivityMode                        string
	// KeepAliveInterval is the interval in milliseconds.
	KeepAliveInterval                                                 int
	Standard                                                          enums.Standard
	Security                                                          enums.Security
	SystemTitle, ServerSystemTitle, BlockCipherKey, AuthenticationKey []byte
	Settings                                                          []GXAuthentication
	ServerSettings                                                    []GXServerAddress
	OBISCodes                                                         GXOBISCodeCollection
	SupportedInterfaces                                               []enums.InterfaceType
}

// Authentication returns the first matching option or nil.
func (m *GXManufacturer) Authentication(mode enums.Authentication) *GXAuthentication {
	for i := range m.Settings {
		if m.Settings[i].Type == mode {
			return &m.Settings[i]
		}
	}
	return nil
}

// Server returns the first matching server address or nil.
func (m *GXManufacturer) Server(kind HDLCAddressType) *GXServerAddress {
	for i := range m.ServerSettings {
		if m.ServerSettings[i].HDLCAddress == kind {
			return &m.ServerSettings[i]
		}
	}
	return nil
}

// GXManufacturerCollection retains the file order of local manufacturer profiles.
type GXManufacturerCollection []*GXManufacturer

// Find returns the first case-insensitive identification match or nil.
func (all GXManufacturerCollection) Find(id string) *GXManufacturer {
	for _, m := range all {
		if m != nil && strings.EqualFold(m.Identification, id) {
			return m
		}
	}
	return nil
}

// LoadManufacturers reads the OBX files in dir in filename order. It stops
// at the first unreadable or malformed file and returns no partial collection.
func LoadManufacturers(dir string) (GXManufacturerCollection, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var all GXManufacturerCollection
	for _, entry := range entries {
		if !entry.Type().IsRegular() || !strings.EqualFold(filepath.Ext(entry.Name()), ".obx") {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		m, err := ReadManufacturer(bytes.NewReader(data))
		if err != nil {
			return nil, &os.PathError{Op: "decode", Path: path, Err: err}
		}
		all = append(all, m)
	}
	return all, nil
}

type obxProfile struct {
	XMLName                                                                     xml.Name `xml:"GXManufacturer"`
	Identification, Name, WebAddress, Info                                      string
	UseLN, UseIEC47, ForceInactivity                                            bool
	StartProtocol, InactivityMode                                               string
	KeepAliveInterval                                                           int
	Standard                                                                    enums.Standard
	Security, SystemTitle, ServerSystemTitle, BlockCipherKey, AuthenticationKey string
	Interfaces                                                                  []string          `xml:"SupporterdInterfaces>InterfaceType"`
	Servers                                                                     []GXServerAddress `xml:"ServerSettings>GXServerAddress"`
	Clients                                                                     []struct {
		Name, Type, Password string
		Selected             bool
		ClientID             *int
		ClientAddress        int
	} `xml:"Settings>GXAuthentication"`
	Codes []struct {
		LogicalName, Description string
		ObjectType               enums.ObjectType
		Append                   bool
		Version                  uint8
		Attributes               []struct {
			Name, Type, UIType, Xml string
			Index                   int
			Access                  enums.AccessMode
			AccessSelector          uint8
			Values                  GXObisValueItemCollection `xml:"Values>GXObisValueItem"`
		} `xml:"Attributes>GXDLMSAttributeSettings"`
	} `xml:"ObisCodes>GXObisCode"`
}

// ReadManufacturer decodes one OBX profile without closing r. It returns
// XML, base64 or enum conversion errors and applies Java defaults for omitted fields.
func ReadManufacturer(r io.Reader) (*GXManufacturer, error) {
	src := obxProfile{StartProtocol: "IEC", InactivityMode: "KeepAlive", KeepAliveInterval: 40000}
	if err := xml.NewDecoder(r).Decode(&src); err != nil {
		return nil, err
	}
	m := &GXManufacturer{Identification: src.Identification, Name: src.Name, WebAddress: src.WebAddress, Info: src.Info, UseLogicalNameReferencing: src.UseLN, UseIEC47: src.UseIEC47, ForceInactivity: src.ForceInactivity, StartProtocol: src.StartProtocol, InactivityMode: src.InactivityMode, KeepAliveInterval: src.KeepAliveInterval, Standard: src.Standard, ServerSettings: src.Servers}
	if src.Security != "" {
		v, err := enums.SecurityParse(src.Security)
		if err != nil {
			return nil, err
		}
		m.Security = v
	}
	for _, name := range src.Interfaces {
		v, err := enums.InterfaceTypeParse(name)
		if err != nil {
			return nil, err
		}
		m.SupportedInterfaces = append(m.SupportedInterfaces, v)
	}
	for _, field := range []struct {
		raw string
		dst *[]byte
	}{
		{src.SystemTitle, &m.SystemTitle}, {src.ServerSystemTitle, &m.ServerSystemTitle}, {src.BlockCipherKey, &m.BlockCipherKey}, {src.AuthenticationKey, &m.AuthenticationKey},
	} {
		if field.raw != "" {
			v, err := base64.StdEncoding.DecodeString(strings.TrimSpace(field.raw))
			if err != nil {
				return nil, err
			}
			*field.dst = v
		}
	}
	for _, a := range src.Clients {
		mode := enums.Authentication(enums.AuthenticationNone)
		if a.Type != "" {
			v, err := enums.AuthenticationParse(a.Type)
			if err != nil {
				return nil, err
			}
			mode = v
		}
		pw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(a.Password))
		if err != nil {
			return nil, err
		}
		if a.ClientID != nil {
			a.ClientAddress = *a.ClientID
		}
		m.Settings = append(m.Settings, GXAuthentication{Name: a.Name, Selected: a.Selected, Type: mode, ClientAddress: a.ClientAddress, Password: pw})
	}
	for _, code := range src.Codes {
		item := NewGXOBISCode(code.LogicalName, code.ObjectType, code.Description)
		item.Append = code.Append
		item.Version = code.Version
		for _, a := range code.Attributes {
			attr := &GXDLMSAttributeSettings{Name: a.Name, Index: a.Index, Xml: a.Xml, Access: a.Access, AccessSelector: a.AccessSelector, Values: a.Values}
			if a.Type != "" {
				dt, err := enums.DataTypeParse(a.Type)
				if err != nil {
					return nil, err
				}
				attr.SetType(dt)
			}
			if a.UIType != "" {
				dt, err := enums.DataTypeParse(a.UIType)
				if err != nil {
					return nil, err
				}
				attr.UIType = dt
			}
			item.Attributes = append(item.Attributes, attr)
		}
		for _, a := range item.Attributes {
			a.Parent = item.Attributes
		}
		m.OBISCodes = append(m.OBISCodes, item)
	}
	return m, nil
}
