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
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"

	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"

	"github.com/Gurux/gxdlms-go/secure"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
)

// NewGXDLMSTranslator creates a translator using the selected XML vocabulary.
// A translator holds frame sequence state and must not be used concurrently.
func NewGXDLMSTranslator(outputType enums.TranslatorOutputType) *GXDLMSTranslator {
	g := &GXDLMSTranslator{outputType: outputType, Hex: true, ShowStringAsHex: false}
	g.ensureTags()
	return g
}

// ensureTags also makes the zero value usable with the simple XML vocabulary.
func (g *GXDLMSTranslator) ensureTags() {
	if g.tags == nil {
		g.tags = make(map[int]string)
	}
	confirmation := "DataNotificationConfirm"
	if g.outputType == enums.TranslatorOutputTypeStandardXML {
		confirmation = "data-notification-confirm"
	}
	g.tags[int(enums.CommandDataNotificationConfirm)] = confirmation
	if g.tagsByName == nil {
		g.tagsByName = make(map[string]int)
		g.GetTags(g.outputType, g.tags, g.tagsByName)
		g.tagsByName[strings.ToLower(confirmation)] = int(enums.CommandDataNotificationConfirm)
	}
}

// encodePDUXML interprets XML using the same numeric and string policy as the decoder.
func (g *GXDLMSTranslator) encodePDUXML(input string, state *gxDLMSXmlSettings) ([]byte, error) {
	g.ensureTags()
	var root translatorXMLNode
	if err := xml.Unmarshal([]byte(input), &root); err != nil {
		return nil, err
	}
	if state == nil {
		state = &gxDLMSXmlSettings{showNumericsAsHex: g.Hex && g.outputType == enums.TranslatorOutputTypeSimpleXML, outputType: g.outputType, ShowStringAsHex: g.ShowStringAsHex, Tags: g.tagsByName}
	}
	if state.Tags == nil {
		state.Tags = g.tagsByName
	}
	canonical := make(map[int]string)
	g.GetTags(enums.TranslatorOutputTypeSimpleXML, canonical, make(map[string]int))
	name := func(n translatorXMLNode) string {
		if strings.EqualFold(n.XMLName.Local, "Data") {
			return "data"
		}
		switch n.XMLName.Local {
		case "result":
			return "result"
		case "data":
			return "data"
		case "variable-name":
			return "variablename"
		case "date-time":
			return "datetime"
		}
		tag, ok := g.getNodeTagID(n, state)
		if ok {
			if text := canonical[tag]; text != "" {
				return strings.ToLower(text)
			}
		}
		return strings.ToLower(strings.NewReplacer("-", "", "_", "").Replace(n.XMLName.Local))
	}
	out := types.NewGXByteBuffer()
	var command enums.Command
	var requestType byte
	keyInfoPresent := false
	var encode func(translatorXMLNode, string) error
	number := func(n translatorXMLNode, width int) error {
		raw := g.getNodeValue(n)
		if raw == "*" && strings.Contains(strings.ToLower(n.XMLName.Local), "invoke") {
			raw = "193"
			if state.showNumericsAsHex {
				raw = "C1"
			}
		}
		base := 10
		if state.showNumericsAsHex {
			base = 16
		}
		raw = strings.TrimPrefix(raw, "0x")
		v, err := strconv.ParseUint(raw, base, width*8)
		if strings.HasPrefix(raw, "-") {
			signed, e := strconv.ParseInt(raw, base, width*8)
			v = uint64(signed)
			err = e
		}
		if err != nil {
			return fmt.Errorf("%s: %w", n.XMLName.Local, err)
		}
		for i := width - 1; i >= 0; i-- {
			if err = out.SetUint8(byte(v >> uint(i*8))); err != nil {
				return err
			}
		}
		return nil
	}
	bytes := func(n translatorXMLNode, counted bool) error {
		b := types.NewGXByteBuffer()
		if err := b.SetHexString(g.getNodeValue(n)); err != nil {
			return err
		}
		if counted {
			if err := types.SetObjectCount(b.Size(), out); err != nil {
				return err
			}
		}
		return out.Set(b.Array())
	}
	encode = func(n translatorXMLNode, parent string) error {
		key := name(n)
		tag, known := g.getNodeTagID(n, state)
		children := g.elementChildren(n)
		if tag == int(internal.TranslatorTagsListOfAccessRequestSpecification) || tag == int(internal.TranslatorTagsListOfAccessResponseSpecification) {
			if err := types.SetObjectCount(len(children), out); err != nil {
				return err
			}
		}
		if key == "datetime" && command == enums.CommandEventNotification {
			value := types.NewGXByteBuffer()
			if err := value.SetHexString(g.getNodeValue(n)); err != nil {
				return err
			}
			present := byte(0)
			if value.Size() > 0 {
				present = 1
			}
			if err := out.SetUint8(present); err != nil {
				return err
			}
			if present == 1 {
				return bytes(n, true)
			}
			return nil
		}
		if key == "datetime" && (command == enums.CommandInformationReport || command == enums.CommandGeneralCiphering || command == enums.CommandGeneralSigning || command == enums.CommandDataNotificationConfirm || command == enums.CommandDataNotification || command == enums.CommandEventNotification || command == enums.CommandAccessRequest || command == enums.CommandAccessResponse) {
			return bytes(n, true)
		}
		if known && tag >= settings.DataTypeOffset {
			local := *state
			local.Data = *types.NewGXByteBuffer()
			if err := g.getAllDataNodes([]translatorXMLNode{n}, &local); err != nil {
				return err
			}
			return out.Set(local.Data.Array())
		}
		if known && tag > 0 && tag < 256 && command == enums.CommandNone {
			if command != enums.CommandNone {
				return fmt.Errorf("nested command: %s", n.XMLName.Local)
			}
			command = enums.Command(tag)
			if command == enums.CommandDiscoverRequest || command == enums.CommandDiscoverReport || command == enums.CommandRegisterRequest {
				encoded, err := g.encodePLCXML(n, state, command)
				if err != nil {
					return err
				}
				return out.Set(encoded)
			}
			if command == enums.CommandSnrm || command == enums.CommandUa || command == enums.CommandDisconnectRequest {
				encoded, err := g.encodeNegotiationXML(n, state, command)
				if err != nil {
					return err
				}
				return out.Set(encoded)
			}
			if command == enums.CommandDataNotificationConfirm {
				if len(children) != 2 || name(children[0]) != "longinvokeidandpriority" || name(children[1]) != "datetime" || len(children[0].Nodes) != 0 || len(children[1].Nodes) != 0 {
					return fmt.Errorf("invalid Data-Notification-Confirm fields")
				}
				time := types.NewGXByteBuffer()
				if err := time.SetHexString(g.getNodeValue(children[1])); err != nil {
					return err
				}
				if time.Size() != 0 && time.Size() != 12 {
					return fmt.Errorf("invalid confirmation date-time length")
				}
			}
			if command == enums.CommandInitiateRequest || command == enums.CommandInitiateResponse || command == enums.CommandAarq || command == enums.CommandAare {
				encoded, err := g.encodeAssociationXML(n, state, command)
				if err != nil {
					return err
				}
				return out.Set(encoded)
			}
			state.Command = command
			if err := out.SetUint8(byte(tag)); err != nil {
				return err
			}
			if IsCiphered(byte(tag)) && len(children) == 0 {
				return bytes(n, true)
			}
		} else if known && tag>>8 > 0 && tag>>8 < 256 && (enums.Command(tag>>8) == command || (command == enums.CommandAccessResponse && enums.Command(tag>>8) == enums.CommandAccessRequest)) && key != "variablename" && key != "data" {
			requestType = byte(tag)
			state.RequestType = requestType
			if err := out.SetUint8(requestType); err != nil {
				return err
			}
		} else {
			switch key {
			case "variablename":
				if err := out.SetUint8(2); err != nil {
					return err
				}
				return number(n, 2)
			case "keyinfo":
				keyInfoPresent = true
				if err := out.SetUint8(1); err != nil {
					return err
				}
			case "agreedkey":
				if err := out.SetUint8(2); err != nil {
					return err
				}
			case "keyparameters":
				if err := out.SetUint8(1); err != nil {
					return err
				}
				return number(n, 1)
			case "stateerror":
				var v enums.ExceptionStateError
				var err error
				if state.OutputType() == enums.TranslatorOutputTypeSimpleXML {
					v, err = simplevalueofStateError(g.getNodeValue(n))
				} else {
					v, err = standardvalueofStateError(g.getNodeValue(n))
				}
				if err != nil {
					return err
				}
				return out.SetUint8(byte(v))
			case "serviceerror":
				if command == enums.CommandExceptionResponse {
					var v enums.ExceptionServiceError
					var err error
					if state.OutputType() == enums.TranslatorOutputTypeSimpleXML {
						v, err = simplevalueOfExceptionServiceError(g.getNodeValue(n))
					} else {
						v, err = standardvalueOfExceptionServiceError(g.getNodeValue(n))
					}
					if err != nil {
						return err
					}
					return out.SetUint8(byte(v))
				}
			case "service":
				return number(n, 1)
			case "initiateerror":
				if err := out.SetUint8(1); err != nil {
					return err
				}
			case "accessrequestlistofdata", "accessresponselistofdata", "listofaccessrequestspecification", "listofaccessresponsespecification":
				if err := types.SetObjectCount(len(children), out); err != nil {
					return err
				}
			case "classid", "blocknumberack":
				return number(n, 2)
			case "blocknumber":
				if command == enums.CommandGeneralBlockTransfer {
					return number(n, 2)
				}
				if command == enums.CommandReadRequest || command == enums.CommandReadResponse {
					return number(n, 2)
				}
				return number(n, 4)
			case "longinvokeidandpriority":
				return number(n, 4)
			case "invokeidandpriority", "attributeid", "methodid", "selector", "accessselector", "lastblock", "blockcontrol", "networkid":
				return number(n, 1)
			case "instanceid":
				return bytes(n, false)
			case "cipheredcontent":
				if command == enums.CommandGeneralCiphering && !keyInfoPresent {
					if err := out.SetUint8(0); err != nil {
						return err
					}
				}
				return bytes(n, true)
			case "rawdata", "blockdata", "cipheredservice", "systemtitle", "originatorsystemtitle", "recipientsystemtitle", "transactionid", "otherinformation", "content", "signature", "keyciphereddata":
				return bytes(n, true)
			case "datetime", "currenttime":
				return bytes(n, true)
			case "dataaccesserror", "dataaccessresult":
				value, err := g.ValueOfErrorCode(state.OutputType(), g.getNodeValue(n))
				if err != nil {
					return err
				}
				if key == "dataaccesserror" || (key == "dataaccessresult" && (command == enums.CommandGetResponse || command == enums.CommandReadResponse) && parent == "result") {
					if err = out.SetUint8(1); err != nil {
						return err
					}
				}
				return out.SetUint8(byte(value))
			case "ok":
				return out.SetUint8(0)
			case "listofdata", "listofvariableaccessspecification", "attributedescriptorlist", "valuelist":
				if err := types.SetObjectCount(len(children), out); err != nil {
					return err
				}
			case "accessselection", "methodinvocationparameters", "returnparameters":
				if err := out.SetUint8(1); err != nil {
					return err
				}
			case "reason":
				v := byte(0)
				switch strings.ToLower(g.getNodeValue(n)) {
				case "normal":
				case "urgent":
					v = 1
				case "userdefined", "user-defined":
					v = 30
				default:
					return fmt.Errorf("invalid release reason")
				}
				return out.Set([]byte{3, 0x80, 1, v})
			case "physicaldeviceaddress":
				if err := bytes(n, true); err != nil {
					return err
				}
				command = enums.CommandNone
				return nil
			case "frametype":
				return nil
			case "sourceaddress", "targetaddress":
				address, err := strconv.ParseUint(g.getNodeValue(n), 16, 32)
				if err != nil {
					return err
				}
				if key == "sourceaddress" {
					state.Settings.ClientAddress = int(address)
				} else {
					state.Settings.ServerAddress = int(address)
				}
				return nil
			case "data":
				if (command == enums.CommandGetResponse && parent != "listofdata") || command == enums.CommandReadResponse || (command == enums.CommandMethodResponse && parent == "returnparameters") {
					if err := out.SetUint8(0); err != nil {
						return err
					}
				}
			case "result":
				if command == enums.CommandSetResponse && requestType == 5 && len(children) != 0 {
					if err := types.SetObjectCount(len(children), out); err != nil {
						return err
					}
					break
				}
				if command == enums.CommandGetResponse && requestType == 2 && parent == "result" {
					if err := out.SetUint8(0); err != nil {
						return err
					}
				}
				if command == enums.CommandGetResponse && requestType == 3 {
					if err := types.SetObjectCount(len(children), out); err != nil {
						return err
					}
				}
				if len(children) == 0 {
					v, err := g.ValueOfErrorCode(state.OutputType(), g.getNodeValue(n))
					if strings.EqualFold(g.getNodeValue(n), "Success") {
						v = 0
						err = nil
					}
					if err != nil {
						return err
					}
					return out.SetUint8(byte(v))
				}
			case "accessresponsebody":
				present := byte(0)
				for _, child := range children {
					childTag, _ := g.getNodeTagID(child, state)
					if childTag == int(internal.TranslatorTagsListOfAccessRequestSpecification) {
						present = 1
					}
				}
				if err := out.SetUint8(present); err != nil {
					return err
				}
			case "accessrequestbody", "accessrequestspecification", "accessresponsespecification", "wrapper", "hdlc", "pdu", "xdlms-apdu", "acse-apdu", "notificationbody", "datavalue", "value", "parameter", "accessparameters", "attributedescriptor", "methoddescriptor", "attributedescriptorwithselection", "pblock", "datablock", "singleresponse", "choice", "variableaccessspecification":
			default:
				if command == enums.CommandConfirmedServiceError && len(children) == 0 {
					var service enums.ServiceError
					var err error
					if state.OutputType() == enums.TranslatorOutputTypeSimpleXML {
						service, err = simpleGetServiceErrorByName(n.XMLName.Local)
					} else {
						service, err = standardGetServiceErrorByName(n.XMLName.Local)
					}
					if err != nil {
						return err
					}
					var v byte
					if state.OutputType() == enums.TranslatorOutputTypeSimpleXML {
						v, err = simpleGetError(service, g.getNodeValue(n))
					} else {
						v, err = standardGetError(service, g.getNodeValue(n))
					}
					if err != nil {
						return err
					}
					return out.Set([]byte{byte(service), v})
				}
				if !known {
					return fmt.Errorf("unknown XML element: %s", n.XMLName.Local)
				}
				if len(children) == 0 {
					return fmt.Errorf("unsupported XML element: %s", n.XMLName.Local)
				}
			}
		}
		if command == enums.CommandInformationReport && tag == int(command) {
			hasTime := false
			for _, child := range children {
				if name(child) == "datetime" || name(child) == "currenttime" {
					hasTime = true
				}
			}
			if !hasTime {
				if err := out.SetUint8(0); err != nil {
					return err
				}
			}
		}
		if (command == enums.CommandReadRequest || command == enums.CommandReadResponse || command == enums.CommandWriteResponse) && tag == int(command) {
			if err := types.SetObjectCount(len(children), out); err != nil {
				return err
			}
		}
		for i, child := range children {
			if err := encode(child, key); err != nil {
				return err
			}
			if name(child) == "attributedescriptor" && (command == enums.CommandGetRequest || command == enums.CommandSetRequest) {
				if i+1 == len(children) || name(children[i+1]) != "accessselection" {
					if err := out.SetUint8(0); err != nil {
						return err
					}
				}
			}
		}
		if key == "actionrequestnormal" || key == "methodrequestnormal" {
			if len(children) > 0 && name(children[len(children)-1]) != "methodinvocationparameters" {
				return out.SetUint8(0)
			}
		}
		if command == enums.CommandMethodResponse && requestType == 1 && (strings.HasSuffix(key, "responsenormal") || key == "singleresponse") {
			if len(children) > 0 && name(children[len(children)-1]) != "returnparameters" && name(children[len(children)-1]) != "singleresponse" {
				return out.SetUint8(0)
			}
		}
		return nil
	}
	if err := encode(root, ""); err != nil {
		return nil, err
	}
	if command == enums.CommandNone {
		return nil, fmt.Errorf("XML contains no DLMS command")
	}
	if g.Security != enums.SecurityNone {
		if _, err := getGloMessage(enums.Command(out.Array()[0])); err == nil {
			return g.EncryptPDU(out.Array())
		}
	}
	return out.Array(), nil
}

// LogicalAndPhysicalAddress splits an encoded HDLC server address.
func (g *GXDLMSTranslator) LogicalAndPhysicalAddress(value int) (logical, physical int) {
	return getServerAddress(value)
}

// XMLToPDU converts a DLMS XML document to its native protocol encoding.
func (g *GXDLMSTranslator) XMLToPDU(input string) ([]byte, error) { return g.XmlToPdu(input) }

// PDUToXML converts a protocol data unit to XML.
func (g *GXDLMSTranslator) PDUToXML(value []byte) (string, error) {
	return g.PduToXmlFromByteArray(value)
}

// XMLToData converts typed XML data into A-XDR bytes.
func (g *GXDLMSTranslator) XMLToData(input string) ([]byte, error) { return g.XmlToData(input) }

// encodeAssociationXML reconstructs initiation and association APDUs using the
// native association codec so authentication and cipher policy remain shared.
func (g *GXDLMSTranslator) encodeAssociationXML(root translatorXMLNode, state *gxDLMSXmlSettings, command enums.Command) ([]byte, error) {
	conf := settings.NewGXDLMSSettingsWithParams(command == enums.CommandAare || command == enums.CommandInitiateResponse, true, enums.InterfaceTypePDU, nil)
	conf.Standard = g.Standard
	g.GetCiphering(conf, false)
	conf.ProposedConformance = 0
	conf.NegotiatedConformance = 0
	var result enums.AssociationResult
	var diagnostic enums.SourceDiagnostic
	encrypted := types.NewGXByteBuffer()
	var userInfo []byte
	replacements := make(map[byte][]byte)
	var walk func(translatorXMLNode) error
	walk = func(n translatorXMLNode) error {
		key := strings.ToLower(strings.NewReplacer("-", "", "_", "").Replace(n.XMLName.Local))
		raw := g.getNodeValue(n)
		parse := func(bits int) (uint64, error) {
			base := 10
			if state.showNumericsAsHex {
				base = 16
			}
			return strconv.ParseUint(strings.TrimPrefix(raw, "0x"), base, bits)
		}
		switch key {
		case "applicationcontextname":
			context := byte(1)
			switch strings.ToUpper(raw) {
			case "SN", "2":
				context = 2
			case "LN_WITH_CIPHERING", "3":
				context = 3
			case "SN_WITH_CIPHERING", "4":
				context = 4
			}
			replacements[0xa1] = append([]byte{6, 7, 0x60, 0x85, 0x74, 5, 8, 1}, context)
			switch strings.ToUpper(raw) {
			case "LN", "LN_WITH_CIPHERING", "1", "3":
				conf.SetUseLogicalNameReferencing(true)
			case "SN", "SN_WITH_CIPHERING", "2", "4":
				conf.SetUseLogicalNameReferencing(false)
			default:
				return fmt.Errorf("invalid application context: %s", raw)
			}
		case "proposeddlmsversionnumber", "negotiateddlmsversionnumber":
			v, err := parse(8)
			if err != nil {
				return err
			}
			conf.DLMSVersion = byte(v)
		case "proposedmaxpdusize", "negotiatedmaxpdusize", "clientmaxreceivepdusize", "servermaxreceivepdusize":
			v, err := parse(16)
			if err != nil {
				return err
			}
			if err = conf.SetMaxPduSize(uint16(v)); err != nil {
				return err
			}
		case "negotiatedqualityofservice", "proposedqualityofservice":
			v, err := parse(8)
			if err != nil {
				return err
			}
			conf.QualityOfService = byte(v)
		case "vaaname":
			v, err := parse(16)
			if err != nil {
				return err
			}
			conf.SetUseLogicalNameReferencing(v == 7)
		case "proposedconformance", "negotiatedconformance":
			for _, word := range strings.Fields(raw) {
				v, err := enums.ConformanceParse(word)
				if err != nil {
					v, err = standardvalueOfConformance(word)
				}
				if err != nil {
					return err
				}
				conf.ProposedConformance |= v
				conf.NegotiatedConformance |= v
			}
		case "conformancebit":
			for _, attr := range n.Attrs {
				if strings.EqualFold(attr.Name.Local, "Name") {
					v, err := enums.ConformanceParse(attr.Value)
					if err != nil {
						return err
					}
					conf.ProposedConformance |= v
					conf.NegotiatedConformance |= v
				}
			}
		case "calledaptitle", "calledaequalifier", "callingaequalifier":
			b := types.NewGXByteBuffer()
			if err := b.SetHexString(raw); err != nil {
				return err
			}
			field := byte(0xa2)
			if key == "calledaequalifier" {
				field = 0xa3
			}
			if key == "callingaequalifier" {
				field = 0xa7
			}
			replacements[field] = translatorBER(4, b.Array())
		case "calledapinvocationid", "calledaeinvocationid", "callingapinvocationid":
			v, err := parse(8)
			if err != nil {
				return err
			}
			field := byte(0xa4)
			if key == "calledaeinvocationid" {
				field = 0xa5
			}
			if key == "callingapinvocationid" {
				field = 0xa8
			}
			replacements[field] = []byte{2, 1, byte(v)}
		case "mechanismname":
			v, err := enums.AuthenticationParse(raw)
			if err != nil {
				u, e := strconv.ParseUint(raw, 10, 8)
				v = enums.Authentication(u)
				err = e
			}
			if err != nil {
				return err
			}
			conf.Authentication = v
		case "callingauthentication", "charstring", "respondingauthentication":
			b := types.NewGXByteBuffer()
			if err := b.SetHexString(raw); err != nil {
				return err
			}
			if conf.Authentication == enums.AuthenticationLow {
				conf.Password = b.Array()
			} else if conf.IsServer() {
				conf.SetStoCChallenge(b.Array())
			} else {
				conf.SetCtoSChallenge(b.Array())
			}
		case "callingaptitle", "respondingaptitle":
			b := types.NewGXByteBuffer()
			if err := b.SetHexString(raw); err != nil {
				return err
			}
			if conf.Cipher == nil {
				g.GetCiphering(conf, true)
			}
			if err := conf.Cipher.SetSystemTitle(b.Array()); err != nil {
				return err
			}
		case "dedicatedkey":
			b := types.NewGXByteBuffer()
			if err := b.SetHexString(raw); err != nil {
				return err
			}
			if conf.Cipher == nil {
				g.GetCiphering(conf, true)
			}
			if err := conf.Cipher.SetDedicatedKey(b.Array()); err != nil {
				return err
			}
		case "associationresult", "result":
			v, err := enums.AssociationResultParse(raw)
			if err != nil {
				u, e := strconv.ParseUint(raw, 10, 8)
				v = enums.AssociationResult(u)
				err = e
			}
			if err != nil {
				return err
			}
			result = v
		case "acseserviceuser":
			v, err := parse(8)
			if err != nil {
				return err
			}
			diagnostic = enums.SourceDiagnostic(v)

		case "callingaeinvocationid", "respondingaeinvocationid":
			v, err := parse(8)
			if err != nil {
				return err
			}
			conf.UserID = int(v)
		case "protocolversion":
			conf.ProtocolVersion = raw
		case "userinformation":
			b := types.NewGXByteBuffer()
			if err := b.SetHexString(raw); err != nil {
				return err
			}
			userInfo = b.Array()
		case "gloinitiaterequest", "gloinitiateresponse":
			if err := encrypted.SetHexString(raw); err != nil {
				return err
			}
		}
		for _, child := range n.Nodes {
			if err := walk(child); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(root); err != nil {
		return nil, err
	}
	if len(userInfo) > 0 && (userInfo[0] == 1 || userInfo[0] == 8) {
		conf.ProposedConformance = 0xffffff
		_, err := parseInitiate(command == enums.CommandAarq, conf, conf.Cipher, types.NewGXByteBufferWithData(userInfo), nil)
		if err != nil {
			return nil, err
		}
		conf.ProposedConformance = conf.NegotiatedConformance
	}
	out := types.NewGXByteBuffer()
	switch command {
	case enums.CommandInitiateRequest:
		if err := getInitiateRequest(conf, out); err != nil {
			return nil, err
		}
	case enums.CommandInitiateResponse:
		return getUserInformation(conf, nil)
	case enums.CommandAarq:
		if err := generateAarq(conf, conf.Cipher, encrypted, out); err != nil {
			return nil, err
		}
	case enums.CommandAare:
		if err := generateAARE(conf, out, result, diagnostic, conf.Cipher, nil, encrypted); err != nil {
			return nil, err
		}
	}
	if userInfo != nil && (command == enums.CommandInitiateRequest || command == enums.CommandInitiateResponse) {
		return userInfo, nil
	}
	if userInfo != nil {
		replacements[0xbe] = translatorBER(4, userInfo)
	}
	if command == enums.CommandAarq || command == enums.CommandAare {
		return rewriteAssociationFields(out.Array(), replacements)
	}
	return out.Array(), nil
}

// compactXMLDescription keeps the fixed array length separate from its type.
type compactXMLDescription struct {
	kind     enums.DataType
	count    int
	children []compactXMLDescription
}

// encodeCompactXML encodes the compact-array descriptor and its untagged values.
func (g *GXDLMSTranslator) encodeCompactXML(node translatorXMLNode, state *gxDLMSXmlSettings) ([]byte, error) {
	descriptor := types.NewGXByteBuffer()
	payload := types.NewGXByteBuffer()
	var parse func(translatorXMLNode) (compactXMLDescription, error)
	parse = func(n translatorXMLNode) (compactXMLDescription, error) {
		tag, ok := g.getNodeTagID(n, state)
		if !ok || tag < settings.DataTypeOffset {
			return compactXMLDescription{}, fmt.Errorf("invalid compact type: %s", n.XMLName.Local)
		}
		d := compactXMLDescription{kind: enums.DataType(tag - settings.DataTypeOffset)}
		if err := descriptor.SetUint8(byte(d.kind)); err != nil {
			return d, err
		}
		if d.kind == enums.DataTypeStructure {
			if err := types.SetObjectCount(len(n.Nodes), descriptor); err != nil {
				return d, err
			}
		}
		if d.kind == enums.DataTypeArray {
			d.count = len(n.Nodes)
			if d.count == 0 {
				return d, fmt.Errorf("compact array has no element type")
			}
			if err := descriptor.SetUint16(uint16(d.count)); err != nil {
				return d, err
			}
		}
		for i, child := range n.Nodes {
			if d.kind == enums.DataTypeArray && i > 0 {
				break
			}
			v, err := parse(child)
			if err != nil {
				return d, err
			}
			d.children = append(d.children, v)
		}
		return d, nil
	}
	var descriptions []translatorXMLNode
	var contents translatorXMLNode
	for _, child := range node.Nodes {
		key := strings.ToLower(strings.ReplaceAll(child.XMLName.Local, "-", ""))
		switch key {
		case "contentsdescription":
			descriptions = child.Nodes
		case "arraycontents":
			contents = child
		}
	}
	if len(descriptions) == 0 {
		return nil, fmt.Errorf("compact array has no contents description")
	}
	var root compactXMLDescription
	if len(descriptions) > 1 {
		root.kind = enums.DataTypeStructure
		if err := descriptor.SetUint8(byte(root.kind)); err != nil {
			return nil, err
		}
		if err := types.SetObjectCount(len(descriptions), descriptor); err != nil {
			return nil, err
		}
		for _, n := range descriptions {
			d, err := parse(n)
			if err != nil {
				return nil, err
			}
			root.children = append(root.children, d)
		}
	} else {
		var err error
		root, err = parse(descriptions[0])
		if err != nil {
			return nil, err
		}
	}
	if state.OutputType() == enums.TranslatorOutputTypeStandardXML {
		if err := payload.SetHexString(g.getNodeValue(contents)); err != nil {
			return nil, err
		}
	} else {
		values := strings.FieldsFunc(strings.TrimSpace(contents.Text), func(r rune) bool { return r == ';' || r == '\r' || r == '\n' })
		position := 0
		var appendValue func(compactXMLDescription) error
		appendValue = func(d compactXMLDescription) error {
			if d.kind == enums.DataTypeStructure {
				for _, child := range d.children {
					if err := appendValue(child); err != nil {
						return err
					}
				}
				return nil
			}
			if d.kind == enums.DataTypeArray {
				if err := types.SetObjectCount(d.count, payload); err != nil {
					return err
				}
				for i := 0; i < d.count; i++ {
					if err := appendValue(d.children[0]); err != nil {
						return err
					}
				}
				return nil
			}
			if position >= len(values) {
				return fmt.Errorf("compact array row is incomplete")
			}
			raw := strings.TrimSpace(values[position])
			position++
			local := *state
			local.showNumericsAsHex = false
			local.ShowStringAsHex = false
			local.Data = *types.NewGXByteBuffer()
			n := translatorXMLNode{Attrs: []xml.Attr{{Name: xml.Name{Local: "Value"}, Value: raw}}}
			if _, err := g.updateDataType(n, &local, settings.DataTypeOffset+int(d.kind)); err != nil {
				return err
			}
			b := local.Data.Array()
			if len(b) == 0 {
				return fmt.Errorf("empty compact array value")
			}
			return payload.Set(b[1:])
		}
		for position < len(values) {
			before := position
			if err := appendValue(root); err != nil {
				return nil, err
			}
			if position == before {
				return nil, fmt.Errorf("compact type consumes no values")
			}
		}
	}
	out := types.NewGXByteBuffer()
	if err := out.SetUint8(byte(enums.DataTypeCompactArray)); err != nil {
		return nil, err
	}
	if err := out.Set(descriptor.Array()); err != nil {
		return nil, err
	}
	if err := types.SetObjectCount(payload.Size(), out); err != nil {
		return nil, err
	}
	if err := out.Set(payload.Array()); err != nil {
		return nil, err
	}
	return out.Array(), nil
}

// XMLToValue decodes one typed XML value using the native A-XDR value codec.
// Invalid XML, out-of-range values and incomplete encodings return an error.
func (g *GXDLMSTranslator) XMLToValue(input string) (any, error) {
	data, err := g.XMLToData(input)
	if err != nil {
		return nil, err
	}
	info := internal.GXDataInfo{}
	value, err := internal.GetData(nil, types.NewGXByteBufferWithData(data), &info)
	if err == nil && !info.Complete {
		return nil, fmt.Errorf("incomplete XML data value")
	}
	return value, err
}

// XmlToValue decodes one typed XML value.
//
// Deprecated: Use [GXDLMSTranslator.XMLToValue].
func (g *GXDLMSTranslator) XmlToValue(input string) (any, error) { return g.XMLToValue(input) }

// XMLToHexPDU converts a protocol XML document into uppercase hexadecimal bytes.
func (g *GXDLMSTranslator) XMLToHexPDU(input string) (string, error) {
	data, err := g.XMLToPDU(input)
	if err != nil {
		return "", err
	}
	return types.ToHex(data, false), nil
}

// XmlToHexPdu converts protocol XML into hexadecimal bytes.
//
// Deprecated: Use [GXDLMSTranslator.XMLToHexPDU].
func (g *GXDLMSTranslator) XmlToHexPdu(input string) (string, error) { return g.XMLToHexPDU(input) }

// translatorBER wraps one BER field; its length is independent of integer format.
func translatorBER(tag byte, value []byte) []byte {
	out := types.NewGXByteBuffer()
	_ = out.SetUint8(tag)
	_ = types.SetObjectCount(len(value), out)
	_ = out.Set(value)
	return out.Array()
}

// rewriteAssociationFields preserves explicit BER fields which are not exposed
// by the session codec, including caller-supplied user information.
func rewriteAssociationFields(encoded []byte, replacements map[byte][]byte) ([]byte, error) {
	if len(replacements) == 0 {
		return encoded, nil
	}
	input := types.NewGXByteBufferWithData(encoded)
	tag, err := input.Uint8()
	if err != nil {
		return nil, err
	}
	length, err := types.GetObjectCount(input)
	if err != nil || length != input.Available() {
		return nil, fmt.Errorf("invalid association BER length")
	}
	body := types.NewGXByteBuffer()
	seen := make(map[byte]bool)
	for input.Available() > 0 {
		field, err := input.Uint8()
		if err != nil {
			return nil, err
		}
		length, err := types.GetObjectCount(input)
		if err != nil {
			return nil, err
		}
		value := make([]byte, length)
		if err = input.Get(value); err != nil {
			return nil, err
		}
		// New optional fields precede authentication and user information.
		for _, candidate := range []byte{0x80, 0xa1, 0xa2, 0xa3, 0xa4, 0xa5, 0xa6, 0xa7, 0xa8, 0xa9} {
			if candidate < field && !seen[candidate] {
				if replacement, ok := replacements[candidate]; ok {
					if err := body.Set(translatorBER(candidate, replacement)); err != nil {
						return nil, err
					}
					seen[candidate] = true
				}
			}
		}
		if replacement, ok := replacements[field]; ok {
			value = replacement
		}
		if !seen[field] {
			if err := body.Set(translatorBER(field, value)); err != nil {
				return nil, err
			}
			seen[field] = true
		}
	}
	for field, value := range replacements {
		if !seen[field] {
			if err := body.Set(translatorBER(field, value)); err != nil {
				return nil, err
			}
		}
	}
	return translatorBER(tag, body.Array()), nil
}

// encodeNegotiationXML uses the normal HDLC frame builder, including its FCS.
func (g *GXDLMSTranslator) encodeNegotiationXML(node translatorXMLNode, state *gxDLMSXmlSettings, command enums.Command) ([]byte, error) {
	conf := settings.NewGXDLMSSettingsWithParams(command == enums.CommandUa, true, enums.InterfaceTypeHDLC, nil)
	conf.ClientAddress = state.Settings.ClientAddress
	conf.ServerAddress = state.Settings.ServerAddress
	if command == enums.CommandUa {
		conf.ClientAddress, conf.ServerAddress = conf.ServerAddress, conf.ClientAddress
	}
	values := types.NewGXByteBuffer()
	for _, child := range node.Nodes {
		key := strings.ToLower(strings.ReplaceAll(child.XMLName.Local, "-", ""))
		id := byte(0)
		width := 1
		switch key {
		case "maxinfotx":
			id = 5
		case "maxinforx":
			id = 6
		case "windowsizetx":
			id = 7
			width = 4
		case "windowsizerx":
			id = 8
			width = 4
		default:
			return nil, fmt.Errorf("invalid HDLC negotiation field: %s", child.XMLName.Local)
		}
		base := 10

		v, err := strconv.ParseUint(g.getNodeValue(child), base, 32)
		if err != nil {
			return nil, err
		}
		if width == 1 && v > 255 {
			width = 2
		}
		if width == 2 && v > 65535 {
			return nil, fmt.Errorf("HDLC information size out of range")
		}
		if err := values.SetUint8(id); err != nil {
			return nil, err
		}
		if err := values.SetUint8(byte(width)); err != nil {
			return nil, err
		}
		for i := width - 1; i >= 0; i-- {
			if err := values.SetUint8(byte(v >> uint(i*8))); err != nil {
				return nil, err
			}
		}
	}
	data := types.NewGXByteBuffer()
	if values.Size() > 0 {
		if err := data.Set([]byte{0x81, 0x80, byte(values.Size())}); err != nil {
			return nil, err
		}
		if err := data.Set(values.Array()); err != nil {
			return nil, err
		}
	}
	return getHdlcFrame(conf, byte(command), data, true)
}

// encodePLCXML reconstructs management payloads whose titles have fixed widths.
func (g *GXDLMSTranslator) encodePLCXML(node translatorXMLNode, state *gxDLMSXmlSettings, command enums.Command) ([]byte, error) {
	out := types.NewGXByteBuffer()
	if err := out.SetUint8(byte(command)); err != nil {
		return nil, err
	}
	if command == enums.CommandDiscoverReport || command == enums.CommandRegisterRequest {
		count := 0
		for _, n := range node.Nodes {
			if strings.EqualFold(n.XMLName.Local, "SystemTitle") {
				count++
			}
		}
		if count > 255 {
			return nil, fmt.Errorf("too many PLC system titles")
		}
		if command == enums.CommandDiscoverReport {
			if err := out.SetUint8(byte(count)); err != nil {
				return nil, err
			}
		}
	}
	for _, n := range node.Nodes {
		key := strings.ToLower(strings.ReplaceAll(n.XMLName.Local, "-", ""))
		switch key {
		case "systemtitle", "activeinitiator":
			b := types.NewGXByteBuffer()
			if err := b.SetHexString(g.getNodeValue(n)); err != nil {
				return nil, err
			}
			if b.Size() != 6 && b.Size() != 8 {
				return nil, fmt.Errorf("invalid PLC system title length")
			}
			if err := out.Set(b.Array()); err != nil {
				return nil, err
			}
			if key == "activeinitiator" {
				count := 0
				for _, child := range node.Nodes {
					if strings.EqualFold(child.XMLName.Local, "SystemTitle") {
						count++
					}
				}
				if err := out.SetUint8(byte(count)); err != nil {
					return nil, err
				}
			}
		case "responseprobability", "allowedtimeslots", "discoverreportinitialcredit", "icequalcredit", "alarmdescriptor", "macaddress":
			bits := 8
			if key == "macaddress" {
				bits = 16
			}
			base := 10
			if state.showNumericsAsHex {
				base = 16
			}
			v, err := strconv.ParseUint(g.getNodeValue(n), base, bits)
			if err != nil {
				return nil, err
			}
			if key == "alarmdescriptor" {
				if err := out.SetUint8(1); err != nil {
					return nil, err
				}
			}
			if bits == 16 {
				if err := out.SetUint16(uint16(v)); err != nil {
					return nil, err
				}
			} else {
				if err := out.SetUint8(byte(v)); err != nil {
					return nil, err
				}
			}
		default:
			return nil, fmt.Errorf("invalid PLC field: %s", n.XMLName.Local)
		}
	}
	if command == enums.CommandDiscoverReport {
		found := false
		for _, n := range node.Nodes {
			if strings.EqualFold(n.XMLName.Local, "AlarmDescriptor") {
				found = true
			}
		}
		if !found {
			if err := out.SetUint8(0); err != nil {
				return nil, err
			}
		}
	}
	return out.Array(), nil
}

// generalCipheringToXML parses the protection envelope without requiring its
// keys. Ciphertext is preserved verbatim, so inspecting an offline capture does
// not require a live cryptographic session.
func (g *GXDLMSTranslator) generalCipheringToXML(ctx *pduToXMLContext) error {
	if err := g.appendAsymmetricComment(ctx); err != nil {
		return err
	}
	x := ctx.xml
	x.AppendStartTag(int(ctx.cmd), "", "", false)
	read := func(tag internal.TranslatorTags) error {
		length, err := types.GetObjectCount(ctx.value)
		if err != nil {
			return err
		}
		if length > ctx.value.Available() {
			return fmt.Errorf("truncated ciphering field")
		}
		value := make([]byte, length)
		if err = ctx.value.Get(value); err != nil {
			return err
		}
		x.AppendLineFromTag(int(tag), "", types.ToHex(value, false))
		return nil
	}
	for _, tag := range []internal.TranslatorTags{internal.TranslatorTagsTransactionId, internal.TranslatorTagsOriginatorSystemTitle, internal.TranslatorTagsRecipientSystemTitle, internal.TranslatorTagsDateTime, internal.TranslatorTagsOtherInformation} {
		if err := read(tag); err != nil {
			return err
		}
	}
	present, err := ctx.value.Uint8()
	if err != nil {
		return err
	}
	if present > 1 {
		return fmt.Errorf("invalid key-info presence")
	}
	if present == 1 {
		choice, err := ctx.value.Uint8()
		if err != nil {
			return err
		}
		if choice != 2 {
			return fmt.Errorf("unsupported key-info choice: %d", choice)
		}
		x.AppendStartTag(int(internal.TranslatorTagsKeyInfo), "", "", false)
		x.AppendStartTag(int(internal.TranslatorTagsAgreedKey), "", "", false)
		length, err := types.GetObjectCount(ctx.value)
		if err != nil {
			return err
		}
		if length != 1 {
			return fmt.Errorf("invalid key-parameters length")
		}
		value, err := ctx.value.Uint8()
		if err != nil {
			return err
		}
		x.AppendLineFromTag(int(internal.TranslatorTagsKeyParameters), "", x.IntegerToHex(value, 2, false))
		if err := read(internal.TranslatorTagsKeyCipheredData); err != nil {
			return err
		}
		x.AppendEndTag(int(internal.TranslatorTagsAgreedKey), false)
		x.AppendEndTag(int(internal.TranslatorTagsKeyInfo), false)
	}
	if err := read(internal.TranslatorTagsCipheredContent); err != nil {
		return err
	}
	if ctx.value.Available() != 0 {
		return fmt.Errorf("extra general-ciphering data")
	}
	x.AppendEndTag(int(ctx.cmd), false)
	return nil
}

// appendProtectionComment decrypts only when comments were requested. The
// returned plaintext is rendered inside a comment, leaving ciphertext intact.
func (g *GXDLMSTranslator) appendProtectionComment(ctx *pduToXMLContext) {
	if !g.Comments {
		return
	}
	packet := append([]byte(nil), ctx.value.Array()...)
	plain := ctx.settings.Crypt(enums.CertificateTypeDigitalSignature, packet, false, enums.CryptoKeyTypeBlockCipher)
	if plain == nil && (len(g.blockCipherKey) == 16 || len(g.blockCipherKey) == 32) {
		title := g.systemTitle
		switch ctx.cmd {
		case enums.CommandGloGetResponse, enums.CommandGloSetResponse, enums.CommandGloMethodResponse, enums.CommandDedGetResponse, enums.CommandDedSetResponse, enums.CommandDedMethodResponse:
			if len(g.serverSystemTitle) > 0 {
				title = g.serverSystemTitle
			}
		}
		key := g.blockCipherKey
		switch ctx.cmd {
		case enums.CommandGeneralDedCiphering, enums.CommandDedGetRequest, enums.CommandDedSetRequest, enums.CommandDedMethodRequest, enums.CommandDedGetResponse, enums.CommandDedSetResponse, enums.CommandDedMethodResponse:
			if len(g.dedicatedKey) > 0 {
				key = g.dedicatedKey
			}
		}
		parameter := settings.NewAesGcmParameter3(ctx.settings, title, key, g.authenticationKey)
		var err error
		plain, err = secure.Decrypt(parameter, types.NewGXByteBufferWithData(packet))
		if err != nil {
			ctx.xml.AppendComment(err.Error())
			return
		}
	}
	if len(plain) == 0 {
		return
	}
	x := settings.NewGXDLMSTranslatorStructure(g.outputType, true, g.Hex, g.ShowStringAsHex, false, g.tags)
	text, err := g.pduToXml(x, types.NewGXByteBufferWithData(plain), true, true, true, nil)
	if err == nil {
		ctx.xml.AppendComment("Decrypt data: " + types.ToHex(plain, true) + "\r\n" + strings.ReplaceAll(text, "--", "- -"))
	}
}

// associationSystemTitle reads a bounded ACSE calling or responding AP title.
func associationSystemTitle(packet []byte) ([]byte, error) {
	if len(packet) == 0 || (packet[0] != 0x60 && packet[0] != 0x61) {
		return nil, nil
	}
	data := types.NewGXByteBufferWithData(packet)
	if err := data.SetPosition(1); err != nil {
		return nil, err
	}
	length, err := types.GetObjectCount(data)
	if err != nil || length > data.Available() {
		return nil, fmt.Errorf("invalid association BER length")
	}
	end := data.Position() + length
	wanted := byte(0xA6)
	if packet[0] == 0x61 {
		wanted = 0xA4
	}
	for data.Position() < end {
		tag, err := data.Uint8()
		if err != nil {
			return nil, err
		}
		size, err := types.GetObjectCount(data)
		if err != nil || size > end-data.Position() {
			return nil, fmt.Errorf("invalid association BER field")
		}
		finish := data.Position() + size
		if tag == wanted {
			inner, err := data.Uint8()
			if err != nil || inner != 4 {
				return nil, fmt.Errorf("invalid AP title")
			}
			width, err := types.GetObjectCount(data)
			if err != nil || width != 8 || data.Position()+width != finish {
				return nil, fmt.Errorf("invalid system title")
			}
			title := make([]byte, 8)
			return title, data.Get(title)
		}
		if err := data.SetPosition(finish); err != nil {
			return nil, err
		}
	}
	return nil, nil
}
