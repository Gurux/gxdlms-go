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
package dlms

import (
	"crypto/ecdsa"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"reflect"
	"sort"
	"strconv"
	"strings"

	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/constants"
	"github.com/Gurux/gxdlms-go/secure"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
)

// GXDLMSTranslator translates DLMS frames, PDUs and typed data to and from XML.
type GXDLMSTranslator struct {
	// Keys contains private keys and certificates available for protected XML.
	Keys []*types.GXKeyValuePair[*types.GXPkcs8, *types.GXx509Certificate]
	// OnKeys resolves a missing asymmetric key for a translation operation.
	OnKeys settings.KeyEventHandler
	// OnCrypto optionally performs cryptographic operations outside the library.
	OnCrypto settings.CryptoEventHandler

	systemTitle []byte

	sAck uint16
	rAck uint16

	sending       bool
	senderAddress int
	lastIFrame    [2]uint8 // Store frame + 1 so zero means no previous I-frame.

	sSendSequence uint8

	sReceiveSequence uint8

	rSendSequence uint8

	rReceiveSequence uint8

	// Sending data in multiple frames.
	multipleFrames bool

	// If only PDUs are shown and PDU is received on parts.
	pduFrames types.GXByteBuffer

	outputType enums.TranslatorOutputType

	tags map[int]string

	tagsByName map[string]int

	// Are comments added.
	Comments bool

	// Is only PDU shown when data is parsed with MessageToXml
	PduOnly bool

	// Is only complete PDU parsed and shown.
	CompletePdu bool

	// Are numeric values shown as hex.
	Hex bool

	// Is string serialized as hex.
	ShowStringAsHex bool

	// Is XML declaration skipped.
	OmitXmlDeclaration bool

	// Is XML name space skipped.
	OmitXmlNameSpace bool

	// Used security.
	Security enums.Security

	// Used security suite.
	SecuritySuite enums.SecuritySuite

	// Invocation Counter.
	InvocationCounter uint32

	// Is General Protection used.
	UseGeneralProtection bool

	// Used standard.
	Standard enums.Standard

	// Public/private key signing key pair.
	// Private key is for the initializer and Public key is for the target.
	SigningKeyPair *types.GXKeyValuePair[*ecdsa.PublicKey, *ecdsa.PrivateKey]

	// Public/private key TLS key pair.
	// Private key is for the initializer and Public key is for the target.
	TlsKeyPair *types.GXKeyValuePair[*ecdsa.PublicKey, *ecdsa.PrivateKey]
	// Ephemeral key pair.
	EphemeralKeyPair *types.GXKeyValuePair[*ecdsa.PublicKey, *ecdsa.PrivateKey]

	// Public/private key key agreement key pair.
	KeyAgreementKeyPair *types.GXKeyValuePair[*ecdsa.PublicKey, *ecdsa.PrivateKey]

	serverSystemTitle []byte
	dedicatedKey      []byte
	blockCipherKey    []byte
	authenticationKey []byte
}

// OutputType reports the configured XML vocabulary.
func (g *GXDLMSTranslator) OutputType() enums.TranslatorOutputType {
	return g.outputType
}

// SystemTitle returns the system title.
func (g *GXDLMSTranslator) SystemTitle() []byte {
	return g.systemTitle
}

// SetSystemTitle sets the system title.
func (g *GXDLMSTranslator) SetSystemTitle(value []byte) error {
	if value != nil {
		if len(value) == 0 {
			value = nil
		} else if len(value) != 8 {
			return errors.New("invalid system title. System title size is 8 bytes")
		}
	}
	g.systemTitle = value
	return nil
}

// ServerSystemTitle returns the server system title.
func (g *GXDLMSTranslator) ServerSystemTitle() []byte {
	return g.serverSystemTitle
}

// SetServerSystemTitle sets the server system title.
func (g *GXDLMSTranslator) SetServerSystemTitle(value []byte) error {
	if value != nil {
		if len(value) == 0 {
			value = nil
		} else if len(value) != 8 {
			return errors.New("invalid server system title. Server system title size is 8 bytes")
		}
	}
	g.serverSystemTitle = value
	return nil
}

// DedicatedKey returns the dedicated key.
func (g *GXDLMSTranslator) DedicatedKey() []byte {
	return g.dedicatedKey
}

// SetDedicatedKey sets the dedicated key.
func (g *GXDLMSTranslator) SetDedicatedKey(value []byte) error {
	if value != nil {
		if len(value) == 0 {
			value = nil
		} else if (g.SecuritySuite != enums.SecuritySuite2 && len(value) != 16) || (g.SecuritySuite == enums.SecuritySuite2 && len(value) != 32) {
			return errors.New("invalid dedicated key. Dedicated key size is 16 bytes")
		}
	}
	g.dedicatedKey = value
	return nil
}

// BlockCipherKey returns the block cipher key.
func (g *GXDLMSTranslator) BlockCipherKey() []byte {
	return g.blockCipherKey
}

// SetBlockCipherKey sets the block cipher key.
func (g *GXDLMSTranslator) SetBlockCipherKey(value []byte) error {
	if value != nil {
		if len(value) == 0 {
			value = nil
		} else if (g.SecuritySuite != enums.SecuritySuite2 && len(value) != 16) || (g.SecuritySuite == enums.SecuritySuite2 && len(value) != 32) {
			return errors.New("invalid block cipher key. Block cipher key size is 16 bytes")
		}
	}
	g.blockCipherKey = value
	return nil
}

// AuthenticationKey returns the authentication key.
func (g *GXDLMSTranslator) AuthenticationKey() []byte {
	return g.authenticationKey
}

// SetAuthenticationKey sets the authentication key.
func (g *GXDLMSTranslator) SetAuthenticationKey(value []byte) error {
	if value != nil {
		if len(value) == 0 {
			value = nil
		} else if (g.SecuritySuite != enums.SecuritySuite2 && len(value) != 16) || (g.SecuritySuite == enums.SecuritySuite2 && len(value) != 32) {
			return errors.New("invalid authentication key. Authentication key size is 16 bytes")
		}
	}
	g.authenticationKey = value
	return nil
}

// GetTags returns the get all tags.
//
// Parameters:
//
//	type: Output type.
//	list: List of tags by ID.
//	tagsByName: List of tags by name.
func (g *GXDLMSTranslator) GetTags(type_ enums.TranslatorOutputType, list map[int]string, tagsByName map[string]int) {
	if type_ == enums.TranslatorOutputTypeSimpleXML {
		simpleGetGeneralTags(type_, list)
		simpleGetSnTags(type_, list)
		simpleGetLnTags(type_, list)
		simpleGetGloTags(type_, list)
		simpleGetDedTags(type_, list)
		simpleGetTranslatorTags(type_, list)
		simpleGetDataTypeTags(list)
		simpleGetPlcTags(list)
	} else {
		standardGetGeneralTags(type_, list)
		standardGetSnTags(type_, list)
		standardGetLnTags(type_, list)
		standardGetGloTags(type_, list)
		standardGetDedTags(type_, list)
		standardGetTranslatorTags(type_, list)
		standardGetDataTypeTags(list)
		standardGetPlcTags(list)
	}
	// Simple is not case sensitive.
	lowercase := type_ == enums.TranslatorOutputTypeSimpleXML
	keys := make([]int, 0, len(list))
	for k := range list {
		keys = append(keys, k)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(keys)))
	for _, k := range keys {
		v := list[k]
		str := v
		if lowercase {
			str = strings.ToLower(str)
		}
		_, ok := tagsByName[str]
		if !ok {
			tagsByName[str] = k
		}
	}
}

// GetCiphering copies keys and cryptographic callbacks into an operation settings instance.
func (g *GXDLMSTranslator) GetCiphering(conf *settings.GXDLMSSettings, force bool) {
	conf.Keys = g.Keys
	if g.OnKeys != nil {
		conf.KeyHandler = func(_ any, args *settings.GXCryptoKeyParameter) error { return g.OnKeys(g, args) }
	}
	if g.OnCrypto != nil {
		conf.CryptoHandler = func(_ any, args *settings.GXCryptoKeyParameter) error { return g.OnCrypto(g, args) }
	}
	if !force && g.Security == enums.SecurityNone {
		conf.Cipher = nil
		return
	}

	c := &secure.GXCiphering{}
	_ = c.SetSecuritySuite(g.SecuritySuite)
	_ = c.SetSecurity(g.Security)
	if len(g.systemTitle) == 8 {
		_ = c.SetSystemTitle(g.systemTitle)
	}
	if len(g.blockCipherKey) != 0 {
		_ = c.SetBlockCipherKey(g.blockCipherKey)
	}
	if len(g.authenticationKey) != 0 {
		_ = c.SetAuthenticationKey(g.authenticationKey)
	}
	_ = c.SetInvocationCounter(g.InvocationCounter)
	if len(g.dedicatedKey) != 0 {
		_ = c.SetDedicatedKey(g.dedicatedKey)
	}
	if g.UseGeneralProtection {
		conf.ProposedConformance |= enums.ConformanceGeneralProtection
		conf.NegotiatedConformance |= enums.ConformanceGeneralProtection
	} else {
		conf.ProposedConformance &= ^enums.ConformanceGeneralProtection
		conf.NegotiatedConformance &= ^enums.ConformanceGeneralProtection
	}
	if len(g.serverSystemTitle) != 0 {
		conf.SetSourceSystemTitle(g.serverSystemTitle)
	}
	_ = c.SetSigningKeyPair(g.SigningKeyPair)
	_ = c.SetKeyAgreementKeyPair(g.KeyAgreementKeyPair)
	_ = c.SetTLSKeyPair(g.TlsKeyPair)
	_ = c.SetEphemeralKeyPair(g.EphemeralKeyPair)
	conf.Cipher = c
}

// CheckFrame tracks HDLC sequence numbers and emits diagnostic XML comments.
func (g *GXDLMSTranslator) CheckFrame(frame uint8, xml *settings.GXDLMSTranslatorStructure) {
	g.checkFrame(frame, xml, 0)
}

func (g *GXDLMSTranslator) checkFrame(frame uint8, xml *settings.GXDLMSTranslatorStructure, source int) {
	appendComment := func(comment string) {
		if xml != nil {
			xml.AppendComment(comment)
		}
	}

	// Skip notification frames.
	if frame == 0x13 {
		appendComment("Notification frame.")
		return
	}

	if source == 0 {
		g.sending = !g.sending
	} else {
		if g.senderAddress == 0 || frame == uint8(enums.CommandSnrm) {
			g.senderAddress = source
		}
		g.sending = source == g.senderAddress
	}
	if frame == uint8(enums.CommandSnrm) || frame == uint8(enums.CommandUa) {
		g.lastIFrame = [2]uint8{}
	}
	if frame == uint8(enums.CommandSnrm) {
		g.sending = true
		appendComment("SNRM frame.")
		g.sSendSequence = 0
		g.sReceiveSequence = 0
		g.rSendSequence = 0
		g.rReceiveSequence = 0
		g.sAck = 0
		g.rAck = 0
		return
	}
	if frame == uint8(enums.CommandUa) {
		g.sending = false
		g.sSendSequence = 0
		g.sReceiveSequence = 0
		g.rSendSequence = 0
		g.rReceiveSequence = 0
		g.sAck = 0
		g.rAck = 0
		appendComment("UA frame.")
		return
	}
	if frame == uint8(enums.CommandDisconnectRequest) {
		g.sending = false
		appendComment("Disconnect Request frame.")
		return
	}
	if frame == uint8(enums.CommandDisconnectMode) {
		g.sending = false
		appendComment("Disconnect mode.")
		return
	}

	// S-frame.
	if (frame & 3) == uint8(constants.HdlcFrameTypeSframe) {
		kind := [...]string{"RR", "RNR", "REJ", "SREJ"}[(frame>>2)&3]
		receiveSequence := (frame >> 5) & 0x7
		if !g.sending && (g.sSendSequence+1)%8 == receiveSequence {
			g.rAck++
		} else if g.sending && ((g.rSendSequence+1)%8) == receiveSequence {
			g.sAck++
		} else if g.sSendSequence != 0 && g.rSendSequence != 0 {
			expected := (g.sSendSequence + 1) % 8
			if g.sending {
				expected = (g.rSendSequence + 1) % 8
			}
			appendComment(fmt.Sprintf("Invalid S frame. Expected N(R): %d", expected))
		}
		appendComment(fmt.Sprintf("%s N(R): %d", kind, receiveSequence))
		return
	}

	// U-frame.
	if (frame & uint8(constants.HdlcFrameTypeUframe)) == uint8(constants.HdlcFrameTypeUframe) {
		appendComment("U frame.")
		return
	}

	// I-frame.
	sendSequence := (frame >> 1) & 7
	receiveSequence := frame >> 5
	defer appendComment(fmt.Sprintf("N(S): %d N(R): %d", sendSequence, receiveSequence))
	direction := 0
	if !g.sending {
		direction = 1
	}
	if g.lastIFrame[direction] == frame+1 {
		appendComment("Repeated I frame.")
		return
	}
	g.lastIFrame[direction] = frame + 1
	if frame == 0x10 && g.sReceiveSequence == 0 && g.sSendSequence == 0 {
		appendComment("AARQ frame.")
		return
	}
	if frame == 0x30 && g.rReceiveSequence == 0 && g.rSendSequence == 0 {
		appendComment("AARE frame.")
		g.rReceiveSequence = 1
		return
	}

	if g.sending {
		if ((g.sSendSequence + 1) % 8) == sendSequence {
			if ((g.sReceiveSequence + 1) % 8) == receiveSequence {
				g.sSendSequence = sendSequence
				g.sReceiveSequence = receiveSequence
			} else if g.rAck != 0 && g.sReceiveSequence == receiveSequence {
				g.sSendSequence = sendSequence
				g.sReceiveSequence = receiveSequence
			} else if ((g.sReceiveSequence + 1 + uint8(g.sAck)) % 8) == receiveSequence {
				g.sSendSequence = sendSequence
				g.sReceiveSequence = receiveSequence
				g.sAck = 0
			}
		} else if g.sSendSequence == 0 && g.sReceiveSequence == 0 && g.rSendSequence == 0 && g.rReceiveSequence == 0 {
			// If all data is not handled.
			g.sSendSequence = sendSequence
			g.sReceiveSequence = receiveSequence
		} else {
			expected := uint8((((g.sReceiveSequence+1)<<1 | 1) << 4) | ((g.sSendSequence + 1) << 1))
			appendComment(fmt.Sprintf("Invalid I Frame: %X. Expected: %X", frame, expected))
		}
		return
	}

	if ((g.rReceiveSequence+uint8(g.rAck)+1)%8) == receiveSequence || (g.sAck != 0 && g.rReceiveSequence == receiveSequence) {
		if ((g.rSendSequence + 1) % 8) == sendSequence {
			g.rSendSequence = sendSequence
			g.rReceiveSequence = receiveSequence
		} else {
			g.sAck = 0
		}
		if g.rAck != 0 {
			g.rAck = 0
			g.rReceiveSequence = (g.rReceiveSequence + 7) % 8
		}
	} else if g.rSendSequence == 0 && g.rReceiveSequence == 0 {
		// If all data is not handled.
		g.rSendSequence = sendSequence
		g.rReceiveSequence = receiveSequence
	} else {
		expected := uint8((((g.sReceiveSequence+1)<<1 | 1) << 4) | ((g.sSendSequence + 1) << 1))
		appendComment(fmt.Sprintf("Invalid I Frame: %X. Expected: %X", frame, expected))
	}
}

// UpdateAddress copies message source and target addresses according to command direction.
func (g *GXDLMSTranslator) UpdateAddress(settings *settings.GXDLMSSettings, msg *GXDLMSTranslatorMessage) {
	reply := false
	switch msg.Command {
	case enums.CommandReadRequest,
		enums.CommandWriteRequest,
		enums.CommandGetRequest,
		enums.CommandSetRequest,
		enums.CommandMethodRequest,
		enums.CommandSnrm,
		enums.CommandAarq,
		enums.CommandDisconnectRequest,
		enums.CommandReleaseRequest,
		enums.CommandAccessRequest,
		enums.CommandGloGetRequest,
		enums.CommandGloSetRequest,
		enums.CommandGloMethodRequest,
		enums.CommandGloInitiateRequest,
		enums.CommandGloReadRequest,
		enums.CommandGloWriteRequest,
		enums.CommandDedInitiateRequest,
		enums.CommandDedReadRequest,
		enums.CommandDedWriteRequest,
		enums.CommandDedGetRequest,
		enums.CommandDedSetRequest,
		enums.CommandDedMethodRequest,
		enums.CommandGatewayRequest,
		enums.CommandDiscoverRequest,
		enums.CommandRegisterRequest,
		enums.CommandPingRequest:
		reply = false

	case enums.CommandReadResponse,
		enums.CommandWriteResponse,
		enums.CommandGetResponse,
		enums.CommandSetResponse,
		enums.CommandMethodResponse,
		enums.CommandDisconnectMode,
		enums.CommandUnacceptableFrame,
		enums.CommandUa,
		enums.CommandAare,
		enums.CommandReleaseResponse,
		enums.CommandConfirmedServiceError,
		enums.CommandExceptionResponse,
		enums.CommandAccessResponse,
		enums.CommandDataNotification,
		enums.CommandGloGetResponse,
		enums.CommandGloSetResponse,
		enums.CommandGloEventNotification,
		enums.CommandGloMethodResponse,
		enums.CommandGloInitiateResponse,
		enums.CommandGloReadResponse,
		enums.CommandGloWriteResponse,
		enums.CommandGloConfirmedServiceError,
		enums.CommandGloInformationReport,
		enums.CommandInformationReport,
		enums.CommandEventNotification,
		enums.CommandDedInitiateResponse,
		enums.CommandDedReadResponse,
		enums.CommandDedWriteResponse,
		enums.CommandDedConfirmedServiceError,
		enums.CommandDedUnconfirmedWriteRequest,
		enums.CommandDedInformationReport,
		enums.CommandDedGetResponse,
		enums.CommandDedSetResponse,
		enums.CommandDedEventNotification,
		enums.CommandDedMethodResponse,
		enums.CommandGatewayResponse,
		enums.CommandDiscoverReport,
		enums.CommandPingResponse:
		reply = true

	}
	if reply {
		msg.TargetAddress = settings.ClientAddress
		msg.SourceAddress = settings.ServerAddress
	} else {
		msg.SourceAddress = settings.ClientAddress
		msg.TargetAddress = settings.ServerAddress
	}
}

// GetUa decodes HDLC negotiation parameters from the supplied information field.
func (g *GXDLMSTranslator) GetUa(data *types.GXByteBuffer, xml *settings.GXDLMSTranslatorStructure) error {
	if _, err := data.Uint8(); err != nil { // Format ID.
		return err
	}
	if _, err := data.Uint8(); err != nil { // Group ID.
		return err
	}
	if _, err := data.Uint8(); err != nil { // Group length.
		return err
	}

	for data.Position() < data.Size() {
		idValue, err := data.Uint8()
		if err != nil {
			return err
		}
		id := internal.HDLCInfo(idValue)
		length, err := data.Uint8()
		if err != nil {
			return err
		}

		var value any
		switch length {
		case 1:
			value, err = data.Uint8()
		case 2:
			value, err = data.Uint16()
		case 4:
			value, err = data.Uint32()
		default:
			return errors.New("invalid UA response")
		}
		if err != nil {
			return err
		}

		switch id {
		case internal.HDLCInfoMaxInfoTX:
			xml.AppendLine("MaxInfoTX", "Value", fmt.Sprint(value))
		case internal.HDLCInfoMaxInfoRX:
			xml.AppendLine("MaxInfoRX", "Value", fmt.Sprint(value))
		case internal.HDLCInfoWindowSizeTX:
			xml.AppendLine("WindowSizeTX", "Value", fmt.Sprint(value))
		case internal.HDLCInfoWindowSizeRX:
			xml.AppendLine("WindowSizeRX", "Value", fmt.Sprint(value))
		default:
			return errors.New("invalid UA response")
		}
	}
	return nil
}

// PduToXmlInternal converts a PDU and records any error in the supplied message.
func (g *GXDLMSTranslator) PduToXmlInternal(value *types.GXByteBuffer, omitDeclaration bool, omitNameSpace bool, arg *GXDLMSTranslatorMessage) string {
	g.ensureTags()
	structure := settings.NewGXDLMSTranslatorStructure(g.outputType, omitNameSpace, g.Hex, g.ShowStringAsHex, g.Comments, g.tags)
	result, err := g.pduToXml(structure, value, omitDeclaration, omitNameSpace, true, arg)
	if arg != nil {
		arg.exception = err
		arg.Xml = result
	}
	return result
}

// HandleDiscoverRequest decodes PLC discovery request fields into the reply XML.
func (g *GXDLMSTranslator) HandleDiscoverRequest(data *GXReplyData) {
	if data == nil || data.Data == nil || data.Xml() == nil {
		return
	}
	responseProbability, err := data.Data.Uint8()
	if err != nil {
		data.Xml().AppendComment(err.Error())
		return
	}
	allowedTimeSlots, err := data.Data.Uint8()
	if err != nil {
		data.Xml().AppendComment(err.Error())
		return
	}
	discoverReportInitialCredit, err := data.Data.Uint8()
	if err != nil {
		data.Xml().AppendComment(err.Error())
		return
	}
	icEqualCredit, err := data.Data.Uint8()
	if err != nil {
		data.Xml().AppendComment(err.Error())
		return
	}
	data.Xml().AppendLine("ResponseProbability", "Value", responseProbability)
	data.Xml().AppendLine("AllowedTimeSlots", "Value", allowedTimeSlots)
	data.Xml().AppendLine("DiscoverReportInitialCredit", "Value", discoverReportInitialCredit)
	data.Xml().AppendLine("ICEqualCredit", "Value", icEqualCredit)
}

// HandleRegisterRequest decodes PLC registration system titles and MAC addresses.
func (g *GXDLMSTranslator) HandleRegisterRequest(interfaceType enums.InterfaceType, data *GXReplyData) {
	if data == nil || data.Data == nil || data.Xml() == nil {
		return
	}

	stLen := 6
	if interfaceType == enums.InterfaceTypePlcHdlc {
		stLen = 8
	}
	st := make([]byte, stLen)
	if err := data.Data.Get(st); err != nil {
		data.Xml().AppendComment(err.Error())
		return
	}
	data.Xml().AppendLine("ActiveInitiator", "Value", types.ToHex(st, true))

	count, err := data.Data.Uint8()
	if err != nil {
		data.Xml().AppendComment(err.Error())
		return
	}
	for pos := uint8(0); pos != count; pos++ {
		if err = data.Data.Get(st); err != nil {
			data.Xml().AppendComment(err.Error())
			return
		}
		data.Xml().AppendLine("SystemTitle", "Value", types.ToHex(st, true))
		address, err := data.Data.Uint16()
		if err != nil {
			data.Xml().AppendComment(err.Error())
			return
		}
		data.Xml().AppendLine("MacAddress", "Value", address)
	}
}

// HandleDiscoverResponse decodes PLC discovery report titles and its optional alarm descriptor.
func (g *GXDLMSTranslator) HandleDiscoverResponse(settings *settings.GXDLMSSettings, data *GXReplyData) {
	if settings == nil || data == nil || data.Data == nil || data.Xml() == nil {
		return
	}

	count, err := data.Data.Uint8()
	if err != nil {
		data.Xml().AppendComment(err.Error())
		return
	}
	for pos := uint8(0); pos != count; pos++ {
		stLen := 8
		if settings.InterfaceType == enums.InterfaceTypePlc {
			stLen = 6
		}
		st := make([]byte, stLen)
		if err = data.Data.Get(st); err != nil {
			data.Xml().AppendComment(err.Error())
			return
		}
		data.Xml().AppendLine("SystemTitle", "Value", types.ToHex(st, true))
	}

	// Alarm-Descriptor presence flag.
	present, err := data.Data.Uint8()
	if err != nil {
		data.Xml().AppendComment(err.Error())
		return
	}
	if present != 0 {
		alarmDescriptor, err := data.Data.Uint8()
		if err != nil {
			data.Xml().AppendComment(err.Error())
			return
		}
		data.Xml().AppendLine("AlarmDescriptor", "Value", alarmDescriptor)
	}
}

// ValueOfErrorCode parses an error code from the selected XML vocabulary.
func (g *GXDLMSTranslator) ValueOfErrorCode(type_ enums.TranslatorOutputType, value string) (enums.ErrorCode, error) {
	if type_ == enums.TranslatorOutputTypeStandardXML {
		return standardvalueOfErrorCode(value)
	}
	return simpleValueOfErrorCode(value)
}

// AppendValue appends compact values described by the supplied type description.
func (g *GXDLMSTranslator) AppendValue(s *gxDLMSXmlSettings, dt *any, tmp2 *types.GXByteBuffer, values *[]string, pos int) error {
	if s == nil || dt == nil || tmp2 == nil || values == nil {
		return errors.New("invalid append value arguments")
	}

	index := pos
	appendTyped := func(typeValue enums.DataType) error {
		if index < 0 || index >= len(*values) {
			return errors.New("value index out of range")
		}
		raw := (*values)[index]
		converted, err := internal.Convert(raw, typeValue)
		if err != nil {
			return err
		}
		tmp := types.NewGXByteBuffer()
		if err = internal.SetData(&s.Settings, tmp, typeValue, converted); err != nil {
			return err
		}
		if tmp.Size() == 1 {
			// Null value marker.
			return s.Data.SetUint8(0)
		}
		b, err := tmp.SubArray(1, tmp.Size()-1)
		if err != nil {
			return err
		}
		if err = tmp2.Set(b); err != nil {
			return err
		}
		index++
		return nil
	}

	var walk func(any) error
	walk = func(current any) error {
		switch v := current.(type) {
		case []any:
			if s.Settings.Standard == enums.StandardItaly {
				if err := tmp2.SetUint8(uint8(len(v))); err != nil {
					return err
				}
			}
			for _, item := range v {
				if err := walk(item); err != nil {
					return err
				}
			}
			return nil
		case []enums.DataType:
			if s.Settings.Standard == enums.StandardItaly {
				if err := tmp2.SetUint8(uint8(len(v))); err != nil {
					return err
				}
			}
			for _, item := range v {
				if err := appendTyped(item); err != nil {
					return err
				}
			}
			return nil
		case enums.DataType:
			return appendTyped(v)
		case int:
			return appendTyped(enums.DataType(v))
		case uint8:
			return appendTyped(enums.DataType(v))
		default:
			return fmt.Errorf("unsupported data type descriptor: %T", current)
		}
	}

	if err := walk(*dt); err != nil {
		return err
	}
	return nil
}

// AddTag initializes the standard translator vocabulary.
//
// Deprecated: New translators initialize their vocabulary automatically.
func (g *GXDLMSTranslator) AddTag() { g.ensureTags() }

// PduToXml returns the convert bytes to xml.
//
// Parameters:
//
//	value: Bytes to convert.
//	interfaceType: Interface type.
//
// Returns:
//
//	Converted xml.
func (g *GXDLMSTranslator) PduToXml(value *types.GXByteBuffer, interfaceType enums.InterfaceType) (string, error) {
	g.ensureTags()
	msg := &GXDLMSTranslatorMessage{InterfaceType: interfaceType}
	xml := settings.NewGXDLMSTranslatorStructure(g.outputType, g.OmitXmlNameSpace, g.Hex, g.ShowStringAsHex, g.Comments, g.tags)
	return g.pduToXml(xml, value, g.OmitXmlDeclaration, g.OmitXmlNameSpace, true, msg)
}

type pduToXMLContext struct {
	translator          *GXDLMSTranslator
	xml                 *settings.GXDLMSTranslatorStructure
	value               *types.GXByteBuffer
	settings            *settings.GXDLMSSettings
	reply               *GXReplyData
	msg                 *GXDLMSTranslatorMessage
	cmd                 enums.Command
	allowUnknownCommand bool
	omitDeclaration     bool
	omitNameSpace       bool
}

type pduToXMLHandler interface {
	Handle(ctx *pduToXMLContext) error
}

type pduToXMLHandlerFunc func(ctx *pduToXMLContext) error

func (f pduToXMLHandlerFunc) Handle(ctx *pduToXMLContext) error {
	return f(ctx)
}

func (g *GXDLMSTranslator) getReleaseRequestReasonText(xml *settings.GXDLMSTranslatorStructure, reason uint8) string {
	if xml.OutputType() == enums.TranslatorOutputTypeSimpleXML {
		str, err := simpleReleaseRequestReasonToString(constants.ReleaseRequestReason(reason))
		if err == nil {
			return str
		}
		return fmt.Sprintf("%d", reason)
	}
	str, err := standardReleaseRequestReasonToString(constants.ReleaseRequestReason(reason))
	if err == nil {
		return str
	}
	return fmt.Sprintf("%d", reason)
}

func (g *GXDLMSTranslator) getReleaseResponseReasonText(xml *settings.GXDLMSTranslatorStructure, reason uint8) string {
	if xml.OutputType() == enums.TranslatorOutputTypeSimpleXML {
		str, err := simpleReleaseResponseReasonToString(constants.ReleaseResponseReason(reason))
		if err == nil {
			return str
		}
		return fmt.Sprintf("%d", reason)
	}
	str, err := standardReleaseResponseReasonToString(constants.ReleaseResponseReason(reason))
	if err == nil {
		return str
	}
	return fmt.Sprintf("%d", reason)
}

func (g *GXDLMSTranslator) toFinalXML(xml *settings.GXDLMSTranslatorStructure, cmd enums.Command, omitDeclaration bool, omitNameSpace bool) string {
	if g.outputType != enums.TranslatorOutputTypeStandardXML {
		return xml.String()
	}
	var sb strings.Builder
	if !omitDeclaration {
		sb.WriteString("<?xml version=\"1.0\" encoding=\"utf-8\"?>\r\n")
	}
	if !omitNameSpace {
		if cmd != enums.CommandAare && cmd != enums.CommandAarq {
			sb.WriteString("<x:xDLMS-APDU xmlns:x=\"http://www.dlms.com/COSEMpdu\">\r\n")
		} else {
			sb.WriteString("<x:aCSE-APDU xmlns:x=\"http://www.dlms.com/COSEMpdu\">\r\n")
		}
	}
	sb.WriteString(xml.String())
	if !omitNameSpace {
		if cmd != enums.CommandAare && cmd != enums.CommandAarq {
			sb.WriteString("</x:xDLMS-APDU>\r\n")
		} else {
			sb.WriteString("</x:aCSE-APDU>\r\n")
		}
	}
	return sb.String()
}

func (g *GXDLMSTranslator) buildPduHandlers() map[enums.Command]pduToXMLHandler {
	viaGetPdu := pduToXMLHandlerFunc(func(ctx *pduToXMLContext) error {
		if ctx.cmd == enums.CommandReadResponse {
			ctx.settings.SetUseLogicalNameReferencing(false)
		}
		ctx.reply.SetXml(ctx.xml)
		ctx.reply.Data = ctx.value
		_ = ctx.value.SetPosition(0)
		return GetPdu(ctx.settings, ctx.reply)
	})

	return map[enums.Command]pduToXMLHandler{
		enums.CommandGetRequest: pduToXMLHandlerFunc(func(ctx *pduToXMLContext) error {
			return handleGetRequest(ctx.settings, nil, ctx.value, nil, ctx.xml, enums.CommandNone)
		}),
		enums.CommandSetRequest: pduToXMLHandlerFunc(func(ctx *pduToXMLContext) error {
			err := handleSetRequest(ctx.settings, nil, ctx.value, nil, ctx.xml, enums.CommandNone)
			if err == nil && ctx.value.Array()[1] == 4 && ctx.value.Available() != 0 {
				return fmt.Errorf("trailing SET request data")
			}
			return err
		}),
		enums.CommandReadRequest: pduToXMLHandlerFunc(func(ctx *pduToXMLContext) error {
			return handleReadRequest(ctx.settings, nil, ctx.value, nil, ctx.xml, enums.CommandNone)
		}),
		enums.CommandMethodRequest: pduToXMLHandlerFunc(func(ctx *pduToXMLContext) error {
			return handleMethodRequest(ctx.settings, nil, ctx.value, nil, nil, ctx.xml, enums.CommandNone)
		}),
		enums.CommandWriteRequest: pduToXMLHandlerFunc(func(ctx *pduToXMLContext) error {
			return handleWriteRequest(ctx.settings, nil, ctx.value, nil, ctx.xml, enums.CommandNone)
		}),
		enums.CommandAccessRequest: pduToXMLHandlerFunc(func(ctx *pduToXMLContext) error {
			return handleAccessRequest(ctx.settings, nil, ctx.value, nil, ctx.xml, enums.CommandNone)
		}),
		enums.CommandDataNotification:     viaGetPdu,
		enums.CommandReadResponse:         viaGetPdu,
		enums.CommandWriteResponse:        viaGetPdu,
		enums.CommandGetResponse:          viaGetPdu,
		enums.CommandSetResponse:          viaGetPdu,
		enums.CommandMethodResponse:       viaGetPdu,
		enums.CommandAccessResponse:       pduToXMLHandlerFunc(g.accessResponseToXML),
		enums.CommandGeneralBlockTransfer: viaGetPdu,
		enums.CommandGeneralCiphering:     pduToXMLHandlerFunc(g.generalCipheringToXML),
		enums.CommandInformationReport: pduToXMLHandlerFunc(func(ctx *pduToXMLContext) error {
			ctx.reply.SetXml(ctx.xml)
			ctx.reply.Data = ctx.value
			return handleInformationReport(ctx.settings, ctx.reply, nil)
		}),
		enums.CommandEventNotification: pduToXMLHandlerFunc(func(ctx *pduToXMLContext) error {
			ctx.reply.SetXml(ctx.xml)
			ctx.reply.Data = ctx.value
			return handleEventNotification(ctx.settings, ctx.reply, nil)
		}),
		enums.CommandConfirmedServiceError: pduToXMLHandlerFunc(func(ctx *pduToXMLContext) error {
			ctx.reply.SetXml(ctx.xml)
			ctx.reply.Data = ctx.value
			return HandleConfirmedServiceError(ctx.reply)
		}),
		enums.CommandExceptionResponse: pduToXMLHandlerFunc(func(ctx *pduToXMLContext) error {
			ctx.reply.SetXml(ctx.xml)
			ctx.reply.Data = ctx.value
			return HandleExceptionResponse(ctx.reply)
		}),
	}
}

func (g *GXDLMSTranslator) handleSpecialPduCommand(ctx *pduToXMLContext) error {
	if IsCiphered(byte(ctx.cmd)) && ctx.cmd != enums.CommandAarq && ctx.cmd != enums.CommandAare && ctx.cmd != enums.CommandReleaseRequest && ctx.cmd != enums.CommandGeneralCiphering && ctx.cmd != enums.CommandGeneralSigning && ctx.cmd != enums.CommandGeneralGloCiphering && ctx.cmd != enums.CommandGeneralDedCiphering {
		g.appendProtectionComment(ctx)
		length, err := types.GetObjectCount(ctx.value)
		if err != nil {
			return err
		}
		if length != ctx.value.Available() {
			return fmt.Errorf("invalid ciphered length")
		}
		ctx.xml.AppendLineFromTag(int(ctx.cmd), "Value", ctx.value.RemainingHexString(false))
		return nil
	}
	switch ctx.cmd {
	case enums.CommandSnrm, enums.CommandUa:
		ctx.xml.AppendStartTag(int(ctx.cmd), "", "", false)
		if ctx.value.Available() > 0 {
			if err := g.GetUa(ctx.value, ctx.xml); err != nil {
				return err
			}
		}
		ctx.xml.AppendEndTag(int(ctx.cmd), false)
		return nil
	case enums.CommandDataNotificationConfirm:
		invoke, err := ctx.value.Uint32()
		if err != nil {
			return err
		}
		length, err := ctx.value.Uint8()
		if err != nil {
			return err
		}
		if (length != 0 && length != 12) || ctx.value.Available() != int(length) {
			return errors.New("invalid Data-Notification-Confirm length")
		}
		time := make([]byte, int(length))
		if err = ctx.value.Get(time); err != nil {
			return err
		}
		ctx.xml.AppendStartTag(int(ctx.cmd), "", "", false)
		ctx.xml.AppendLineFromTag(int(internal.TranslatorTagsLongInvokeId), "", ctx.xml.IntegerToHex(invoke, 8, false))
		ctx.xml.AppendLineFromTag(int(internal.TranslatorTagsDateTime), "", types.ToHex(time, false))
		ctx.xml.AppendEndTag(int(ctx.cmd), false)
		return nil
	case enums.CommandAarq:
		_ = ctx.value.SetPosition(0)
		ctx.settings.SetSourceSystemTitle(nil)
		_, err := parsePDU(ctx.settings, ctx.settings.Cipher, ctx.value, ctx.xml)
		if err != nil {
			return err
		}
		if ctx.settings.Cipher != nil {
			g.dedicatedKey = ctx.settings.Cipher.DedicatedKey()
		}
		if ctx.msg != nil {
			ctx.msg.SystemTitle = ctx.settings.SourceSystemTitle()
			if title, err := associationSystemTitle(ctx.value.Array()); err == nil && len(title) != 0 {
				ctx.msg.SystemTitle = title
			}
			if ctx.settings.Cipher != nil {
				ctx.msg.DedicatedKey = ctx.settings.Cipher.DedicatedKey()
			}
		}
		return nil
	case enums.CommandInitiateRequest:
		_ = ctx.value.SetPosition(0)
		ctx.settings = settings.NewGXDLMSSettingsWithParams(true, true, enums.InterfaceTypeHDLC, nil)
		_, err := parseInitiate(true, ctx.settings, ctx.settings.Cipher, ctx.value, ctx.xml)
		return err
	case enums.CommandInitiateResponse:
		_ = ctx.value.SetPosition(0)
		ctx.settings = settings.NewGXDLMSSettingsWithParams(false, true, enums.InterfaceTypeHDLC, nil)
		ctx.translator.GetCiphering(ctx.settings, true)
		_, err := parseInitiate(true, ctx.settings, ctx.settings.Cipher, ctx.value, ctx.xml)
		return err
	case enums.CommandAare:
		_ = ctx.value.SetPosition(0)
		ctx.settings = settings.NewGXDLMSSettingsWithParams(false, true, enums.InterfaceTypeHDLC, nil)
		ctx.translator.GetCiphering(ctx.settings, true)
		ctx.settings.SetSourceSystemTitle(nil)
		_, err := parsePDU(ctx.settings, ctx.settings.Cipher, ctx.value, ctx.xml)
		if err != nil {
			return err
		}
		if ctx.msg != nil {
			ctx.msg.SystemTitle = ctx.settings.SourceSystemTitle()
			if title, err := associationSystemTitle(ctx.value.Array()); err == nil && len(title) != 0 {
				ctx.msg.SystemTitle = title
			}
		}
		return nil
	case enums.CommandReleaseRequest:
		ctx.xml.AppendStartTag(int(ctx.cmd), "", "", false)
		_, err := ctx.value.Uint8()
		if err != nil {
			ctx.xml.AppendEndTag(int(ctx.cmd), false)
			return err
		}
		if ctx.value.Available() != 0 {
			if _, err = ctx.value.Uint8(); err != nil {
				ctx.xml.AppendEndTag(int(ctx.cmd), false)
				return err
			}
			if _, err = ctx.value.Uint8(); err != nil {
				ctx.xml.AppendEndTag(int(ctx.cmd), false)
				return err
			}
			reason, err := ctx.value.Uint8()
			if err != nil {
				ctx.xml.AppendEndTag(int(ctx.cmd), false)
				return err
			}
			ctx.xml.AppendLineFromTag(int(internal.TranslatorTagsReason), "", g.getReleaseRequestReasonText(ctx.xml, reason))
			if ctx.value.Available() != 0 {
				len2 := ctx.xml.GetXmlLength()
				ctx.xml.AppendStartTag(int(constants.TranslatorGeneralTagsUserInformation), "", "", false)
				_, err = parsePDU2(ctx.settings, ctx.settings.Cipher, ctx.value, ctx.xml)
				if err == nil {
					ctx.xml.AppendEndTag(int(constants.TranslatorGeneralTagsUserInformation), false)
				} else {
					ctx.xml.SetXmlLength(len2)
				}
			}
		}
		ctx.xml.AppendEndTag(int(ctx.cmd), false)
		return nil
	case enums.CommandReleaseResponse:
		ctx.xml.AppendStartTag(int(ctx.cmd), "", "", false)
		ret, err := ctx.value.Uint8()
		if err != nil {
			ctx.xml.AppendEndTag(int(ctx.cmd), false)
			return err
		}
		if ret != 0 {
			if _, err = ctx.value.Uint8(); err != nil {
				ctx.xml.AppendEndTag(int(ctx.cmd), false)
				return err
			}
			if _, err = ctx.value.Uint8(); err != nil {
				ctx.xml.AppendEndTag(int(ctx.cmd), false)
				return err
			}
			reason, err := ctx.value.Uint8()
			if err != nil {
				ctx.xml.AppendEndTag(int(ctx.cmd), false)
				return err
			}
			ctx.xml.AppendLineFromTag(int(internal.TranslatorTagsReason), "Value", g.getReleaseResponseReasonText(ctx.xml, reason))
			if ctx.value.Available() != 0 {
				_, err = parsePDU2(ctx.settings, ctx.settings.Cipher, ctx.value, ctx.xml)
				if err != nil {
					ctx.xml.AppendEndTag(int(ctx.cmd), false)
					return err
				}
			}
		}
		ctx.xml.AppendEndTag(int(ctx.cmd), false)
		return nil
	case enums.CommandGloReadRequest,
		enums.CommandGloWriteRequest,
		enums.CommandGloGetRequest,
		enums.CommandGloSetRequest,
		enums.CommandGloReadResponse,
		enums.CommandGloWriteResponse,
		enums.CommandGloGetResponse,
		enums.CommandGloSetResponse,
		enums.CommandGloMethodRequest,
		enums.CommandGloMethodResponse,
		enums.CommandDedGetRequest,
		enums.CommandDedSetRequest,
		enums.CommandDedReadResponse,
		enums.CommandDedWriteResponse,
		enums.CommandDedGetResponse,
		enums.CommandDedSetResponse,
		enums.CommandDedMethodRequest,
		enums.CommandDedMethodResponse,
		enums.CommandGloConfirmedServiceError,
		enums.CommandDedConfirmedServiceError:
		cnt, err := types.GetObjectCount(ctx.value)
		if err != nil {
			return err
		}
		if cnt != ctx.value.Available() {
			ctx.xml.AppendComment(fmt.Sprintf("Invalid length: %d. It should be: %d", cnt, ctx.value.Available()))
		}
		ctx.xml.AppendLineFromTag(int(ctx.cmd), "Value", ctx.value.RemainingHexString(false))
		return nil
	case enums.CommandGeneralGloCiphering, enums.CommandGeneralDedCiphering:
		g.appendProtectionComment(ctx)
		ctx.xml.AppendStartTag(int(ctx.cmd), "", "", false)
		len, err := types.GetObjectCount(ctx.value)
		if err != nil {
			ctx.xml.AppendEndTag(int(ctx.cmd), false)
			return err
		}
		tmp := make([]byte, len)
		if err = ctx.value.Get(tmp); err != nil {
			ctx.xml.AppendEndTag(int(ctx.cmd), false)
			return err
		}
		ctx.xml.AppendLineFromTag(int(internal.TranslatorTagsSystemTitle), "", types.ToHex(tmp, false))
		len, err = types.GetObjectCount(ctx.value)
		if err != nil {
			ctx.xml.AppendEndTag(int(ctx.cmd), false)
			return err
		}
		tmp = make([]byte, len)
		if err = ctx.value.Get(tmp); err != nil {
			ctx.xml.AppendEndTag(int(ctx.cmd), false)
			return err
		}
		ctx.xml.AppendLineFromTag(int(internal.TranslatorTagsCipheredService), "", types.ToHex(tmp, false))
		ctx.xml.AppendEndTag(int(ctx.cmd), false)
		return nil
	case enums.CommandGeneralSigning:
		return g.signingToXML(ctx)
	case enums.CommandGatewayRequest, enums.CommandGatewayResponse:
		ctx.xml.AppendStartTag(int(ctx.cmd), "", "", false)
		id, err := ctx.value.Uint8()
		if err != nil {
			ctx.xml.AppendEndTag(int(ctx.cmd), false)
			return err
		}
		len, err := types.GetObjectCount(ctx.value)
		if err != nil {
			ctx.xml.AppendEndTag(int(ctx.cmd), false)
			return err
		}
		tmp := make([]byte, len)
		if err = ctx.value.Get(tmp); err != nil {
			ctx.xml.AppendEndTag(int(ctx.cmd), false)
			return err
		}
		ctx.xml.AppendLineFromTag(int(internal.TranslatorTagsNetworkId), "", id)
		ctx.xml.AppendLineFromTag(int(internal.TranslatorTagsPhysicalDeviceAddress), "", types.ToHex(tmp, false))
		remaining, err := ctx.value.Remaining()
		if err != nil {
			ctx.xml.AppendEndTag(int(ctx.cmd), false)
			return err
		}
		if _, err := g.pduToXml(ctx.xml, types.NewGXByteBufferWithData(remaining), true, true, ctx.allowUnknownCommand, ctx.msg); err != nil {
			return err
		}
		ctx.xml.AppendEndTag(int(ctx.cmd), false)
		return nil
	case enums.CommandDiscoverRequest:
		ctx.reply.SetXml(ctx.xml)
		ctx.reply.Data = ctx.value
		ctx.xml.AppendStartTag(int(ctx.cmd), "", "", false)
		g.HandleDiscoverRequest(ctx.reply)
		ctx.xml.AppendEndTag(int(ctx.cmd), false)
		return nil
	case enums.CommandDiscoverReport:
		ctx.reply.SetXml(ctx.xml)
		ctx.reply.Data = ctx.value
		ctx.xml.AppendStartTag(int(ctx.cmd), "", "", false)
		g.HandleDiscoverResponse(ctx.settings, ctx.reply)
		ctx.xml.AppendEndTag(int(ctx.cmd), false)
		return nil
	case enums.CommandRegisterRequest:
		ctx.reply.SetXml(ctx.xml)
		ctx.reply.Data = ctx.value
		ctx.xml.AppendStartTag(int(ctx.cmd), "", "", false)
		it := enums.InterfaceTypeHDLC
		if ctx.msg != nil {
			it = ctx.msg.InterfaceType
		}
		g.HandleRegisterRequest(it, ctx.reply)
		ctx.xml.AppendEndTag(int(ctx.cmd), false)
		return nil
	case enums.CommandPingResponse:
		ctx.reply.SetXml(ctx.xml)
		ctx.reply.Data = ctx.value
		ctx.xml.AppendStartTag(int(ctx.cmd), "", "", false)
		err := HandleExceptionResponse(ctx.reply)
		ctx.xml.AppendEndTag(int(ctx.cmd), false)
		return err
	default:
		if !ctx.allowUnknownCommand {
			return errors.New("invalid command")
		}
		_ = ctx.value.SetPosition(ctx.value.Position() - 1)
		ctx.xml.AppendLineFromTag(int(internal.TranslatorTagsData), "Value", ctx.value.RemainingHexString(false))
		return nil
	}
}

func (g *GXDLMSTranslator) pduToXml(xml *settings.GXDLMSTranslatorStructure,
	value *types.GXByteBuffer,
	omitDeclaration bool,
	omitNameSpace bool,
	allowUnknownCommand bool,
	msg *GXDLMSTranslatorMessage) (string, error) {
	if value == nil {
		return "", errors.New("data is nil")
	}
	if msg != nil && msg.InterfaceType == enums.InterfaceTypePrimeDcWrapper {
		pos := value.Position()
		handled, err := primeDcHandleNotification(value, nil, xml)
		if err == nil && handled {
			return g.toFinalXML(xml, enums.CommandNone, omitDeclaration, omitNameSpace), err
		}
		_ = value.SetPosition(pos)
	}

	if value == nil {
		return "", errors.New("data is nil")
	}
	cmdByte, err := value.Uint8()
	if err != nil {
		xml.AppendComment(err.Error())
		return g.toFinalXML(xml, enums.CommandNone, omitDeclaration, omitNameSpace), err
	}
	cmd := enums.Command(cmdByte)
	if cmdByte == 0x81 {
		cmd = enums.CommandUa
	}
	if msg != nil {
		msg.Command = cmd
	}

	conf := settings.NewGXDLMSSettingsWithParams(true, true, enums.InterfaceTypeHDLC, nil)
	g.GetCiphering(conf, IsCiphered(cmdByte))
	conf.Standard = g.Standard
	if msg != nil && (msg.InterfaceType == enums.InterfaceTypePlc || msg.InterfaceType == enums.InterfaceTypePlcHdlc) {
		conf.InterfaceType = msg.InterfaceType
	}
	ctx := &pduToXMLContext{
		translator:          g,
		xml:                 xml,
		value:               value,
		settings:            conf,
		reply:               NewGXReplyData(),
		msg:                 msg,
		cmd:                 cmd,
		allowUnknownCommand: allowUnknownCommand,
		omitDeclaration:     omitDeclaration,
		omitNameSpace:       omitNameSpace,
	}

	handlers := g.buildPduHandlers()
	if h, ok := handlers[cmd]; ok {
		err = h.Handle(ctx)
	} else if cmdByte == 0x81 {
		_ = value.SetPosition(0)
		err = g.GetUa(value, xml)
	} else {
		err = g.handleSpecialPduCommand(ctx)
	}
	if err != nil {
		xml.AppendComment(err.Error())
	}
	return g.toFinalXML(xml, cmd, omitDeclaration, omitNameSpace), err
}

// GetDataTypeTags returns data type tags for simple XML output.
func GetDataTypeTags(list map[int]string) {
	simpleGetDataTypeTags(list)
}

// ErrorCodeToString formats a protocol error using the selected XML vocabulary.
func ErrorCodeToString(type_ enums.TranslatorOutputType, value enums.ErrorCode) (string, error) {
	if type_ == enums.TranslatorOutputTypeStandardXML {
		return standardErrorCodeToString(value)
	} else {
		return simpleErrorCodeToString(value)
	}
}

// XmlToPduInternal converts XML into a DLMS protocol data unit.
//
// Deprecated: Use [GXDLMSTranslator.XMLToPDU].
//
// Parameters:
//
//	xml: Converted xml.
//
// Returns:
//
//	Converted bytes.
func (g *GXDLMSTranslator) XmlToPduInternal(xml string, s *gxDLMSXmlSettings) ([]byte, error) {
	return g.encodePDUXML(xml, s)
}

// GetDlmsFraming returns the identify used DLMS framing type.
//
// Parameters:
//
//	value: Input data.
//
// Returns:
//
//	Interface type.
func (g *GXDLMSTranslator) GetDlmsFraming(value *types.GXByteBuffer) (enums.InterfaceType, error) {
	if value == nil {
		return enums.InterfaceTypeHDLC, errors.New("data is nil")
	}
	isCoAPData := func(buff *types.GXByteBuffer) bool {
		if buff == nil || buff.Available() < 4 {
			return false
		}
		first, err := buff.Uint8At(buff.Position())
		if err != nil {
			return false
		}
		// CoAP version is 1 (binary 01) and token length is max 8.
		if (first&0xC0) != 0x40 || (first&0x0F) > 8 {
			return false
		}
		return true
	}

	for pos := value.Position(); pos < value.Size(); pos++ {
		ch, err := value.Uint8At(pos)
		if err != nil {
			continue
		}
		if ch == 0x7E {
			return enums.InterfaceTypeHDLC, nil
		}
		if value.Size()-pos > 1 {
			w, err := value.Uint16At(pos)
			if err == nil && w == 1 {
				return enums.InterfaceTypeWRAPPER, nil
			}
		}
		if ch == 0x02 {
			return enums.InterfaceTypePlc, nil
		}
		if ch == 0x68 {
			return enums.InterfaceTypeWiredMBus, nil
		}

		raw, err := value.SubArray(pos, value.Size()-pos)
		if err != nil {
			continue
		}
		segment := types.NewGXByteBufferWithData(raw)
		if isCoAPData(segment) {
			return enums.InterfaceTypeCoAP, nil
		}
		if isWirelessMBusData(segment) {
			return enums.InterfaceTypeWirelessMBus, nil
		}
		if getPlcSfskFrameSize(segment) != 0 {
			return enums.InterfaceTypePlcHdlc, nil
		}
	}
	return enums.InterfaceTypePlcHdlc, errors.New("invalid DLMS framing")
}

// getWrapperAddressInfo gets Wrapper sender and receiver address information.
func getWrapperAddressInfo(reply *types.GXByteBuffer, target *int, source *int) error {
	if reply == nil || target == nil || source == nil {
		return errors.New("invalid wrapper address arguments")
	}
	*target = 0
	*source = 0

	pos := reply.Position()
	defer func() {
		_ = reply.SetPosition(pos)
	}()

	if reply.Available() <= 2 {
		return nil
	}

	header, err := reply.Uint16()
	if err != nil {
		return err
	}
	if header != 1 {
		return nil
	}

	conf := settings.NewGXDLMSSettingsWithParams(true, true, enums.InterfaceTypeWRAPPER, nil)
	_, err = checkWrapperAddress(conf, reply, NewGXReplyData(), nil)
	if err != nil {
		return err
	}
	*target = conf.ServerAddress
	*source = conf.ClientAddress
	return nil
}

// GetAddressInfo reads frame addresses without consuming the caller buffer.
func (g *GXDLMSTranslator) GetAddressInfo(type_ enums.InterfaceType, reply *types.GXByteBuffer, target *int, source *int) error {
	if reply == nil || target == nil || source == nil {
		return errors.New("invalid address-info arguments")
	}
	position := reply.Position()
	defer func() { _ = reply.SetPosition(position) }()
	*target = 0
	*source = 0
	var err error
	switch type_ {
	case enums.InterfaceTypeHDLC:
		var frame byte
		err = getHdlcAddressInfo(reply, target, source, &frame)
	case enums.InterfaceTypeWRAPPER:
		err = getWrapperAddressInfo(reply, target, source)
	default:
		err = errors.New("invalid interface type")
	}
	return err
}

// FindNextFrame returns the find next frame from the string.
// Position of data is set to the begin of new frame. If Pdu is nil it is not updated.
//
// Parameters:
//
//	msg: GXDLMS Translator message.
//	pdu: Pdu of received frame is set here.
//	clientAddress: If client address is set only messages that use this client address are accepted.
//	serverAddress: If server address is set only messages that use this server addresses are find.
//
// Returns:
//
//	Is new frame found.
func (g *GXDLMSTranslator) FindNextFrame(msg *GXDLMSTranslatorMessage,
	pdu *types.GXByteBuffer,
	clientAddress int,
	serverAddress int) (bool, error) {
	g.ensureTags()
	if msg == nil || msg.Message == nil {
		return false, errors.New("translator message is nil")
	}

	msg.SourceAddress = 0
	msg.TargetAddress = 0

	data := msg.Message
	original := data.Position()
	conf := settings.NewGXDLMSSettingsWithParams(true, true, msg.InterfaceType, nil)
	g.GetCiphering(conf, true)
	reply := NewGXReplyData()
	reply.setMoreData(msg.moreData)
	reply.SetXml(settings.NewGXDLMSTranslatorStructure(g.outputType, g.OmitXmlNameSpace, g.Hex, g.ShowStringAsHex, g.Comments, g.tags))
	reply.Data.Clear()

	addressMatch := func() bool {
		return (clientAddress == 0 || clientAddress == reply.SourceAddress || clientAddress == reply.TargetAddress) &&
			(serverAddress == 0 || serverAddress == reply.TargetAddress || serverAddress == reply.SourceAddress)
	}
	isCoAPAtCurrentPosition := func() bool {
		if data.Available() < 4 {
			return false
		}
		first, err := data.Uint8At(data.Position())
		if err != nil {
			return false
		}
		// CoAP version is 1 (binary 01) and token length is max 8.
		return (first&0xC0) == 0x40 && (first&0x0F) <= 8
	}

	found := false
	for data.Position() != data.Size() {
		pos := data.Position()
		ch, chErr := data.Uint8At(pos)
		if chErr != nil {
			break
		}

		matched := false
		restorePos := true
		useFilter := false

		switch msg.InterfaceType {
		case enums.InterfaceTypeHDLC, enums.InterfaceTypeHdlcWithModeE:
			matched = ch == 0x7E
		case enums.InterfaceTypeWRAPPER, enums.InterfaceTypePrimeDcWrapper:
			if data.Available() > 1 {
				w, err := data.Uint16At(pos)
				matched = err == nil && w == 0x0001
			}
			useFilter = true
			restorePos = false
		case enums.InterfaceTypePlc:
			matched = ch == 0x02
		case enums.InterfaceTypePlcHdlc:
			matched = getPlcSfskFrameSize(data) != 0
		case enums.InterfaceTypeCoAP:
			matched = isCoAPAtCurrentPosition()
		case enums.InterfaceTypeWirelessMBus:
			matched = isWirelessMBusData(data)
		case enums.InterfaceTypeWiredMBus:
			matched = IsWiredMBusData(data)
		case enums.InterfaceTypeSMS:
			matched = data.Available() > 2
			useFilter = true
			restorePos = false
		default:
			matched = false
		}

		if matched {
			var err error
			found, err = getData(conf, data, reply, nil)
			if err != nil {
				_ = data.SetPosition(original)
				return false, fmt.Errorf("invalid %v frame: %w", msg.InterfaceType, err)
			}
			if found {
				if !useFilter || addressMatch() {
					_ = data.SetPosition(pos)
					break
				}
			} else if restorePos {
				_ = data.SetPosition(pos)
			}
		}

		_ = data.SetPosition(data.Position() + 1)
	}

	msg.moreData = reply.GetMoreData()
	msg.SourceAddress = reply.SourceAddress
	msg.TargetAddress = reply.TargetAddress
	if pdu != nil {
		pdu.Clear()
		arr, err := reply.Data.SubArray(0, reply.Data.Size())
		if err != nil {
			_ = data.SetPosition(original)
			return false, err
		}
		if err = pdu.Set(arr); err != nil {
			_ = data.SetPosition(original)
			return false, err
		}
	}

	ret := data.Position() != data.Size()
	if !found {
		_ = data.SetPosition(original)
	}
	return ret, nil
}

// GetPdu returns the get PDU from data.
//
// Parameters:
//
//	value: Data.
//
// Returns:
//
//	PDU from the data.
func (g *GXDLMSTranslator) GetPdu(value []byte) ([]byte, error) {
	return g.GetPduFromByteBuffer(types.NewGXByteBufferWithData(value))
}

// GetPduFromByteBuffer returns PDU from data.
//
// Parameters:
//
//	value: Data.
//
// Returns:
//
//	PDU from the data.
func (g *GXDLMSTranslator) GetPduFromByteBuffer(value *types.GXByteBuffer) ([]byte, error) {
	if value == nil || value.Available() == 0 {
		return nil, errors.New("message is empty")
	}

	data := NewGXReplyData()
	data.SetXml(settings.NewGXDLMSTranslatorStructure(g.outputType, g.OmitXmlNameSpace, g.Hex, g.ShowStringAsHex, g.Comments, g.tags))
	conf := settings.NewGXDLMSSettingsWithParams(true, true, enums.InterfaceTypeHDLC, nil)
	g.GetCiphering(conf, true)

	pos := value.Position()
	first, err := value.Uint8At(pos)
	if err != nil {
		return nil, err
	}
	if first == 0x7E {
		conf.InterfaceType = enums.InterfaceTypeHDLC
	} else if value.Available() > 1 {
		header, err := value.Uint16At(pos)
		if err != nil {
			return nil, err
		}
		if header == 0x0001 {
			conf.InterfaceType = enums.InterfaceTypeWRAPPER
		} else {
			return nil, errors.New("invalid DLMS framing")
		}
	} else {
		return nil, errors.New("invalid DLMS framing")
	}

	found, err := getData(conf, value, data, nil)
	if err != nil {
		return nil, err
	}
	// Only fully assembled PDUs are returned.
	if !found || data.IsMoreData() {
		return nil, nil
	}
	return data.Data.SubArray(0, data.Data.Size())
}

// Clear returns the clear MessageToXml internal settings.
func (g *GXDLMSTranslator) Clear() {
	g.multipleFrames = false
	g.pduFrames.Clear()
	g.senderAddress = 0
	g.lastIFrame = [2]uint8{}
	g.sending = false
	g.sSendSequence = 0
	g.sReceiveSequence = 0
	g.rSendSequence = 0
	g.rReceiveSequence = 0
	g.sAck = 0
	g.rAck = 0
}

// MessageToXmlFromByteArray converts message to XML.
//
// Parameters:
//
//	value: Bytes to convert.
//
// Returns:
//
//	Converted xml.
func (g *GXDLMSTranslator) MessageToXmlFromByteArray(value []byte) string {
	return g.MessageToXmlFromByteBuffer(types.NewGXByteBufferWithData(value))
}

// MessageToXmlFromByteBuffer converts message to XML.
//
// Parameters:
//
//	value: Message to convert.
//	value: Bytes to convert.
//
// Returns:
//
//	Converted xml.
func (g *GXDLMSTranslator) MessageToXmlFromByteBuffer(value *types.GXByteBuffer) string {
	msg := &GXDLMSTranslatorMessage{Message: value}
	_, _ = g.MessageToXml(msg)
	return msg.Xml
}

// GetLogicalAndPhysicalAddress preserves the legacy by-value address API.
//
// Deprecated: Use [GXDLMSTranslator.LogicalAndPhysicalAddress] to receive both values.
//
// Parameters:
//
//	value: Server address.
//	logical: Logical server address.
//	physical: Physical server address.
func (g *GXDLMSTranslator) GetLogicalAndPhysicalAddress(value int, _, _ int) {
	g.LogicalAndPhysicalAddress(value)
}

// MessageToXml returns the convert message to xml.
//
// Parameters:
//
//	msg: Translator message data.
//
// Returns:
//
//	Converted xml.
func (g *GXDLMSTranslator) MessageToXml(msg *GXDLMSTranslatorMessage) (string, error) {
	g.ensureTags()
	if msg == nil || msg.Message == nil || msg.Message.Size() == 0 {
		return "", errors.New("message is empty")
	}

	msg.exception = nil
	msg.SystemTitle = nil
	data := NewGXReplyData()
	xml := settings.NewGXDLMSTranslatorStructure(g.outputType, g.OmitXmlNameSpace, g.Hex, g.ShowStringAsHex, g.Comments, g.tags)
	conf := settings.NewGXDLMSSettingsWithParams(true, true, msg.InterfaceType, nil)
	g.GetCiphering(conf, true)
	data.SetXml(xml)
	offset := msg.Message.Position()

	appendRawLine := func(v string) {
		xml.AppendStringLine(v)
		xml.AppendString("\r\n")
	}
	isCoAPData := func(buff *types.GXByteBuffer) bool {
		if buff == nil || buff.Available() < 4 {
			return false
		}
		first, err := buff.Uint8At(buff.Position())
		if err != nil {
			return false
		}
		return (first&0xC0) == 0x40 && (first&0x0F) <= 8
	}
	translatePDU := func(source *types.GXByteBuffer, omitDeclaration bool, omitNameSpace bool) (string, error) {
		if source == nil || source.Available() == 0 {
			return "", nil
		}
		arr, err := source.SubArray(source.Position(), source.Available())
		if err != nil {
			return "", err
		}
		tmp := types.NewGXByteBufferWithData(arr)
		tmpXML := settings.NewGXDLMSTranslatorStructure(g.outputType, omitNameSpace, g.Hex, g.ShowStringAsHex, g.Comments, g.tags)
		return g.pduToXml(tmpXML, tmp, omitDeclaration, omitNameSpace, true, msg)
	}
	appendPDU := func(blockLabel string) error {
		if data.Data == nil || data.Data.Size() == 0 {
			if (data.FrameId()&0x1) != 0 && data.Command() == enums.CommandNone {
				if !g.CompletePdu {
					appendRawLine("<Command Value=\"NextFrame\" />")
				}
				g.multipleFrames = true
				return nil
			}
			msg.Command = data.Command()
			if blockLabel == "NextFrame" && data.FrameId()&3 == 3 && data.Command() != enums.CommandNone {
				xml.AppendStartTag(int(data.Command()), "", "", false)
				xml.AppendEndTag(int(data.Command()), false)
			} else {
				appendRawLine(fmt.Sprintf("<Command Value=\"%s\" />", strings.ToUpper(data.Command().String())))
			}
			return nil
		}

		var pdu string
		if g.multipleFrames || (data.GetMoreData()&enums.RequestTypesFrame) != 0 {
			if g.CompletePdu {
				arr, err := data.Data.SubArray(data.Data.Position(), data.Data.Available())
				if err != nil {
					return err
				}
				if err = g.pduFrames.Set(arr); err != nil {
					return err
				}
				if data.GetMoreData() == enums.RequestTypesNone {
					var err error
					pdu, err = translatePDU(&g.pduFrames, true, true)
					g.pduFrames.Clear()
					if err != nil {
						return err
					}
				}
			} else {
				pdu = fmt.Sprintf("<%s Value=\"%s\" />", blockLabel, data.Data.RemainingHexString(false))
			}
			// A final HDLC segment has no Frame flag of its own.
			g.multipleFrames = data.GetMoreData()&enums.RequestTypesFrame != 0
		} else {
			if g.pduFrames.Size() != 0 {
				arr, err := data.Data.SubArray(data.Data.Position(), data.Data.Available())
				if err != nil {
					return err
				}
				if err = g.pduFrames.Set(arr); err != nil {
					return err
				}
				pdu, err = translatePDU(&g.pduFrames, true, true)
				g.pduFrames.Clear()
				if err != nil {
					return err
				}
			} else if g.CompletePdu {
				arr, err := data.Data.SubArray(data.Data.Position(), data.Data.Available())
				if err != nil {
					return err
				}
				if err = g.pduFrames.Set(arr); err != nil {
					return err
				}
				if data.GetMoreData() == enums.RequestTypesNone {
					pdu, err = translatePDU(&g.pduFrames, true, true)
					g.pduFrames.Clear()
					if err != nil {
						return err
					}
				}
			} else {
				var err error
				pdu, err = translatePDU(data.Data, true, true)
				if err != nil {
					return err
				}
			}
		}

		if pdu != "" {
			wrapped := !g.PduOnly && !strings.HasPrefix(pdu, "<NextFrame")
			if wrapped {
				appendRawLine("<PDU>")
			}
			if blockLabel == "NextFrame" && !strings.HasPrefix(pdu, "<NextFrame") &&
				(data.Command() == enums.CommandUa || data.Command() == enums.CommandSnrm) {
				xml.AppendStartTag(int(data.Command()), "", "", false)
				appendRawLine(pdu)
				xml.AppendEndTag(int(data.Command()), false)
			} else {
				appendRawLine(pdu)
			}
			if wrapped {
				appendRawLine("</PDU>")
			}
		}
		return nil
	}

	handleErr := func(err error) (string, error) {
		msg.exception = err
		appendRawLine(err.Error())
		msg.Xml = xml.String()
		return msg.Xml, err
	}

	first, _ := msg.Message.Uint8At(msg.Message.Position())
	header, _ := msg.Message.Uint16At(msg.Message.Position())

	parseWithInterface := func(it enums.InterfaceType) (bool, error) {
		msg.InterfaceType = it
		conf.InterfaceType = it
		if it == enums.InterfaceTypeCoAP && conf.Coap != nil {
			conf.Coap.Reset()
		}
		ok, err := getData(conf, msg.Message, data, nil)
		if err != nil {
			return false, err
		}
		if !ok {
			return false, nil
		}
		msg.moreData = data.GetMoreData()
		msg.SourceAddress = data.SourceAddress
		msg.TargetAddress = data.TargetAddress
		return true, nil
	}

	if (msg.InterfaceType == enums.InterfaceTypeHDLC || msg.InterfaceType == enums.InterfaceTypeHdlcWithModeE) && first == 0x7E {
		ok, err := parseWithInterface(enums.InterfaceTypeHDLC)
		if err != nil {
			return handleErr(err)
		}
		if ok {
			if !g.PduOnly {
				appendRawLine(fmt.Sprintf("<HDLC len=\"%X\" >", data.PacketLength-offset))
				appendRawLine(fmt.Sprintf("<TargetAddress Value=\"%X\" />", conf.ServerAddress))
				appendRawLine(fmt.Sprintf("<SourceAddress Value=\"%X\" />", conf.ClientAddress))
				if g.Comments {
					// Use the original HDLC source address to identify retransmissions.
					pos := msg.Message.Position()
					_ = msg.Message.SetPosition(offset)
					var target, source int
					_ = g.GetAddressInfo(enums.InterfaceTypeHDLC, msg.Message, &target, &source)
					_ = msg.Message.SetPosition(pos)
					g.checkFrame(data.FrameId(), xml, source)
				}
				appendRawLine(fmt.Sprintf("<FrameType Value=\"%X\" />", data.FrameId()))
			}
			if err = appendPDU("NextFrame"); err != nil {
				return handleErr(err)
			}
			if !g.PduOnly {
				appendRawLine("</HDLC>")
			}
			g.UpdateAddress(conf, msg)
			msg.Xml = xml.String()
			return msg.Xml, nil
		}
	}

	if (msg.InterfaceType == enums.InterfaceTypeHDLC || msg.InterfaceType == enums.InterfaceTypeWRAPPER || msg.InterfaceType == enums.InterfaceTypePrimeDcWrapper) && msg.Message.Available() > 1 && header == 0x0001 {
		wrapperType := enums.InterfaceTypeWRAPPER
		if msg.InterfaceType == enums.InterfaceTypePrimeDcWrapper {
			wrapperType = enums.InterfaceTypePrimeDcWrapper
		}
		ok, err := parseWithInterface(wrapperType)
		if err != nil {
			return handleErr(err)
		}
		if ok {
			if !g.PduOnly {
				appendRawLine(fmt.Sprintf("<WRAPPER len=\"%s\" >", xml.IntegerToHex(data.Data.Size(), 0, g.Hex)))
				appendRawLine(fmt.Sprintf("<SourceAddress Value=\"%X\" />", conf.ClientAddress))
				appendRawLine(fmt.Sprintf("<TargetAddress Value=\"%X\" />", conf.ServerAddress))
			}
			if conf.Coap != nil && conf.Coap.HasBlock && !g.CompletePdu {
				g.multipleFrames = true
			}
			if err = appendPDU("Block"); err != nil {
				return handleErr(err)
			}
			if !g.PduOnly {
				appendRawLine("</WRAPPER>")
			}
			g.UpdateAddress(conf, msg)
			msg.Xml = xml.String()
			return msg.Xml, nil
		}
	}

	if (msg.InterfaceType == enums.InterfaceTypeHDLC || msg.InterfaceType == enums.InterfaceTypePlc) && first == 0x02 {
		ok, err := parseWithInterface(enums.InterfaceTypePlc)
		if err != nil {
			return handleErr(err)
		}
		if ok {
			if !g.PduOnly {
				appendRawLine(fmt.Sprintf("<Plc len=\"%X\" >", data.PacketLength-offset))
				if g.Comments {
					switch enums.PlcSourceAddress(data.TargetAddress) {
					case enums.PlcSourceAddressInitiator:
						xml.AppendComment("Initiator")
					case enums.PlcSourceAddressNew:
						xml.AppendComment("New")
					}
					if enums.PlcDestinationAddress(data.SourceAddress) == enums.PlcDestinationAddressAllPhysical {
						xml.AppendComment("AllPhysical")
					}
				}
				appendRawLine(fmt.Sprintf("<SourceAddress Value=\"%X\" />", data.TargetAddress))
				appendRawLine(fmt.Sprintf("<DestinationAddress Value=\"%X\" />", data.SourceAddress))
			}
			if err = appendPDU("NextFrame"); err != nil {
				return handleErr(err)
			}
			if !g.PduOnly {
				appendRawLine("</Plc>")
			}
			g.UpdateAddress(conf, msg)
			msg.Xml = xml.String()
			return msg.Xml, nil
		}
	}

	if (msg.InterfaceType == enums.InterfaceTypeHDLC || msg.InterfaceType == enums.InterfaceTypePlcHdlc) &&
		getPlcSfskFrameSize(msg.Message) != 0 {
		ok, err := parseWithInterface(enums.InterfaceTypePlcHdlc)
		if err != nil {
			return handleErr(err)
		}
		if ok {
			if !g.PduOnly {
				appendRawLine(fmt.Sprintf("<PlcSFsk len=\"%X\" >", data.PacketLength-offset))
				appendRawLine(fmt.Sprintf("<SourceAddress Value=\"%X\" />", data.TargetAddress))
				appendRawLine(fmt.Sprintf("<DestinationAddress Value=\"%X\" />", data.SourceAddress))
			}
			if err = appendPDU("NextFrame"); err != nil {
				return handleErr(err)
			}
			if !g.PduOnly {
				appendRawLine("</PlcSFsk>")
			}
			g.UpdateAddress(conf, msg)
			msg.Xml = xml.String()
			return msg.Xml, nil
		}
	}

	if (msg.InterfaceType == enums.InterfaceTypeHDLC || msg.InterfaceType == enums.InterfaceTypeWiredMBus) && IsWiredMBusData(msg.Message) {
		ok, err := parseWithInterface(enums.InterfaceTypeWiredMBus)
		if err != nil {
			return handleErr(err)
		}
		if ok {
			if !g.PduOnly {
				appendRawLine(fmt.Sprintf("<WiredMBus len=\"%X\" >", data.PacketLength-offset))
				appendRawLine(fmt.Sprintf("<TargetAddress Value=\"%X\" />", conf.ServerAddress))
				appendRawLine(fmt.Sprintf("<SourceAddress Value=\"%X\" />", conf.ClientAddress))
			}
			if err = appendPDU("NextFrame"); err != nil {
				return handleErr(err)
			}
			if !g.PduOnly {
				appendRawLine("</WiredMBus>")
			}
			g.UpdateAddress(conf, msg)
			msg.Xml = xml.String()
			return msg.Xml, nil
		}
	}

	if msg.InterfaceType == enums.InterfaceTypeCoAP || msg.InterfaceType == enums.InterfaceTypeHDLC || isCoAPData(msg.Message) {
		ok, err := parseWithInterface(enums.InterfaceTypeCoAP)
		if err != nil {
			return handleErr(err)
		}
		if ok {
			if !g.PduOnly {
				appendRawLine(fmt.Sprintf("<CoAP len=\"%s\" >", xml.IntegerToHex(data.Data.Size(), 0, g.Hex)))
				if conf.Coap != nil {
					switch conf.Coap.Class {
					case constants.CoAPClassMethod:
						appendRawLine(fmt.Sprintf("<Code Value=\"Method.%v\" />", conf.Coap.Method))
					case constants.CoAPClassSuccess:
						appendRawLine(fmt.Sprintf("<Code Value=\"Success.%v\" />", conf.Coap.Success))
					case constants.CoAPClassClientError:
						appendRawLine(fmt.Sprintf("<Code Value=\"ClientError.%v\" />", conf.Coap.ClientError))
					case constants.CoAPClassServerError:
						appendRawLine(fmt.Sprintf("<Code Value=\"ServerError.%v\" />", conf.Coap.ServerError))
					case constants.CoAPClassSignaling:
						appendRawLine(fmt.Sprintf("<Code Value=\"Signaling.%v\" />", conf.Coap.Signaling))
					}
					appendRawLine(fmt.Sprintf("<MessageId Value=\"%d\" />", conf.Coap.MessageId))
					appendRawLine(fmt.Sprintf("<Token Value=\"%X\" />", conf.Coap.Token))
					if conf.Coap.Host != "" {
						appendRawLine(fmt.Sprintf("<Host Value=\"%s\" />", html.EscapeString(conf.Coap.Host)))
					}
					if conf.Coap.Port != 0 {
						appendRawLine(fmt.Sprintf("<Port Value=\"%d\" />", conf.Coap.Port))
					}
					if conf.Coap.Path != "" {
						appendRawLine(fmt.Sprintf("<Path Value=\"%s\" />", html.EscapeString(conf.Coap.Path)))
					}
					if conf.Coap.ContentFormat != enums.CoAPContentTypeNone {
						content := conf.Coap.ContentFormat.String()
						if content == "" {
							content = strconv.Itoa(int(conf.Coap.ContentFormat))
						}
						appendRawLine(fmt.Sprintf("<ContentType Value=\"%s\" />", content))
					}
					if conf.Coap.IfNoneMatch != enums.CoAPContentTypeNone {
						appendRawLine(fmt.Sprintf("<IfNoneMatch Value=\"%v\" />", conf.Coap.IfNoneMatch))
					}
					if conf.Coap.HasBlock && data.GetMoreData() != enums.RequestTypesNone {
						appendRawLine(fmt.Sprintf("<MoreData BlockNumber=\"%d\" />", conf.Coap.BlockNumber+1))
					}
					if conf.Coap.MaxAge != 0 {
						appendRawLine(fmt.Sprintf("<MaxAge Value=\"%d\" />", conf.Coap.MaxAge))
					}
					for k, v := range conf.Coap.Options {
						if ba, ok := v.([]byte); ok {
							appendRawLine(fmt.Sprintf("<Unknown Option=\"%d\" Value=\"0x%s\" />", k, types.ToHex(ba, false)))
						} else {
							appendRawLine(fmt.Sprintf("<Unknown Option=\"%d\" Value=\"%v\" />", k, v))
						}
					}
				}
			}
			if conf.Coap != nil && conf.Coap.HasBlock && !g.CompletePdu {
				g.multipleFrames = true
			}
			if err = appendPDU("Block"); err != nil {
				return handleErr(err)
			}
			if !g.PduOnly {
				appendRawLine("</CoAP>")
			}
			g.UpdateAddress(conf, msg)
			msg.Xml = xml.String()
			return msg.Xml, nil
		}
	}

	if (msg.InterfaceType == enums.InterfaceTypeHDLC || msg.InterfaceType == enums.InterfaceTypeWirelessMBus) && isWirelessMBusData(msg.Message) {
		ok, err := parseWithInterface(enums.InterfaceTypeWirelessMBus)
		if err != nil {
			return handleErr(err)
		}
		if ok {
			if !g.PduOnly {
				appendRawLine(fmt.Sprintf("<WirelessMBus len=\"%X\" >", data.PacketLength-offset))
				appendRawLine(fmt.Sprintf("<TargetAddress Value=\"%X\" />", conf.ServerAddress))
				appendRawLine(fmt.Sprintf("<SourceAddress Value=\"%X\" />", conf.ClientAddress))
			}
			if err = appendPDU("NextFrame"); err != nil {
				return handleErr(err)
			}
			if !g.PduOnly {
				appendRawLine("</WirelessMBus>")
			}
			g.UpdateAddress(conf, msg)
			msg.Xml = xml.String()
			return msg.Xml, nil
		}
	}

	if msg.InterfaceType == enums.InterfaceTypeSMS && msg.Message.Available() > 2 {
		ok, err := parseWithInterface(enums.InterfaceTypeSMS)
		if err != nil {
			return handleErr(err)
		}
		if ok {
			if !g.PduOnly {
				appendRawLine(fmt.Sprintf("<SMS len=\"%s\" >", xml.IntegerToHex(data.Data.Size(), 0, g.Hex)))
				appendRawLine(fmt.Sprintf("<Destination AP Value=\"%X\" />", conf.ClientAddress))
				appendRawLine(fmt.Sprintf("<Source AP Value=\"%X\" />", conf.ServerAddress))
			}
			if conf.Coap != nil && conf.Coap.HasBlock && !g.CompletePdu {
				g.multipleFrames = true
			}
			if err = appendPDU("Block"); err != nil {
				return handleErr(err)
			}
			if !g.PduOnly {
				appendRawLine("</SMS>")
			}
			g.UpdateAddress(conf, msg)
			msg.Xml = xml.String()
			return msg.Xml, nil
		}
	}

	return handleErr(errors.New("invalid DLMS framing"))
}

// PduToXmlFromByteArray converts bytes to XML.
//
// Parameters:
//
//	value: Bytes to convert.
//
// Returns:
//
//	Converted xml.
func (g *GXDLMSTranslator) PduToXmlFromByteArray(value []byte) (string, error) {
	return g.PduToXmlFromByteBuffer(types.NewGXByteBufferWithData(value))
}

// PduToXmlFromByteBuffer returns the convert bytes to xml.
//
// Parameters:
//
//	value: Bytes to convert.
//
// Returns:
//
//	Converted xml.
func (g *GXDLMSTranslator) PduToXmlFromByteBuffer(value *types.GXByteBuffer) (string, error) {
	g.ensureTags()

	msg := &GXDLMSTranslatorMessage{}
	xml := settings.NewGXDLMSTranslatorStructure(g.outputType, g.OmitXmlNameSpace, g.Hex, g.ShowStringAsHex, g.Comments, g.tags)
	return g.pduToXml(xml, value, g.OmitXmlDeclaration, g.OmitXmlNameSpace, true, msg)
}

// XmlToPdu converts XML into a DLMS protocol data unit.
//
// Deprecated: Use [GXDLMSTranslator.XMLToPDU].
//
// Parameters:
//
//	xml: Converted xml.
//
// Returns:
//
//	Converted bytes.
func (g *GXDLMSTranslator) XmlToPdu(xml string) ([]byte, error) {
	return g.encodePDUXML(xml, nil)
}

type translatorXMLNode struct {
	XMLName xml.Name
	Attrs   []xml.Attr          `xml:",any,attr"`
	Nodes   []translatorXMLNode `xml:",any"`
	Text    string              `xml:",chardata"`
}

func (g *GXDLMSTranslator) getNodeTagID(node translatorXMLNode, s *gxDLMSXmlSettings) (int, bool) {
	if s == nil || s.Tags == nil {
		return 0, false
	}
	name := node.XMLName.Local
	if s.OutputType() == enums.TranslatorOutputTypeSimpleXML {
		name = strings.ToLower(name)
	}
	v, ok := s.Tags[name]
	return v, ok
}

func (g *GXDLMSTranslator) getNodeValue(node translatorXMLNode) string {
	for _, a := range node.Attrs {
		if strings.EqualFold(a.Name.Local, "Value") {
			return strings.TrimSpace(a.Value)
		}
	}
	return strings.TrimSpace(node.Text)
}

func (g *GXDLMSTranslator) elementChildren(node translatorXMLNode) []translatorXMLNode {
	ret := make([]translatorXMLNode, 0, len(node.Nodes))
	for _, n := range node.Nodes {
		if n.XMLName.Local != "" {
			ret = append(ret, n)
		}
	}
	return ret
}

func (g *GXDLMSTranslator) updateDataType(node translatorXMLNode, s *gxDLMSXmlSettings, tag int) (*types.GXByteBuffer, error) {
	if tag < settings.DataTypeOffset {
		return nil, nil
	}
	dt := enums.DataType(tag - settings.DataTypeOffset)
	if dt == enums.DataTypeCompactArray {
		encoded, err := g.encodeCompactXML(node, s)
		if err != nil {
			return nil, err
		}
		return nil, s.Data.Set(encoded)
	}
	if dt == enums.DataTypeArray || dt == enums.DataTypeStructure {
		bb := types.NewGXByteBuffer()
		if err := bb.SetUint8(uint8(dt)); err != nil {
			return nil, err
		}
		return bb, nil
	}

	raw := g.getNodeValue(node)
	integerWidths := map[enums.DataType]int{enums.DataTypeInt8: 1, enums.DataTypeInt16: 2, enums.DataTypeInt32: 4, enums.DataTypeInt64: 8, enums.DataTypeUint8: 1, enums.DataTypeUint16: 2, enums.DataTypeUint32: 4, enums.DataTypeUint64: 8, enums.DataTypeEnum: 1, enums.DataTypeBcd: 1, enums.DataTypeDeltaInt8: 1, enums.DataTypeDeltaInt16: 2, enums.DataTypeDeltaInt32: 4, enums.DataTypeDeltaUint8: 1, enums.DataTypeDeltaUint16: 2, enums.DataTypeDeltaUint32: 4}
	if width, ok := integerWidths[dt]; ok {
		signed := dt == enums.DataTypeInt8 || dt == enums.DataTypeInt16 || dt == enums.DataTypeInt32 || dt == enums.DataTypeInt64 || dt == enums.DataTypeDeltaInt8 || dt == enums.DataTypeDeltaInt16 || dt == enums.DataTypeDeltaInt32
		var v uint64
		var err error
		if s.showNumericsAsHex {
			if strings.HasPrefix(raw, "-") {
				n, e := strconv.ParseInt(raw, 16, width*8)
				v = uint64(n)
				err = e
			} else {
				v, err = strconv.ParseUint(raw, 16, width*8)
			}
		} else if signed {
			n, e := strconv.ParseInt(raw, 10, width*8)
			v = uint64(n)
			err = e
		} else {
			v, err = strconv.ParseUint(raw, 10, width*8)
		}
		if err != nil {
			return nil, err
		}
		if err = s.Data.SetUint8(byte(dt)); err != nil {
			return nil, err
		}
		for i := width - 1; i >= 0; i-- {
			if err = s.Data.SetUint8(byte(v >> uint(i*8))); err != nil {
				return nil, err
			}
		}
		return nil, nil
	}
	// Floating point XML values preserve their IEEE bits, including NaNs.
	if dt == enums.DataTypeFloat32 || dt == enums.DataTypeFloat64 || dt == enums.DataTypeDateTime || dt == enums.DataTypeDate || dt == enums.DataTypeTime {
		width := map[enums.DataType]int{enums.DataTypeFloat32: 4, enums.DataTypeFloat64: 8, enums.DataTypeDateTime: 12, enums.DataTypeDate: 5, enums.DataTypeTime: 4}[dt]
		value, err := hex.DecodeString(raw)
		if err != nil {
			return nil, err
		}
		if len(value) != width {
			return nil, fmt.Errorf("invalid %s length: %d", dt, len(value))
		}
		if err = s.Data.SetUint8(uint8(dt)); err != nil {
			return nil, err
		}
		return nil, s.Data.Set(value)
	}
	var value any
	switch dt {
	case enums.DataTypeNone:
		value = nil
	case enums.DataTypeBoolean:
		if !strings.EqualFold(raw, "true") && !strings.EqualFold(raw, "false") && raw != "0" && raw != "1" {
			return nil, fmt.Errorf("invalid Boolean value: %s", raw)
		}
		value = strings.EqualFold(raw, "true") || raw == "1"
	case enums.DataTypeString, enums.DataTypeStringUTF8:
		raw = node.Text
		for _, a := range node.Attrs {
			if strings.EqualFold(a.Name.Local, "Value") {
				raw = a.Value
				break
			}
		}
		if s.ShowStringAsHex {
			decoded, err := hex.DecodeString(strings.ReplaceAll(raw, " ", ""))
			if err != nil {
				return nil, err
			}
			value = string(decoded)
		} else {
			value = raw
		}
	case enums.DataTypeOctetString:
		value = strings.TrimPrefix(raw, "0x")
	case enums.DataTypeBitString:
		v, err := types.NewGXBitStringFromString(raw)
		if err != nil {
			return nil, err
		}
		value = *v
	default:
		return nil, fmt.Errorf("unsupported data type in XmlToData: %v", dt)
	}

	if err := internal.SetData(&s.Settings, &s.Data, dt, value); err != nil {
		return nil, err
	}
	return nil, nil
}

func (g *GXDLMSTranslator) getAllDataNodes(nodes []translatorXMLNode, s *gxDLMSXmlSettings) error {
	for _, n := range nodes {
		tag, ok := g.getNodeTagID(n, s)
		if !ok {
			return fmt.Errorf("unknown XML data element: %s", n.XMLName.Local)
		}
		if tag == int(internal.TranslatorTagsRawData) {
			if err := s.Data.SetHexString(g.getNodeValue(n)); err != nil {
				return err
			}
			continue
		}
		if enums.DataType(tag-settings.DataTypeOffset) == enums.DataTypeCompactArray {
			encoded, err := g.encodeCompactXML(n, s)
			if err != nil {
				return err
			}
			if err = s.Data.Set(encoded); err != nil {
				return err
			}
			continue
		}
		preData, err := g.updateDataType(n, s, tag)
		if err != nil {
			return err
		}
		if preData != nil {
			children := g.elementChildren(n)
			if err = types.SetObjectCount(len(children), preData); err != nil {
				return err
			}
			prefixed, err := preData.SubArray(0, preData.Size())
			if err != nil {
				return err
			}
			if err = s.Data.Set(prefixed); err != nil {
				return err
			}
			if err = g.getAllDataNodes(children, s); err != nil {
				return err
			}
		}
	}
	return nil
}

// XmlToData converts typed XML into A-XDR data.
//
// Deprecated: Use [GXDLMSTranslator.XMLToData].
//
// Parameters:
//
//	xml: XML data.
//
// Returns:
//
//	Data in bytes.
func (g *GXDLMSTranslator) XmlToData(xmlData string) ([]byte, error) {
	g.ensureTags()
	var root translatorXMLNode
	if err := xml.Unmarshal([]byte(xmlData), &root); err != nil {
		return nil, err
	}
	s := &gxDLMSXmlSettings{
		showNumericsAsHex: g.Hex && g.outputType == enums.TranslatorOutputTypeSimpleXML,
		outputType:        g.outputType,
		ShowStringAsHex:   g.ShowStringAsHex,
		Tags:              g.tagsByName,
		Data:              *types.NewGXByteBuffer(),
	}
	dataTags := make(map[int]string)
	if g.outputType == enums.TranslatorOutputTypeSimpleXML {
		simpleGetDataTypeTags(dataTags)
	} else {
		standardGetDataTypeTags(dataTags)
	}
	s.Tags = make(map[string]int)
	for k, v := range dataTags {
		if g.outputType == enums.TranslatorOutputTypeSimpleXML {
			v = strings.ToLower(v)
		}
		s.Tags[v] = k
	}
	for k, v := range g.tagsByName {
		if _, exists := s.Tags[k]; !exists {
			s.Tags[k] = v
		}
	}
	s.Tags["RawData"] = int(internal.TranslatorTagsRawData)
	s.Tags["rawdata"] = int(internal.TranslatorTagsRawData)
	if err := g.getAllDataNodes([]translatorXMLNode{root}, s); err != nil {
		return nil, err
	}
	return s.Data.SubArray(0, s.Data.Size())
}

// DataToXmlFromString converts data bytes to XML.
//
// Parameters:
//
//	data: Data to parse as a hex string.
//	xml: Generated xml.
func (g *GXDLMSTranslator) DataToXmlFromString(data string, xml string) (string, error) {
	bb := types.GXByteBuffer{}
	err := bb.SetHexString(data)
	if err != nil {
		return "", err
	}
	return g.DataToXmlFromByteBuffer(&bb, xml)
}

// DataToXml returns the convert data bytes to XML.
//
// Parameters:
//
//	data: Data to parse.
//	xml: Generated xml.
func (g *GXDLMSTranslator) DataToXml(data []byte, xml string) (string, error) {
	return g.DataToXmlFromByteBuffer(types.NewGXByteBufferWithData(data), xml)
}

// DataToXmlFromByteBuffer converts data bytes to XML.
//
// Parameters:
//
//	data: Data to parse.
//	xml: Generated xml.
func (g *GXDLMSTranslator) DataToXmlFromByteBuffer(data *types.GXByteBuffer, _ string) (string, error) {
	g.ensureTags()
	if data == nil {
		return "", errors.New("data is nil")
	}

	info := internal.GXDataInfo{}
	conf := settings.NewGXDLMSSettingsWithParams(false, true, enums.InterfaceTypeHDLC, nil)
	info.Xml = settings.NewGXDLMSTranslatorStructure(g.outputType, g.OmitXmlNameSpace, g.Hex, g.ShowStringAsHex, g.Comments, g.tags)
	_, err := internal.GetData(conf, data, &info)
	if err == nil && !info.Complete {
		err = io.ErrUnexpectedEOF
	}

	xml := info.Xml.String()
	if data.Position() != data.Size() {
		xml += "<!--\r\n"
		xml += "Extra data:\r\n"
		xml += data.RemainingHexString(true)
		xml += "\r\n-->"
	}
	return xml, err
}

// ValueToXml returns the convert data to xml.
func (g *GXDLMSTranslator) ValueToXml(value any) (string, error) {
	tags := make(map[int]string)
	GetDataTypeTags(tags)
	xml := settings.NewGXDLMSTranslatorStructure(enums.TranslatorOutputTypeSimpleXML, true, false, false, false, tags)

	dt, err := internal.GetDLMSDataType(reflect.TypeOf(value))
	if err != nil {
		return "", err
	}

	buff := types.NewGXByteBuffer()
	if err = internal.SetData(nil, buff, dt, value); err != nil {
		return "", err
	}

	info := internal.GXDataInfo{}
	info.Xml = xml
	conf := settings.NewGXDLMSSettingsWithParams(false, true, enums.InterfaceTypeHDLC, nil)
	_, err = internal.GetData(conf, buff, &info)
	if err != nil {
		return "", err
	}
	return xml.String(), nil
}
