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
	"errors"

	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
)

// GXDLMSCharge represents the corresponding COSEM account or register interface.
type GXDLMSCharge struct {
	GXDLMSObject
	// TotalAmountPaid total amount paid
	// Online help:
	// https://www.gurux.fi/Gurux.DLMS.Objects.GXDLMSCharge
	TotalAmountPaid int32

	// ChargeType charge type.
	// Online help:
	// https://www.gurux.fi/Gurux.DLMS.Objects.GXDLMSCharge
	ChargeType enums.ChargeType

	// Priority priority.
	// Online help:
	// https://www.gurux.fi/Gurux.DLMS.Objects.GXDLMSCharge
	Priority uint8

	// UnitChargeActive unit charge active.
	// Online help:
	// https://www.gurux.fi/Gurux.DLMS.Objects.GXDLMSCharge
	UnitChargeActive GXUnitCharge

	// UnitChargePassive unit charge passive.
	// Online help:
	// https://www.gurux.fi/Gurux.DLMS.Objects.GXDLMSCharge
	UnitChargePassive GXUnitCharge

	// UnitChargeActivationTime unit charge activation time.
	// Online help:
	// https://www.gurux.fi/Gurux.DLMS.Objects.GXDLMSCharge
	UnitChargeActivationTime types.GXDateTime

	// Period period.
	// Online help:
	// https://www.gurux.fi/Gurux.DLMS.Objects.GXDLMSCharge
	Period uint32

	// ChargeConfiguration charge configuration,
	// Online help:
	// https://www.gurux.fi/Gurux.DLMS.Objects.GXDLMSCharge
	ChargeConfiguration enums.ChargeConfiguration

	// LastCollectionTime last collection time.
	// Online help:
	// https://www.gurux.fi/Gurux.DLMS.Objects.GXDLMSCharge
	LastCollectionTime types.GXDateTime

	// LastCollectionAmount last collection amount.
	// Online help:
	// https://www.gurux.fi/Gurux.DLMS.Objects.GXDLMSCharge
	LastCollectionAmount int32

	// TotalAmountRemaining total amount remaining.
	// Online help:
	// https://www.gurux.fi/Gurux.DLMS.Objects.GXDLMSCharge
	TotalAmountRemaining int32

	// Proportion proportion.
	// Online help:
	// https://www.gurux.fi/Gurux.DLMS.Objects.GXDLMSCharge
	Proportion uint16
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSCharge) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// Invoke returns the invokes method.
//
// Parameters:
//
//	settings: DLMS settings.
//	e: Invoke parameters.
func (g *GXDLMSCharge) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// GetAttributeIndexToRead returns the collection of attributes to read.
// If attribute is static and already read or device is returned HW error it is not returned.
//
// Parameters:
//
//	all: All items are returned even if they are read already.
//
// Returns:
//
//	Collection of attributes to read.
func (g *GXDLMSCharge) GetAttributeIndexToRead(all bool) []int {
	var attributes []int
	// LN is static and read only once.
	if all || g.LogicalName() == "" {
		attributes = append(attributes, 1)
	}
	// TotalAmountPaid
	if all || g.CanRead(2) {
		attributes = append(attributes, 2)
	}
	// ChargeType
	if all || g.CanRead(3) {
		attributes = append(attributes, 3)
	}
	// Priority
	if all || g.CanRead(4) {
		attributes = append(attributes, 4)
	}
	// UnitChargeActive
	if all || g.CanRead(5) {
		attributes = append(attributes, 5)
	}
	// UnitChargePassive
	if all || g.CanRead(6) {
		attributes = append(attributes, 6)
	}
	// UnitChargeActivationTime
	if all || g.CanRead(7) {
		attributes = append(attributes, 7)
	}
	// Period
	if all || g.CanRead(8) {
		attributes = append(attributes, 8)
	}
	// ChargeConfiguration
	if all || g.CanRead(9) {
		attributes = append(attributes, 9)
	}
	// LastCollectionTime
	if all || g.CanRead(10) {
		attributes = append(attributes, 10)
	}
	// LastCollectionAmount
	if all || g.CanRead(11) {
		attributes = append(attributes, 11)
	}
	// TotalAmountRemaining
	if all || g.CanRead(12) {
		attributes = append(attributes, 12)
	}
	// Proportion
	if all || g.CanRead(13) {
		attributes = append(attributes, 13)
	}
	return attributes
}

// GetNames returns the names of attribute indexes.
func (g *GXDLMSCharge) GetNames() []string {
	return cosemNames(g.Base(), "LogicalNameTxt", "CosemAccountRegisterTotalAmountPaid", "CosemAccountRegisterChargeType", "CosemAccountRegisterPriority", "CosemAccountRegisterUnitChargeActive", "CosemAccountRegisterUnitChargePassive", "CosemAccountRegisterUnitChargeActivationTime", "CosemAccountRegisterPeriod", "CosemAccountRegisterChargeConfiguration", "CosemAccountRegisterLastCollectionTime", "CosemAccountRegisterLastCollectionAmount", "CosemAccountRegisterTotalAmountRemaining", "CosemAccountRegisterProportion")
}

// GetMethodNames returns the names of method indexes.
func (g *GXDLMSCharge) GetMethodNames() []string {
	return cosemNames(g.Base(), "CosemAccountRegisterUpdateunitcharge", "CosemAccountRegisterActivatepassiveunitcharge", "CosemAccountRegisterCollect", "CosemAccountRegisterUpdatetotalamountremaining", "CosemAccountRegisterSettotalamountremaining")
}

// GetAttributeCount returns the amount of attributes.
//
// Returns:
//
//	Count of attributes.
func (g *GXDLMSCharge) GetAttributeCount() int {
	return 13
}

// GetMethodCount returns the amount of methods.
func (g *GXDLMSCharge) GetMethodCount() int {
	return 5
}

// GetUnitCharge encodes the unit-charge scaling, commodity reference and tariff rows as a complete AXDR structure.
func (g *GXDLMSCharge) GetUnitCharge(settings *settings.GXDLMSSettings, charge *GXUnitCharge) ([]byte, error) {
	bb := types.NewGXByteBuffer()
	err := bb.SetUint8(byte(enums.DataTypeStructure))
	if err != nil {
		return nil, err
	}
	err = bb.SetUint8(3)
	if err != nil {
		return nil, err
	}
	err = bb.SetUint8(byte(enums.DataTypeStructure))
	if err != nil {
		return nil, err
	}
	err = bb.SetUint8(2)
	if err != nil {
		return nil, err
	}
	err = internal.SetData(settings, bb, enums.DataTypeInt8, charge.ChargePerUnitScaling.CommodityScale)
	if err != nil {
		return nil, err
	}
	err = internal.SetData(settings, bb, enums.DataTypeInt8, charge.ChargePerUnitScaling.PriceScale)
	if err != nil {
		return nil, err
	}
	err = bb.SetUint8(byte(enums.DataTypeStructure))
	if err != nil {
		return nil, err
	}
	err = bb.SetUint8(3)
	if err != nil {
		return nil, err
	}
	if charge.Commodity.Target == nil {
		err = internal.SetData(settings, bb, enums.DataTypeUint16, uint16(0))
		if err != nil {
			return nil, err
		}
		err = bb.SetUint8(enums.DataTypeOctetString)
		if err != nil {
			return nil, err
		}
		err = bb.SetUint8(6)
		if err != nil {
			return nil, err
		}
		err = bb.SetUint8(0)
		if err != nil {
			return nil, err
		}
		err = bb.SetUint8(0)
		if err != nil {
			return nil, err
		}
		err = bb.SetUint8(0)
		if err != nil {
			return nil, err
		}
		err = bb.SetUint8(0)
		if err != nil {
			return nil, err
		}
		err = bb.SetUint8(0)
		if err != nil {
			return nil, err
		}
		err = bb.SetUint8(0)
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, bb, enums.DataTypeInt8, int8(0))
		if err != nil {
			return nil, err
		}
	} else {
		err = internal.SetData(settings, bb, enums.DataTypeUint16, charge.Commodity.Target.Base().ObjectType())
		if err != nil {
			return nil, err
		}
		ln, err := helpers.LogicalNameToBytes(charge.Commodity.Target.Base().LogicalName())
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, bb, enums.DataTypeOctetString, ln)
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, bb, enums.DataTypeInt8, charge.Commodity.Index)
		if err != nil {
			return nil, err
		}
	}
	err = bb.SetUint8(enums.DataTypeArray)
	if err != nil {
		return nil, err
	}
	if charge.ChargeTables == nil {
		err = bb.SetUint8(0)
		if err != nil {
			return nil, err
		}
	} else {
		if err := types.SetObjectCount(len(charge.ChargeTables), bb); err != nil {
			return nil, err
		}
		for _, it := range charge.ChargeTables {
			err = bb.SetUint8(enums.DataTypeStructure)
			if err != nil {
				return nil, err
			}
			err = bb.SetUint8(2)
			if err != nil {
				return nil, err
			}
			err = internal.SetData(settings, bb, enums.DataTypeOctetString, []byte(it.Index))
			if err != nil {
				return nil, err
			}
			err = internal.SetData(settings, bb, enums.DataTypeInt16, it.ChargePerUnit)
			if err != nil {
				return nil, err
			}
		}
	}
	return bb.Array(), nil
}

// GetValue returns the value of given attribute.
// When raw parameter us not used example register multiplies value by scalar.
//
// Parameters:
//
//	settings: DLMS settings.
//	e: Get parameters.
//
// Returns:
//
//	Value of the attribute index.
func (g *GXDLMSCharge) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	var ret any
	var err error
	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		ret = g.TotalAmountPaid
	case 3:
		ret = uint8(g.ChargeType)
	case 4:
		ret = g.Priority
	case 5:
		ret, err = g.GetUnitCharge(settings, &g.UnitChargeActive)
	case 6:
		ret, err = g.GetUnitCharge(settings, &g.UnitChargePassive)
	case 7:
		ret = g.UnitChargeActivationTime
	case 8:
		ret = g.Period
	case 9:
		ret, err = types.NewGXBitStringFromInteger(int(g.ChargeConfiguration), 2)
	case 10:
		ret = g.LastCollectionTime
	case 11:
		ret = g.LastCollectionAmount
	case 12:
		ret = g.TotalAmountRemaining
	case 13:
		ret = g.Proportion
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
	}
	return ret, err
}

// SetUnitCharge validates scaling, commodity identity and tariff rows before replacing the supplied unit charge. A nil value clears the charge.
func (g *GXDLMSCharge) SetUnitCharge(charge *GXUnitCharge, value any, objects *GXDLMSObjectCollection) error {
	if charge == nil {
		return enums.ErrorCodeUnmatchedType
	}
	next := GXUnitCharge{}
	if value != nil {
		f, err := cosemStructure(value, 3)
		if err != nil {
			return err
		}
		scale, err := cosemStructure(f[0], 2)
		if err != nil {
			return err
		}
		commodity, err := cosemStructure(f[1], 3)
		if err != nil {
			return err
		}
		cs, err := cosemInt(scale[0], 8)
		if err != nil {
			return err
		}
		ps, err := cosemInt(scale[1], 8)
		if err != nil {
			return err
		}
		id, err := cosemUint(commodity[0], 16)
		if err != nil {
			return err
		}
		ln, err := helpers.ToLogicalName(commodity[1])
		if err != nil {
			return err
		}
		index, err := cosemInt(commodity[2], 8)
		if err != nil {
			return err
		}
		next.ChargePerUnitScaling.CommodityScale = int8(cs)
		next.ChargePerUnitScaling.PriceScale = int8(ps)
		next.Commodity.Index = int8(index)
		if id != 0 {
			if objects != nil {
				next.Commodity.Target = objects.FindByLN(enums.ObjectType(id), ln)
			}
			if next.Commodity.Target == nil {
				next.Commodity.Target, err = cosemResolveObject(nil, enums.ObjectType(id), ln)
				if err != nil {
					return err
				}
			}
		}
		rows, err := cosemArray(f[2])
		if err != nil {
			return err
		}
		next.ChargeTables = make([]GXChargeTable, 0, len(rows))
		for _, row := range rows {
			entry, err := cosemStructure(row, 2)
			if err != nil {
				return err
			}
			name, err := cosemBytes(entry[0])
			if err != nil {
				return err
			}
			amount, err := cosemInt(entry[1], 16)
			if err != nil {
				return err
			}
			next.ChargeTables = append(next.ChargeTables, GXChargeTable{Index: string(name), ChargePerUnit: int16(amount)})
		}
	}
	*charge = next
	return nil
}

// SetValue returns the set value of given attribute.
// When raw parameter us not used example register multiplies value by scalar.
//
// Parameters:
//
//	settings: DLMS settings.
//	e: Set parameters.
func (g *GXDLMSCharge) SetValue(conf *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	err := g.setAccountRegisterValue(conf, e)
	if err != nil && e.Error == enums.ErrorCodeOk {
		e.Error = enums.ErrorCodeUnmatchedType
	}
	return err
}
func (g *GXDLMSCharge) setAccountRegisterValue(conf *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	switch e.Index {
	case 1:
		return cosemSetLogicalName(g.Base(), e)
	case 2:
		v, err := cosemInt(e.Value, 32)
		if err != nil {
			return err
		}
		g.TotalAmountPaid = int32(v)
	case 11:
		v, err := cosemInt(e.Value, 32)
		if err != nil {
			return err
		}
		g.LastCollectionAmount = int32(v)
	case 12:
		v, err := cosemInt(e.Value, 32)
		if err != nil {
			return err
		}
		g.TotalAmountRemaining = int32(v)
	case 3:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			return err
		}
		g.ChargeType = enums.ChargeType(v)
	case 4:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			return err
		}
		g.Priority = uint8(v)
	case 8:
		v, err := cosemUint(e.Value, 32)
		if err != nil {
			return err
		}
		g.Period = uint32(v)
	case 13:
		v, err := cosemUint(e.Value, 16)
		if err != nil {
			return err
		}
		g.Proportion = uint16(v)
	case 5, 6:
		var objects *GXDLMSObjectCollection
		if conf != nil {
			objects = getObjectCollection(conf.Objects)
		}
		target := &g.UnitChargeActive
		if e.Index == 6 {
			target = &g.UnitChargePassive
		}
		return g.SetUnitCharge(target, e.Value, objects)
	case 7, 10:
		v, err := registerAccountDate(conf, e.Value)
		if err != nil {
			return err
		}
		if e.Index == 7 {
			g.UnitChargeActivationTime = v
		} else {
			g.LastCollectionTime = v
		}
	case 9:
		v, err := registerAccountBits(e.Value)
		if err != nil {
			return err
		}
		g.ChargeConfiguration = enums.ChargeConfiguration(v.ToInteger())
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return enums.ErrorCodeReadWriteDenied
	}
	return nil
}

// LoadUnitChargeActive loads one named active or passive unit charge, retaining temporary commodity references until PostLoad.
func (g *GXDLMSCharge) LoadUnitChargeActive(reader *GXXmlReader,
	name string,
	charge *GXUnitCharge) error {
	var err error
	if ret, err := reader.IsStartElementNamed(name, true); ret && err == nil {
		charge.ChargePerUnitScaling.CommodityScale, err = reader.ReadElementContentAsInt8("Scale", 0)
		if err != nil {
			return err
		}
		charge.ChargePerUnitScaling.PriceScale, err = reader.ReadElementContentAsInt8("PriceScale", 0)
		if err != nil {
			return err
		}
		ret, err := reader.ReadElementContentAsInt("Type", 0)
		if err != nil {
			return err
		}
		ot := enums.ObjectType(ret)
		ln, err := reader.ReadElementContentAsString("Ln", "")
		if err != nil {
			return err
		}
		charge.Commodity.Target = nil
		if ot != enums.ObjectTypeNone {
			if reader.Objects != nil {
				charge.Commodity.Target = reader.Objects.FindByLN(ot, ln)
			}
			if charge.Commodity.Target == nil {
				charge.Commodity.Target, err = cosemResolveObject(nil, ot, ln)
				if err != nil {
					return err
				}
			}
		}
		charge.Commodity.Index, err = reader.ReadElementContentAsInt8("Index", 0)
		if err != nil {
			return err
		}
		charge.ChargeTables = charge.ChargeTables[:0]
		if ret, err := reader.IsStartElementNamed("ChargeTables", true); ret && err == nil {
			for {
				ret, err = reader.IsStartElementNamed("Item", true)
				if err != nil {
					return err
				}
				if !ret {
					break
				}
				it := GXChargeTable{}
				it.Index, err = reader.ReadElementContentAsString("Index", "")
				if err != nil {
					return err
				}
				it.ChargePerUnit, err = reader.ReadElementContentAsInt16("ChargePerUnit", 0)
				if err != nil {
					return err
				}
				charge.ChargeTables = append(charge.ChargeTables, it)
			}
			if err := reader.ReadEndElement("ChargeTables"); err != nil {
				return err
			}
		}
		if err := reader.ReadEndElement(name); err != nil {
			return err
		}
	}
	return err
}

// Load returns the load object content from XML.
//
// Parameters:
//
//	reader: XML reader.
func (g *GXDLMSCharge) Load(reader *GXXmlReader) error {
	var err error
	g.TotalAmountPaid, err = reader.ReadElementContentAsInt32("TotalAmountPaid", 0)
	if err != nil {
		return err
	}
	ret, err := reader.ReadElementContentAsInt("ChargeType", 0)
	if err != nil {
		return err
	}
	g.ChargeType = enums.ChargeType(ret)
	g.Priority, err = reader.ReadElementContentAsUInt8("Priority", 0)
	if err != nil {
		return err
	}
	err = g.LoadUnitChargeActive(reader, "UnitChargeActive", &g.UnitChargeActive)
	if err != nil {
		return err
	}
	err = g.LoadUnitChargeActive(reader, "UnitChargePassive", &g.UnitChargePassive)
	if err != nil {
		return err
	}
	g.UnitChargeActivationTime, err = reader.ReadElementContentAsGXDateTime("UnitChargeActivationTime")
	if err != nil {
		return err
	}
	g.Period, err = reader.ReadElementContentAsUInt32("Period", 0)
	if err != nil {
		return err
	}
	ret, err = reader.ReadElementContentAsInt("ChargeConfiguration", 0)
	if err != nil {
		return err
	}
	g.ChargeConfiguration = enums.ChargeConfiguration(ret)
	g.LastCollectionTime, err = reader.ReadElementContentAsGXDateTime("LastCollectionTime")
	if err != nil {
		return err
	}
	g.LastCollectionAmount, err = reader.ReadElementContentAsInt32("LastCollectionAmount", 0)
	if err != nil {
		return err
	}
	g.TotalAmountRemaining, err = reader.ReadElementContentAsInt32("TotalAmountRemaining", 0)
	if err != nil {
		return err
	}
	g.Proportion, err = reader.ReadElementContentAsUInt16("Proportion", 0)
	return err
}

// SaveUnitCharge writes one named active or passive unit charge using reference XML field names.
func (g *GXDLMSCharge) SaveUnitCharge(writer *GXXmlWriter, name string, charge *GXUnitCharge) error {
	if err := writer.WriteStartElement(name); err != nil {
		return err
	}
	err := writer.WriteElementString("Scale", charge.ChargePerUnitScaling.CommodityScale)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("PriceScale", charge.ChargePerUnitScaling.PriceScale)
	if err != nil {
		return err
	}
	if charge.Commodity.Target != nil {
		if err := writer.WriteElementString("Type", int(charge.Commodity.Target.Base().ObjectType())); err != nil {
			return err
		}
		if err := writer.WriteElementString("Ln", charge.Commodity.Target.Base().LogicalName()); err != nil {
			return err
		}
	} else {
		err = writer.WriteElementString("Type", 0)
		if err != nil {
			return err
		}
		err = writer.WriteElementString("Ln", "0.0.0.0.0.0")
		if err != nil {
			return err
		}
	}
	err = writer.WriteElementString("Index", charge.Commodity.Index)
	if err != nil {
		return err
	}
	if err := writer.WriteStartElement("ChargeTables"); err != nil {
		return err
	}
	if charge.ChargeTables != nil {
		for _, it := range charge.ChargeTables {
			if err := writer.WriteStartElement("Item"); err != nil {
				return err
			}
			err = writer.WriteElementString("Index", it.Index)
			if err != nil {
				return err
			}
			err = writer.WriteElementString("ChargePerUnit", it.ChargePerUnit)
			if err != nil {
				return err
			}
			if err := writer.WriteEndElement(); err != nil {
				return err
			}
		}
	}
	if err := writer.WriteEndElement(); err != nil {
		return err
	}
	if err := writer.WriteEndElement(); err != nil {
		return err
	}
	return err
}

// Save returns the save object content to XML.
//
// Parameters:
//
//	writer: XML writer.
func (g *GXDLMSCharge) Save(writer *GXXmlWriter) error {
	err := writer.WriteElementString("TotalAmountPaid", g.TotalAmountPaid)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("ChargeType", int(g.ChargeType))
	if err != nil {
		return err
	}
	err = writer.WriteElementString("Priority", g.Priority)
	if err != nil {
		return err
	}
	if err = g.SaveUnitCharge(writer, "UnitChargeActive", &g.UnitChargeActive); err != nil {
		return err
	}
	if err = g.SaveUnitCharge(writer, "UnitChargePassive", &g.UnitChargePassive); err != nil {
		return err
	}
	err = writer.WriteElementString("UnitChargeActivationTime", g.UnitChargeActivationTime)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("Period", g.Period)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("ChargeConfiguration", int(g.ChargeConfiguration))
	if err != nil {
		return err
	}
	err = writer.WriteElementString("LastCollectionTime", g.LastCollectionTime)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("LastCollectionAmount", g.LastCollectionAmount)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("TotalAmountRemaining", g.TotalAmountRemaining)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("Proportion", g.Proportion)
	if err != nil {
		return err
	}
	return err
}

// PostLoad returns the handle actions after Load.
//
// Parameters:
//
//	reader: XML reader.
func (g *GXDLMSCharge) PostLoad(reader *GXXmlReader) error {
	if reader.Objects != nil {
		for _, charge := range []*GXUnitCharge{&g.UnitChargeActive, &g.UnitChargePassive} {
			if target := charge.Commodity.Target; target != nil {
				if loaded := reader.Objects.FindByLN(target.Base().ObjectType(), target.Base().LogicalName()); loaded != nil {
					charge.Commodity.Target = loaded
				}
			}
		}
	}
	return nil
}

// GetValues returns an array containing the object's current attribute values.
func (g *GXDLMSCharge) GetValues() []any {
	return []any{g.LogicalName(), g.TotalAmountPaid, g.ChargeType, g.Priority,
		g.UnitChargeActive, g.UnitChargePassive, g.UnitChargeActivationTime, g.Period,
		g.ChargeConfiguration, g.LastCollectionTime, g.LastCollectionAmount, g.TotalAmountRemaining, g.Proportion}
}

// GetDataType returns the device data type of selected attribute index.
//
// Parameters:
//
//	index: Attribute index of the object.
//
// Returns:
//
//	Device data type of the object.
func (g *GXDLMSCharge) GetDataType(index int) (enums.DataType, error) {
	var ret enums.DataType
	var err error
	switch index {
	case 1:
		ret = enums.DataTypeOctetString
	case 2:
		ret = enums.DataTypeInt32
	case 3:
		ret = enums.DataTypeEnum
	case 4:
		ret = enums.DataTypeUint8
	case 5:
		ret = enums.DataTypeStructure
	case 6:
		ret = enums.DataTypeStructure
	case 7:
		ret = enums.DataTypeOctetString
	case 8:
		ret = enums.DataTypeUint32
	case 9:
		ret = enums.DataTypeBitString
	case 10:
		ret = enums.DataTypeDateTime
	case 11:
		ret = enums.DataTypeInt32
	case 12:
		ret = enums.DataTypeInt32
	case 13:
		ret = enums.DataTypeUint16
	default:
		err = errors.New("getDataType failed. Invalid attribute index")
	}
	return ret, err
}

// GetUIDataType returns the UI data type of selected index.
//
// Parameters:
//
//	index: Attribute index of the object.
//
// Returns:
//
//	UI data type of the object.
func (g *GXDLMSCharge) GetUIDataType(index int) enums.DataType {
	if index == 7 || index == 10 {
		return enums.DataTypeDateTime
	}
	return g.Base().GetUIDataType(index)
}

// NewGXDLMSCharge creates a new Charge object instance.
//
// The function validates `ln` before creating the object.
// `ln` is the Logical Name and `sn` is the Short Name of the object.
func NewGXDLMSCharge(ln string, sn int16) (*GXDLMSCharge, error) {
	err := ValidateLogicalName(ln)
	if err != nil {
		return nil, err
	}
	return &GXDLMSCharge{
		GXDLMSObject: GXDLMSObject{
			objectType:  enums.ObjectTypeCharge,
			logicalName: ln,
			ShortName:   sn,
		},
	}, nil
}

// GetMaxSupportedVersion returns the supported COSEM class version.
func (g *GXDLMSCharge) GetMaxSupportedVersion() int { return 0 }
