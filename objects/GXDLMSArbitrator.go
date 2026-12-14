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
	"github.com/Gurux/gxdlms-go/dlmserrors"
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
)

// GXDLMSArbitrator represents DLMS arbitrator object.
type GXDLMSArbitrator struct {
	GXDLMSObject
	// Actions stores the actions protocol value.
	Actions []GXDLMSActionItem
	// PermissionsTable stores the permissions table protocol value.
	PermissionsTable []string
	// WeightingsTable stores the weightings table protocol value.
	WeightingsTable [][]uint16
	// MostRecentRequestsTable stores the most recent requests table protocol value.
	MostRecentRequestsTable []string
	// LastOutcome stores the last outcome protocol value.
	LastOutcome uint8
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSArbitrator) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// Invoke executes supported server actions.
func (g *GXDLMSArbitrator) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	switch e.Index {
	case 1:
		a, err := cosemStructure(e.Parameters, 2)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return nil, err
		}
		n, err := cosemUint(a[0], 8)
		if err != nil {
			return nil, err
		}
		if _, err = lpwanDecode[*types.GXBitString](a[1]); err != nil {
			return nil, err
		}
		g.LastOutcome = uint8(n)
	case 2:
		for i := range g.PermissionsTable {
			g.PermissionsTable[i] = ""
		}
		for i := range g.WeightingsTable {
			for j := range g.WeightingsTable[i] {
				g.WeightingsTable[i][j] = 0
			}
		}
		for i := range g.MostRecentRequestsTable {
			g.MostRecentRequestsTable[i] = ""
		}
		g.LastOutcome = 0
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
	}
	return nil, nil
}

// GetAttributeIndexToRead returns readable attributes needing refresh.
func (g *GXDLMSArbitrator) GetAttributeIndexToRead(all bool) []int {
	var a []int
	if all || g.LogicalName() == "" {
		a = append(a, 1)
	}
	for i := 2; i <= 6; i++ {
		if all || g.CanRead(i) {
			a = append(a, i)
		}
	}
	return a
}

// GetNames returns localized attribute names.
func (g *GXDLMSArbitrator) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "AuditArbitratorAttributeLogicalName", "AuditArbitratorAttributeActions", "AuditArbitratorAttributePermissionstable", "AuditArbitratorAttributeWeightingstable", "AuditArbitratorAttributeMostrecentrequeststable", "AuditArbitratorAttributeLastoutcome")
}

// GetMethodNames returns localized action names.
func (g *GXDLMSArbitrator) GetMethodNames() []string {
	return cosemNames(&g.GXDLMSObject, "AuditArbitratorMethodRequestAction", "AuditArbitratorMethodReset")
}

// GetAttributeCount returns the supported attribute count.
func (g *GXDLMSArbitrator) GetAttributeCount() int { return 6 }

// GetMethodCount returns the supported method count.
func (g *GXDLMSArbitrator) GetMethodCount() int { return 2 }

// GetDataType returns the protocol attribute type.
func (g *GXDLMSArbitrator) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1:
		return enums.DataTypeOctetString, nil
	case 2, 3, 4, 5:
		return enums.DataTypeArray, nil
	case 6:
		return enums.DataTypeUint8, nil
	default:
		return 0, dlmserrors.ErrInvalidAttributeIndex
	}
}

// GetValue reads a protocol attribute.
func (g *GXDLMSArbitrator) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		return g.encodeActions(settings)
	case 3:
		return g.encodeBitStrings(settings, g.PermissionsTable)
	case 4:
		return g.encodeWeights(settings)
	case 5:
		return g.encodeBitStrings(settings, g.MostRecentRequestsTable)
	case 6:
		return g.LastOutcome, nil
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, nil
	}
}

// SetValue validates and assigns an attribute.
func (g *GXDLMSArbitrator) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (retErr error) {
	defer func() {
		if retErr != nil && e.Error == 0 {
			e.Error = enums.ErrorCodeUnmatchedType
		}
	}()
	var err error
	switch e.Index {
	case 1:
		ln, err := helpers.ToLogicalName(e.Value)
		if err != nil {
			e.Error = enums.ErrorCodeReadWriteDenied
			return err
		}
		return g.SetLogicalName(ln)
	case 2:
		g.Actions, err = parseActions(e.Value)
	case 3:
		g.PermissionsTable, err = parseStringArray(e.Value)
	case 4:
		g.WeightingsTable, err = parseWeights(e.Value)
	case 5:
		g.MostRecentRequestsTable, err = parseStringArray(e.Value)
	case 6:
		var n uint64
		n, err = cosemUint(e.Value, 8)
		if err == nil {
			g.LastOutcome = uint8(n)
		}
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
	}
	return err
}

// Load restores the C# XML state.
func (g *GXDLMSArbitrator) Load(reader *GXXmlReader) error {
	var err error
	g.Actions, err = loadArbActions(reader)
	if err != nil {
		return err
	}
	g.PermissionsTable, err = loadStringItems(reader, "PermissionTable")
	if err != nil {
		return err
	}
	g.WeightingsTable, err = loadWeights(reader)
	if err != nil {
		return err
	}
	g.MostRecentRequestsTable, err = loadStringItems(reader, "MostRecentRequestsTable")
	if err != nil {
		return err
	}
	g.LastOutcome, err = reader.ReadElementContentAsUInt8("LastOutcome", 0)
	return err
}

// Save persists the C# XML state.
func (g *GXDLMSArbitrator) Save(writer *GXXmlWriter) error {
	if err := saveArbActions(writer, g.Actions); err != nil {
		return err
	}
	if err := saveStringItems(writer, "PermissionTable", g.PermissionsTable); err != nil {
		return err
	}
	if err := saveWeights(writer, g.WeightingsTable); err != nil {
		return err
	}
	if err := saveStringItems(writer, "MostRecentRequestsTable", g.MostRecentRequestsTable); err != nil {
		return err
	}
	return writer.WriteElementString("LastOutcome", g.LastOutcome)
}

// PostLoad resolves loaded object references.
func (g *GXDLMSArbitrator) PostLoad(reader *GXXmlReader) error { return nil }

// GetValues returns attributes in normative order.
func (g *GXDLMSArbitrator) GetValues() []any {
	return []any{g.LogicalName(), g.Actions, g.PermissionsTable, g.WeightingsTable, g.MostRecentRequestsTable, g.LastOutcome}
}

// RequestAction builds the arbitration request for the actor and action mask.
func (g *GXDLMSArbitrator) RequestAction(client IGXDLMSClient, actor uint8, actions string) ([][]byte, error) {
	bb := types.NewGXByteBuffer()
	_ = bb.SetUint8(uint8(enums.DataTypeStructure))
	_ = bb.SetUint8(2)
	if err := internal.SetData(nil, bb, enums.DataTypeUint8, actor); err != nil {
		return nil, err
	}
	if err := internal.SetData(nil, bb, enums.DataTypeBitString, actions); err != nil {
		return nil, err
	}
	return client.Method(g, 1, bb.Array(), enums.DataTypeStructure)
}

// Reset builds the reset request for the device.
func (g *GXDLMSArbitrator) Reset(client IGXDLMSClient) ([][]byte, error) {
	return client.Method(g, 2, int8(0), enums.DataTypeInt8)
}

func (g *GXDLMSArbitrator) encodeActions(settings *settings.GXDLMSSettings) ([]byte, error) {
	data := types.NewGXByteBuffer()
	_ = data.SetUint8(uint8(enums.DataTypeArray))
	_ = types.SetObjectCount(len(g.Actions), data)
	for _, it := range g.Actions {
		_ = data.SetUint8(uint8(enums.DataTypeStructure))
		_ = data.SetUint8(2)
		ln, err := helpers.LogicalNameToBytes(it.LogicalName)
		if err != nil {
			return nil, err
		}
		if err = internal.SetData(settings, data, enums.DataTypeOctetString, ln); err != nil {
			return nil, err
		}
		if err = internal.SetData(settings, data, enums.DataTypeUint16, it.ScriptSelector); err != nil {
			return nil, err
		}
	}
	return data.Array(), nil
}
func (g *GXDLMSArbitrator) encodeBitStrings(settings *settings.GXDLMSSettings, arr []string) ([]byte, error) {
	data := types.NewGXByteBuffer()
	_ = data.SetUint8(uint8(enums.DataTypeArray))
	_ = types.SetObjectCount(len(arr), data)
	for _, it := range arr {
		if err := internal.SetData(settings, data, enums.DataTypeBitString, it); err != nil {
			return nil, err
		}
	}
	return data.Array(), nil
}
func (g *GXDLMSArbitrator) encodeWeights(settings *settings.GXDLMSSettings) ([]byte, error) {
	data := types.NewGXByteBuffer()
	_ = data.SetUint8(uint8(enums.DataTypeArray))
	_ = types.SetObjectCount(len(g.WeightingsTable), data)
	for _, row := range g.WeightingsTable {
		_ = data.SetUint8(uint8(enums.DataTypeArray))
		_ = types.SetObjectCount(len(row), data)
		for _, it := range row {
			if err := internal.SetData(settings, data, enums.DataTypeUint16, it); err != nil {
				return nil, err
			}
		}
	}
	return data.Array(), nil
}

// parseActions validates script references before returning a new action table.
func parseActions(value any) ([]GXDLMSActionItem, error) {
	rows, err := cosemArray(value)
	if err != nil {
		return nil, err
	}
	items := make([]GXDLMSActionItem, 0, len(rows))
	for _, row := range rows {
		a, err := cosemStructure(row, 2)
		if err != nil {
			return nil, err
		}
		ln, err := helpers.ToLogicalName(a[0])
		if err != nil {
			return nil, err
		}
		n, err := cosemUint(a[1], 16)
		if err != nil {
			return nil, err
		}
		items = append(items, GXDLMSActionItem{LogicalName: ln, ScriptSelector: uint16(n)})
	}
	return items, nil
}

// parseStringArray preserves exact bit counts in permission and request masks.
func parseStringArray(value any) ([]string, error) {
	rows, err := cosemArray(value)
	if err != nil {
		return nil, err
	}
	items := make([]string, 0, len(rows))
	for _, row := range rows {
		bits, err := lpwanDecode[*types.GXBitString](row)
		if err != nil {
			return nil, err
		}
		items = append(items, bits.String())
	}
	return items, nil
}

// parseWeights rejects overflowing actor weights before committing a table.
func parseWeights(value any) ([][]uint16, error) {
	rows, err := cosemArray(value)
	if err != nil {
		return nil, err
	}
	items := make([][]uint16, 0, len(rows))
	for _, row := range rows {
		a, err := cosemArray(row)
		if err != nil {
			return nil, err
		}
		weights := make([]uint16, len(a))
		for i, v := range a {
			n, err := cosemUint(v, 16)
			if err != nil {
				return nil, err
			}
			weights[i] = uint16(n)
		}
		items = append(items, weights)
	}
	return items, nil
}

func loadArbActions(reader *GXXmlReader) ([]GXDLMSActionItem, error) {
	list := make([]GXDLMSActionItem, 0)
	ok, err := reader.IsStartElementNamed("Actions", true)
	if err != nil {
		return nil, err
	}
	if !ok {
		return list, nil
	}
	for {
		ok, err = reader.IsStartElementNamed("Item", true)
		if err != nil {
			return nil, err
		}
		if !ok {
			break
		}
		ln, err := reader.ReadElementContentAsString("LN", "")
		if err != nil {
			return nil, err
		}
		ss, err := reader.ReadElementContentAsUInt16("ScriptSelector", 0)
		if err != nil {
			return nil, err
		}
		list = append(list, GXDLMSActionItem{LogicalName: ln, ScriptSelector: ss})
	}
	if err := reader.ReadEndElement("Actions"); err != nil {
		return nil, err
	}
	return list, nil
}
func loadStringItems(reader *GXXmlReader, name string) ([]string, error) {
	list := make([]string, 0)
	ok, err := reader.IsStartElementNamed(name, true)
	if err != nil {
		return nil, err
	}
	if !ok {
		return list, nil
	}
	for {
		ok, err = reader.IsStartElementNamed("Item", false)
		if err != nil {
			return nil, err
		}
		if !ok {
			break
		}
		v, err := reader.ReadElementContentAsString("Item", "")
		if err != nil {
			return nil, err
		}
		list = append(list, v)
	}
	if err := reader.ReadEndElement(name); err != nil {
		return nil, err
	}
	return list, nil
}
func loadWeights(reader *GXXmlReader) ([][]uint16, error) {
	list := make([][]uint16, 0)
	ok, err := reader.IsStartElementNamed("WeightingTable", true)
	if err != nil {
		return nil, err
	}
	if !ok {
		return list, nil
	}
	for {
		ok, err = reader.IsStartElementNamed("Weightings", true)
		if err != nil {
			return nil, err
		}
		if !ok {
			break
		}
		row := make([]uint16, 0)
		for {
			ok, err = reader.IsStartElementNamed("Item", false)
			if err != nil {
				return nil, err
			}
			if !ok {
				break
			}
			v, err := reader.ReadElementContentAsUInt16("Item", 0)
			if err != nil {
				return nil, err
			}
			row = append(row, v)
		}
		list = append(list, row)
	}
	if err := reader.ReadEndElement("WeightingTable"); err != nil {
		return nil, err
	}
	return list, nil
}
func saveArbActions(writer *GXXmlWriter, list []GXDLMSActionItem) error {
	if len(list) == 0 {
		return nil
	}
	if err := writer.WriteStartElement("Actions"); err != nil {
		return err
	}
	for _, it := range list {
		if err := writer.WriteStartElement("Item"); err != nil {
			return err
		}
		if err := writer.WriteElementString("LN", it.LogicalName); err != nil {
			return err
		}
		if err := writer.WriteElementString("ScriptSelector", it.ScriptSelector); err != nil {
			return err
		}
		if err := writer.WriteEndElement(); err != nil {
			return err
		}
	}
	if err := writer.WriteEndElement(); err != nil {
		return err
	}
	return nil
}
func saveStringItems(writer *GXXmlWriter, name string, list []string) error {
	if len(list) == 0 {
		return nil
	}
	if err := writer.WriteStartElement(name); err != nil {
		return err
	}
	for _, it := range list {
		if err := writer.WriteElementString("Item", it); err != nil {
			return err
		}
	}
	if err := writer.WriteEndElement(); err != nil {
		return err
	}
	return nil
}
func saveWeights(writer *GXXmlWriter, list [][]uint16) error {
	if len(list) == 0 {
		return nil
	}
	if err := writer.WriteStartElement("WeightingTable"); err != nil {
		return err
	}
	for _, row := range list {
		if err := writer.WriteStartElement("Weightings"); err != nil {
			return err
		}
		for _, it := range row {
			if err := writer.WriteElementString("Item", it); err != nil {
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
	return nil
}

// NewGXDLMSArbitrator creates a new arbitrator object instance.
//
// The function validates `ln` before creating the object.
// `ln` is the Logical Name and `sn` is the Short Name of the object.
func NewGXDLMSArbitrator(ln string, sn int16) (*GXDLMSArbitrator, error) {
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSArbitrator{
			GXDLMSObject: GXDLMSObject{
				objectType:  enums.ObjectTypeArbitrator,
				logicalName: ln,
				ShortName:   sn}},
		nil
}

// GetMaxSupportedVersion returns the highest implemented interface version.
func (g *GXDLMSArbitrator) GetMaxSupportedVersion() int { return 0 }
