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
	"encoding/hex"
	"math"
	"strconv"
	"strings"

	"github.com/Gurux/gxdlms-go/dlmserrors"
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
)

// GXDLMSRegisterTable groups homogeneous captured protocol values with a common scaler and unit.
type GXDLMSRegisterTable struct {
	GXDLMSObject
	// TableCellValues holds raw snapshots in definition order.
	TableCellValues types.GXArray
	// TableCellDefinition identifies source objects and attributes.
	TableCellDefinition *GXDLMSRegisterTableDefinition
	// Unit is the common measurement unit.
	Unit   enums.Unit
	scaler int8
}

// NewGXDLMSRegisterTable creates a register table with an empty Register source definition.
func NewGXDLMSRegisterTable(ln string, sn int16) (*GXDLMSRegisterTable, error) {
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSRegisterTable{GXDLMSObject: GXDLMSObject{objectType: enums.ObjectTypeRegisterTable, logicalName: ln, ShortName: sn}, TableCellValues: types.GXArray{}, TableCellDefinition: NewGXDLMSRegisterTableDefinition(), Unit: enums.UnitNone}, nil
}

// Base returns the embedded object metadata.
func (g *GXDLMSRegisterTable) Base() *GXDLMSObject { return &g.GXDLMSObject }

// Scaler returns the power-of-ten multiplier associated with raw cell values.
func (g *GXDLMSRegisterTable) Scaler() float64 { return math.Pow10(int(g.scaler)) }

// SetScaler accepts positive powers of ten whose exponent fits an Int8.
func (g *GXDLMSRegisterTable) SetScaler(value float64) error {
	exp := math.Log10(value)
	if math.IsNaN(exp) || math.IsInf(exp, 0) || exp < -128 || exp > 127 || math.Abs(exp-math.Round(exp)) > 1e-10 {
		return enums.ErrorCodeUnmatchedType
	}
	g.scaler = int8(math.Round(exp))
	return nil
}

// Reset clears captured values and retains the definition, scaler and unit.
func (g *GXDLMSRegisterTable) Reset() { g.TableCellValues = types.GXArray{} }

// ResetRequest encodes the reset action for a remote server.
func (g *GXDLMSRegisterTable) ResetRequest(c IGXDLMSClient) ([][]byte, error) {
	return c.Method(g, 1, int8(0), enums.DataTypeInt8)
}

// CaptureRequest encodes the capture action for a remote server.
func (g *GXDLMSRegisterTable) CaptureRequest(c IGXDLMSClient) ([][]byte, error) {
	return c.Method(g, 2, int8(0), enums.DataTypeInt8)
}

// GetAttributeCount returns the four COSEM attributes.
func (g *GXDLMSRegisterTable) GetAttributeCount() int { return 4 }

// GetMethodCount returns the reset and capture action count.
func (g *GXDLMSRegisterTable) GetMethodCount() int { return 2 }

// GetMaxSupportedVersion returns the supported class version.
func (g *GXDLMSRegisterTable) GetMaxSupportedVersion() int { return 0 }

// GetNames returns localized attribute labels.
func (g *GXDLMSRegisterTable) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "RegisterTableCellValuesLabel", "RegisterTableCellDefinitionLabel", "ScalerAndUnitLabel")
}

// GetMethodNames returns localized action labels.
func (g *GXDLMSRegisterTable) GetMethodNames() []string {
	return cosemNames(&g.GXDLMSObject, "ResetLabel", "CaptureLabel")
}

// GetAttributeIndexToRead returns definitions before values, avoiding repeated static reads.
func (g *GXDLMSRegisterTable) GetAttributeIndexToRead(all bool) []int {
	var ret []int
	if all || g.LogicalName() == "" {
		ret = append(ret, 1)
	}
	for _, i := range []int{3, 4} {
		if all || (g.CanRead(i) && !g.IsRead(i)) {
			ret = append(ret, i)
		}
	}
	if all || g.CanRead(2) {
		ret = append(ret, 2)
	}
	return ret
}

// GetValues returns raw table values, definition and display scaler/unit.
func (g *GXDLMSRegisterTable) GetValues() []any {
	return []any{g.LogicalName(), g.TableCellValues, g.TableCellDefinition, types.GXStructure{g.Scaler(), g.Unit}}
}

// GetDataType returns the protocol data type of a valid attribute.
func (g *GXDLMSRegisterTable) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1:
		return enums.DataTypeOctetString, nil
	case 2:
		return enums.DataTypeArray, nil
	case 3, 4:
		return enums.DataTypeStructure, nil
	}
	return 0, dlmserrors.ErrInvalidAttributeIndex
}
func (g *GXDLMSRegisterTable) definitionValue() (types.GXStructure, error) {
	d := g.TableCellDefinition
	if err := d.Validate(); err != nil {
		return nil, err
	}
	ln, err := helpers.LogicalNameToBytes(d.LogicalName)
	if err != nil {
		return nil, err
	}
	groups := types.GXArray{}
	for _, v := range d.GroupEValues {
		groups = append(groups, v)
	}
	return types.GXStructure{uint16(d.ClassID), ln, groups, d.AttributeIndex}, nil
}

// GetValue returns encoded arrays and structures with their normative AXDR field widths.
func (g *GXDLMSRegisterTable) GetValue(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	var value any
	var dt enums.DataType
	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		dt = enums.DataTypeArray
		value = g.TableCellValues
		if g.TableCellValues == nil {
			value = types.GXArray{}
		}
	case 3:
		v, err := g.definitionValue()
		if err != nil {
			return nil, err
		}
		value = v
		dt = enums.DataTypeStructure
	case 4:
		value = types.GXStructure{g.scaler, types.GXEnum{Value: uint8(g.Unit)}}
		dt = enums.DataTypeStructure
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, dlmserrors.ErrInvalidAttributeIndex
	}
	data, err := cosemEncode(s, dt, value)
	if err == nil {
		e.ByteArray = true
	}
	return data, err
}
func registerTableParseDefinition(value any) (*GXDLMSRegisterTableDefinition, error) {
	f, err := cosemArray(value)
	if err != nil {
		return nil, err
	}
	if len(f) != 4 {
		return nil, enums.ErrorCodeUnmatchedType
	}
	id, err := cosemUint(f[0], 16)
	if err != nil {
		return nil, err
	}
	ln, err := helpers.ToLogicalName(f[1])
	if err != nil {
		return nil, err
	}
	groups, err := cosemArray(f[2])
	if err != nil {
		return nil, err
	}
	cells := make([]byte, len(groups))
	for i, v := range groups {
		n, err := cosemUint(v, 8)
		if err != nil {
			return nil, err
		}
		cells[i] = byte(n)
	}
	index, err := cosemInt(f[3], 8)
	if err != nil {
		return nil, err
	}
	d := &GXDLMSRegisterTableDefinition{ClassID: enums.ObjectType(id), LogicalName: ln, GroupEValues: cells, AttributeIndex: int8(index)}
	if err := d.Validate(); err != nil {
		return nil, err
	}
	return d, nil
}

// SetValue validates complete composite values before committing changes.
func (g *GXDLMSRegisterTable) SetValue(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	err := g.setValue(e)
	if err != nil && e.Error == enums.ErrorCodeOk {
		e.Error = enums.ErrorCodeUnmatchedType
	}
	return err
}
func (g *GXDLMSRegisterTable) setValue(e *internal.ValueEventArgs) error {
	switch e.Index {
	case 1:
		return cosemSetLogicalName(&g.GXDLMSObject, e)
	case 2:
		var v []any
		if e.Value != nil {
			var err error
			v, err = cosemArray(e.Value)
			if err != nil {
				return err
			}
		}
		g.TableCellValues = append(types.GXArray{}, v...)
	case 3:
		d, err := registerTableParseDefinition(e.Value)
		if err != nil {
			return err
		}
		g.TableCellDefinition = d
		g.Reset()
	case 4:
		f, err := cosemArray(e.Value)
		if err != nil {
			return err
		}
		if len(f) != 2 {
			return enums.ErrorCodeUnmatchedType
		}
		exp, err := cosemInt(f[0], 8)
		if err != nil {
			return err
		}
		unit, err := cosemUint(f[1], 8)
		if err != nil {
			return err
		}
		g.scaler = int8(exp)
		g.Unit = enums.Unit(unit)
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return dlmserrors.ErrInvalidAttributeIndex
	}
	return nil
}
func registerTableDecode(s *settings.GXDLMSSettings, encoded []byte) (any, error) {
	b := types.NewGXByteBufferWithData(encoded)
	info := &internal.GXDataInfo{}
	v, err := internal.GetData(s, b, info)
	if err != nil {
		return nil, err
	}
	if !info.Complete || b.Available() != 0 {
		return nil, enums.ErrorCodeUnmatchedType
	}
	return v, nil
}
func registerTableReadCell(s *settings.GXDLMSSettings, server internal.IGXDLMSServer, target IGXDLMSBase, index int) (any, error) {
	e := internal.NewValueEventArgs(s, target, uint8(index))
	e.Server = server
	args := []*internal.ValueEventArgs{e}
	if server != nil {
		server.NotifyRead(args)
	}
	if e.Error != enums.ErrorCodeOk {
		return nil, e.Error
	}
	if !e.Handled {
		v, err := target.GetValue(s, e)
		if err != nil {
			return nil, err
		}
		e.Value = v
	}
	if server != nil {
		server.NotifyPostRead(args)
	}
	if e.Error != enums.ErrorCodeOk {
		return nil, e.Error
	}
	var encoded []byte
	if e.ByteArray {
		v, ok := e.Value.([]byte)
		if !ok {
			return nil, enums.ErrorCodeUnmatchedType
		}
		encoded = v
	} else {
		dt, err := target.GetDataType(index)
		if err != nil {
			return nil, err
		}
		var err2 error
		encoded, err2 = cosemEncode(s, dt, e.Value)
		if err2 != nil {
			return nil, err2
		}
	}
	return registerTableDecode(s, encoded)
}

// Capture snapshots configured attributes from settings objects, using optional server read callbacks.
// A failed source read leaves the existing cell values unchanged.
func (g *GXDLMSRegisterTable) Capture(s *settings.GXDLMSSettings, server internal.IGXDLMSServer) error {
	if s == nil {
		return enums.ErrorCodeUnavailableObject
	}
	if err := g.TableCellDefinition.Validate(); err != nil {
		return err
	}
	var objects *GXDLMSObjectCollection
	switch c := s.Objects.(type) {
	case GXDLMSObjectCollection:
		objects = &c
	case *GXDLMSObjectCollection:
		objects = c
	default:
		return enums.ErrorCodeUnavailableObject
	}
	if objects == nil {
		return enums.ErrorCodeUnavailableObject
	}
	d := g.TableCellDefinition
	ln, err := helpers.LogicalNameToBytes(d.LogicalName)
	if err != nil {
		return err
	}
	values := types.GXArray{}
	for _, group := range d.GroupEValues {
		ln[4] = group
		name, err := helpers.ToLogicalName(ln)
		if err != nil {
			return err
		}
		target := objects.FindByLN(d.ClassID, name)
		if target == nil || target == g {
			return enums.ErrorCodeUndefinedObject
		}
		index := int(d.AttributeIndex)
		if index > target.GetAttributeCount() {
			return enums.ErrorCodeReadWriteDenied
		}
		if index == 0 {
			attrs := types.GXStructure{}
			for j := 1; j <= target.GetAttributeCount(); j++ {
				if !target.Base().CanRead(j) {
					return enums.ErrorCodeReadWriteDenied
				}
				v, err := registerTableReadCell(s, server, target, j)
				if err != nil {
					return err
				}
				attrs = append(attrs, v)
			}
			values = append(values, attrs)
		} else {
			if !target.Base().CanRead(index) {
				return enums.ErrorCodeReadWriteDenied
			}
			v, err := registerTableReadCell(s, server, target, index)
			if err != nil {
				return err
			}
			values = append(values, v)
		}
	}
	g.TableCellValues = values
	return nil
}

// Invoke executes reset and capture, retaining the protocol error reported by source objects.
func (g *GXDLMSRegisterTable) Invoke(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	switch e.Index {
	case 1:
		g.Reset()
	case 2:
		if err := g.Capture(s, e.Server); err != nil {
			if code, ok := err.(enums.ErrorCode); ok {
				e.Error = code
				return nil, nil
			} else {
				e.Error = enums.ErrorCodeUnmatchedType
			}
			return nil, err
		}
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
	}
	return nil, nil
}

// Save writes raw cell AXDR as hex and the standard definition XML structure.
func (g *GXDLMSRegisterTable) Save(w *GXXmlWriter) error {
	if err := g.TableCellDefinition.Validate(); err != nil {
		return err
	}
	if err := w.WriteElementString("Unit", int(g.Unit)); err != nil {
		return err
	}
	if err := w.WriteElementStringDouble("Scaler", g.Scaler(), 1); err != nil {
		return err
	}
	v := g.TableCellValues
	if v == nil {
		v = types.GXArray{}
	}
	encoded, err := cosemEncode(nil, enums.DataTypeArray, v)
	if err != nil {
		return err
	}
	if err = w.WriteElementString("TableCellValues", strings.ToUpper(hex.EncodeToString(encoded))); err != nil {
		return err
	}
	if err = w.WriteStartElement("TableCellDefinition"); err != nil {
		return err
	}
	d := g.TableCellDefinition
	for _, item := range []struct {
		name  string
		value any
	}{{"ClassId", int(d.ClassID)}, {"LogicalName", d.LogicalName}} {
		if err = w.WriteElementString(item.name, item.value); err != nil {
			return err
		}
	}
	groups := types.GXArray{}
	for _, v := range d.GroupEValues {
		groups = append(groups, v)
	}
	if err = w.WriteElementObject("GroupEValues", groups, enums.DataTypeArray, enums.DataTypeArray); err != nil {
		return err
	}
	if err = w.WriteElementString("AttributeIndex", strconv.Itoa(int(d.AttributeIndex))); err != nil {
		return err
	}
	return w.WriteEndElement()
}

// Load restores cell values without losing their DLMS data types and validates the definition.
func (g *GXDLMSRegisterTable) Load(r *GXXmlReader) error {
	unit, err := r.ReadElementContentAsUInt8("Unit", 0)
	if err != nil {
		return err
	}
	scaler, err := r.ReadElementContentAsDouble("Scaler", 1)
	if err != nil {
		return err
	}
	temp := *g
	if err = temp.SetScaler(scaler); err != nil {
		return err
	}
	encoded, err := r.ReadElementContentAsString("TableCellValues", "")
	if err != nil {
		return err
	}
	cells := types.GXArray{}
	if encoded != "" {
		b, err := hex.DecodeString(strings.Join(strings.Fields(encoded), ""))
		if err != nil {
			return err
		}
		v, err := registerTableDecode(nil, b)
		if err != nil {
			return err
		}
		a, err := cosemArray(v)
		if err != nil {
			return err
		}
		cells = append(cells, a...)
	}
	d := g.TableCellDefinition
	start, err := r.IsStartElementNamed("TableCellDefinition", true)
	if err != nil {
		return err
	}
	if start {
		id, err := r.ReadElementContentAsUInt16("ClassId", 0)
		if err != nil {
			return err
		}
		ln, err := r.ReadElementContentAsString("LogicalName", "")
		if err != nil {
			return err
		}
		groups, err := r.ReadElementContentAsObject("GroupEValues", types.GXArray{}, nil, 0)
		if err != nil {
			return err
		}
		index, err := r.ReadElementContentAsInt8("AttributeIndex", 2)
		if err != nil {
			return err
		}
		d, err = registerTableParseDefinition(types.GXStructure{id, ln, groups, index})
		if err != nil {
			return err
		}
		if err = r.ReadEndElement("TableCellDefinition"); err != nil {
			return err
		}
	}
	g.Unit = enums.Unit(unit)
	g.scaler = temp.scaler
	g.TableCellValues = cells
	g.TableCellDefinition = d
	return nil
}

// PostLoad completes XML loading; table sources are resolved afresh for every capture.
func (g *GXDLMSRegisterTable) PostLoad(r *GXXmlReader) error { return nil }
