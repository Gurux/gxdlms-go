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

// GXDLMSSpecialDaysTable models the COSEM scheduling or network interface.
type GXDLMSSpecialDaysTable struct {
	GXDLMSObject
	// Entries value of COSEM Data object.
	Entries []GXDLMSSpecialDay
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSSpecialDaysTable) Base() *GXDLMSObject {
	return &g.GXDLMSObject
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
func (g *GXDLMSSpecialDaysTable) GetAttributeIndexToRead(all bool) []int {
	var attributes []int
	// LN is static and read only once.
	if all || g.LogicalName() == "" {
		attributes = append(attributes, 1)
	}
	// Entries
	if all || !g.IsRead(2) {
		attributes = append(attributes, 2)
	}
	return attributes
}

// GetNames returns the names of attribute indexes.
func (g *GXDLMSSpecialDaysTable) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "AuditSpecialDaysTableAttributeLogicalName", "AuditSpecialDaysTableAttributeEntries")
}

// GetMethodNames returns the names of method indexes.
func (g *GXDLMSSpecialDaysTable) GetMethodNames() []string {
	return cosemNames(&g.GXDLMSObject, "AuditSpecialDaysTableMethodInsert", "AuditSpecialDaysTableMethodDelete")
}

// GetAttributeCount returns the amount of attributes.
//
// Returns:
//
//	Count of attributes.
func (g *GXDLMSSpecialDaysTable) GetAttributeCount() int {
	return 2
}

// GetMethodCount returns the amount of methods.
func (g *GXDLMSSpecialDaysTable) GetMethodCount() int {
	return 2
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
func (g *GXDLMSSpecialDaysTable) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	if e.Index == 1 {
		return helpers.LogicalNameToBytes(g.LogicalName())
	}
	if e.Index == 2 {
		data := types.NewGXByteBuffer()
		err := data.SetUint8(uint8(enums.DataTypeArray))
		if err != nil {
			return nil, err
		}
		if g.Entries == nil {
			err = data.SetUint8(0)
			if err != nil {
				return nil, err
			}
		} else {
			cnt := len(g.Entries)
			if err := types.SetObjectCount(cnt, data); err != nil {
				return nil, err
			}
			if cnt != 0 {
				for _, it := range g.Entries {
					err = data.SetUint8(uint8(enums.DataTypeStructure))
					if err != nil {
						return nil, err
					}
					err = data.SetUint8(uint8(3))
					if err != nil {
						return nil, err
					}
					err = internal.SetData(settings, data, enums.DataTypeUint16, it.Index)
					if err != nil {
						return nil, err
					}
					if settings != nil && settings.Standard == enums.StandardSaudiArabia {
						err = internal.SetData(settings, data, enums.DataTypeDate, it.Date)
					} else {
						err = internal.SetData(settings, data, enums.DataTypeOctetString, it.Date)
					}
					if err != nil {
						return nil, err
					}
					err = internal.SetData(settings, data, enums.DataTypeUint8, it.DayId)
					if err != nil {
						return nil, err
					}
				}
			}
		}
		e.ByteArray = true
		return data.Array(), nil
	}
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// SetValue returns the set value of given attribute.
// When raw parameter us not used example register multiplies value by scalar.
//
// Parameters:
//
//	settings: DLMS settings.
//	e: Set parameters.
func (g *GXDLMSSpecialDaysTable) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (retErr error) {
	defer func() {
		if retErr != nil && e.Error == 0 {
			e.Error = enums.ErrorCodeUnmatchedType
		}
	}()
	if e.Index == 1 {
		return cosemSetLogicalName(&g.GXDLMSObject, e)
	}
	if e.Index != 2 {
		e.Error = enums.ErrorCodeReadWriteDenied
		return dlmserrors.ErrInvalidAttributeIndex
	}
	rows, err := cosemArray(e.Value)
	if err != nil {
		return err
	}
	items := make([]GXDLMSSpecialDay, 0, len(rows))
	for _, row := range rows {
		it, err := specialDayDecode(settings, row)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		items = append(items, it)
	}
	g.Entries = items
	return nil
}

// Invoke returns the invokes method.
//
// Parameters:
//
//	settings: DLMS settings.
//	e: Invoke parameters.
func (g *GXDLMSSpecialDaysTable) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	if e.Index != 1 && e.Index != 2 {
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, nil
	}
	var index uint16
	var entry GXDLMSSpecialDay
	if e.Index == 1 {
		it, err := specialDayDecode(settings, e.Parameters)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return nil, err
		}
		entry = it
		index = it.Index
	} else {
		n, err := cosemUint(e.Parameters, 16)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return nil, err
		}
		index = uint16(n)
	}
	items := make([]GXDLMSSpecialDay, 0, len(g.Entries)+1)
	for _, it := range g.Entries {
		if it.Index != index {
			items = append(items, it)
		}
	}
	if e.Index == 1 {
		items = append(items, entry)
	}
	g.Entries = items
	return nil, nil
}

// Load returns the load object content from XML.
//
// Parameters:
//
//	reader: XML reader.
func (g *GXDLMSSpecialDaysTable) Load(reader *GXXmlReader) error {
	var err error
	list := []GXDLMSSpecialDay{}
	if ret, err := reader.IsStartElementNamed("Entries", true); ret && err == nil {
		for {
			ret, err = reader.IsStartElementNamed("Entry", true)
			if err != nil {
				return err
			}
			if !ret {
				break
			}
			it := GXDLMSSpecialDay{}
			ret, err := reader.ReadElementContentAsInt("Index", 0)
			if err != nil {
				return err
			}
			it.Index = uint16(ret)
			it.Date, err = reader.ReadElementContentAsGXDate("Date")
			if err != nil {
				return err
			}
			ret, err = reader.ReadElementContentAsInt("DayId", 0)
			it.DayId = uint8(ret)
			if err != nil {
				return err
			}
			list = append(list, it)
		}
		if err := reader.ReadEndElement("Entries"); err != nil {
			return err
		}
	}
	g.Entries = list
	return err
}

// Save returns the save object content to XML.
//
// Parameters:
//
//	writer: XML writer.
func (g *GXDLMSSpecialDaysTable) Save(writer *GXXmlWriter) error {
	var err error
	if g.Entries != nil {
		if err := writer.WriteStartElement("Entries"); err != nil {
			return err
		}
		for _, it := range g.Entries {
			if err := writer.WriteStartElement("Entry"); err != nil {
				return err
			}
			err = writer.WriteElementString("Index", it.Index)
			if err != nil {
				return err
			}
			err = writer.WriteElementString("Date", it.Date)
			if err != nil {
				return err
			}
			err = writer.WriteElementString("DayId", it.DayId)
			if err != nil {
				return err
			}
			if err := writer.WriteEndElement(); err != nil {
				return err
			}
		}
		if err := writer.WriteEndElement(); err != nil {
			return err
		}
	}
	return err
}

// PostLoad returns the handle actions after Load.
//
// Parameters:
//
//	reader: XML reader.
func (g *GXDLMSSpecialDaysTable) PostLoad(reader *GXXmlReader) error {
	return nil
}

// Insert returns the inserts a new entry in the table.
//
// Returns:
//
//	If a special day with the same index or with the same date as an already defined day is inserted,
//	the old entry will be overwritten.
func (g *GXDLMSSpecialDaysTable) Insert(client IGXDLMSClient, entry *GXDLMSSpecialDay) ([][]uint8, error) {
	bb := types.NewGXByteBuffer()
	err := bb.SetUint8(enums.DataTypeStructure)
	if err != nil {
		return nil, err
	}
	err = bb.SetUint8(3)
	if err != nil {
		return nil, err
	}
	err = internal.SetData(nil, bb, enums.DataTypeUint16, entry.Index)
	if err != nil {
		return nil, err
	}
	err = internal.SetData(nil, bb, enums.DataTypeOctetString, entry.Date)
	if err != nil {
		return nil, err
	}
	err = internal.SetData(nil, bb, enums.DataTypeUint8, entry.DayId)
	if err != nil {
		return nil, err
	}
	return client.Method(g, 1, bb.Array(), enums.DataTypeArray)
}

// Delete returns the deletes an entry from the table.
func (g *GXDLMSSpecialDaysTable) Delete(client IGXDLMSClient, entry *GXDLMSSpecialDay) ([][]uint8, error) {
	return client.Method(g, 2, uint16(entry.Index), enums.DataTypeUint16)
}

// GetValues returns an array containing the object's current attribute values.
func (g *GXDLMSSpecialDaysTable) GetValues() []any {
	return []any{g.LogicalName(), g.Entries}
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
func (g *GXDLMSSpecialDaysTable) GetDataType(index int) (enums.DataType, error) {
	if index == 1 {
		return enums.DataTypeOctetString, nil
	}
	if index == 2 {
		return enums.DataTypeArray, nil
	}
	return 0, dlmserrors.ErrInvalidAttributeIndex
}

// NewGXDLMSSpecialDaysTable creates a new special days table object instance.
//
// The function validates `ln` before creating the object.
// `ln` is the Logical Name and `sn` is the Short Name of the object.
func NewGXDLMSSpecialDaysTable(ln string, sn int16) (*GXDLMSSpecialDaysTable, error) {
	err := ValidateLogicalName(ln)
	if err != nil {
		return nil, err
	}
	return &GXDLMSSpecialDaysTable{
		GXDLMSObject: GXDLMSObject{
			objectType:  enums.ObjectTypeSpecialDaysTable,
			logicalName: ln,
			ShortName:   sn,
		},
	}, nil
}

// specialDayDecode validates a complete indexed date and profile identifier.
func specialDayDecode(s *settings.GXDLMSSettings, value any) (GXDLMSSpecialDay, error) {
	var result GXDLMSSpecialDay
	a, err := cosemStructure(value, 3)
	if err != nil {
		return result, err
	}
	index, err := cosemUint(a[0], 16)
	if err != nil {
		return result, err
	}
	v, err := internal.Convert(a[1], enums.DataTypeDate)
	if err != nil {
		return result, err
	}
	date, ok := v.(types.GXDate)
	if !ok {
		if p, yes := v.(*types.GXDate); yes && p != nil {
			date = *p
		} else {
			return result, errLPWANInvalidValue
		}
	}
	id, err := cosemUint(a[2], 8)
	if err != nil {
		return result, err
	}
	return GXDLMSSpecialDay{Index: uint16(index), Date: date, DayId: uint8(id)}, nil
}

// GetMaxSupportedVersion returns the highest implemented interface version.
func (g *GXDLMSSpecialDaysTable) GetMaxSupportedVersion() int { return 0 }
