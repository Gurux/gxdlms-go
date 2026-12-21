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
	"context"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/objects"
	"github.com/Gurux/gxdlms-go/secure"
	"github.com/Gurux/gxdlms-go/types"
)

// MeterConfiguration is the generated meter's typed provisioning boundary.
type MeterConfiguration struct {
	// ConfigureAssociation applies per-client options after a matching SAP is found.
	ConfigureAssociation func(*GXDLMSServer, int)
	// SecuritySuite selects the cipher and Security Setup suite. The zero value selects suite 0.
	SecuritySuite enums.SecuritySuite

	PersistSettings, UseAccess, UseGeneralBlockTransfer bool
	SendPDU                                             uint16
	FirmwareEnabled                                     bool
	ImageBlockSize, ImageSlotSize                       uint32
	// CreateObjects supplies the meter inventory, reusing cached objects across sessions.
	CreateObjects func(map[string]objects.IGXDLMSBase) ([]objects.IGXDLMSBase, error)
	// Configure sets up roles, native attributes and access rights after CreateObjects.
	Configure                                                  func(*MeterBuilder)
	ServerTitle, ClientTitle, BlockKey, AuthenticationKey, KEK string
	MaxPDU                                                     uint16
	MaxInfoTX, MaxInfoRX                                       uint16
}

// MeterState represents the meter state.
type MeterState struct {
	activeRole                   *objects.GXDLMSAssociationLogicalName
	saved                        map[string]map[string]string
	clocks                       map[string]meterClock
	Gate                         sync.Mutex
	objects                      map[string]objects.IGXDLMSBase
	serverCounter, clientCounter uint32
	config                       MeterConfiguration
}

// NewMeterState creates a meter state. It rejects unsupported suites and invalid counter files.
func NewMeterState(config MeterConfiguration) (*MeterState, error) {
	if config.SecuritySuite < enums.SecuritySuite0 || config.SecuritySuite > enums.SecuritySuite2 {
		return nil, fmt.Errorf("unsupported security suite %d", config.SecuritySuite)
	}
	m := &MeterState{objects: map[string]objects.IGXDLMSBase{}, config: config, serverCounter: 600000000, clientCounter: 1}
	b, err := os.ReadFile("meter-go-counters.bin")
	if err == nil {
		if len(b) != 12 || binary.LittleEndian.Uint32(b) != 0x4758474f {
			return nil, fmt.Errorf("invalid counter file")
		}
		m.serverCounter = binary.LittleEndian.Uint32(b[4:])
		m.clientCounter = binary.LittleEndian.Uint32(b[8:])
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	if err := m.loadSettings(); err != nil {
		return nil, err
	}
	return m, nil
}
func meterHex(value string) []byte {
	b, err := hex.DecodeString(value)
	if err != nil {
		panic(err)
	}
	return b
}

// NewServer creates an independent session sharing this meter's COSEM objects.
// ServerTitle may be omitted when no association uses message protection or
// authentication requiring a system title. Invalid titles return an error.
func (m *MeterState) NewServer(transport enums.InterfaceType) (*GXDLMSServer, error) {
	g := NewGXDLMSServer(transport)
	g.ExpectedClientTitle = meterHex(m.config.ClientTitle)
	g.maximumInfoTX = m.config.MaxInfoTX
	g.maximumInfoRX = m.config.MaxInfoRX
	s := g.Settings
	c := m.config
	cipher := &secure.GXCiphering{}
	if err := cipher.SetSecuritySuite(c.SecuritySuite); err != nil {
		return nil, err
	}
	s.Cipher = cipher
	if c.ServerTitle != "" {
		title, err := hex.DecodeString(c.ServerTitle)
		if err != nil {
			return nil, fmt.Errorf("invalid server system title: %w", err)
		}
		if err := cipher.SetSystemTitle(title); err != nil {
			return nil, err
		}
	}
	if err := cipher.SetBlockCipherKey(meterHex(c.BlockKey)); err != nil {
		return nil, err
	}
	if err := cipher.SetAuthenticationKey(meterHex(c.AuthenticationKey)); err != nil {
		return nil, err
	}
	s.Kek = meterHex(c.KEK)
	s.SetMaxServerPDUSize(c.MaxPDU)
	if err := s.SetMaxPduSize(c.MaxPDU); err != nil {
		return nil, err
	}
	if s.Hdlc != nil {
		if err := s.Hdlc.SetMaxInfoTX(c.MaxInfoTX); err != nil {
			return nil, err
		}
		if err := s.Hdlc.SetMaxInfoRX(c.MaxInfoRX); err != nil {
			return nil, err
		}
	}
	s.ProposedConformance &^= enums.ConformanceGeneralProtection
	if !c.UseAccess {
		s.ProposedConformance &^= enums.ConformanceAccess
	}
	if !c.UseGeneralBlockTransfer {
		s.ProposedConformance &^= enums.ConformanceGeneralBlockTransfer
	}
	roles := map[int]*objects.GXDLMSAssociationLogicalName{}
	policies := map[int]int{}
	local := map[string]objects.IGXDLMSBase{}
	if c.CreateObjects != nil {
		inventory, err := c.CreateObjects(m.objects)
		if err != nil {
			return nil, err
		}
		for _, obj := range inventory {
			if obj == nil {
				return nil, fmt.Errorf("nil meter object")
			}
			local[obj.Base().LogicalName()] = obj
			g.Objects.Add(obj)
		}
	}
	builder := &MeterBuilder{server: g, config: &c, shared: m.objects, local: local, roles: roles, policies: policies}
	if c.Configure != nil {
		c.Configure(builder)
	}
	if builder.err != nil {
		return nil, builder.err
	}
	permissions := builder.permissions
	applyAccess := builder.ApplyAccess
	alias, err := objects.NewGXDLMSAssociationLogicalName("0.0.40.0.0.255", 0)
	if err != nil {
		return nil, err
	}
	alias.Version = 2
	alias.ObjectList = g.Objects
	local[alias.LogicalName()] = alias
	for sap, a := range roles {
		auth := a.AuthenticationMechanismName.MechanismID
		if c.ServerTitle == "" && (policies[sap] != 0 || auth == enums.AuthenticationHighGMAC ||
			auth == enums.AuthenticationHighSHA256 || auth == enums.AuthenticationHighECDSA) {
			return nil, fmt.Errorf("server system title required for SAP %d", sap)
		}
		a.ObjectList = g.Objects
		if policies[sap] != 0 {
			a.ApplicationContextName.ContextID = enums.ApplicationContextNameLogicalNameWithCiphering
		}
	}
	for ln, o := range local {
		if hdlc, ok := o.(*objects.GXDLMSHdlcSetup); ok {
			g.HdlcSetup = hdlc
		}
		if image, ok := o.(*objects.GXDLMSImageTransfer); ok && m.objects[ln] == nil && c.FirmwareEnabled {
			image.ImageBlockSize = c.ImageBlockSize
			if err := image.ConfigureStorage("firmware-"+ln, c.ImageSlotSize, firmwareHook("GX_FIRMWARE_VERIFY_PROGRAM"), firmwareHook("GX_FIRMWARE_ACTIVATE_PROGRAM")); err != nil {
				return nil, err
			}
		}

		if clock, ok := o.(*objects.GXDLMSClock); ok && m.objects[ln] == nil && clock.Time.Value.Year() <= 1970 {
			clock.Time = *types.NewGXDateTimeFromTime(time.Now().UTC())
		}
		if ss, ok := o.(*objects.GXDLMSSecuritySetup); ok && m.objects[ln] == nil {
			ss.SecuritySuite = c.SecuritySuite
			if err := ss.SetGuek(meterHex(c.BlockKey)); err != nil {
				return nil, err
			}
			if err := ss.SetGak(meterHex(c.AuthenticationKey)); err != nil {
				return nil, err
			}
			ss.Kek = meterHex(c.KEK)
			ss.ServerSystemTitle = meterHex(c.ServerTitle)
			ss.ClientSystemTitle = meterHex(c.ClientTitle)
		}
		if o.Base().ObjectType() != 15 {
			m.objects[ln] = o
		}
	}
	g.FindObject = func(class enums.ObjectType, sn int, ln string) any {
		o := local[ln]
		if o != nil && o.Base().ObjectType() == class {
			return o
		}
		return nil
	}
	// Gate serializes sessions sharing the same COSEM object instances.
	selectAccess := func(a *objects.GXDLMSAssociationLogicalName) {
		if m.activeRole == a {
			return
		}
		m.activeRole = nil
		for _, o := range g.Objects {
			for i := 1; i <= o.GetAttributeCount(); i++ {
				o.Base().SetAccess(i, enums.AccessModeNoAccess)
			}
			for i := 1; i <= o.GetMethodCount(); i++ {
				_ = o.Base().SetMethodAccess(i, enums.MethodAccessModeNoAccess)
			}
		}
		if applyAccess != nil {
			applyAccess(int(uint8(a.ClientSAP)), local)
		}
		for _, right := range permissions {
			if roles[right.sap] != a {
				continue
			}
			target := local[right.name]
			if target == nil {
				continue
			}
			if right.method {
				_ = target.Base().SetMethodAccess(right.index, enums.MethodAccessMode(right.mode))
			} else {
				target.Base().SetAccess(right.index, enums.AccessMode(right.mode))
			}
		}
		m.activeRole = a
	}
	accessTarget := func(e *internal.ValueEventArgs) objects.IGXDLMSBase {
		o, ok := e.Target.(objects.IGXDLMSBase)
		a := roles[s.ClientAddress]
		if !ok || a == nil {
			return nil
		}
		selectAccess(a)
		if o == alias {
			return a
		}
		return o
	}
	g.AttributeAccess = func(e *internal.ValueEventArgs) int {
		if target := accessTarget(e); target != nil {
			if att := target.Base().Attributes.Find(int(e.Index)); att != nil {
				return int(att.Access)
			}
		}
		return 0
	}
	g.MethodAccess = func(e *internal.ValueEventArgs) int {
		if target := accessTarget(e); target != nil {
			if e.Target == alias && e.Index == 1 && s.Authentication > enums.AuthenticationLow {
				return int(enums.MethodAccessModeAccess)
			}
			if att := target.Base().MethodAttributes.Find(int(e.Index)); att != nil {
				return int(att.MethodAccess)
			}
		}
		return 0
	}
	g.Target = func(server, client int) bool {
		a := roles[client]
		if server != 1 || a == nil {
			return false
		}
		if c.ConfigureAssociation != nil {
			c.ConfigureAssociation(g, client)
		}
		alias.Version = a.Version
		alias.ClientSAP = a.ClientSAP
		alias.ServerSAP = a.ServerSAP
		alias.Secret = a.Secret
		alias.AuthenticationMechanismName = a.AuthenticationMechanismName
		alias.ApplicationContextName = a.ApplicationContextName
		alias.XDLMSContextInfo = a.XDLMSContextInfo
		alias.SecuritySetupReference = a.SecuritySetupReference
		g.RequiredSecurity = enums.Security(policies[client] << 4)
		_ = cipher.SetSecurityPolicy(enums.SecurityPolicy(policies[client]))
		s.SetAssignedAssociation(alias)
		s.ProposedConformance = a.XDLMSContextInfo.Conformance
		selectAccess(a)
		if ss, ok := local[a.SecuritySetupReference].(*objects.GXDLMSSecuritySetup); ok {
			_ = cipher.SetBlockCipherKey(ss.Guek())
			_ = cipher.SetAuthenticationKey(ss.Gak())
			s.Kek = ss.Kek
		}
		return true
	}
	if err := m.initializeSettings(g, local); err != nil {
		return nil, err
	}
	return g, nil
}

// Handle serializes shared COSEM state and checkpoints counters before replies leave the process.
func (m *MeterState) Handle(g *GXDLMSServer, input []byte) ([]byte, error) {
	m.Gate.Lock()
	defer m.Gate.Unlock()
	if m.serverCounter >= 0xffffff00 || m.clientCounter >= 0xffffff00 {
		return nil, fmt.Errorf("invocation counters exhausted")
	}
	if a, ok := g.Settings.AssignedAssociation().(*objects.GXDLMSAssociationLogicalName); ok {
		if ss, ok := m.objects[a.SecuritySetupReference].(*objects.GXDLMSSecuritySetup); ok {
			if err := g.Settings.Cipher.SetBlockCipherKey(ss.Guek()); err != nil {
				return nil, err
			}
			if err := g.Settings.Cipher.SetAuthenticationKey(ss.Gak()); err != nil {
				return nil, err
			}
			g.Settings.Kek = ss.Kek
		}
	}
	if g.Settings.ClientAddress != 0 && g.Target != nil {
		g.Target(g.Settings.ServerAddress, g.Settings.ClientAddress)
	}
	if err := g.Settings.Cipher.SetInvocationCounter(m.serverCounter); err != nil {
		return nil, err
	}
	g.Settings.SetExpectedInvocationCounter(uint64(m.clientCounter))
	if o, ok := m.objects["0.0.43.1.0.255"].(*objects.GXDLMSData); ok {
		o.Value = m.clientCounter
	}
	reply, err := g.HandleRequest(input)
	m.serverCounter = max(m.serverCounter, g.Settings.Cipher.InvocationCounter())
	m.clientCounter = max(m.clientCounter, uint32(g.Settings.ExpectedInvocationCounter()))
	b := make([]byte, 12)
	binary.LittleEndian.PutUint32(b, 0x4758474f)
	binary.LittleEndian.PutUint32(b[4:], m.serverCounter)
	binary.LittleEndian.PutUint32(b[8:], m.clientCounter)
	f, e := os.OpenFile("meter-go-counters.bin.tmp", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if e != nil {
		return nil, e
	}
	_, e = f.Write(b)
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e != nil {
		return nil, e
	}
	if ce != nil {
		return nil, ce
	}
	if e = os.Rename("meter-go-counters.bin.tmp", "meter-go-counters.bin"); e != nil {
		return nil, e
	}
	return reply, err
}

func firmwareHook(name string) func(string, uint32) bool {
	return func(image string, size uint32) bool {
		executable := os.Getenv(name)
		if !filepath.IsAbs(executable) {
			return false
		}
		info, err := os.Stat(executable)
		if err != nil || !info.Mode().IsRegular() {
			return false
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		return exec.CommandContext(ctx, executable, image, strconv.FormatUint(uint64(size), 10)).Run() == nil
	}
}

// MeterBuilder provisions one server after all COSEM objects have been added.
// It is valid only during the Configure callback.
type MeterBuilder struct {
	ApplyAccess   func(sap int, local map[string]objects.IGXDLMSBase)
	server        *GXDLMSServer
	config        *MeterConfiguration
	shared, local map[string]objects.IGXDLMSBase
	roles         map[int]*objects.GXDLMSAssociationLogicalName
	policies      map[int]int
	permissions   []meterRight
	err           error
}

type meterRight struct {
	sap         int
	name        string
	index, mode int
	method      bool
}

// AddAssociation configures the association and its security setup reference.
func (b *MeterBuilder) AddAssociation(sap, authentication int, name string, version byte, secret, setup string) {
	if b.err != nil {
		return
	}
	a, err := objects.NewGXDLMSAssociationLogicalName(name, 0)
	if err != nil {
		b.err = err
		return
	}
	a.Version = version
	a.ClientSAP = int8(sap)
	a.ServerSAP = 1
	a.Secret, err = hex.DecodeString(secret)
	if err != nil {
		b.err = err
		return
	}
	if len(a.Secret) == 0 && authentication != 0 && authentication != 5 {
		a.Secret = []byte(os.Getenv("GX_PASSWORD_" + strconv.Itoa(sap)))
		if len(a.Secret) == 0 {
			b.err = fmt.Errorf("set GX_PASSWORD_%d", sap)
			return
		}
	}
	a.SecuritySetupReference = setup
	a.AuthenticationMechanismName.MechanismID = enums.Authentication(authentication)
	a.XDLMSContextInfo.Conformance = b.server.Settings.ProposedConformance
	if authentication == 0 {
		a.XDLMSContextInfo.Conformance = enums.ConformanceGet | enums.ConformanceSelectiveAccess | enums.ConformanceBlockTransferWithGetOrRead
	}
	a.XDLMSContextInfo.MaxReceivePduSize = b.config.MaxPDU
	a.XDLMSContextInfo.MaxSendPduSize = b.config.SendPDU
	if b.config.SendPDU == 0 {
		a.XDLMSContextInfo.MaxSendPduSize = b.config.MaxPDU
	}
	b.roles[sap] = a
	b.local[name] = a
	b.server.Objects.Add(a)
}

// SetPolicy selects security policy for a client SAP.
func (b *MeterBuilder) SetPolicy(sap, policy int) { b.policies[sap] = policy }

// GrantAttribute sets the mode restored when this client becomes active.
func (b *MeterBuilder) GrantAttribute(sap int, name string, index, mode int) {
	b.permissions = append(b.permissions, meterRight{sap, name, index, mode, false})
}

// GrantMethod sets the action mode for one client.
func (b *MeterBuilder) GrantMethod(sap int, name string, index, mode int) {
	b.permissions = append(b.permissions, meterRight{sap, name, index, mode, true})
}

// SetAttribute applies a native value without serializing it first.
func (b *MeterBuilder) SetAttribute(name string, index byte, tag enums.DataType, value any) {
	if b.err != nil || b.shared[name] != nil {
		return
	}
	o := b.local[name]
	if o == nil {
		b.err = fmt.Errorf("initial object %s not found", name)
		return
	}
	if index == 2 && (o.Base().ObjectType() == 1 || o.Base().ObjectType() == 3) {
		o.Base().SetDataType(2, tag)
	}
	s := b.server.Settings
	e := internal.NewValueEventArgs(s, o, index)
	e.Value = value
	if err := o.SetValue(s, e); err != nil || e.Error != 0 {
		b.err = fmt.Errorf("initialize %s/%d: %v / %v", name, index, err, e.Error)
	}
}

// SetEncoded accepts an AXDR value for compound attributes.
func (b *MeterBuilder) SetEncoded(name string, index byte, encoded string) {
	if b.err != nil || b.shared[name] != nil {
		return
	}
	raw, err := hex.DecodeString(encoded)
	if err != nil || len(raw) == 0 {
		b.err = fmt.Errorf("invalid initial value %s/%d", name, index)
		return
	}
	info := internal.GXDataInfo{}
	value, err := internal.GetData(b.server.Settings, types.NewGXByteBufferWithData(raw), &info)
	if err != nil {
		b.err = fmt.Errorf("initialize %s/%d: %w", name, index, err)
		return
	}
	b.SetAttribute(name, index, enums.DataType(raw[0]), value)
}
