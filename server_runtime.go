package dlms

import (
	"bytes"
	"crypto/rand"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/objects"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
)

// ValueEventArgs represents the value event args.
type ValueEventArgs = internal.ValueEventArgs

type serverSession struct {
	incoming, outgoing           *types.GXByteBuffer
	info                         *GXReplyData
	lastOctet, lastRequest       time.Time
	gbtInput, gbtOutput, gbtLast []byte
	gbtRX, gbtTX, gbtLastTX      uint16
}

// NewGXDLMSServer creates a logical-name server. Calls on a server and shared
// COSEM objects must be serialized by the host.
func NewGXDLMSServer(interfaceType enums.InterfaceType) *GXDLMSServer {
	g := &GXDLMSServer{maximumInfoTX: 128, maximumInfoRX: 128}
	g.Settings = settings.NewGXDLMSSettingsWithParams(true, true, interfaceType, &g.Objects)
	g.session = serverSession{incoming: types.NewGXByteBuffer(), outgoing: types.NewGXByteBuffer(), info: NewGXReplyData()}
	return g
}

// Reset resets the current state.
func (g *GXDLMSServer) Reset() {
	s := g.Settings
	s.Connected = 0
	s.ClientAddress = 0
	s.ServerAddress = 0
	s.Authentication = 0
	s.SetAssignedAssociation(nil)
	s.SetCtoSChallenge(nil)
	s.SetSourceSystemTitle(nil)
	s.SetStoCChallenge(nil)
	s.ResetFrameSequence()
	s.ResetBlockIndex()
	s.Count = 0
	s.Index = 0
	if s.Cipher != nil {
		_ = s.Cipher.SetSecurity(0)
		_ = s.Cipher.SetDedicatedKey(nil)
	}
	g.transaction = nil
	g.session.gbtInput = nil
	g.session.gbtOutput = nil
	g.session.gbtLast = nil
	g.session.gbtRX = 0
	g.session.gbtTX = 0
	g.session.gbtLastTX = 0
	g.session.lastRequest = time.Time{}
	g.session.lastOctet = time.Time{}
	g.session.incoming.Clear()
	g.session.outgoing.Clear()
	g.session.info.Clear()
}

func (g *GXDLMSServer) frame(control byte, data *types.GXByteBuffer) ([]byte, error) {
	if g.Settings.InterfaceType == enums.InterfaceTypeWRAPPER {
		return getWrapperFrame(g.Settings, enums.CommandNone, data)
	}
	return getHdlcFrame(g.Settings, control, data, true)
}
func (g *GXDLMSServer) exception(service byte) ([]byte, error) {
	b := types.NewGXByteBufferWithData([]byte{0xd8, 1, service})
	if useHdlc(g.Settings.InterfaceType) {
		b = types.NewGXByteBufferWithData(append([]byte{0xe6, 0xe7, 0}, b.Array()...))
	}
	return g.frame(0, b)
}

// HandleRequest accepts fragmented transport bytes and returns the next frame.
func (g *GXDLMSServer) HandleRequest(input []byte) (reply []byte, err error) {
	defer func() {
		if v := recover(); v != nil {
			log.Printf("DLMS service panic: %v", v)
			reply, err = g.exception(2)
			g.session.info.Clear()
			g.session.incoming.Clear()
		}
	}()
	q := &g.session
	s := g.Settings
	hdlc := useHdlc(s.InterfaceType)
	now := time.Now()
	if hdlc {
		if !q.lastOctet.IsZero() && now.Sub(q.lastOctet) > 500*time.Millisecond && q.incoming.Size() != 0 {
			q.incoming.Clear()
			q.info.Clear()
		}
		if !q.lastRequest.IsZero() && now.Sub(q.lastRequest) >= 120*time.Second {
			g.Reset()
		}
		q.lastOctet = now
	}
	if err := q.incoming.Set(input); err != nil {
		return nil, err
	}
	_, err = getData(s, q.incoming, q.info, nil)
	if err != nil {
		log.Printf("DLMS parse: %v", err)
		q.incoming.Clear()
		q.info.Clear()
		return nil, nil
	}
	if !q.info.IsComplete() {
		q.incoming.Trim()
		return nil, nil
	}
	q.incoming.Clear()
	cmd := q.info.Command()
	control := byte(0)
	if g.Target != nil && (s.AssignedAssociation() == nil || cmd == enums.CommandAarq || cmd == enums.CommandSnrm) && !g.Target(s.ServerAddress, s.ClientAddress) {
		q.info.Clear()
		return nil, nil
	}
	if cmd == enums.CommandDataNotificationConfirm && q.info.moreData == enums.RequestTypesNone {
		for _, item := range g.Objects {
			if push, ok := item.(*objects.GXDLMSPushSetup); ok && HandlePushConfirmation(push, q.info) {
				break
			}
		}
		q.info.Clear()
		return nil, nil
	}
	if hdlc && s.HDLCSequenceError != 0 {
		control := byte(0x97)
		if s.Connected&enums.ConnectionStateHdlc == 0 {
			control = 0x1f
		} else if s.HDLCSequenceError == 1 || s.HDLCSequenceError == 3 {
			control = s.KeepAlive()
		}
		q.info.Clear()
		return getHdlcFrame(s, control, types.NewGXByteBuffer(), true)
	}
	if hdlc && (q.info.moreData&enums.RequestTypesFrame) != 0 {
		return getHdlcFrame(s, s.ReceiverReady(), q.outgoing, true)
	}
	if hdlc && s.Connected&enums.ConnectionStateHdlc == 0 && cmd != enums.CommandSnrm {
		q.info.Clear()
		return getHdlcFrame(s, 0x1f, types.NewGXByteBuffer(), true)
	}
	if q.outgoing.Available() != 0 && cmd == enums.CommandNone {
		control = s.NextSend(false)
	} else {
		q.outgoing.Clear()
		switch cmd {
		case enums.CommandSnrm:
			s.Connected = enums.ConnectionStateHdlc
			s.ResetFrameSequence()
			err = parseSnrmUaResponse(q.info.Data, s)
			if err == nil {
				maxTX, maxRX := g.maximumInfoTX, g.maximumInfoRX
				if g.HdlcSetup != nil {
					maxTX = min(maxTX, g.HdlcSetup.MaximumInfoLengthTransmit())
					maxRX = min(maxRX, g.HdlcSetup.MaximumInfoLengthReceive())
				}
				if err := s.Hdlc.SetMaxInfoTX(min(s.Hdlc.MaxInfoTX(), maxTX)); err != nil {
					return nil, err
				}
				if err := s.Hdlc.SetMaxInfoRX(min(s.Hdlc.MaxInfoRX(), maxRX)); err != nil {
					return nil, err
				}
				if err := s.Hdlc.SetWindowSizeTX(1); err != nil {
					return nil, err
				}
				if err := s.Hdlc.SetWindowSizeRX(1); err != nil {
					return nil, err
				}
				b := types.NewGXByteBuffer()
				if err := b.SetUint8(5); err != nil {
					return nil, err
				}
				if err := appendHdlcParameter(b, s.Hdlc.MaxInfoTX()); err != nil {
					return nil, err
				}
				if err := b.SetUint8(6); err != nil {
					return nil, err
				}
				if err := appendHdlcParameter(b, s.Hdlc.MaxInfoRX()); err != nil {
					return nil, err
				}
				if err := b.SetUint8(7); err != nil {
					return nil, err
				}
				if err := b.SetUint8(4); err != nil {
					return nil, err
				}
				if err := b.SetUint32(uint32(s.Hdlc.WindowSizeTX())); err != nil {
					return nil, err
				}
				if err := b.SetUint8(8); err != nil {
					return nil, err
				}
				if err := b.SetUint8(4); err != nil {
					return nil, err
				}
				if err := b.SetUint32(uint32(s.Hdlc.WindowSizeRX())); err != nil {
					return nil, err
				}
				if err := q.outgoing.Set([]byte{0x81, 0x80, byte(b.Size())}); err != nil {
					return nil, err
				}
				if err := q.outgoing.Set(b.Array()); err != nil {
					return nil, err
				}
			}
			control = 0x73
		case enums.CommandAarq:
			err = g.aarq(q.info.Data, q.outgoing)
		case enums.CommandGetRequest:
			if s.Connected&enums.ConnectionStateDlms == 0 {
				q.info.Clear()
				return g.exception(2)
			}
			if g.RequiredSecurity != 0 && q.info.CipheredCommand() == 0 {
				q.info.Clear()
				return g.exception(2)
			}
			err = g.service(cmd, q.info.Data, q.outgoing, q.info.CipheredCommand())
		case enums.CommandSetRequest:
			if s.NegotiatedConformance&enums.ConformanceSet == 0 || g.RequiredSecurity != 0 && q.info.CipheredCommand() == 0 {
				q.info.Clear()
				return g.exception(2)
			}
			err = g.service(cmd, q.info.Data, q.outgoing, q.info.CipheredCommand())
		case enums.CommandMethodRequest:
			if s.Connected&enums.ConnectionStateDlms != 0 && s.NegotiatedConformance&enums.ConformanceAction == 0 || g.RequiredSecurity != 0 && q.info.CipheredCommand() == 0 {
				q.info.Clear()
				return g.exception(2)
			}
			err = g.service(cmd, q.info.Data, q.outgoing, q.info.CipheredCommand())
		case enums.CommandAccessRequest:
			err = g.service(cmd, q.info.Data, q.outgoing, q.info.CipheredCommand())
			if err == nil && q.outgoing.Size() == 0 {
				q.info.Clear()
				return nil, nil
			}
		case enums.CommandGeneralBlockTransfer:
			err = g.generalBlock(q.info.Data, q.outgoing)
			if err == nil && q.outgoing.Size() == 0 {
				q.info.Clear()
				return nil, nil
			}
		case enums.CommandReleaseRequest:
			if hdlc {
				if err := q.outgoing.Set([]byte{0xe6, 0xe7, 0}); err != nil {
					return nil, err
				}
			}
			if err := q.outgoing.Set([]byte{0x63, 3, 0x80, 1, 0}); err != nil {
				return nil, err
			}
			s.Connected &^= enums.ConnectionStateDlms
		case enums.CommandDisconnectRequest:
			control = 0x73
			s.Connected = 0
			s.SetAssignedAssociation(nil)
		case enums.CommandNone:
			if hdlc {
				control = s.KeepAlive()
			} else {
				q.info.Clear()
				return nil, nil
			}
		default:
			q.info.Clear()
			return g.exception(2)
		}
	}
	q.lastRequest = now
	q.info.Clear()
	if err != nil {
		log.Printf("DLMS service %v: %v", cmd, err)
		q.outgoing.Clear()
		return g.exception(2)
	}
	return g.frame(control, q.outgoing)
}

func (g *GXDLMSServer) aarq(data, out *types.GXByteBuffer) error {
	s := g.Settings
	s.Connected &^= enums.ConnectionStateDlms
	s.SetCtoSChallenge(nil)
	s.SetSourceSystemTitle(nil)
	if err := s.Cipher.SetSecurity(0); err != nil {
		return err
	}
	if err := s.Cipher.SetDedicatedKey(nil); err != nil {
		return err
	}
	result := enums.AssociationResultAccepted
	var diagnostic any = enums.SourceDiagnosticNone
	s.ProtocolVersion = ""
	s.QualityOfService = 0
	s.UserID = -1
	s.Password = nil
	s.Authentication = 0
	s.DLMSVersion = 6
	s.NegotiatedConformance = 0
	sanitized, versionOK, err := serverAarqFields(data)
	var parsed any
	if err == nil {
		parsed, err = parsePDU(s, s.Cipher, sanitized, nil)
	}
	s.UserID = -1
	var serviceError *types.GXByteBuffer
	rejectService := func(code byte) {
		result = enums.AssociationResultPermanentRejected
		diagnostic = enums.SourceDiagnosticNoReasonGiven
		serviceError = types.NewGXByteBufferWithData([]byte{0x0e, 1, 6, code})
	}
	if err != nil {
		result = enums.AssociationResultPermanentRejected
		diagnostic = enums.SourceDiagnosticNoReasonGiven
		if strings.Contains(err.Error(), "application context") {
			diagnostic = enums.SourceDiagnosticApplicationContextNameNotSupported
		}
		if strings.Contains(err.Error(), "PDU too short") {
			rejectService(3)
		}
	}
	if d, ok := parsed.(enums.SourceDiagnostic); ok && d != 0 {
		diagnostic = d
		result = enums.AssociationResultPermanentRejected
	}
	if d, ok := parsed.(enums.ApplicationContextName); ok && d != enums.ApplicationContextNameUnknown {
		diagnostic = enums.SourceDiagnosticApplicationContextNameNotSupported
		result = enums.AssociationResultPermanentRejected
	}
	if !versionOK {
		diagnostic = enums.AcseServiceProvider(2)
		result = enums.AssociationResultPermanentRejected
	}
	if result == enums.AssociationResultAccepted {
		if s.DLMSVersion < 6 {
			rejectService(1)
		} else if s.NegotiatedConformance == 0 {
			rejectService(2)
		} else if len(s.Cipher.DedicatedKey()) != 0 && s.Cipher.Security() == 0 {
			rejectService(0)
		}
	}
	s.DLMSVersion = 6
	a, ok := s.AssignedAssociation().(*objects.GXDLMSAssociationLogicalName)
	if !ok {
		return fmt.Errorf("association is not selected")
	}
	if result == enums.AssociationResultAccepted && s.Cipher.Security() != g.RequiredSecurity {
		result = enums.AssociationResultPermanentRejected
		diagnostic = enums.SourceDiagnosticApplicationContextNameNotSupported
	}
	if result == enums.AssociationResultAccepted && s.Authentication == enums.AuthenticationHighGMAC && !bytes.Equal(s.SourceSystemTitle(), g.ExpectedClientTitle) {
		result = enums.AssociationResultPermanentRejected
		diagnostic = enums.SourceDiagnosticCallingApTitleNotRecognized
	}
	if result == enums.AssociationResultAccepted && s.Authentication != a.AuthenticationMechanismName.MechanismID {
		diagnostic = enums.SourceDiagnosticAuthenticationMechanismNameNotRecognized
		result = enums.AssociationResultPermanentRejected
	}
	if result == enums.AssociationResultAccepted && s.Authentication == enums.AuthenticationLow && !bytes.Equal(s.Password, a.Secret) {
		diagnostic = enums.SourceDiagnosticAuthenticationFailure
		result = enums.AssociationResultPermanentRejected
	}
	if result == enums.AssociationResultAccepted && s.Authentication > enums.AuthenticationLow {
		diagnostic = enums.SourceDiagnosticAuthenticationRequired
		challenge := make([]byte, 16)
		if _, err = rand.Read(challenge); err != nil {
			return err
		}
		s.SetStoCChallenge(challenge)
		a.AssociationStatus = enums.AssociationStatusAssociationPending
	} else if result == enums.AssociationResultAccepted {
		s.Connected |= enums.ConnectionStateDlms
		a.AssociationStatus = enums.AssociationStatusAssociated
	}
	if useHdlc(s.InterfaceType) {
		if err := out.Set([]byte{0xe6, 0xe7, 0}); err != nil {
			return err
		}
	}
	if result != enums.AssociationResultAccepted {
		log.Printf("AARQ rejected: parse=%v conformance=%v diagnostic=%v", err, s.NegotiatedConformance, diagnostic)
		s.Authentication = 0
		if err := s.Cipher.SetSecurity(0); err != nil {
			return err
		}
	}
	return generateAARE(s, out, result, diagnostic, s.Cipher, serviceError, nil)
}

// Unused ACSE identification fields are ignored by this server profile.
func serverAarqFields(data *types.GXByteBuffer) (*types.GXByteBuffer, bool, error) {
	b := types.NewGXByteBufferWithData(data.Array())
	tag, err := b.Uint8()
	if err != nil || tag != 0x60 {
		return nil, true, fmt.Errorf("invalid AARQ")
	}
	n, err := types.GetObjectCount(b)
	if err != nil || n != b.Available() {
		return nil, true, fmt.Errorf("invalid AARQ length")
	}
	fields := types.NewGXByteBuffer()
	versionOK := true
	for b.Available() > 0 {
		tag, err = b.Uint8()
		if err != nil {
			return nil, true, err
		}
		n, err = types.GetObjectCount(b)
		if err != nil || n > b.Available() {
			return nil, true, fmt.Errorf("invalid ACSE field")
		}
		v := make([]byte, n)
		if err := b.Get(v); err != nil {
			return nil, false, err
		}
		if tag == 0x80 {
			versionOK = len(v) == 2 && (v[1]&0x80) != 0
			continue
		}
		switch tag {
		case 0xa1, 0xa6, 0x8a, 0x8b, 0xac, 0xbe:
			if err := fields.SetUint8(tag); err != nil {
				return nil, false, err
			}
			if err := types.SetObjectCount(n, fields); err != nil {
				return nil, false, err
			}
			if err := fields.Set(v); err != nil {
				return nil, false, err
			}
		}
	}
	out := types.NewGXByteBuffer()
	if err := out.SetUint8(0x60); err != nil {
		return nil, false, err
	}
	if err := types.SetObjectCount(fields.Size(), out); err != nil {
		return nil, false, err
	}
	if err := out.Set(fields.Array()); err != nil {
		return nil, false, err
	}
	return out, versionOK, nil
}
