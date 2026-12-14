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
	"encoding/hex"
	"encoding/xml"
	"errors"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/types"
)

// GXDLMSXMLClient loads XML scripts and frames commands using the embedded
// client's session. A session must be used by one goroutine at a time.
type GXDLMSXMLClient struct {
	*GXDLMSSecureClient
	// Translator controls the input vocabulary and numeric representation.
	Translator *GXDLMSTranslator
}

// XMLLoadSettings replaces both date bounds in selector 1 profile reads.
// Leave either bound nil to preserve the original range.
type XMLLoadSettings struct {
	Start, End *types.GXDateTime
}

// GXDLMSXMLPDU represents a script action. Data is nil for comparison templates.
// Sleep is the script delay in milliseconds. Loading does not perform I/O
// against the device or wait for this delay.
type GXDLMSXMLPDU struct {
	Command                      enums.Command
	XML                          string
	Data                         []byte
	Description, Error, ErrorURL string
	Sleep                        int
}

// NewGXDLMSXMLClient configures logical-name HDLC with decimal XML values.
// It returns any error from client initialization.
func NewGXDLMSXMLClient(output enums.TranslatorOutputType) (*GXDLMSXMLClient, error) {
	client, err := NewGXDLMSSecureClient(true, 16, 1, enums.AuthenticationNone, nil, enums.InterfaceTypeHDLC)
	if err != nil {
		return nil, err
	}
	tr := NewGXDLMSTranslator(output)
	tr.Hex = false
	return &GXDLMSXMLClient{client, tr}, nil
}

// IsRequest reports whether the action initiates a client exchange.
func (p GXDLMSXMLPDU) IsRequest() bool {
	switch p.Command {
	case enums.CommandSnrm, enums.CommandAarq, enums.CommandReadRequest, enums.CommandGloReadRequest, enums.CommandWriteRequest, enums.CommandGloWriteRequest, enums.CommandGetRequest, enums.CommandGloGetRequest, enums.CommandSetRequest, enums.CommandGloSetRequest, enums.CommandMethodRequest, enums.CommandGloMethodRequest, enums.CommandDisconnectRequest, enums.CommandReleaseRequest:
		return true
	}
	return false
}

// LoadFile reads an XML script and closes the file before returning.
// It propagates file and script errors.
func (c *GXDLMSXMLClient) LoadFile(path string, opts *XMLLoadSettings) ([]GXDLMSXMLPDU, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return c.Load(string(raw), opts)
}

func xmlTemplate(n translatorXMLNode) bool {
	if strings.TrimSpace(n.Text) == "*" {
		return true
	}
	for _, a := range n.Attrs {
		if a.Name.Local == "Value" && a.Value == "*" {
			return true
		}
	}
	for _, child := range n.Nodes {
		if xmlTemplate(child) {
			return true
		}
	}
	return false
}

// Load decodes child actions in document order. Metadata remains in effect
// until changed. Successful loads apply HDLC parameters to the session.
// Malformed commands and invalid delays return an error.
func (c *GXDLMSXMLClient) Load(input string, opts *XMLLoadSettings) ([]GXDLMSXMLPDU, error) {
	var root translatorXMLNode
	if err := xml.Unmarshal([]byte(input), &root); err != nil {
		return nil, err
	}
	tr := c.Translator
	tr.ensureTags()
	hdlc := *c.settings.Hdlc
	var actions []GXDLMSXMLPDU
	var meta GXDLMSXMLPDU
	for _, node := range root.Nodes {
		value := tr.getNodeValue(node)
		switch node.XMLName.Local {
		case "Description":
			meta.Description = value
			continue
		case "Error":
			meta.Error = value
			continue
		case "ErrorUrl":
			meta.ErrorURL = value
			continue
		case "Sleep":
			delay, err := strconv.ParseUint(value, 10, 31)
			if err != nil {
				return nil, err
			}
			meta.Sleep = int(delay)
			continue
		}
		if opts != nil && opts.Start != nil && opts.End != nil && node.XMLName.Local == "GetRequest" {
			if err := c.replaceRange(node, opts); err != nil {
				return nil, err
			}
		}
		raw, err := xml.Marshal(node)
		if err != nil {
			return nil, err
		}
		p := meta
		p.XML = string(raw)
		state := &gxDLMSXmlSettings{outputType: tr.outputType, Tags: tr.tagsByName, showNumericsAsHex: tr.Hex && tr.outputType == enums.TranslatorOutputTypeSimpleXML, ShowStringAsHex: tr.ShowStringAsHex}
		state.Settings.ClientAddress = c.settings.ClientAddress
		state.Settings.ServerAddress = c.settings.ServerAddress
		if xmlTemplate(node) {
			id, ok := tr.getNodeTagID(node, state)
			if !ok || id <= 0 || id > 255 {
				return nil, errors.ErrUnsupported
			}
			p.Command = enums.Command(id)
		} else {
			p.Data, err = tr.encodePDUXML(p.XML, state)
			if err != nil {
				return nil, err
			}
			if len(p.Data) == 0 {
				return nil, io.ErrUnexpectedEOF
			}
			p.Command = state.Command
			if id, ok := tr.getNodeTagID(node, state); ok && (id == enums.CommandSnrm || id == enums.CommandUa || id == enums.CommandDisconnectRequest) {
				p.Command = enums.Command(id)
				if id != enums.CommandDisconnectRequest {
					for _, field := range node.Nodes {
						key := strings.ToLower(strings.ReplaceAll(field.XMLName.Local, "-", ""))
						v, err := strconv.ParseUint(tr.getNodeValue(field), 10, 16)
						if err != nil {
							return nil, err
						}
						if strings.HasPrefix(key, "windowsize") && v > 7 {
							return nil, enums.ErrorCodeUnmatchedType
						}
						switch key {
						case "maxinfotx":
							err = hdlc.SetMaxInfoTX(uint16(v))
						case "maxinforx":
							err = hdlc.SetMaxInfoRX(uint16(v))
						case "windowsizetx":
							err = hdlc.SetWindowSizeTX(uint8(v))
						case "windowsizerx":
							err = hdlc.SetWindowSizeRX(uint8(v))
						}
						if err != nil {
							return nil, err
						}
					}
				}
			}
			if p.Command == enums.CommandNone {
				p.Command = enums.Command(p.Data[0])
			}
		}
		actions = append(actions, p)
	}
	*c.settings.Hdlc = hdlc
	return actions, nil
}

func xmlChild(n translatorXMLNode, name string) translatorXMLNode {
	for _, child := range n.Nodes {
		if child.XMLName.Local == name {
			return child
		}
	}
	return translatorXMLNode{}
}

func (c *GXDLMSXMLClient) replaceRange(node translatorXMLNode, opts *XMLLoadSettings) error {
	selection := xmlChild(xmlChild(node, "GetRequestNormal"), "AccessSelection")
	if c.Translator.getNodeValue(xmlChild(selection, "AccessSelector")) != "1" {
		return nil
	}
	params := xmlChild(xmlChild(selection, "AccessParameters"), "Structure")
	bounds := []*types.GXDateTime{opts.Start, opts.End}
	for _, child := range params.Nodes {
		if child.XMLName.Local != "OctetString" {
			continue
		}
		for i, a := range child.Attrs {
			if a.Name.Local != "Value" {
				continue
			}
			b := types.NewGXByteBuffer()
			if err := internal.SetData(c.settings, b, enums.DataTypeOctetString, bounds[0]); err != nil {
				return err
			}
			if b.Size() != 14 {
				return enums.ErrorCodeUnmatchedType
			}
			child.Attrs[i].Value = strings.ToUpper(hex.EncodeToString(b.Array()[2:]))
			bounds = bounds[1:]
			if len(bounds) == 0 {
				return nil
			}
			break
		}
	}
	return io.ErrUnexpectedEOF
}

// PDUToMessages applies session protection and framing without transmitting.
// Comparison templates and unsupported transports return errors.
func (c *GXDLMSXMLClient) PDUToMessages(p GXDLMSXMLPDU) ([][]byte, error) {
	if len(p.Data) == 0 {
		return nil, io.ErrUnexpectedEOF
	}
	switch p.Command {
	case enums.CommandSnrm, enums.CommandUa, enums.CommandDisconnectRequest:
		return [][]byte{append([]byte(nil), p.Data...)}, nil
	}
	s := c.settings
	data := p.Data
	if s.IsCiphered(false) {
		params := NewGXDLMSLNParameters(s, 0, p.Command, 0, nil, nil, 0xff, enums.CommandNone)
		var err error
		data, err = Cipher0(params, data)
		if err != nil {
			return nil, err
		}
	}
	if s.InterfaceType == enums.InterfaceTypeWRAPPER {
		if len(data) > 65535 {
			return nil, io.ErrShortBuffer
		}
		frame, err := getWrapperFrame(s, p.Command, types.NewGXByteBufferWithData(data))
		if err != nil {
			return nil, err
		}
		return [][]byte{frame}, nil
	}
	b := types.NewGXByteBuffer()
	if err := b.Set(internal.LLCSendBytes); err != nil {
		return nil, err
	}
	if err := b.Set(data); err != nil {
		return nil, err
	}
	if s.InterfaceType == enums.InterfaceTypePDU {
		return [][]byte{b.Array()}, nil
	}
	if !useHdlc(s.InterfaceType) {
		return nil, errors.ErrUnsupported
	}
	var control byte
	switch p.Command {
	case enums.CommandAarq:
		control = 0x10
	case enums.CommandAare:
		control = 0x30
	case enums.CommandEventNotification:
		control = 0x13
	}
	var frames [][]byte
	for b.Available() > 0 {
		remaining := b.Available()
		frame, err := getHdlcFrame(s, control, b, true)
		if err != nil {
			return nil, err
		}
		if b.Available() >= remaining {
			return nil, io.ErrNoProgress
		}
		frames = append(frames, frame)
		if b.Available() > 0 {
			control = s.NextSend(false)
		}
	}
	return frames, nil
}

// Compare returns the element paths that differ from the expected XML.
// A wildcard matches any value and None with a wildcard matches any type.
// Array and structure templates compare only their common prefix.
// Invalid XML returns a decoding error.
func (p GXDLMSXMLPDU) Compare(actual string) ([]string, error) {
	var expected, received translatorXMLNode
	if err := xml.Unmarshal([]byte(p.XML), &expected); err != nil {
		return nil, err
	}
	if err := xml.Unmarshal([]byte(actual), &received); err != nil {
		return nil, err
	}
	var differences []string
	var tr GXDLMSTranslator
	var compare func(translatorXMLNode, translatorXMLNode, string)
	compare = func(want, got translatorXMLNode, path string) {
		name := want.XMLName.Local
		path += "/" + name
		value := tr.getNodeValue(want)
		if name == "None" && value == "*" {
			return
		}
		if name != got.XMLName.Local || value != "*" && value != tr.getNodeValue(got) {
			differences = append(differences, path)
			return
		}
		if value == "*" {
			return
		}
		if len(want.Nodes) != len(got.Nodes) && name != "Array" && name != "Structure" {
			differences = append(differences, path)
			return
		}
		for i := 0; i < min(len(want.Nodes), len(got.Nodes)); i++ {
			compare(want.Nodes[i], got.Nodes[i], path+"["+strconv.Itoa(i+1)+"]")
		}
	}
	compare(expected, received, "")
	return differences, nil
}
