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

// GXDLMSPrimeNbOfdmPlcMacNetworkAdministrationData stores PRIME MAC network administration data.
type GXDLMSPrimeNbOfdmPlcMacNetworkAdministrationData struct {
	GXDLMSObject
	MulticastEntries  []GXMacMulticastEntry
	SwitchTable       []int16
	DirectTable       []GXMacDirectTable
	AvailableSwitches []GXMacAvailableSwitch
	Communications    []GXMacPhyCommunication
}

// Base returns the common COSEM object state.
func (g *GXDLMSPrimeNbOfdmPlcMacNetworkAdministrationData) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// Invoke executes the reference server action or reports denied access.
func (g *GXDLMSPrimeNbOfdmPlcMacNetworkAdministrationData) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	if e.Index == 1 {
		g.MulticastEntries = nil
		g.SwitchTable = nil
		g.DirectTable = nil
		g.AvailableSwitches = nil
		g.Communications = nil
	} else {
		e.Error = enums.ErrorCodeReadWriteDenied
	}
	return nil, nil
}

// GetAttributeIndexToRead selects attributes using the reference read rules.
func (g *GXDLMSPrimeNbOfdmPlcMacNetworkAdministrationData) GetAttributeIndexToRead(all bool) []int {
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

// GetNames returns localized attribute labels with English fallback.
func (g *GXDLMSPrimeNbOfdmPlcMacNetworkAdministrationData) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemPlcLegacyMulticastEntries", "CosemPlcLegacySwitchTable", "CosemPlcLegacyDirectTable", "CosemPlcLegacyAvailableSwitches", "CosemPlcLegacyCommunications")
}

// GetMethodNames returns localized method labels with English fallback.
func (g *GXDLMSPrimeNbOfdmPlcMacNetworkAdministrationData) GetMethodNames() []string {
	return cosemNames(&g.GXDLMSObject, "CosemPlcLegacyReset")
}

// GetAttributeCount returns the number of attributes in class version zero.
func (g *GXDLMSPrimeNbOfdmPlcMacNetworkAdministrationData) GetAttributeCount() int { return 6 }

// GetMethodCount returns the number of actions in class version zero.
func (g *GXDLMSPrimeNbOfdmPlcMacNetworkAdministrationData) GetMethodCount() int { return 1 }

// GetDataType returns the attribute wire type or ErrInvalidAttributeIndex.
func (g *GXDLMSPrimeNbOfdmPlcMacNetworkAdministrationData) GetDataType(index int) (enums.DataType, error) {
	if index == 1 {
		return enums.DataTypeOctetString, nil
	}
	if index >= 2 && index <= 6 {
		return enums.DataTypeArray, nil
	}
	return 0, dlmserrors.ErrInvalidAttributeIndex
}

// GetValue reads a scalar or a complete A-XDR composite value.
func (g *GXDLMSPrimeNbOfdmPlcMacNetworkAdministrationData) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	dt, _ := g.GetDataType(int(e.Index))
	e.ByteArray = dt == enums.DataTypeArray || dt == enums.DataTypeStructure

	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		return g.getMulticastEntries(settings)
	case 3:
		return g.getSwitchTable(settings)
	case 4:
		return g.getDirectTable(settings)
	case 5:
		return g.getAvailableSwitches(settings)
	case 6:
		return g.getCommunications(settings)
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, nil
	}
}

func (g *GXDLMSPrimeNbOfdmPlcMacNetworkAdministrationData) setLegacyValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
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
		g.MulticastEntries, err = parseMulticastEntries(e.Value)
	case 3:
		g.SwitchTable, err = parseSwitchTable(e.Value)
	case 4:
		g.DirectTable, err = parseDirectTable(e.Value)
	case 5:
		g.AvailableSwitches, err = parseAvailableSwitches(e.Value)
	case 6:
		g.Communications, err = parseCommunications(e.Value)
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
	}
	return err
}

// Load loads the reference XML fields and returns parsing errors.
func (g *GXDLMSPrimeNbOfdmPlcMacNetworkAdministrationData) Load(reader *GXXmlReader) error {
	var err error
	g.MulticastEntries, err = loadMulticastEntries(reader)
	if err != nil {
		return err
	}
	g.SwitchTable, err = loadSwitchTable(reader)
	if err != nil {
		return err
	}
	g.DirectTable, err = loadDirectTable(reader)
	if err != nil {
		return err
	}
	g.AvailableSwitches, err = loadAvailableSwitches(reader)
	if err != nil {
		return err
	}
	g.Communications, err = loadCommunications(reader)
	return err
}

// Save writes the reference XML fields and returns writer errors.
func (g *GXDLMSPrimeNbOfdmPlcMacNetworkAdministrationData) Save(writer *GXXmlWriter) error {
	if err := saveMulticastEntries(writer, g.MulticastEntries); err != nil {
		return err
	}
	if err := saveSwitchTable(writer, g.SwitchTable); err != nil {
		return err
	}
	if err := saveDirectTable(writer, g.DirectTable); err != nil {
		return err
	}
	if err := saveAvailableSwitches(writer, g.AvailableSwitches); err != nil {
		return err
	}
	return saveCommunications(writer, g.Communications)
}

// PostLoad completes loading this self-contained object.
func (g *GXDLMSPrimeNbOfdmPlcMacNetworkAdministrationData) PostLoad(reader *GXXmlReader) error {
	return nil
}

// GetValues returns the current typed attributes in protocol order.
func (g *GXDLMSPrimeNbOfdmPlcMacNetworkAdministrationData) GetValues() []any {
	return []any{g.LogicalName(), g.MulticastEntries, g.SwitchTable, g.DirectTable, g.AvailableSwitches, g.Communications}
}

// Reset builds the reference reset action request.
func (g *GXDLMSPrimeNbOfdmPlcMacNetworkAdministrationData) Reset(client IGXDLMSClient) ([][]byte, error) {
	return client.Method(g, 1, int8(0), enums.DataTypeInt8)
}

func (g *GXDLMSPrimeNbOfdmPlcMacNetworkAdministrationData) getMulticastEntries(settings *settings.GXDLMSSettings) ([]byte, error) {
	bb := types.NewGXByteBuffer()
	_ = bb.SetUint8(uint8(enums.DataTypeArray))
	_ = types.SetObjectCount(len(g.MulticastEntries), bb)
	for _, it := range g.MulticastEntries {
		_ = bb.SetUint8(uint8(enums.DataTypeStructure))
		_ = bb.SetUint8(2)
		if err := internal.SetData(settings, bb, enums.DataTypeInt8, it.Id); err != nil {
			return nil, err
		}
		if err := internal.SetData(settings, bb, enums.DataTypeInt16, it.Members); err != nil {
			return nil, err
		}
	}
	return bb.Array(), nil
}
func (g *GXDLMSPrimeNbOfdmPlcMacNetworkAdministrationData) getSwitchTable(settings *settings.GXDLMSSettings) ([]byte, error) {
	bb := types.NewGXByteBuffer()
	_ = bb.SetUint8(uint8(enums.DataTypeArray))
	_ = types.SetObjectCount(len(g.SwitchTable), bb)
	for _, it := range g.SwitchTable {
		if err := internal.SetData(settings, bb, enums.DataTypeInt16, it); err != nil {
			return nil, err
		}
	}
	return bb.Array(), nil
}
func (g *GXDLMSPrimeNbOfdmPlcMacNetworkAdministrationData) getDirectTable(settings *settings.GXDLMSSettings) ([]byte, error) {
	bb := types.NewGXByteBuffer()
	_ = bb.SetUint8(uint8(enums.DataTypeArray))
	_ = types.SetObjectCount(len(g.DirectTable), bb)
	for _, it := range g.DirectTable {
		_ = bb.SetUint8(uint8(enums.DataTypeStructure))
		_ = bb.SetUint8(7)
		if err := internal.SetData(settings, bb, enums.DataTypeInt16, it.SourceSId); err != nil {
			return nil, err
		}
		if err := internal.SetData(settings, bb, enums.DataTypeInt16, it.SourceLnId); err != nil {
			return nil, err
		}
		if err := internal.SetData(settings, bb, enums.DataTypeInt16, it.SourceLcId); err != nil {
			return nil, err
		}
		if err := internal.SetData(settings, bb, enums.DataTypeInt16, it.DestinationSId); err != nil {
			return nil, err
		}
		if err := internal.SetData(settings, bb, enums.DataTypeInt16, it.DestinationLnId); err != nil {
			return nil, err
		}
		if err := internal.SetData(settings, bb, enums.DataTypeInt16, it.DestinationLcId); err != nil {
			return nil, err
		}
		if err := internal.SetData(settings, bb, enums.DataTypeOctetString, it.Did); err != nil {
			return nil, err
		}
	}
	return bb.Array(), nil
}
func (g *GXDLMSPrimeNbOfdmPlcMacNetworkAdministrationData) getAvailableSwitches(settings *settings.GXDLMSSettings) ([]byte, error) {
	bb := types.NewGXByteBuffer()
	_ = bb.SetUint8(uint8(enums.DataTypeArray))
	_ = types.SetObjectCount(len(g.AvailableSwitches), bb)
	for _, it := range g.AvailableSwitches {
		_ = bb.SetUint8(uint8(enums.DataTypeStructure))
		_ = bb.SetUint8(5)
		if err := internal.SetData(settings, bb, enums.DataTypeOctetString, it.Sna); err != nil {
			return nil, err
		}
		if err := internal.SetData(settings, bb, enums.DataTypeInt16, it.LsId); err != nil {
			return nil, err
		}
		if err := internal.SetData(settings, bb, enums.DataTypeInt8, it.Level); err != nil {
			return nil, err
		}
		if err := internal.SetData(settings, bb, enums.DataTypeInt8, it.RxLevel); err != nil {
			return nil, err
		}
		if err := internal.SetData(settings, bb, enums.DataTypeInt8, it.RxSnr); err != nil {
			return nil, err
		}
	}
	return bb.Array(), nil
}
func (g *GXDLMSPrimeNbOfdmPlcMacNetworkAdministrationData) getCommunications(settings *settings.GXDLMSSettings) ([]byte, error) {
	bb := types.NewGXByteBuffer()
	_ = bb.SetUint8(uint8(enums.DataTypeArray))
	_ = types.SetObjectCount(len(g.Communications), bb)
	for _, it := range g.Communications {
		_ = bb.SetUint8(uint8(enums.DataTypeStructure))
		_ = bb.SetUint8(9)
		if err := internal.SetData(settings, bb, enums.DataTypeOctetString, it.Eui); err != nil {
			return nil, err
		}
		if err := internal.SetData(settings, bb, enums.DataTypeInt8, it.TxPower); err != nil {
			return nil, err
		}
		if err := internal.SetData(settings, bb, enums.DataTypeInt8, it.TxCoding); err != nil {
			return nil, err
		}
		if err := internal.SetData(settings, bb, enums.DataTypeInt8, it.RxCoding); err != nil {
			return nil, err
		}
		if err := internal.SetData(settings, bb, enums.DataTypeInt8, it.RxLvl); err != nil {
			return nil, err
		}
		if err := internal.SetData(settings, bb, enums.DataTypeInt8, it.Snr); err != nil {
			return nil, err
		}
		if err := internal.SetData(settings, bb, enums.DataTypeInt8, it.TxPowerModified); err != nil {
			return nil, err
		}
		if err := internal.SetData(settings, bb, enums.DataTypeInt8, it.TxCodingModified); err != nil {
			return nil, err
		}
		if err := internal.SetData(settings, bb, enums.DataTypeInt8, it.RxCodingModified); err != nil {
			return nil, err
		}
	}
	return bb.Array(), nil
}

func parseMulticastEntries(value any) ([]GXMacMulticastEntry, error) {
	rows, err := cosemArray(value)
	if err != nil {
		return nil, err
	}
	ret := make([]GXMacMulticastEntry, 0, len(rows))
	for _, raw := range rows {
		row, err := cosemStructure(raw, 2)
		if err != nil {
			return nil, err
		}
		var entry GXMacMulticastEntry
		v0, err := plcI8(row[0])
		if err != nil {
			return nil, err
		}
		entry.Id = v0
		v1, err := plcLegacyI16(row[1])
		if err != nil {
			return nil, err
		}
		entry.Members = v1
		ret = append(ret, entry)
	}
	return ret, nil
}
func parseSwitchTable(value any) ([]int16, error) {
	rows, err := cosemArray(value)
	if err != nil {
		return nil, err
	}
	ret := make([]int16, 0, len(rows))
	for _, row := range rows {
		v, err := plcLegacyI16(row)
		if err != nil {
			return nil, err
		}
		ret = append(ret, v)
	}
	return ret, nil
}
func parseDirectTable(value any) ([]GXMacDirectTable, error) {
	rows, err := cosemArray(value)
	if err != nil {
		return nil, err
	}
	ret := make([]GXMacDirectTable, 0, len(rows))
	for _, raw := range rows {
		row, err := cosemStructure(raw, 7)
		if err != nil {
			return nil, err
		}
		var entry GXMacDirectTable
		v0, err := plcLegacyI16(row[0])
		if err != nil {
			return nil, err
		}
		entry.SourceSId = v0
		v1, err := plcLegacyI16(row[1])
		if err != nil {
			return nil, err
		}
		entry.SourceLnId = v1
		v2, err := plcLegacyI16(row[2])
		if err != nil {
			return nil, err
		}
		entry.SourceLcId = v2
		v3, err := plcLegacyI16(row[3])
		if err != nil {
			return nil, err
		}
		entry.DestinationSId = v3
		v4, err := plcLegacyI16(row[4])
		if err != nil {
			return nil, err
		}
		entry.DestinationLnId = v4
		v5, err := plcLegacyI16(row[5])
		if err != nil {
			return nil, err
		}
		entry.DestinationLcId = v5
		v6, err := cosemBytes(row[6])
		if err != nil {
			return nil, err
		}
		entry.Did = v6
		ret = append(ret, entry)
	}
	return ret, nil
}
func parseAvailableSwitches(value any) ([]GXMacAvailableSwitch, error) {
	rows, err := cosemArray(value)
	if err != nil {
		return nil, err
	}
	ret := make([]GXMacAvailableSwitch, 0, len(rows))
	for _, raw := range rows {
		row, err := cosemStructure(raw, 5)
		if err != nil {
			return nil, err
		}
		var entry GXMacAvailableSwitch
		v0, err := cosemBytes(row[0])
		if err != nil {
			return nil, err
		}
		entry.Sna = v0
		v1, err := plcLegacyI16(row[1])
		if err != nil {
			return nil, err
		}
		entry.LsId = v1
		v2, err := plcI8(row[2])
		if err != nil {
			return nil, err
		}
		entry.Level = v2
		v3, err := plcI8(row[3])
		if err != nil {
			return nil, err
		}
		entry.RxLevel = v3
		v4, err := plcI8(row[4])
		if err != nil {
			return nil, err
		}
		entry.RxSnr = v4
		ret = append(ret, entry)
	}
	return ret, nil
}

func parseCommunications(value any) ([]GXMacPhyCommunication, error) {
	rows, err := cosemArray(value)
	if err != nil {
		return nil, err
	}
	ret := make([]GXMacPhyCommunication, 0, len(rows))
	for _, raw := range rows {
		row, err := cosemStructure(raw, 9)
		if err != nil {
			return nil, err
		}
		var entry GXMacPhyCommunication
		v0, err := cosemBytes(row[0])
		if err != nil {
			return nil, err
		}
		entry.Eui = v0
		v1, err := plcI8(row[1])
		if err != nil {
			return nil, err
		}
		entry.TxPower = v1
		v2, err := plcI8(row[2])
		if err != nil {
			return nil, err
		}
		entry.TxCoding = v2
		v3, err := plcI8(row[3])
		if err != nil {
			return nil, err
		}
		entry.RxCoding = v3
		v4, err := plcI8(row[4])
		if err != nil {
			return nil, err
		}
		entry.RxLvl = v4
		v5, err := plcI8(row[5])
		if err != nil {
			return nil, err
		}
		entry.Snr = v5
		v6, err := plcI8(row[6])
		if err != nil {
			return nil, err
		}
		entry.TxPowerModified = v6
		v7, err := plcI8(row[7])
		if err != nil {
			return nil, err
		}
		entry.TxCodingModified = v7
		v8, err := plcI8(row[8])
		if err != nil {
			return nil, err
		}
		entry.RxCodingModified = v8
		ret = append(ret, entry)
	}
	return ret, nil
}

func loadMulticastEntries(reader *GXXmlReader) ([]GXMacMulticastEntry, error) {
	list := make([]GXMacMulticastEntry, 0)
	ok, err := reader.IsStartElementNamed("MulticastEntries", true)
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
		it := GXMacMulticastEntry{}
		it.Id, err = plcLegacyReadI8(reader, "Id", 0)
		if err != nil {
			return nil, err
		}
		it.Members, err = plcLegacyReadI16(reader, "Members", 0)
		if err != nil {
			return nil, err
		}
		list = append(list, it)
	}
	if err := reader.ReadEndElement("MulticastEntries"); err != nil {
		return nil, err
	}
	return list, nil
}
func loadSwitchTable(reader *GXXmlReader) ([]int16, error) {
	list := make([]int16, 0)
	ok, err := reader.IsStartElementNamed("SwitchTable", true)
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
		v, err := plcLegacyReadI16(reader, "Item", 0)
		if err != nil {
			return nil, err
		}
		list = append(list, v)
	}
	if err := reader.ReadEndElement("SwitchTable"); err != nil {
		return nil, err
	}
	return list, nil
}
func loadDirectTable(reader *GXXmlReader) ([]GXMacDirectTable, error) {
	list := make([]GXMacDirectTable, 0)
	ok, err := reader.IsStartElementNamed("DirectTable", true)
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
		it := GXMacDirectTable{}
		it.SourceSId, err = plcLegacyReadI16(reader, "SourceSId", 0)
		if err != nil {
			return nil, err
		}
		it.SourceLnId, err = plcLegacyReadI16(reader, "SourceLnId", 0)
		if err != nil {
			return nil, err
		}
		it.SourceLcId, err = plcLegacyReadI16(reader, "SourceLcId", 0)
		if err != nil {
			return nil, err
		}
		it.DestinationSId, err = plcLegacyReadI16(reader, "DestinationSId", 0)
		if err != nil {
			return nil, err
		}
		it.DestinationLnId, err = plcLegacyReadI16(reader, "DestinationLnId", 0)
		if err != nil {
			return nil, err
		}
		it.DestinationLcId, err = plcLegacyReadI16(reader, "DestinationLcId", 0)
		if err != nil {
			return nil, err
		}
		s, err := reader.ReadElementContentAsString("Did", "")
		if err != nil {
			return nil, err
		}
		decoded, err := plcHex(s)
		if err != nil {
			return nil, err
		}
		it.Did = decoded
		list = append(list, it)
	}
	if err := reader.ReadEndElement("DirectTable"); err != nil {
		return nil, err
	}
	return list, nil
}
func loadAvailableSwitches(reader *GXXmlReader) ([]GXMacAvailableSwitch, error) {
	list := make([]GXMacAvailableSwitch, 0)
	ok, err := reader.IsStartElementNamed("AvailableSwitches", true)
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
		it := GXMacAvailableSwitch{}
		s, err := reader.ReadElementContentAsString("Sna", "")
		if err != nil {
			return nil, err
		}
		decoded, err := plcHex(s)
		if err != nil {
			return nil, err
		}
		it.Sna = decoded
		it.LsId, err = plcLegacyReadI16(reader, "LsId", 0)
		if err != nil {
			return nil, err
		}
		it.Level, err = plcLegacyReadI8(reader, "Level", 0)
		if err != nil {
			return nil, err
		}
		it.RxLevel, err = plcLegacyReadI8(reader, "RxLevel", 0)
		if err != nil {
			return nil, err
		}
		it.RxSnr, err = plcLegacyReadI8(reader, "RxSnr", 0)
		if err != nil {
			return nil, err
		}
		list = append(list, it)
	}
	if err := reader.ReadEndElement("AvailableSwitches"); err != nil {
		return nil, err
	}
	return list, nil
}
func loadCommunications(reader *GXXmlReader) ([]GXMacPhyCommunication, error) {
	list := make([]GXMacPhyCommunication, 0)
	ok, err := reader.IsStartElementNamed("Communications", true)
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
		it := GXMacPhyCommunication{}
		s, err := reader.ReadElementContentAsString("Eui", "")
		if err != nil {
			return nil, err
		}
		decoded, err := plcHex(s)
		if err != nil {
			return nil, err
		}
		it.Eui = decoded
		it.TxPower, err = plcLegacyReadI8(reader, "TxPower", 0)
		if err != nil {
			return nil, err
		}
		it.TxCoding, err = plcLegacyReadI8(reader, "TxCoding", 0)
		if err != nil {
			return nil, err
		}
		it.RxCoding, err = plcLegacyReadI8(reader, "RxCoding", 0)
		if err != nil {
			return nil, err
		}
		it.RxLvl, err = plcLegacyReadI8(reader, "RxLvl", 0)
		if err != nil {
			return nil, err
		}
		it.Snr, err = plcLegacyReadI8(reader, "Snr", 0)
		if err != nil {
			return nil, err
		}
		it.TxPowerModified, err = plcLegacyReadI8(reader, "TxPowerModified", 0)
		if err != nil {
			return nil, err
		}
		it.TxCodingModified, err = plcLegacyReadI8(reader, "TxCodingModified", 0)
		if err != nil {
			return nil, err
		}
		it.RxCodingModified, err = plcLegacyReadI8(reader, "RxCodingModified", 0)
		if err != nil {
			return nil, err
		}
		list = append(list, it)
	}
	if err := reader.ReadEndElement("Communications"); err != nil {
		return nil, err
	}
	return list, nil
}

func saveMulticastEntries(writer *GXXmlWriter, list []GXMacMulticastEntry) error {
	if err := writer.WriteStartElement("MulticastEntries"); err != nil {
		return err
	}
	for _, it := range list {
		if err := writer.WriteStartElement("Item"); err != nil {
			return err
		}
		if err := writer.WriteElementString("Id", it.Id); err != nil {
			return err
		}
		if err := writer.WriteElementString("Members", it.Members); err != nil {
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
func saveSwitchTable(writer *GXXmlWriter, list []int16) error {
	if err := writer.WriteStartElement("SwitchTable"); err != nil {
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
func saveDirectTable(writer *GXXmlWriter, list []GXMacDirectTable) error {
	if err := writer.WriteStartElement("DirectTable"); err != nil {
		return err
	}
	for _, it := range list {
		if err := writer.WriteStartElement("Item"); err != nil {
			return err
		}
		if err := writer.WriteElementString("SourceSId", it.SourceSId); err != nil {
			return err
		}
		if err := writer.WriteElementString("SourceLnId", it.SourceLnId); err != nil {
			return err
		}
		if err := writer.WriteElementString("SourceLcId", it.SourceLcId); err != nil {
			return err
		}
		if err := writer.WriteElementString("DestinationSId", it.DestinationSId); err != nil {
			return err
		}
		if err := writer.WriteElementString("DestinationLnId", it.DestinationLnId); err != nil {
			return err
		}
		if err := writer.WriteElementString("DestinationLcId", it.DestinationLcId); err != nil {
			return err
		}
		if err := writer.WriteElementString("Did", types.ToHex(it.Did, false)); err != nil {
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
func saveAvailableSwitches(writer *GXXmlWriter, list []GXMacAvailableSwitch) error {
	if err := writer.WriteStartElement("AvailableSwitches"); err != nil {
		return err
	}
	for _, it := range list {
		if err := writer.WriteStartElement("Item"); err != nil {
			return err
		}
		if err := writer.WriteElementString("Sna", types.ToHex(it.Sna, false)); err != nil {
			return err
		}
		if err := writer.WriteElementString("LsId", it.LsId); err != nil {
			return err
		}
		if err := writer.WriteElementString("Level", it.Level); err != nil {
			return err
		}
		if err := writer.WriteElementString("RxLevel", it.RxLevel); err != nil {
			return err
		}
		if err := writer.WriteElementString("RxSnr", it.RxSnr); err != nil {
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
func saveCommunications(writer *GXXmlWriter, list []GXMacPhyCommunication) error {
	if err := writer.WriteStartElement("Communications"); err != nil {
		return err
	}
	for _, it := range list {
		if err := writer.WriteStartElement("Item"); err != nil {
			return err
		}
		if err := writer.WriteElementString("Eui", types.ToHex(it.Eui, false)); err != nil {
			return err
		}
		if err := writer.WriteElementString("TxPower", it.TxPower); err != nil {
			return err
		}
		if err := writer.WriteElementString("TxCoding", it.TxCoding); err != nil {
			return err
		}
		if err := writer.WriteElementString("RxCoding", it.RxCoding); err != nil {
			return err
		}
		if err := writer.WriteElementString("RxLvl", it.RxLvl); err != nil {
			return err
		}
		if err := writer.WriteElementString("Snr", it.Snr); err != nil {
			return err
		}
		if err := writer.WriteElementString("TxPowerModified", it.TxPowerModified); err != nil {
			return err
		}
		if err := writer.WriteElementString("TxCodingModified", it.TxCodingModified); err != nil {
			return err
		}
		if err := writer.WriteElementString("RxCodingModified", it.RxCodingModified); err != nil {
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

// NewGXDLMSPrimeNbOfdmPlcMacNetworkAdministrationData validates the logical name and creates the reference class defaults.
func NewGXDLMSPrimeNbOfdmPlcMacNetworkAdministrationData(ln string, sn int16) (*GXDLMSPrimeNbOfdmPlcMacNetworkAdministrationData, error) {
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSPrimeNbOfdmPlcMacNetworkAdministrationData{GXDLMSObject: GXDLMSObject{objectType: enums.ObjectTypePrimeNbOfdmPlcMacNetworkAdministrationData, logicalName: ln, ShortName: sn}}, nil
}

// SetValue validates the complete decoded value before replacing an attribute.
// Unsupported indexes set ReadWriteDenied; malformed values set UnmatchedType.
func (g *GXDLMSPrimeNbOfdmPlcMacNetworkAdministrationData) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	if e.Index < 1 || int(e.Index) > g.GetAttributeCount() {
		e.Error = enums.ErrorCodeReadWriteDenied
		return dlmserrors.ErrInvalidAttributeIndex
	}
	next := *g
	if err := next.setLegacyValue(settings, e); err != nil {
		e.Error = enums.ErrorCodeUnmatchedType
		return err
	}
	*g = next
	return nil
}

// GetMaxSupportedVersion returns the sole supported class version.
func (g *GXDLMSPrimeNbOfdmPlcMacNetworkAdministrationData) GetMaxSupportedVersion() int { return 0 }
