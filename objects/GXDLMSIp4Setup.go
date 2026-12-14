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
	"encoding/binary"
	"fmt"
	"net"

	"github.com/Gurux/gxdlms-go/dlmserrors"
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
)

// GXDLMSIp4Setup models the COSEM scheduling or network interface.
type GXDLMSIp4Setup struct {
	GXDLMSObject

	// DataLinkLayerReference stores the data link layer reference protocol value.
	DataLinkLayerReference string
	// IPAddress stores the ipaddress protocol value.
	IPAddress net.IP
	// MulticastIPAddress stores the multicast ipaddress protocol value.
	MulticastIPAddress []net.IP
	// IPOptions stores the ipoptions protocol value.
	IPOptions []GXDLMSIp4SetupIpOption
	// SubnetMask stores the subnet mask protocol value.
	SubnetMask net.IP
	// GatewayIPAddress stores the gateway ipaddress protocol value.
	GatewayIPAddress net.IP
	// UseDHCP stores the use dhcp protocol value.
	UseDHCP bool
	// PrimaryDNSAddress stores the primary dnsaddress protocol value.
	PrimaryDNSAddress net.IP
	// SecondaryDNSAddress stores the secondary dnsaddress protocol value.
	SecondaryDNSAddress net.IP
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSIp4Setup) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// Invoke invokes method.
func (g *GXDLMSIp4Setup) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// GetAttributeIndexToRead returns the collection of attributes to read.
func (g *GXDLMSIp4Setup) GetAttributeIndexToRead(all bool) []int {
	var attributes []int
	if all || g.LogicalName() == "" {
		attributes = append(attributes, 1)
	}
	if all || !g.IsRead(2) {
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
	if all || !g.IsRead(8) {
		attributes = append(attributes, 8)
	}
	if all || g.CanRead(9) {
		attributes = append(attributes, 9)
	}
	if all || g.CanRead(10) {
		attributes = append(attributes, 10)
	}
	return attributes
}

// GetNames returns the names of attribute indexes.
func (g *GXDLMSIp4Setup) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "AuditIp4SetupAttributeLogicalName", "AuditIp4SetupAttributeDataLinkLayerReference", "AuditIp4SetupAttributeIPAddress", "AuditIp4SetupAttributeMulticastIPAddress", "AuditIp4SetupAttributeIPOptions", "AuditIp4SetupAttributeSubnetMask", "AuditIp4SetupAttributeGatewayIPAddress", "AuditIp4SetupAttributeUseDHCP", "AuditIp4SetupAttributePrimaryDNSAddress", "AuditIp4SetupAttributeSecondaryDNSAddress")
}

// GetMethodNames returns the names of method indexes.
func (g *GXDLMSIp4Setup) GetMethodNames() []string {
	return cosemNames(&g.GXDLMSObject, "AuditIp4SetupMethodAddmcIPaddress", "AuditIp4SetupMethodDeletemcIPaddress", "AuditIp4SetupMethodGetnbofmcIPaddresses")
}

// GetAttributeCount returns the amount of attributes.
func (g *GXDLMSIp4Setup) GetAttributeCount() int {
	return 10
}

// GetMethodCount returns the amount of methods.
func (g *GXDLMSIp4Setup) GetMethodCount() int {
	return 3
}

// GetValues returns an array containing the COSEM object's attribute values.
func (g *GXDLMSIp4Setup) GetValues() []any {
	return []any{
		g.LogicalName(),
		g.DataLinkLayerReference,
		ip4StringOrEmpty(g.IPAddress),
		g.MulticastIPAddress,
		g.IPOptions,
		ip4StringOrEmpty(g.SubnetMask),
		ip4StringOrEmpty(g.GatewayIPAddress),
		g.UseDHCP,
		ip4StringOrEmpty(g.PrimaryDNSAddress),
		ip4StringOrEmpty(g.SecondaryDNSAddress),
	}
}

// GetDataType returns the data type of selected attribute index.
func (g *GXDLMSIp4Setup) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1, 2:
		return enums.DataTypeOctetString, nil
	case 3, 6, 7, 9, 10:
		return enums.DataTypeUint32, nil
	case 4, 5:
		return enums.DataTypeArray, nil
	case 8:
		return enums.DataTypeBoolean, nil
	default:
		return 0, dlmserrors.ErrInvalidAttributeIndex
	}
}

// GetValue returns the value of given attribute.
func (g *GXDLMSIp4Setup) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		return helpers.LogicalNameToBytes(g.DataLinkLayerReference)
	case 3:
		return ip4ToUint32(g.IPAddress), nil
	case 4:
		data := types.NewGXByteBuffer()
		if err := data.SetUint8(uint8(enums.DataTypeArray)); err != nil {
			return nil, err
		}
		if err := types.SetObjectCount(len(g.MulticastIPAddress), data); err != nil {
			return nil, err
		}
		for _, it := range g.MulticastIPAddress {
			if err := internal.SetData(settings, data, enums.DataTypeUint32, ip4ToUint32(it)); err != nil {
				return nil, err
			}
		}
		return data.Array(), nil
	case 5:
		data := types.NewGXByteBuffer()
		if err := data.SetUint8(uint8(enums.DataTypeArray)); err != nil {
			return nil, err
		}
		if err := types.SetObjectCount(len(g.IPOptions), data); err != nil {
			return nil, err
		}
		for _, it := range g.IPOptions {
			if err := data.SetUint8(uint8(enums.DataTypeStructure)); err != nil {
				return nil, err
			}
			if err := data.SetUint8(3); err != nil {
				return nil, err
			}
			if err := internal.SetData(settings, data, enums.DataTypeUint8, uint8(it.Type())); err != nil {
				return nil, err
			}
			if err := internal.SetData(settings, data, enums.DataTypeUint8, it.Length); err != nil {
				return nil, err
			}
			if err := internal.SetData(settings, data, enums.DataTypeOctetString, it.Data); err != nil {
				return nil, err
			}
		}
		return data.Array(), nil
	case 6:
		return ip4ToUint32(g.SubnetMask), nil
	case 7:
		return ip4ToUint32(g.GatewayIPAddress), nil
	case 8:
		return g.UseDHCP, nil
	case 9:
		return ip4ToUint32(g.PrimaryDNSAddress), nil
	case 10:
		return ip4ToUint32(g.SecondaryDNSAddress), nil
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, nil
	}
}

// SetValue sets value of given attribute.
func (g *GXDLMSIp4Setup) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (retErr error) {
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
		var ln string
		ln, err = helpers.ToLogicalName(e.Value)
		if err == nil {
			g.DataLinkLayerReference = ln
		}
	case 3, 6, 7, 9, 10:
		var ip net.IP
		switch e.Value.(type) {
		case nil, net.IP, string, []byte, *types.GXByteBuffer:
			ip, err = toIPv4(e.Value)
		default:
			var n uint64
			n, err = cosemUint(e.Value, 32)
			if err == nil {
				ip = uint32ToIP4(uint32(n))
			}
		}
		if err == nil {
			switch e.Index {
			case 3:
				g.IPAddress = ip
			case 6:
				g.SubnetMask = ip
			case 7:
				g.GatewayIPAddress = ip
			case 9:
				g.PrimaryDNSAddress = ip
			case 10:
				g.SecondaryDNSAddress = ip
			}
		}
	case 4:
		var rows []any
		rows, err = cosemArray(e.Value)
		items := make([]net.IP, 0, len(rows))
		if err == nil {
			for _, row := range rows {
				var ip net.IP
				switch row.(type) {
				case net.IP, string, []byte:
					ip, err = toIPv4(row)
				default:
					var n uint64
					n, err = cosemUint(row, 32)
					if err == nil {
						ip = uint32ToIP4(uint32(n))
					}
				}
				if err != nil {
					break
				}
				items = append(items, ip)
			}
			if err == nil {
				g.MulticastIPAddress = items
			}
		}
	case 5:
		var rows []any
		rows, err = cosemArray(e.Value)
		items := make([]GXDLMSIp4SetupIpOption, 0, len(rows))
		if err == nil {
			for _, row := range rows {
				a, x := cosemStructure(row, 3)
				if x != nil {
					err = x
					break
				}
				typ, x := cosemUint(a[0], 8)
				if x != nil {
					err = x
					break
				}
				length, x := cosemUint(a[1], 8)
				if x != nil {
					err = x
					break
				}
				data, x := cosemBytes(a[2])
				if x != nil {
					err = x
					break
				}
				it := GXDLMSIp4SetupIpOption{Length: uint8(length), Data: data}
				if x = it.SetType(enums.IP4SetupIPOptionType(typ)); x != nil {
					err = x
					break
				}
				items = append(items, it)
			}
			if err == nil {
				g.IPOptions = items
			}
		}
	case 8:
		var v bool
		v, err = lpwanDecode[bool](e.Value)
		if err == nil {
			g.UseDHCP = v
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
func (g *GXDLMSIp4Setup) Load(reader *GXXmlReader) error {
	var err error
	g.DataLinkLayerReference, err = reader.ReadElementContentAsString("DataLinkLayerReference", "")
	if err != nil {
		return err
	}

	if str, err := reader.ReadElementContentAsString("IPAddress", ""); err != nil {
		return err
	} else {
		g.IPAddress = parseIPv4String(str)
	}

	mc := make([]net.IP, 0)
	if ok, err := reader.IsStartElementNamed("MulticastIPAddress", true); err != nil {
		return err
	} else if ok {
		for {
			ok, err = reader.IsStartElementNamed("Value", false)
			if err != nil {
				return err
			}
			if !ok {
				break
			}
			v, err := reader.ReadElementContentAsString("Value", "")
			if err != nil {
				return err
			}
			mc = append(mc, parseIPv4String(v))
		}
		if err := reader.ReadEndElement("MulticastIPAddress"); err != nil {
			return err
		}
	}
	g.MulticastIPAddress = mc

	opts := make([]GXDLMSIp4SetupIpOption, 0)
	if ok, err := reader.IsStartElementNamed("IPOptions", true); err != nil {
		return err
	} else if ok {
		for {
			itemFound := false
			if itemFound, err = reader.IsStartElementNamed("IPOption", true); err != nil {
				return err
			}
			if !itemFound {
				if itemFound, err = reader.IsStartElementNamed("IPOptions", true); err != nil {
					return err
				}
			}
			if !itemFound {
				break
			}
			item := GXDLMSIp4SetupIpOption{}
			typeValue, err := reader.ReadElementContentAsInt("Type", 0)
			if err != nil {
				return err
			}
			_ = item.SetType(enums.IP4SetupIPOptionType(typeValue))
			length, err := reader.ReadElementContentAsInt("Length", 0)
			if err != nil {
				return err
			}
			item.Length = uint8(length)
			hex, err := reader.ReadElementContentAsString("Data", "")
			if err != nil {
				return err
			}
			item.Data = types.HexToBytes(hex)
			opts = append(opts, item)
		}
		if err := reader.ReadEndElement("IPOptions"); err != nil {
			return err
		}
	}
	g.IPOptions = opts

	if str, err := reader.ReadElementContentAsString("SubnetMask", ""); err != nil {
		return err
	} else {
		g.SubnetMask = parseIPv4String(str)
	}
	if str, err := reader.ReadElementContentAsString("GatewayIPAddress", ""); err != nil {
		return err
	} else {
		g.GatewayIPAddress = parseIPv4String(str)
	}
	if v, err := reader.ReadElementContentAsBool("UseDHCP", false); err != nil {
		return err
	} else {
		g.UseDHCP = v
	}
	if str, err := reader.ReadElementContentAsString("PrimaryDNSAddress", ""); err != nil {
		return err
	} else {
		g.PrimaryDNSAddress = parseIPv4String(str)
	}
	if str, err := reader.ReadElementContentAsString("SecondaryDNSAddress", ""); err != nil {
		return err
	} else {
		g.SecondaryDNSAddress = parseIPv4String(str)
	}
	return nil
}

// Save saves object content to XML.
func (g *GXDLMSIp4Setup) Save(writer *GXXmlWriter) error {
	if err := writer.WriteElementString("DataLinkLayerReference", g.DataLinkLayerReference); err != nil {
		return err
	}
	if err := writer.WriteElementString("IPAddress", ip4StringOrZero(g.IPAddress)); err != nil {
		return err
	}
	if err := writer.WriteStartElement("MulticastIPAddress"); err != nil {
		return err
	}
	for _, it := range g.MulticastIPAddress {
		if err := writer.WriteElementString("Value", ip4StringOrZero(it)); err != nil {
			return err
		}
	}
	if err := writer.WriteEndElement(); err != nil {
		return err
	}

	if err := writer.WriteStartElement("IPOptions"); err != nil {
		return err
	}
	for _, it := range g.IPOptions {
		if err := writer.WriteStartElement("IPOption"); err != nil {
			return err
		}
		if err := writer.WriteElementString("Type", int(it.Type())); err != nil {
			return err
		}
		if err := writer.WriteElementString("Length", it.Length); err != nil {
			return err
		}
		if err := writer.WriteElementString("Data", types.ToHex(it.Data, false)); err != nil {
			return err
		}
		if err := writer.WriteEndElement(); err != nil {
			return err
		}
	}
	if err := writer.WriteEndElement(); err != nil {
		return err
	}

	if err := writer.WriteElementString("SubnetMask", ip4StringOrZero(g.SubnetMask)); err != nil {
		return err
	}
	if err := writer.WriteElementString("GatewayIPAddress", ip4StringOrZero(g.GatewayIPAddress)); err != nil {
		return err
	}
	if err := writer.WriteElementString("UseDHCP", g.UseDHCP); err != nil {
		return err
	}
	if err := writer.WriteElementString("PrimaryDNSAddress", ip4StringOrZero(g.PrimaryDNSAddress)); err != nil {
		return err
	}
	if err := writer.WriteElementString("SecondaryDNSAddress", ip4StringOrZero(g.SecondaryDNSAddress)); err != nil {
		return err
	}
	return nil
}

// PostLoad handles actions after Load.
func (g *GXDLMSIp4Setup) PostLoad(reader *GXXmlReader) error {
	return nil
}

func ip4ToUint32(value net.IP) uint32 {
	if value == nil {
		return 0
	}
	ip := value.To4()
	if ip == nil {
		return 0
	}
	return binary.BigEndian.Uint32(ip)
}

func uint32ToIP4(value uint32) net.IP {
	if value == 0 {
		return net.IPv4zero
	}
	buff := make([]byte, 4)
	binary.BigEndian.PutUint32(buff, value)
	return net.IP(buff)
}

func parseIPv4String(value string) net.IP {
	if value == "" {
		return net.IPv4zero
	}
	if ip := net.ParseIP(value); ip != nil {
		if ip4 := ip.To4(); ip4 != nil {
			return ip4
		}
	}
	return net.IPv4zero
}

func ip4StringOrEmpty(value net.IP) string {
	if value == nil {
		return ""
	}
	if ip := value.To4(); ip != nil {
		return ip.String()
	}
	return ""
}

func ip4StringOrZero(value net.IP) string {
	if value == nil {
		return net.IPv4zero.String()
	}
	if ip := value.To4(); ip != nil {
		return ip.String()
	}
	return net.IPv4zero.String()
}

func toIPv4(value any) (net.IP, error) {
	switch v := value.(type) {
	case nil:
		return nil, nil
	case net.IP:
		if ip := v.To4(); ip != nil {
			return ip, nil
		}
		return nil, fmt.Errorf("invalid IPv4 address")
	case string:
		if v == "" {
			return nil, nil
		}
		ip := net.ParseIP(v)
		if ip == nil || ip.To4() == nil {
			return nil, fmt.Errorf("invalid IPv4 address: %s", v)
		}
		return ip.To4(), nil
	case []byte:
		if len(v) == 0 {
			return nil, nil
		}
		if len(v) == 4 {
			return net.IP(v), nil
		}
		if ip := net.ParseIP(string(v)); ip != nil && ip.To4() != nil {
			return ip.To4(), nil
		}
		return nil, fmt.Errorf("invalid IPv4 byte length: %d", len(v))
	case *types.GXByteBuffer:
		return toIPv4(v.Array())
	default:
		u32, err := toUint32(v)
		if err != nil {
			return nil, err
		}
		return uint32ToIP4(u32), nil
	}
}

// NewGXDLMSIp4Setup creates a new Ip4 setup object instance.
func NewGXDLMSIp4Setup(ln string, sn int16) (*GXDLMSIp4Setup, error) {
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSIp4Setup{
		GXDLMSObject: GXDLMSObject{
			objectType:  enums.ObjectTypeIP4Setup,
			logicalName: ln,
			ShortName:   sn,
		},
	}, nil
}

// GetMaxSupportedVersion returns the highest implemented interface version.
func (g *GXDLMSIp4Setup) GetMaxSupportedVersion() int { return 0 }
