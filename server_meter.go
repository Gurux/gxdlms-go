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
	"strings"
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
	PersistSettings, UseAccess, UseGeneralBlockTransfer               bool
	SendPDU                                                           uint16
	FirmwareEnabled                                                   bool
	ImageBlockSize, ImageSlotSize                                     uint32
	Model, ServerTitle, ClientTitle, BlockKey, AuthenticationKey, KEK string
	MaxPDU                                                            uint16
	MaxInfoTX, MaxInfoRX                                              uint16
}

// MeterState represents the meter state.
type MeterState struct {
	saved                        map[string]map[string]string
	clocks                       map[string]meterClock
	Gate                         sync.Mutex
	objects                      map[string]objects.IGXDLMSBase
	serverCounter, clientCounter uint32
	config                       MeterConfiguration
}

// NewMeterState creates a meter state.
func NewMeterState(config MeterConfiguration) (*MeterState, error) {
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
func meterInt(value string) int {
	i, err := strconv.Atoi(value)
	if err != nil {
		panic(err)
	}
	return i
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
	supported := s.ProposedConformance
	roles := map[int]*objects.GXDLMSAssociationLogicalName{}
	rights := map[string]int{}
	policies := map[int]int{}
	local := map[string]objects.IGXDLMSBase{}
	rows := strings.Split(strings.TrimSpace(c.Model), "\n")
	for _, line := range rows {
		r := strings.Split(strings.TrimSpace(line), "|")
		if len(r) < 2 {
			continue
		}
		switch r[0] {
		case "O":
			o := m.objects[r[3]]
			if o == nil {
				var err error
				o, err = objects.CreateObject(enums.ObjectType(meterInt(r[1])), r[3], int16(meterInt(r[4])))
				if err != nil {
					return nil, err
				}
			}
			o.Base().Version = byte(meterInt(r[2]))
			o.Base().Description = string(meterHex(r[5]))
			local[r[3]] = o
			g.Objects.Add(o)
		case "L":
			sap := meterInt(r[1])
			a, err := objects.NewGXDLMSAssociationLogicalName(r[3], 0)
			if err != nil {
				return nil, err
			}
			a.Version = byte(meterInt(r[4]))
			a.ClientSAP = int8(sap)
			a.ServerSAP = 1
			a.Secret = meterHex(r[5])
			if len(a.Secret) == 0 && meterInt(r[2]) != 0 && meterInt(r[2]) != 5 {
				a.Secret = []byte(os.Getenv("GX_PASSWORD_" + r[1]))
				if len(a.Secret) == 0 {
					return nil, fmt.Errorf("set GX_PASSWORD_%s", r[1])
				}
			}
			a.SecuritySetupReference = r[6]
			a.AuthenticationMechanismName.MechanismID = enums.Authentication(meterInt(r[2]))
			a.XDLMSContextInfo.Conformance = supported
			if a.AuthenticationMechanismName.MechanismID == 0 {
				a.XDLMSContextInfo.Conformance = enums.ConformanceGet | enums.ConformanceSelectiveAccess | enums.ConformanceBlockTransferWithGetOrRead
			}
			a.XDLMSContextInfo.MaxReceivePduSize = c.MaxPDU
			a.XDLMSContextInfo.MaxSendPduSize = c.SendPDU
			if c.SendPDU == 0 {
				a.XDLMSContextInfo.MaxSendPduSize = c.MaxPDU
			}
			roles[sap] = a
			local[r[3]] = a
			g.Objects.Add(a)
		case "S":
			policies[meterInt(r[1])] = meterInt(r[2])
		case "R", "M":
			rights[strings.Join(r[:4], "|")] = meterInt(r[4])
		}
	}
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
	for _, line := range rows {
		r := strings.Split(strings.TrimSpace(line), "|")
		if r[0] == "V" && m.objects[r[1]] == nil {
			o := local[r[1]]
			raw := meterHex(r[3])
			index := byte(meterInt(r[2]))
			if index == 2 && (o.Base().ObjectType() == 1 || o.Base().ObjectType() == 3) {
				o.Base().SetDataType(2, enums.DataType(raw[0]))
			}
			info := internal.GXDataInfo{}
			value, err := internal.GetData(s, types.NewGXByteBufferWithData(raw), &info)
			if err != nil {
				return nil, fmt.Errorf("initialize %s/%d: %w", r[1], index, err)
			}
			e := internal.NewValueEventArgs(s, o, index)
			e.Value = value
			if err = o.SetValue(s, e); err != nil || e.Error != 0 {
				return nil, fmt.Errorf("initialize %s/%d: %v / %v", r[1], index, err, e.Error)
			}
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
	access := func(kind string, e *internal.ValueEventArgs) int {
		o, ok := e.Target.(objects.IGXDLMSBase)
		if !ok {
			return 0
		}
		ln := o.Base().LogicalName()
		if ln == alias.LogicalName() {
			if a := roles[s.ClientAddress]; a != nil {
				ln = a.LogicalName()
			}
		}
		return rights[fmt.Sprintf("%s|%d|%s|%d", kind, s.ClientAddress, ln, e.Index)]
	}
	g.AttributeAccess = func(e *internal.ValueEventArgs) int { return access("R", e) }
	g.MethodAccess = func(e *internal.ValueEventArgs) int {
		if e.Target == alias && e.Index == 1 && s.Authentication > enums.AuthenticationLow {
			return 1
		}
		return access("M", e)
	}
	g.Target = func(server, client int) bool {
		a := roles[client]
		if server != 1 || a == nil {
			return false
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
		for _, o := range g.Objects {
			for i := 1; i <= o.GetAttributeCount(); i++ {
				o.Base().SetAccess(i, enums.AccessMode(rights[fmt.Sprintf("R|%d|%s|%d", client, o.Base().LogicalName(), i)]))
			}
			for i := 1; i <= o.GetMethodCount(); i++ {
				_ = o.Base().SetMethodAccess(i, enums.MethodAccessMode(rights[fmt.Sprintf("M|%d|%s|%d", client, o.Base().LogicalName(), i)]))
			}
		}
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
