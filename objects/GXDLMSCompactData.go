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
	"bytes"
	"encoding/hex"
	"io"
	"reflect"

	common "github.com/Gurux/gxcommon-go"
	"github.com/Gurux/gxdlms-go/dlmserrors"
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
)

// GXDLMSCompactData represents COSEM compact data, class 62. It stores capture
// definitions, an untagged buffer and its type template. Objects are mutable and
// require external synchronization when shared between readers or goroutines.
type GXDLMSCompactData struct {
	GXDLMSObject
	// Buffer contains compact rows without ordinary A-XDR type tags.
	Buffer []byte
	// CaptureObjects defines the captured columns in their wire order.
	CaptureObjects []types.GXKeyValuePair[IGXDLMSBase, *GXDLMSCaptureObject]
	// TemplateID identifies the current template within the meter.
	TemplateID uint8
	// TemplateDescription contains the compact type description, without tag 19.
	TemplateDescription []byte
	// CaptureMethod determines whether capture is explicit or implicit on reading.
	CaptureMethod enums.CaptureMethod
}

// NewGXDLMSCompactData creates a version-one compact-data object and validates
// its logical name. Version can be set to zero for four-element capture entries.
func NewGXDLMSCompactData(ln string, sn int16) (*GXDLMSCompactData, error) {
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSCompactData{GXDLMSObject: GXDLMSObject{objectType: enums.ObjectTypeCompactData, logicalName: ln, ShortName: sn, Version: 1}}, nil
}

// Base returns the shared COSEM metadata.
func (g *GXDLMSCompactData) Base() *GXDLMSObject { return &g.GXDLMSObject }

// GetAttributeCount returns the six compact-data attributes.
func (g *GXDLMSCompactData) GetAttributeCount() int { return 6 }

// GetMethodCount returns the reset and capture methods.
func (g *GXDLMSCompactData) GetMethodCount() int { return 2 }

// GetNames returns attribute names in wire-index order.
func (g *GXDLMSCompactData) GetNames() []string {
	return []string{"Logical Name", "Buffer", "CaptureObjects", "TemplateId", "TemplateDescription", "CaptureMethod"}
}

// GetMethodNames returns the reset and capture method names.
func (g *GXDLMSCompactData) GetMethodNames() []string { return []string{"Reset", "Capture"} }

// GetValues returns the cached attribute values in wire-index order.
func (g *GXDLMSCompactData) GetValues() []any {
	return []any{g.LogicalName(), g.Buffer, g.CaptureObjects, g.TemplateID, g.TemplateDescription, g.CaptureMethod}
}

// GetAttributeIndexToRead orders the capture definition and template before data.
func (g *GXDLMSCompactData) GetAttributeIndexToRead(all bool) []int {
	ret := make([]int, 0, 6)
	for _, index := range []int{1, 3, 5, 2, 4, 6} {
		if (index == 1 && (all || g.LogicalName() == "")) || (index != 1 && (all || g.CanRead(index))) {
			ret = append(ret, index)
		}
	}
	return ret
}

// GetDataType returns the compact-data attribute's standard wire type.
func (g *GXDLMSCompactData) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1, 2, 5:
		return enums.DataTypeOctetString, nil
	case 3:
		return enums.DataTypeArray, nil
	case 4:
		return enums.DataTypeUint8, nil
	case 6:
		return enums.DataTypeEnum, nil
	default:
		return enums.DataTypeNone, dlmserrors.ErrInvalidAttributeIndex
	}
}

// GetUIDataType returns the configured application representation.
func (g *GXDLMSCompactData) GetUIDataType(index int) enums.DataType {
	return g.GXDLMSObject.GetUIDataType(index)
}

// GetValue returns a wire value. Capture definitions are returned already encoded.
func (g *GXDLMSCompactData) GetValue(conf *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		if conf != nil && conf.IsServer() && g.CaptureMethod == enums.CaptureMethodImplicit {
			if err := g.Capture(conf); err != nil {
				return nil, err
			}
		}
		return g.Buffer, nil
	case 3:
		value, err := g.captureDefinition()
		if err != nil {
			return nil, err
		}
		data := types.NewGXByteBuffer()
		err = internal.SetData(conf, data, enums.DataTypeArray, value)
		e.ByteArray = true
		return data.Array(), err
	case 4:
		return g.TemplateID, nil
	case 5:
		return g.TemplateDescription, nil
	case 6:
		return types.GXEnum{Value: uint8(g.CaptureMethod)}, nil
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, dlmserrors.ErrInvalidAttributeIndex
	}
}

// SetValue validates a decoded attribute and commits it only after validation.
// Capture entries resolve existing objects from conf before creating new objects.
func (g *GXDLMSCompactData) SetValue(conf *settings.GXDLMSSettings, e *internal.ValueEventArgs) (err error) {
	defer func() {
		if err != nil {
			e.Error = enums.ErrorCodeReadWriteDenied
		}
	}()
	switch e.Index {
	case 1:
		var ln string
		ln, err = helpers.ToLogicalName(e.Value)
		if err == nil {
			err = g.SetLogicalName(ln)
		}
		return err
	case 2, 5:
		var value []byte
		switch v := e.Value.(type) {
		case nil:
		case []byte:
			value = append([]byte(nil), v...)
		case string:
			value, err = internal.HexToBytes(v)
			if err != nil {
				return err
			}
		default:
			return common.ErrInvalidArgument
		}
		if e.Index == 2 {
			g.Buffer = value
		} else {
			if len(value) != 0 {
				if _, err = CompactDataTypes(value); err != nil {
					return err
				}
			}
			g.TemplateDescription = value
		}
		return nil
	case 3:
		value, err := g.parseCaptureDefinition(conf, e.Value)
		if err != nil {
			return err
		}
		if conf != nil && conf.IsServer() {
			candidate := *g
			candidate.CaptureObjects = value
			if err := candidate.UpdateTemplateDescription(conf); err != nil {
				return err
			}
			g.TemplateDescription = candidate.TemplateDescription
			g.Buffer = nil
		}
		g.CaptureObjects = value
		return nil
	case 4:
		value, ok := compactInteger(e.Value)
		if !ok || value < 0 || value > 255 {
			return common.ErrInvalidArgument
		}
		g.TemplateID = uint8(value)
		return nil
	case 6:
		value, ok := compactInteger(e.Value)
		if !ok || value < 0 || value > int(enums.CaptureMethodImplicit) {
			return common.ErrInvalidArgument
		}
		g.CaptureMethod = enums.CaptureMethod(value)
		return nil
	default:
		return dlmserrors.ErrInvalidAttributeIndex
	}
}

func compactElements(value any) ([]any, bool) {
	switch v := value.(type) {
	case types.GXArray:
		return []any(v), true
	case types.GXStructure:
		return []any(v), true
	case []any:
		return v, true
	}
	return nil, false
}
func compactInteger(value any) (int, bool) {
	switch v := value.(type) {
	case int8:
		return int(v), true
	case uint8:
		return int(v), true
	case int16:
		return int(v), true
	case uint16:
		return int(v), true
	case int:
		return v, true
	case types.GXEnum:
		return int(v.Value), true
	case enums.CaptureMethod:
		return int(v), true
	case enums.RestrictionType:
		return int(v), true
	}
	return 0, false
}

func (g *GXDLMSCompactData) parseCaptureDefinition(conf *settings.GXDLMSSettings, value any) ([]types.GXKeyValuePair[IGXDLMSBase, *GXDLMSCaptureObject], error) {
	if value == nil {
		return nil, nil
	}
	rows, ok := compactElements(value)
	if !ok {
		return nil, common.ErrInvalidArgument
	}
	ret := make([]types.GXKeyValuePair[IGXDLMSBase, *GXDLMSCaptureObject], 0, len(rows))
	for _, row := range rows {
		entry, ok := compactElements(row)
		want := 4
		if g.Version != 0 {
			want = 5
		}
		if !ok || len(entry) != want {
			return nil, common.ErrInvalidArgument
		}
		class, ok := compactInteger(entry[0])
		if !ok {
			return nil, common.ErrInvalidArgument
		}
		ln, err := helpers.ToLogicalName(entry[1])
		if err != nil {
			return nil, err
		}
		index, ok := compactInteger(entry[2])
		if !ok {
			return nil, common.ErrInvalidArgument
		}
		if index < 0 {
			index = 2
		}
		di, ok := compactInteger(entry[3])
		if !ok || di < 0 || di > 65535 {
			return nil, common.ErrInvalidArgument
		}
		var target IGXDLMSBase
		if conf != nil {
			if collection, ok := conf.Objects.(GXDLMSObjectCollection); ok {
				target = collection.FindByLN(enums.ObjectType(class), ln)
			}
		}
		if target == nil {
			target, err = CreateObject(enums.ObjectType(class), ln, 0)
			if err != nil {
				return nil, err
			}
		}
		if target == nil || index < 1 || index > target.GetAttributeCount() {
			return nil, common.ErrInvalidArgument
		}
		capture := NewGXDLMSCaptureObject(index, uint16(di))
		if g.Version != 0 {
			restriction, ok := compactElements(entry[4])
			if !ok || len(restriction) != 2 {
				return nil, common.ErrInvalidArgument
			}
			kind, ok := compactInteger(restriction[0])
			if !ok || kind < 0 || kind > int(enums.RestrictionTypeEntry) {
				return nil, common.ErrInvalidArgument
			}
			capture.Restriction.Type = enums.RestrictionType(kind)
			if kind == 0 {
				if restriction[1] != nil {
					return nil, common.ErrInvalidArgument
				}
			} else {
				bounds, valid := compactElements(restriction[1])
				if !valid || len(bounds) != 2 {
					return nil, common.ErrInvalidArgument
				}
				capture.Restriction.From, capture.Restriction.To = bounds[0], bounds[1]
			}
		}
		ret = append(ret, types.GXKeyValuePair[IGXDLMSBase, *GXDLMSCaptureObject]{Key: target, Value: capture})
	}
	return ret, nil
}

func (g *GXDLMSCompactData) captureDefinition() (types.GXArray, error) {
	value := make(types.GXArray, len(g.CaptureObjects))
	for i, column := range g.CaptureObjects {
		if column.Key == nil || column.Value == nil {
			return nil, common.ErrInvalidArgument
		}
		ln, err := helpers.LogicalNameToBytes(column.Key.Base().LogicalName())
		if err != nil {
			return nil, err
		}
		entry := types.GXStructure{uint16(column.Key.Base().ObjectType()), ln, int8(column.Value.AttributeIndex), column.Value.DataIndex}
		if g.Version != 0 {
			r := column.Value.Restriction
			var bounds any
			if r.Type != enums.RestrictionTypeNone {
				bounds = types.GXStructure{r.From, r.To}
			}
			entry = append(entry, types.GXStructure{types.GXEnum{Value: uint8(r.Type)}, bounds})
		}
		value[i] = entry
	}
	return value, nil
}

// Invoke applies local reset or capture behavior for server-side use.
func (g *GXDLMSCompactData) Invoke(conf *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	switch e.Index {
	case 1:
		g.Reset()
		return nil, nil
	case 2:
		err := g.Capture(conf)
		if err != nil {
			e.Error = enums.ErrorCodeReadWriteDenied
		}
		return nil, err
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, common.ErrInvalidArgument
	}
}

// Reset clears captured rows while preserving the template and capture definition.
func (g *GXDLMSCompactData) Reset() { g.Buffer = nil }

// DecodedValues returns the rows currently stored in Buffer using TemplateDescription.
func (g *GXDLMSCompactData) DecodedValues() ([]any, error) {
	return DecodeCompactData(g.TemplateDescription, g.Buffer)
}

// Capture snapshots the configured cached object values into one compact row.
// conf may be nil for local use. Definitions, template and buffer are retained
// if any column fails validation or encoding. This does not read remote meters.
func (g *GXDLMSCompactData) Capture(conf *settings.GXDLMSSettings) error {
	template, buffer, err := g.captureValues(conf)
	if err != nil {
		return err
	}
	g.TemplateDescription = template
	g.Buffer = buffer
	return nil
}

// UpdateTemplateDescription derives the compact type template from cached capture
// values and clears the buffer after success. It does not contact a meter.
func (g *GXDLMSCompactData) UpdateTemplateDescription(conf *settings.GXDLMSSettings) error {
	template, _, err := g.captureValues(conf)
	if err != nil {
		return err
	}
	g.TemplateDescription = template
	g.Buffer = nil
	return nil
}

func (g *GXDLMSCompactData) captureValues(conf *settings.GXDLMSSettings) ([]byte, []byte, error) {
	template := types.NewGXByteBuffer()
	if err := template.SetUint8(byte(enums.DataTypeStructure)); err != nil {
		return nil, nil, err
	}
	if err := types.SetObjectCount(len(g.CaptureObjects), template); err != nil {
		return nil, nil, err
	}
	var buffer []byte
	for _, column := range g.CaptureObjects {
		if column.Key == nil || column.Value == nil || column.Value.AttributeIndex < 1 || column.Value.AttributeIndex > column.Key.GetAttributeCount() {
			return nil, nil, common.ErrInvalidArgument
		}
		args := internal.NewValueEventArgs(conf, column.Key, uint8(column.Value.AttributeIndex))
		value, err := column.Key.GetValue(conf, args)
		if err != nil {
			return nil, nil, err
		}
		if args.Error != enums.ErrorCodeOk {
			return nil, nil, common.ErrInvalidArgument
		}
		dt, err := column.Key.GetDataType(column.Value.AttributeIndex)
		if err != nil {
			return nil, nil, err
		}
		if dt == enums.DataTypeNone && value != nil {
			dt, err = internal.GetDLMSDataType(reflect.TypeOf(value))
			if err != nil {
				return nil, nil, err
			}
		}
		encoded := types.NewGXByteBuffer()
		if raw, ok := value.([]byte); ok && (dt == enums.DataTypeArray || dt == enums.DataTypeStructure) {
			if err := encoded.Set(raw); err != nil {
				return nil, nil, err
			}
		} else {
			if err = internal.SetData(conf, encoded, dt, value); err != nil {
				return nil, nil, err
			}
		}
		if column.Value.DataIndex != 0 {
			info := internal.GXDataInfo{}
			decoded, err := internal.GetData(conf, encoded, &info)
			if err != nil {
				return nil, nil, err
			}
			items, ok := compactElements(decoded)
			index := int(column.Value.DataIndex) - 1
			if !ok || index >= len(items) {
				return nil, nil, common.ErrInvalidArgument
			}
			value = items[index]
			dt, err = internal.GetDLMSDataType(reflect.TypeOf(value))
			if err != nil {
				return nil, nil, err
			}
			encoded = types.NewGXByteBuffer()
			if err = internal.SetData(conf, encoded, dt, value); err != nil {
				return nil, nil, err
			}
		}
		desc, content, err := compactFromTagged(encoded, 0)
		if err != nil {
			return nil, nil, err
		}
		if encoded.Available() != 0 {
			return nil, nil, common.ErrInvalidArgument
		}
		if err := template.Set(desc); err != nil {
			return nil, nil, err
		}
		buffer = append(buffer, content...)
	}
	return template.Array(), buffer, nil
}

// compactFromTagged strips ordinary tags while retaining variable value lengths.
func compactFromTagged(data *types.GXByteBuffer, depth int) ([]byte, []byte, error) {
	if depth >= 64 {
		return nil, nil, common.ErrInvalidArgument
	}
	tag, err := data.Uint8()
	if err != nil {
		return nil, nil, io.ErrUnexpectedEOF
	}
	kind := enums.DataType(tag)
	description := []byte{tag}
	var content []byte
	if kind == enums.DataTypeArray || kind == enums.DataTypeStructure {
		count, err := types.GetObjectCount(data)
		if err != nil {
			return nil, nil, err
		}
		if count > 65535 || count > data.Available() {
			return nil, nil, common.ErrInvalidArgument
		}
		if kind == enums.DataTypeArray {
			description = append(description, byte(count>>8), byte(count))
			tmp := types.NewGXByteBuffer()
			if err := types.SetObjectCount(count, tmp); err != nil {
				return nil, nil, err
			}
			content = append(content, tmp.Array()...)
		} else {
			tmp := types.NewGXByteBuffer()
			if err := types.SetObjectCount(count, tmp); err != nil {
				return nil, nil, err
			}
			description = append(description, tmp.Array()...)
		}
		var first []byte
		for i := 0; i < count; i++ {
			child, body, err := compactFromTagged(data, depth+1)
			if err != nil {
				return nil, nil, err
			}
			if kind == enums.DataTypeStructure {
				description = append(description, child...)
			} else if i == 0 {
				first = child
				description = append(description, child...)
			} else if !bytes.Equal(first, child) {
				return nil, nil, common.ErrInvalidArgument
			}
			content = append(content, body...)
		}
		return description, content, nil
	}
	start := data.Position()
	budget := 1 << 20
	if _, err = (compactDescription{kind: kind}).decode(data, &budget); err != nil {
		return nil, nil, err
	}
	body, err := data.SubArray(start, data.Position()-start)
	return description, body, err
}

// Save writes the compact buffer, capture definitions and template to XML.
func (g *GXDLMSCompactData) Save(writer *GXXmlWriter) error {
	if err := writer.WriteElementString("Buffer", hex.EncodeToString(g.Buffer)); err != nil {
		return err
	}
	if err := writer.WriteStartElement("CaptureObjects"); err != nil {
		return err
	}
	for _, c := range g.CaptureObjects {
		if c.Key == nil || c.Value == nil {
			return common.ErrInvalidArgument
		}
		if err := writer.WriteStartElement("Item"); err != nil {
			return err
		}
		for _, entry := range []struct {
			name  string
			value any
		}{{"ObjectType", int(c.Key.Base().ObjectType())}, {"LN", c.Key.Base().LogicalName()}, {"Attribute", c.Value.AttributeIndex}, {"Data", c.Value.DataIndex}} {
			if err := writer.WriteElementString(entry.name, entry.value); err != nil {
				return err
			}
		}
		if err := writer.WriteEndElement(); err != nil {
			return err
		}
	}
	if err := writer.WriteEndElement(); err != nil {
		return err
	}
	for _, entry := range []struct {
		name  string
		value any
	}{{"TemplateId", g.TemplateID}, {"TemplateDescription", hex.EncodeToString(g.TemplateDescription)}, {"CaptureMethod", int(g.CaptureMethod)}} {
		if err := writer.WriteElementString(entry.name, entry.value); err != nil {
			return err
		}
	}
	return nil
}

// Load restores the compact-data XML fields. PostLoad resolves capture references.
func (g *GXDLMSCompactData) Load(reader *GXXmlReader) error {
	buffer, err := reader.ReadElementContentAsString("Buffer", "")
	if err != nil {
		return err
	}
	g.Buffer, err = internal.HexToBytes(buffer)
	if err != nil {
		return err
	}
	g.CaptureObjects = nil
	present, err := reader.IsStartElementNamed("CaptureObjects", true)
	if err != nil {
		return err
	}
	if present {
		for {
			item, err := reader.IsStartElementNamed("Item", true)
			if err != nil {
				return err
			}
			if !item {
				break
			}
			class, err := reader.ReadElementContentAsInt("ObjectType", 0)
			if err != nil {
				return err
			}
			ln, err := reader.ReadElementContentAsString("LN", "")
			if err != nil {
				return err
			}
			index, err := reader.ReadElementContentAsInt("Attribute", 0)
			if err != nil {
				return err
			}
			di, err := reader.ReadElementContentAsInt("Data", 0)
			if err != nil {
				return err
			}
			target, err := CreateObject(enums.ObjectType(class), ln, 0)
			if err != nil {
				return err
			}
			if target == nil || index < 1 || index > target.GetAttributeCount() || di < 0 || di > 65535 {
				return common.ErrInvalidArgument
			}
			g.CaptureObjects = append(g.CaptureObjects, types.GXKeyValuePair[IGXDLMSBase, *GXDLMSCaptureObject]{Key: target, Value: NewGXDLMSCaptureObject(index, uint16(di))})
			if err = reader.ReadEndElement("Item"); err != nil {
				return err
			}
		}
		if err = reader.ReadEndElement("CaptureObjects"); err != nil {
			return err
		}
	}
	g.TemplateID, err = reader.ReadElementContentAsUInt8("TemplateId", 0)
	if err != nil {
		return err
	}
	template, err := reader.ReadElementContentAsString("TemplateDescription", "")
	if err != nil {
		return err
	}
	g.TemplateDescription, err = internal.HexToBytes(template)
	if err != nil {
		return err
	}
	method, err := reader.ReadElementContentAsInt("CaptureMethod", 0)
	if err != nil {
		return err
	}
	if method < 0 || method > 1 {
		return common.ErrInvalidArgument
	}
	g.CaptureMethod = enums.CaptureMethod(method)
	return nil
}

// PostLoad resolves columns to the canonical objects in the loaded collection.
func (g *GXDLMSCompactData) PostLoad(reader *GXXmlReader) error {
	if reader.Objects != nil {
		for i, column := range g.CaptureObjects {
			if target := reader.Objects.FindByLN(column.Key.Base().ObjectType(), column.Key.Base().LogicalName()); target != nil {
				g.CaptureObjects[i].Key = target
			}
		}
	}
	return nil
}
