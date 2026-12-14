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
//  1. GNU General Public License, version 2 only (GPL-2.0-only).
//     See the LICENSE file included with this distribution.
//
//  2. A commercial license granted by Gurux Ltd under a separate written
//     agreement. Use under this option requires a valid commercial license
//     and is governed by the terms of that agreement.
//
// If you have not obtained a commercial license from Gurux Ltd,
// use of this software is governed by GPL-2.0-only.
//
// Commercial licensing: https://www.gurux.fi/
//
// SPDX-License-Identifier: GPL-2.0-only OR LicenseRef-Gurux-Commercial
// --------------------------------------------------------------------------
package settings

import (
	"bytes"
	"crypto/ecdsa"
	"errors"
	"log"

	"github.com/Gurux/gxdlms-go/compression"
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal/constants"
	"github.com/Gurux/gxdlms-go/types"
)

const (
	// defaultMaxReceivePDUSize is the default Max received PDU size.
	defaultMaxReceivePDUSize uint16 = 0xFFFF
)

// GXDLMSSettings includes DLMS communication
type GXDLMSSettings struct {
	ServerRXSequence, ServerTXSequence uint8
	HDLCSequenceError                  int
	// gbtWindowSize is the General Block Transfer window size.
	gbtWindowSize uint8

	// assignedAssociation is the assigned association for the server.
	assignedAssociation any

	useLogicalNameReferencing bool

	// invokeID is the Invoke ID.
	invokeID uint8

	// LongInvokeID is the long Invoke ID.
	LongInvokeID uint32

	// ctoSChallenge is the Client to server challenge.
	ctoSChallenge []byte

	challengeSize uint8

	// stoCChallenge is the Server to Client challenge.
	stoCChallenge []byte

	// SenderFrame is the HDLC sender frame sequence number.
	SenderFrame uint8

	// ReceiverFrame is the HDLC receiver frame sequence number.
	ReceiverFrame uint8

	sourceSystemTitle []byte

	// ClientPublicKeyCertificate is the optional ECDSA public key certificate that is sent in part of AARQ.
	ClientPublicKeyCertificate *types.GXx509Certificate

	// ServerPublicKeyCertificate is the optional ECDSA public key certificate that is sent in part of AARE.
	ServerPublicKeyCertificate *types.GXx509Certificate

	// PreEstablishedSystemTitle is the pre-established system title.
	PreEstablishedSystemTitle []byte

	// Kek is the Key Encrypting Key, also known as Master key.
	Kek []byte

	// Count is the Long data count.
	Count uint32

	// Index is the Long data index.
	Index uint32

	// TargetEphemeralKey is the target ephemeral public key.
	TargetEphemeralKey *ecdsa.PublicKey

	maxReceivePDUSize uint16

	// ProtocolVersion is the protocol version.
	ProtocolVersion string

	// ProposedConformance is what client tells it wants to use when connection is made.
	ProposedConformance enums.Conformance

	// NegotiatedConformance is what server tells is available and client will know it.
	NegotiatedConformance enums.Conformance

	// Cipher is the cipher interface.
	// GXDLMSAssociationShortName and GXDLMSAssociationLogicalName use this if GMAC authentication is used.
	Cipher GXICipher

	// UserID is the identifier of the user.
	// This value is used if user list on Association LN is used.
	UserID int

	// QualityOfService is the quality of service.
	QualityOfService uint8

	// UseUtc2NormalTime indicates if meter is configured to use UTC time (UTC to normal time).
	// Standard says that Time zone is from normal time to UTC in minutes.
	// If meter is configured to use UTC time (UTC to normal time) set this to true.
	UseUtc2NormalTime bool

	// DateTimeSkips are the skipped date time fields.
	// This value can be used if meter can't handle deviation or status.
	DateTimeSkips enums.DateTimeSkips

	// Standard is the used standard.
	Standard enums.Standard

	// Command is the last executed command.
	Command enums.Command

	// CommandType is the last executed command type.
	CommandType uint8

	expectedInvocationCounter uint64

	// InvocationCounter is the invocation counter object.
	InvocationCounter interface{}

	// EphemeralKek is the ephemeral KEK.
	EphemeralKek []byte

	// EphemeralBlockCipherKey is the ephemeral Block cipher key.
	EphemeralBlockCipherKey []byte

	// EphemeralBroadcastBlockCipherKey is the ephemeral broadcast block cipherKey.
	EphemeralBroadcastBlockCipherKey []byte

	// EphemeralAuthenticationKey is the ephemeral authentication key.
	EphemeralAuthenticationKey []byte

	// Keys is the list of certificates to decrypt the data (for XML).
	Keys []*types.GXKeyValuePair[*types.GXPkcs8, *types.GXx509Certificate]

	// UseCustomChallenge indicates if custom challenges are used.
	// If custom challenge is used new challenge is not generated if it is set.
	// This is for debugging purposes.
	UseCustomChallenge bool

	// StartingBlockIndex is the starting block index.
	// Default is One based, but some meters use Zero based value.
	// Usually this is not used.
	StartingBlockIndex uint32

	// DLMSVersion is the DLMS version number.
	DLMSVersion uint8

	// BlockIndex is the current block index.
	BlockIndex uint32

	// isServer indicates if this is server or client
	isServer bool

	// Priority is the used priority.
	Priority enums.Priority

	// ServiceClass is the used service class.
	ServiceClass enums.ServiceClass

	// Objects is the collection of the objects.
	Objects interface{}

	maxServerPDUSize uint16

	// Authentication is the used authentication.
	Authentication enums.Authentication

	// Password is the client password.
	Password []byte

	// Closing indicates if connection is closing.
	// Some meters might return invalid data when disconnect is called and cause infinity loop.
	// This property is used to ignore it.
	Closing bool

	// Connected is the connection state.
	Connected enums.ConnectionState

	// BlockNumberAck is the block number acknowledged in GBT.
	BlockNumberAck uint16

	// OverwriteAttributeAccessRights indicates if association view tells wrong access rights and they are overwritten.
	OverwriteAttributeAccessRights bool

	// Hdlc contains HDLC framing
	Hdlc *GXHdlcSettings

	// Gateway contains gateway
	Gateway *GXDLMSGateway

	// Plc contains PLC
	Plc *GXPlcSettings

	// MBus contains M-Bus
	MBus *GXMBusSettings

	// Pdu contains PDU
	Pdu *GXPduSettings

	// Coap contains CoAP
	Coap *GXCoAPSettings

	// Broadcast indicates if data is sent as a broadcast or unicast.
	Broadcast bool

	// InterfaceType is the used interface.
	InterfaceType enums.InterfaceType

	// ClientAddress is the client address.
	ClientAddress int

	// PushClientAddress is the address server uses when sending push messages.
	// Client address is used if PushAddress is zero.
	PushClientAddress int

	// GbtCount is the General Block Transfer count in server.
	GbtCount uint8

	// ServerAddress is the server address.
	ServerAddress int

	// ServerAddressSize is the size of Server address.
	ServerAddressSize uint8

	// Version can be used for backward compatibility.
	Version int

	// AutoIncreaseInvokeID indicates if Invoke ID is auto increased.
	AutoIncreaseInvokeID bool

	// CryptoHandler is called to encrypt or decrypt the data using external Hardware Security Module.
	CryptoHandler CryptoEventHandler
	// KeyHandler resolves missing asymmetric keys. Callback errors leave the key unresolved.
	KeyHandler KeyEventHandler

	//CustomObject is the event invoked when custom manufacturer object is created.
	CustomObject ObjectCreateEventHandler

	//CustomPdu is the event invoked when custom PDU is handled.
	CustomPdu CustomPduEventHandler

	//CompressionHandler is the event invoked when compression is handled.
	CompressionHandler CompressionEventHandler

	//CompressionOptions defines the compression options used for data transmission.
	CompressionOptions compression.GXCompressionOptions
	//PduEventHandler is called when PDU is decrypted.
	PduEventHandler PduEventHandler
}

// NewGXDLMSSettings creates a new DLMS settings instance with default values.
func NewGXDLMSSettings(objects any) *GXDLMSSettings {
	return NewGXDLMSSettingsWithParams(false, true, enums.InterfaceTypeHDLC, objects)
}

// getInitialConformance returns the get initial Conformance
//
// Parameters:
//
//	useLogicalNameReferencing: Is logical name referencing used.
//
// Returns:
//
//	Initial Conformance.
func getInitialConformance(useLogicalNameReferencing bool) enums.Conformance {
	if useLogicalNameReferencing {
		return enums.ConformanceGeneralBlockTransfer | enums.ConformanceBlockTransferWithAction | enums.ConformanceBlockTransferWithSetOrWrite | enums.ConformanceBlockTransferWithGetOrRead | enums.ConformanceSet | enums.ConformanceSelectiveAccess | enums.ConformanceAction | enums.ConformanceMultipleReferences | enums.ConformanceGet | enums.ConformanceAccess | enums.ConformanceGeneralProtection | enums.ConformanceDeltaValueEncoding
	}
	return enums.ConformanceInformationReport | enums.ConformanceRead | enums.ConformanceUnconfirmedWrite | enums.ConformanceWrite | enums.ConformanceParameterizedAccess | enums.ConformanceMultipleReferences
}

// NewGXDLMSSettingsWithParams creates a new DLMS settings instance with specified parameters.
func NewGXDLMSSettingsWithParams(server bool, ln bool, interfaceType enums.InterfaceType, objects any) *GXDLMSSettings {
	s := &GXDLMSSettings{
		CompressionOptions: *compression.NewGXCompressionOptions(),
		InterfaceType:      interfaceType,
		UseCustomChallenge: false,
		StartingBlockIndex: 1,
		BlockIndex:         1,
		DLMSVersion:        6,
		invokeID:           0x1,
		LongInvokeID:       0x1,
		Priority:           enums.PriorityHigh,
		ServiceClass:       enums.ServiceClassConfirmed,
		maxServerPDUSize:   defaultMaxReceivePDUSize,
		maxReceivePDUSize:  defaultMaxReceivePDUSize,
		isServer:           server,
		gbtWindowSize:      1,
		UserID:             -1,
		Standard:           enums.StandardDLMS,
		challengeSize:      16,
	}
	switch interfaceType {
	case enums.InterfaceTypeHDLC, enums.InterfaceTypeHdlcWithModeE, enums.InterfaceTypePlcHdlc:
		s.Hdlc = NewGXHdlcSettings()
	case enums.InterfaceTypePlc:
		s.Plc = &GXPlcSettings{}
	case enums.InterfaceTypeWirelessMBus, enums.InterfaceTypeWiredMBus:
		s.MBus = &GXMBusSettings{}
	case enums.InterfaceTypePDU:
		s.Pdu = &GXPduSettings{}
	case enums.InterfaceTypeCoAP:
		s.Coap = &GXCoAPSettings{}
	default:
	}
	s.Objects = objects
	s.useLogicalNameReferencing = ln
	s.ProposedConformance = getInitialConformance(ln)
	if server {
		s.ProposedConformance |= enums.ConformanceGeneralProtection
	}
	s.ResetFrameSequence()
	return s
}

// IsCiphered checks if data is ciphered.
func (s *GXDLMSSettings) IsCiphered(checkGeneralSigning bool) bool {
	if s.Cipher == nil {
		return false
	}
	return s.Cipher.Security() != enums.SecurityNone ||
		(checkGeneralSigning && s.Cipher.Signing() == enums.SigningGeneralSigning)
}

// SourceSystemTitle returns the source system title.
func (s *GXDLMSSettings) SourceSystemTitle() []byte {
	if s.Cipher != nil {
		return s.Cipher.RecipientSystemTitle()
	}
	return s.sourceSystemTitle
}

// SetSourceSystemTitle sets the source system title.
func (s *GXDLMSSettings) SetSourceSystemTitle(value []byte) {
	if s.Cipher != nil {
		_ = s.Cipher.SetRecipientSystemTitle(value)
	}
	s.sourceSystemTitle = value
}

// ChallengeSize returns the challenge size.
func (s *GXDLMSSettings) ChallengeSize() uint8 {
	return s.challengeSize
}

// SetChallengeSize sets the challenge size.
// Random challenge is used if value is zero.
func (s *GXDLMSSettings) SetChallengeSize(value uint8) error {
	if s.Authentication == enums.AuthenticationHighECDSA && value < 32 {
		return errors.New("invalid challenge size. ECDSA Challenge must be between 32 to 64 uint8s")
	}
	if value < 8 || value > 64 {
		return errors.New("invalid challenge size. Challenge must be between 8 to 64 uint8s")
	}
	s.challengeSize = value
	return nil
}

// CtoSChallenge returns the Client to Server challenge.
func (s *GXDLMSSettings) CtoSChallenge() []byte {
	return s.ctoSChallenge
}

// SetCtoSChallenge sets the Client to Server challenge.
func (s *GXDLMSSettings) SetCtoSChallenge(value []byte) {
	s.ctoSChallenge = value
}

// StoCChallenge returns the Server to Client challenge.
func (s *GXDLMSSettings) StoCChallenge() []byte {
	return s.stoCChallenge
}

// SetStoCChallenge sets the Server to Client challenge.
func (s *GXDLMSSettings) SetStoCChallenge(value []byte) {
	s.stoCChallenge = value
}

// IncreaseReceiverSequence increases the receiver sequence.
func IncreaseReceiverSequence(value uint8) uint8 {
	return value + 0x20 | 0x10 | value&0xE
}

// IncreaseSendSequence increases the sender sequence.
func IncreaseSendSequence(value uint8) uint8 {
	return value&0xF0 | (value+0x2)&0xE
}

// ResetFrameSequence resets frame sequence.
func (s *GXDLMSSettings) ResetFrameSequence() {
	s.ServerRXSequence = 0
	s.ServerTXSequence = 0
	s.HDLCSequenceError = 0
	if s.isServer {
		s.SenderFrame = 0x1E
		s.ReceiverFrame = 0xEE
	} else {
		s.SenderFrame = 0xFE
		s.ReceiverFrame = 0xE
	}
}

// CheckFrame checks if the frame is valid.
func (s *GXDLMSSettings) CheckFrame(frame uint8, xml interface{}) bool {
	if s.isServer && xml == nil {
		return s.checkServerFrame(frame)
	}
	// If notify
	if frame == 0x13 {
		return true
	}
	// If U frame.
	if (frame & byte(constants.HdlcFrameTypeUframe)) == byte(constants.HdlcFrameTypeUframe) {
		if frame == 0x93 {
			isEcho := !s.isServer && frame == 0x93 &&
				(s.SenderFrame == 0x10 || s.SenderFrame == 0xfe) && s.ReceiverFrame == 0xE
			s.ResetFrameSequence()
			return !isEcho
		}
		if frame == 0x73 && !s.isServer {
			return s.SenderFrame == 0xFE && s.ReceiverFrame == 0xE
		}
		return true
	}
	// If S-frame.
	if (frame & byte(constants.HdlcFrameTypeSframe)) == byte(constants.HdlcFrameTypeSframe) {
		// If echo.
		if frame == (s.SenderFrame & 0xF1) {
			return false
		}
		s.ReceiverFrame = IncreaseReceiverSequence(s.ReceiverFrame)
		return true
	}
	// Handle I-frame.
	var expected uint8
	if (s.SenderFrame & 0x1) == 0 {
		expected = IncreaseReceiverSequence(IncreaseSendSequence(s.ReceiverFrame))
		if frame == expected {
			s.ReceiverFrame = frame
			return true
		}
		// If the final bit is not set.
		if frame == (expected & ^uint8(0x10)) && s.Hdlc.WindowSizeRX() != 1 {
			s.ReceiverFrame = frame
			return true
		}
		// If Final bit is not set for the previous message.
		if (s.ReceiverFrame&0x10) == 0 && s.Hdlc.WindowSizeRX() != 1 {
			expected = 0x10 | IncreaseSendSequence(s.ReceiverFrame)
			if frame == expected {
				s.ReceiverFrame = frame
				return true
			}
			// If the final bit is not set.
			if frame == (expected & ^uint8(0x10)) {
				s.ReceiverFrame = frame
				return true
			}
		}
	} else {
		// If answer for RR.
		expected = IncreaseSendSequence(s.ReceiverFrame)
		if frame == expected {
			s.ReceiverFrame = frame
			return true
		}
		if frame == (expected & ^uint8(0x10)) {
			s.ReceiverFrame = frame
			return true
		}
		if s.Hdlc.WindowSizeRX() != 1 {
			// If HDLC window size is bigger than one.
			if frame == (expected | 0x10) {
				s.ReceiverFrame = frame
				return true
			}
		}
	}
	// If try to find data from bytestream and not real communicating.
	if xml != nil && ((!s.isServer && s.ReceiverFrame == 0xE) ||
		(s.isServer && s.ReceiverFrame == 0xEE)) {
		s.ReceiverFrame = frame
		return true
	}
	log.Printf("Invalid HDLC Frame: %X. Expected: %X\n", frame, expected)
	return false
}

// NextSend generates I-frame.
func (s *GXDLMSSettings) NextSend(first bool) uint8 {
	if s.isServer {
		s.SenderFrame = 0x10 | s.ServerRXSequence<<5 | s.ServerTXSequence<<1
		s.ServerTXSequence = (s.ServerTXSequence + 1) & 7
		return s.SenderFrame
	}
	if first {
		s.SenderFrame = IncreaseReceiverSequence(IncreaseSendSequence(s.SenderFrame))
	} else {
		s.SenderFrame = IncreaseSendSequence(s.SenderFrame)
	}
	return s.SenderFrame
}

// ReceiverReady generates Receiver Ready S-frame.
func (s *GXDLMSSettings) ReceiverReady() uint8 {
	if s.isServer {
		s.SenderFrame = 0x11 | s.ServerRXSequence<<5
		return s.SenderFrame
	}
	s.SenderFrame = IncreaseReceiverSequence(s.SenderFrame) | 1
	return s.SenderFrame & 0xF1
}

// KeepAlive generates Keep Alive S-frame.
func (s *GXDLMSSettings) KeepAlive() uint8 {
	if s.isServer {
		s.SenderFrame = 0x11 | s.ServerRXSequence<<5
		return s.SenderFrame
	}
	s.SenderFrame = s.SenderFrame | 1
	return s.SenderFrame & 0xF1
}

// ResetBlockIndex resets block index to default value.
func (s *GXDLMSSettings) ResetBlockIndex() {
	s.BlockIndex = s.StartingBlockIndex
	s.BlockNumberAck = 0
}

// IncreaseBlockIndex increases block index.
func (s *GXDLMSSettings) IncreaseBlockIndex() {
	s.BlockIndex++
}

// GbtWindowSize returns the General Block Transfer window size.
func (s *GXDLMSSettings) GbtWindowSize() uint8 {
	return s.gbtWindowSize
}

// SetGbtWindowSize sets the General Block Transfer window size.
func (s *GXDLMSSettings) SetGbtWindowSize(value uint8) error {
	if value > 63 {
		return errors.New("maximum size for GBT Window is 63 messages")
	}
	s.gbtWindowSize = value
	return nil
}

// MaxPduSize returns the maximum PDU size.
func (s *GXDLMSSettings) MaxPduSize() uint16 {
	return s.maxReceivePDUSize
}

// SetMaxPduSize sets the maximum PDU size.
func (s *GXDLMSSettings) SetMaxPduSize(value uint16) error {
	if value < 64 && value != 0 {
		return errors.New("MaxReceivePDUSize must be at least 64 or 0")
	}
	s.maxReceivePDUSize = value
	return nil
}

// GetMaxServerPDUSize returns the server maximum PDU size.
func (s *GXDLMSSettings) GetMaxServerPDUSize() uint16 {
	return s.maxServerPDUSize
}

// SetMaxServerPDUSize sets the server maximum PDU size.
func (s *GXDLMSSettings) SetMaxServerPDUSize(value uint16) {
	if s.InterfaceType == enums.InterfaceTypePlc {
		value = 134
	}
	s.maxServerPDUSize = value
}

// UseLogicalNameReferencing returns if Logical Name Referencing is used.
func (s *GXDLMSSettings) UseLogicalNameReferencing() bool {
	return s.useLogicalNameReferencing
}

// SetUseLogicalNameReferencing sets if Logical Name Referencing is used.
func (s *GXDLMSSettings) SetUseLogicalNameReferencing(value bool) {
	if s.useLogicalNameReferencing != value {
		s.useLogicalNameReferencing = value
		s.ProposedConformance = getInitialConformance(value)
		if s.isServer {
			s.ProposedConformance |= enums.ConformanceGeneralProtection
		}
	}
}

// AssignedAssociation returns the assigned association for the server.
func (s *GXDLMSSettings) AssignedAssociation() any {
	return s.assignedAssociation
}

// SetAssignedAssociation sets the assigned association for the server.
func (s *GXDLMSSettings) SetAssignedAssociation(value any) {
	s.assignedAssociation = value
	/*
		if ln, ok := s.assignedAssociation.(*objects.GXDLMSAssociationLogicalName); ok {
			ln.AssociationStatus = enums.AssociationStatusNonAssociated
			ln.XDLMSContextInfo.CypheringInfo = nil
			s.InvocationCounter = nil
			s.Cipher.SetSecurityPolicy(enums.SecurityPolicyNone)
			s.EphemeralBlockCipherKey = nil
			s.EphemeralBroadcastBlockCipherKey = nil
			s.EphemeralAuthenticationKey = nil
			s.Cipher.SetSecuritySuite(enums.SecuritySuite0)
			s.Cipher.SetSigning(enums.SigningNone)
		}
		s.assignedAssociation = value
		if ln2, ok := s.assignedAssociation.(*objects.GXDLMSAssociationLogicalName); ok {
			s.ProposedConformance = ln2.XDLMSContextInfo.Conformance
			s.maxServerPDUSize = ln2.XDLMSContextInfo.MaxReceivePduSize
			s.Authentication = ln2.AuthenticationMechanismName.MechanismId
			s.UpdateSecuritySettings(nil)
		}
	*/
}

// InvokeID returns the Invoke ID.
func (s *GXDLMSSettings) InvokeID() uint8 {
	return s.invokeID
}

// SetInvokeID sets the Invoke ID.
func (s *GXDLMSSettings) SetInvokeID(value uint8) error {
	if value > 0xF {
		return errors.New("invalid InvokeID")
	}
	s.invokeID = value
	return nil
}

// UpdateInvokeID updates invoke ID and priority.
func (s *GXDLMSSettings) UpdateInvokeID(value uint8) {
	if (value & 0x80) != 0 {
		s.Priority = enums.PriorityHigh
	} else {
		s.Priority = enums.PriorityNormal
	}
	if (value & 0x40) != 0 {
		s.ServiceClass = enums.ServiceClassConfirmed
	} else {
		s.ServiceClass = enums.ServiceClassUnConfirmed
	}
	s.invokeID = value & 0xF
}

// ExpectedInvocationCounter returns the expected Invocation (Frame) counter value.
// Expected Invocation counter is not checked if value is zero.
func (s *GXDLMSSettings) ExpectedInvocationCounter() uint64 {
	return s.expectedInvocationCounter
}

// SetExpectedInvocationCounter sets the expected Invocation (Frame) counter value.
func (s *GXDLMSSettings) SetExpectedInvocationCounter(value uint64) {
	s.expectedInvocationCounter = value
}

// CopyTo copies all settings to target.
func (s *GXDLMSSettings) CopyTo(target *GXDLMSSettings) {
	target.UseCustomChallenge = s.UseCustomChallenge
	target.StartingBlockIndex = s.StartingBlockIndex
	target.DLMSVersion = s.DLMSVersion
	target.BlockIndex = s.BlockIndex
	target.isServer = s.isServer
	target.useLogicalNameReferencing = s.useLogicalNameReferencing
	target.ClientAddress = s.ClientAddress
	target.ServerAddress = s.ServerAddress
	target.PushClientAddress = s.PushClientAddress
	target.ServerAddressSize = s.ServerAddressSize
	target.Authentication = s.Authentication
	target.Password = s.Password
	target.ProposedConformance = s.ProposedConformance
	target.invokeID = s.invokeID
	target.LongInvokeID = s.LongInvokeID
	target.Priority = s.Priority
	target.ServiceClass = s.ServiceClass
	target.ctoSChallenge = s.ctoSChallenge
	target.stoCChallenge = s.stoCChallenge
	target.SenderFrame = s.SenderFrame
	target.ReceiverFrame = s.ReceiverFrame
	target.SetSourceSystemTitle(s.SourceSystemTitle())
	target.Kek = s.Kek
	target.Count = s.Count
	target.Index = s.Index
	target.maxReceivePDUSize = s.maxReceivePDUSize
	target.maxServerPDUSize = s.maxServerPDUSize
	target.ProposedConformance = s.ProposedConformance
	target.NegotiatedConformance = s.NegotiatedConformance
	// TODO: Copy Cipher when implemented
	// if s.Cipher != nil && target.Cipher != nil {
	//     s.Cipher.(*GXCiphering).CopyTo(target.Cipher.(*GXCiphering))
	// }
	target.UserID = s.UserID
	target.UseUtc2NormalTime = s.UseUtc2NormalTime
	target.gbtWindowSize = s.gbtWindowSize
	// TODO: Copy Objects when implemented
	// target.Objects.Clear()
	// target.Objects.AddRange(s.Objects)
	_ = target.Hdlc.SetMaxInfoRX(s.Hdlc.MaxInfoRX())
	_ = target.Hdlc.SetMaxInfoTX(s.Hdlc.MaxInfoTX())
	_ = target.Hdlc.SetWindowSizeRX(s.Hdlc.WindowSizeRX())
	_ = target.Hdlc.SetWindowSizeTX(s.Hdlc.WindowSizeTX())
	// TODO: Copy Gateway when implemented
	// if s.Gateway != nil {
	//     target.Gateway = &GXDLMSGateway{}
	//     target.Gateway.NetworkId = s.Gateway.NetworkId
	//     target.Gateway.PhysicalDeviceAddress = s.Gateway.PhysicalDeviceAddress
	// }
}

// UpdateSecurity updates security settings from security setup object.
func (s *GXDLMSSettings) UpdateSecurity(systemTitle []byte, ss interface{}) {
	// TODO: Implement when GXDLMSSecuritySetup is available
	// This method updates cipher settings, certificates, and invocation counter
	// from the security setup object
}

// UpdateSecuritySettings updates security settings from assigned association.
func (s *GXDLMSSettings) UpdateSecuritySettings(systemTitle []byte) {
	/*
		ln, ok := s.assignedAssociation.(*objects.GXDLMSAssociationLogicalName)
		if ok {
			// Update security settings.
			if ln.SecuritySetupReference != "" &&
				(ln.ApplicationContextName.ContextID == enums.ApplicationContextNameLogicalNameWithCiphering ||
					ln.AuthenticationMechanismName.MechanismId == enums.AuthenticationHighGMAC ||
					ln.AuthenticationMechanismName.MechanismId == enums.AuthenticationHighECDSA) {
				ss := ln.ObjectList.FindByLN(enums.ObjectTypeSecuritySetup, ln.SecuritySetupReference)
				s.UpdateSecurity(systemTitle, ss.(*objects.GXDLMSSecuritySetup))
			} else {
				ss := ln.ObjectList.FindByLN(enums.ObjectTypeSecuritySetup, ln.SecuritySetupReference)
				s.UpdateSecurity(systemTitle, ss.(*objects.GXDLMSSecuritySetup))
			}
		}
	*/
}

// Crypt encrypts or decrypts data using external Hardware Security Module.
func (s *GXDLMSSettings) Crypt(certificateType enums.CertificateType, data []byte, encrypt bool, keyType interface{}) []byte {
	if s.CryptoHandler == nil {
		return nil
	}
	args := &GXCryptoKeyParameter{CertificateType: certificateType, Encrypt: encrypt}
	if v, ok := keyType.(enums.CryptoKeyType); ok {
		args.KeyType = v
	}
	if s.Cipher != nil {
		args.SecuritySuite = s.Cipher.SecuritySuite()
		args.SecurityPolicy = s.Cipher.SecurityPolicy()
		args.SystemTitle = append([]byte(nil), s.Cipher.SystemTitle()...)
		args.RecipientSystemTitle = append([]byte(nil), s.Cipher.RecipientSystemTitle()...)
		args.InvocationCounter = s.Cipher.InvocationCounter()
	}
	if encrypt {
		args.PlainText = append([]byte(nil), data...)
	} else {
		args.Encrypted = append([]byte(nil), data...)
	}
	if err := s.CryptoHandler(s, args); err != nil {
		return nil
	}
	if encrypt {
		return args.Encrypted
	}
	return args.PlainText
}

// GetKey resolves an asymmetric key from configured pairs, certificates or the
// key callback. Encrypt requests a private key; decrypt requests a public key.
// A callback error or unavailable key returns nil without caching callback keys.
func (s *GXDLMSSettings) GetKey(certificateType enums.CertificateType, systemTitle []byte, encrypt bool) interface{} {
	if s.Cipher != nil {
		pair := s.Cipher.SigningKeyPair()
		if certificateType == enums.CertificateTypeKeyAgreement {
			pair = s.Cipher.KeyAgreementKeyPair()
		}
		if pair != nil {
			if encrypt && pair.Value != nil {
				return pair.Value
			}
			if !encrypt && pair.Key != nil {
				return pair.Key
			}
		}
	}
	usage := enums.KeyUsageDigitalSignature
	if certificateType == enums.CertificateTypeKeyAgreement {
		usage = enums.KeyUsageKeyAgreement
	}
	for _, pair := range s.Keys {
		if pair == nil || pair.Value == nil || pair.Value.KeyUsage&usage == 0 {
			continue
		}
		title, err := pair.Value.GetSystemTitle()
		if err != nil || !bytes.Equal(title, systemTitle) {
			continue
		}
		if encrypt {
			if pair.Key != nil {
				return pair.Key.PrivateKey()
			}
		} else {
			return pair.Value.PublicKey
		}
	}
	if s.KeyHandler == nil {
		return nil
	}
	args := &GXCryptoKeyParameter{CertificateType: certificateType, SystemTitle: append([]byte(nil), systemTitle...), Encrypt: encrypt}
	if s.Cipher != nil {
		args.SecuritySuite = s.Cipher.SecuritySuite()
	}
	if err := s.KeyHandler(s, args); err != nil {
		return nil
	}
	if encrypt {
		if args.PrivateKey != nil {
			return args.PrivateKey
		}
		return nil
	}
	if args.PublicKey != nil {
		return args.PublicKey
	}
	return nil
}

// IsServer indicates if this is server or client
func (s *GXDLMSSettings) IsServer() bool {
	return s.isServer
}

func (s *GXDLMSSettings) checkServerFrame(frame uint8) bool {
	s.HDLCSequenceError = 0
	if frame&3 == 3 {
		if frame == 0x93 || frame == 0x53 {
			return true
		}
		s.HDLCSequenceError = 4
		return true
	}
	nr := (frame >> 5) & 7
	if frame&1 == 0 {
		ns := (frame >> 1) & 7
		if ns == (s.ServerRXSequence+7)&7 && (nr == s.ServerTXSequence || nr == (s.ServerTXSequence+7)&7) {
			s.HDLCSequenceError = 1
			return true
		}
		if nr != s.ServerTXSequence {
			s.HDLCSequenceError = 2
			return true
		}
		if ns != s.ServerRXSequence {
			s.HDLCSequenceError = 3
			return true
		}
		s.ServerRXSequence = (s.ServerRXSequence + 1) & 7
		s.ReceiverFrame = frame
		return true
	}
	if frame&0xf != 1 {
		s.HDLCSequenceError = 4
		return true
	}
	if nr != s.ServerTXSequence {
		s.HDLCSequenceError = 2
	}
	return true
}
