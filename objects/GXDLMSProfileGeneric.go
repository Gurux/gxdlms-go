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
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/Gurux/gxdlms-go/dlmserrors"
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
)

// GXDLMSProfileGeneric stores captured rows and their capture, sorting, and selection metadata.
//
// Online help:
// https://www.gurux.fi/Gurux.DLMS.Objects.GXDLMSProfileGeneric
type GXDLMSProfileGeneric struct {
	GXDLMSObject
	// Client uses this to save how values are access.
	AccessSelector enums.AccessRange

	// Client uses this to save from which date values are retrieved.
	From any

	// Client uses this to save to which date values are retrieved.
	To any

	// Data of profile generic.
	Buffer [][]any

	CaptureObjects []types.GXKeyValuePair[IGXDLMSBase, *GXDLMSCaptureObject]

	// How often values are captured.
	CapturePeriod uint32

	// How columns are sorted.
	SortMethod enums.SortMethod

	// Column that is used for sorting.
	SortObject IGXDLMSBase

	// Sort object's attribute index.
	SortAttributeIndex int

	// Sort object's data index.
	SortDataIndex int

	// Entries (rows) in Use.
	EntriesInUse uint32

	// Maximum Entries (rows) count.
	ProfileEntries uint32
}

func getObjects(settings *settings.GXDLMSSettings) *GXDLMSObjectCollection {
	return getObjectCollection(settings.Objects)
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSProfileGeneric) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// Invoke returns the invokes method.
//
// Parameters:
//
//	settings: DLMS settings.
//	e: Invoke parameters.
func (g *GXDLMSProfileGeneric) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	switch e.Index {
	case 1:
		g.Buffer = nil
		g.EntriesInUse = 0
	case 2:
		if err := g.captureValues(settings, e.Server); err != nil {
			e.Error = enums.ErrorCodeReadWriteDenied
			return nil, err
		}
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
	}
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
func (g *GXDLMSProfileGeneric) GetAttributeIndexToRead(all bool) []int {
	var attributes []int
	// LN is static and read only once.
	if all || g.LogicalName() == "" {
		attributes = append(attributes, 1)
	}
	// CaptureObjects
	if all || (len(g.CaptureObjects) == 0 && !g.CanRead(3)) {
		attributes = append(attributes, 3)
	}
	// CapturePeriod
	if all || !g.CanRead(4) {
		attributes = append(attributes, 4)
	}
	// SortMethod
	if all || !g.CanRead(5) {
		attributes = append(attributes, 5)
	}
	// SortObject
	if all || !g.CanRead(6) {
		attributes = append(attributes, 6)
	}
	attributes = append(attributes, 2)
	attributes = append(attributes, 7)
	// ProfileEntries
	if all || !g.CanRead(8) {
		attributes = append(attributes, 8)
	}
	return attributes
}

// GetNames returns the names of attribute indexes.
func (g *GXDLMSProfileGeneric) GetNames() []string {
	return []string{"Logical Name", "Buffer", "CaptureObjects", "Capture Period", "Sort Method", "Sort Object", "Entries In Use", "Profile Entries"}
}

// GetMethodNames returns the names of method indexes.
func (g *GXDLMSProfileGeneric) GetMethodNames() []string {
	return []string{"Reset", "Capture"}
}

// GetAttributeCount returns the amount of attributes.
//
// Returns:
//
//	Count of attributes.
func (g *GXDLMSProfileGeneric) GetAttributeCount() int {
	return 8
}

// GetMethodCount returns the amount of methods.
func (g *GXDLMSProfileGeneric) GetMethodCount() int {
	return 2
}

// GetData returns the buffer data.
//
// Parameters:
//
//	settings: DLMS settings.
//	columns: Columns to get. nil if not used.
func (g *GXDLMSProfileGeneric) GetData(settings *settings.GXDLMSSettings,
	e *internal.ValueEventArgs,
	table [][]any,
	columns []types.GXKeyValuePair[IGXDLMSBase, *GXDLMSCaptureObject]) ([]byte, error) {
	var err error
	var start, end uint16
	if e.Selector == 2 {
		params, ok := e.Parameters.([]any)
		if !ok || len(params) < 4 {
			return nil, fmt.Errorf("missing column range")
		}
		var startOK, endOK bool
		start, startOK = params[2].(uint16)
		end, endOK = params[3].(uint16)
		if !startOK || !endOK {
			return nil, fmt.Errorf("invalid column range")
		}
	}
	// Keep the source index and type together when only some columns are requested.
	type column struct {
		index    int
		dataType enums.DataType
	}
	selected := make([]column, 0, len(g.CaptureObjects))
	for i, it := range g.CaptureObjects {
		if i+1 < int(start) || (end != 0 && i+1 > int(end)) || (columns != nil && !internal.Contains(columns, it)) {
			continue
		}
		dt := enums.DataType(enums.DataTypeStructure)
		if it.Value.AttributeIndex != 0 {
			dt, err = it.Key.GetDataType(it.Value.AttributeIndex)
			if err != nil {
				return nil, err
			}
		}
		selected = append(selected, column{i, dt})
	}
	data := types.GXByteBuffer{}
	if settings.Index == 0 {
		err = data.SetUint8(uint8(enums.DataTypeArray))
		if err != nil {
			return nil, err
		}
		if e.RowEndIndex != 0 {
			err = types.SetObjectCount(int((e.RowEndIndex - e.RowBeginIndex)), &data)
		} else {
			err = types.SetObjectCount(len(table), &data)
		}
		if err != nil {
			return nil, err
		}
	}
	for _, items := range table {
		err = data.SetUint8(uint8(enums.DataTypeStructure))
		if err != nil {
			return nil, err
		}
		err = types.SetObjectCount(len(selected), &data)
		if err != nil {
			return nil, err
		}
		for i, col := range selected {
			if col.index >= len(items) {
				return nil, fmt.Errorf("missing profile column %d", col.index+1)
			}
			value := items[col.index]
			tp := col.dataType
			if value == nil {
				tp = enums.DataTypeNone
			} else if tp == enums.DataTypeNone {
				tp, err = internal.GetDLMSDataType(reflect.TypeOf(value))
				if err != nil {
					return nil, err
				}
				selected[i].dataType = tp
			}
			if obj, ok := value.(IGXDLMSBase); ok {
				value = obj.GetValues()
			}
			if err := internal.SetData(settings, &data, tp, value); err != nil {
				return nil, err
			}
		}
		settings.Index++
	}
	if e.RowEndIndex != 0 {
		e.RowBeginIndex = uint32(len(table))
	} else {
		settings.Index = 0
	}
	return data.Array(), nil
}

// GetColumns returns the get selected (filtered) columns.
//
// Parameters:
//
//	cols: Selected columns.
//
// Returns:
//
//	Selected columns.
func (g *GXDLMSProfileGeneric) GetColumns(cols []any) ([]types.GXKeyValuePair[IGXDLMSBase, *GXDLMSCaptureObject], error) {
	var columns []types.GXKeyValuePair[IGXDLMSBase, *GXDLMSCaptureObject]
	if len(cols) != 0 {
		for _, tmp := range cols {
			it := tmp.([]any)
			ot := enums.ObjectType(it[0].(int16))
			ln, err := helpers.ToLogicalName(it[1].([]byte))
			if err != nil {
				return nil, err
			}
			attributeIndex := it[2].(int)
			dataIndex := it[3].(uint16)
			for _, c := range g.CaptureObjects {
				if c.Key.Base().ObjectType() == ot && c.Value.AttributeIndex == attributeIndex && c.Value.DataIndex == dataIndex && strings.Compare(c.Key.Base().LogicalName(), ln) == 0 {
					columns = append(columns, c)
					break
				}

			}
		}
	}
	return columns, nil
}

func (g *GXDLMSProfileGeneric) getProfileGenericData(settings *settings.GXDLMSSettings,
	e *internal.ValueEventArgs) ([]byte, error) {
	table := g.Buffer
	indices := make([]int, len(g.CaptureObjects))
	for i := range indices {
		indices[i] = i
	}
	match := func(value any) (int, error) {
		descriptor, err := cosemStructure(value, 4)
		if err != nil {
			return -1, err
		}
		class, err := cosemUint(descriptor[0], 16)
		if err != nil {
			return -1, err
		}
		ln, err := helpers.ToLogicalName(descriptor[1])
		if err != nil {
			return -1, err
		}
		attribute, err := cosemInt(descriptor[2], 8)
		if err != nil {
			return -1, err
		}
		index, err := cosemUint(descriptor[3], 16)
		if err != nil {
			return -1, err
		}
		for i, capture := range g.CaptureObjects {
			if uint64(capture.Key.Base().ObjectType()) == class && capture.Key.Base().LogicalName() == ln && int64(capture.Value.AttributeIndex) == attribute && uint64(capture.Value.DataIndex) == index {
				return i, nil
			}
		}
		return -1, fmt.Errorf("unknown selected capture object")
	}
	if e.Selector != 0 {
		parameters, err := cosemStructure(e.Parameters, 4)
		if err != nil {
			return nil, err
		}
		switch e.Selector {
		case 2:
			start, err := cosemUint(parameters[0], 32)
			if err != nil {
				return nil, err
			}
			last, err := cosemUint(parameters[1], 32)
			if err != nil {
				return nil, err
			}
			if start == 0 {
				start = 1
			}
			if last == 0 {
				last = uint64(len(table))
			}
			if start > uint64(len(table)) || last < start {
				table = nil
			} else {
				table = table[start-1 : min(last, uint64(len(table)))]
			}
			firstColumn, err := cosemUint(parameters[2], 16)
			if err != nil {
				return nil, err
			}
			lastColumn, err := cosemUint(parameters[3], 16)
			if err != nil {
				return nil, err
			}
			if firstColumn == 0 {
				firstColumn = 1
			}
			if lastColumn == 0 {
				lastColumn = uint64(len(indices))
			}
			if firstColumn > uint64(len(indices)) || lastColumn < firstColumn || lastColumn > uint64(len(indices)) {
				return nil, fmt.Errorf("invalid selected columns")
			}
			indices = indices[firstColumn-1 : lastColumn]
		case 1:
			column, err := match(parameters[0])
			if err != nil {
				return nil, err
			}
			from, err := calendarDateTime(settings, parameters[1])
			if err != nil {
				return nil, err
			}
			to, err := calendarDateTime(settings, parameters[2])
			if err != nil {
				return nil, err
			}
			filtered := make([][]any, 0, len(table))
			for _, row := range table {
				if column >= len(row) {
					return nil, fmt.Errorf("invalid stored row")
				}
				value, err := calendarDateTime(settings, row[column])
				if err != nil {
					return nil, err
				}
				if !value.Value.Before(from.Value) && !value.Value.After(to.Value) {
					filtered = append(filtered, row)
				}
			}
			table = filtered
			selected, err := cosemArray(parameters[3])
			if err != nil {
				return nil, err
			}
			if len(selected) > 0 {
				indices = nil
				for _, descriptor := range selected {
					column, err := match(descriptor)
					if err != nil {
						return nil, err
					}
					indices = append(indices, column)
				}
			}
		default:
			return nil, fmt.Errorf("unsupported selector")
		}
	}
	data := types.NewGXByteBuffer()
	if err := data.SetUint8(byte(enums.DataTypeArray)); err != nil {
		return nil, err
	}
	if err := types.SetObjectCount(len(table), data); err != nil {
		return nil, err
	}
	for _, row := range table {
		if err := data.SetUint8(byte(enums.DataTypeStructure)); err != nil {
			return nil, err
		}
		if err := types.SetObjectCount(len(indices), data); err != nil {
			return nil, err
		}
		for _, index := range indices {
			if index >= len(row) {
				return nil, fmt.Errorf("invalid stored columns")
			}
			capture := g.CaptureObjects[index]
			dt, err := capture.Key.GetDataType(capture.Value.AttributeIndex)
			if err != nil {
				return nil, err
			}
			if dt == enums.DataTypeNone {
				dt, err = internal.GetDLMSDataType(reflect.TypeOf(row[index]))
				if err != nil {
					return nil, err
				}
			}
			if err = internal.SetData(settings, data, dt, row[index]); err != nil {
				return nil, err
			}
		}
	}
	settings.Index = 0
	settings.Count = 0
	return data.Array(), nil
}

// GetColumns returns the captured objects.
//
// Parameters:
//
//	settings: DLMS settings.
func (g *GXDLMSProfileGeneric) getColumns(settings *settings.GXDLMSSettings) ([]byte, error) {
	data := types.NewGXByteBuffer()
	err := data.SetUint8(uint8(enums.DataTypeArray))
	if err != nil {
		return nil, err
	}
	err = types.SetObjectCount(len(g.CaptureObjects), data)
	if err != nil {
		return nil, err
	}
	for _, it := range g.CaptureObjects {
		err = data.SetUint8(uint8(enums.DataTypeStructure))
		if err != nil {
			return nil, err
		}
		err = data.SetUint8(4)
		if err != nil {
			return nil, err
		}
		ln, err := helpers.LogicalNameToBytes(it.Key.Base().LogicalName())
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, data, enums.DataTypeUint16, it.Key.Base().ObjectType())
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, data, enums.DataTypeOctetString, ln)
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, data, enums.DataTypeInt8, it.Value.AttributeIndex)
		if err != nil {
			return nil, err
		}
		err = internal.SetData(settings, data, enums.DataTypeUint16, it.Value.DataIndex)
		if err != nil {
			return nil, err
		}
	}
	return data.Array(), nil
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
func (g *GXDLMSProfileGeneric) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	var err error
	if e.Index == 1 {
		return helpers.LogicalNameToBytes(g.LogicalName())
	}
	if e.Index == 2 {
		return g.getProfileGenericData(settings, e)
	}
	if e.Index == 3 {
		return g.getColumns(settings)
	}
	if e.Index == 4 {
		return g.CapturePeriod, nil
	}
	if e.Index == 5 {
		return g.SortMethod, nil
	}
	if e.Index == 6 {
		data := types.NewGXByteBuffer()
		err = data.SetUint8(uint8(enums.DataTypeStructure))
		if err != nil {
			return nil, err
		}
		err = data.SetUint8(uint8(4))
		if err != nil {
			return nil, err
		}
		if g.SortObject == nil {
			err = internal.SetData(settings, data, enums.DataTypeUint16, 0)
			if err != nil {
				return nil, err
			}
			err = internal.SetData(settings, data, enums.DataTypeOctetString, make([]byte, 6))
			if err != nil {
				return nil, err
			}
			err = internal.SetData(settings, data, enums.DataTypeInt8, 0)
			if err != nil {
				return nil, err
			}
			err = internal.SetData(settings, data, enums.DataTypeUint16, 0)
			if err != nil {
				return nil, err
			}
		} else {
			err = internal.SetData(settings, data, enums.DataTypeUint16, g.SortObject.Base().ObjectType())
			if err != nil {
				return nil, err
			}
			ln, err := helpers.LogicalNameToBytes(g.SortObject.Base().LogicalName())
			if err != nil {
				return nil, err
			}
			err = internal.SetData(settings, data, enums.DataTypeOctetString, ln)
			if err != nil {
				return nil, err
			}
			err = internal.SetData(settings, data, enums.DataTypeInt8, g.SortAttributeIndex)
			if err != nil {
				return nil, err
			}
			err = internal.SetData(settings, data, enums.DataTypeUint16, g.SortDataIndex)
			if err != nil {
				return nil, err
			}
		}
		return data.Array(), nil
	}
	if e.Index == 7 {
		return g.EntriesInUse, nil
	}
	if e.Index == 8 {
		return g.ProfileEntries, nil
	}
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

func (g *GXDLMSProfileGeneric) setBuffer(settings *settings.GXDLMSSettings,
	e *internal.ValueEventArgs) error {
	var err error
	var cols []types.GXKeyValuePair[IGXDLMSBase, *GXDLMSCaptureObject]
	if v, ok := e.Parameters.([]types.GXKeyValuePair[IGXDLMSBase, *GXDLMSCaptureObject]); ok {
		cols = v
	}
	if cols == nil {
		cols = g.CaptureObjects
	}
	if e.Value != nil {
		var index2 int
		var lastDate time.Time
		for _, tmp := range e.Value.(types.GXArray) {
			row := tmp.(types.GXStructure)
			if len(cols) != 0 {
				if len(row) != len(cols) {
					return errors.New("the number of columns does not match")
				}
				for pos := 0; pos != len(row); pos++ {
					if cols == nil {
						index2 = 0
					} else {
						index2 = cols[pos].Value.AttributeIndex
					}
					var type_ enums.DataType
					// Actaris SL 7000 and ACE 6000 returns 0.
					if index2 > 0 {
						type_ = cols[pos].Key.GetUIDataType(index2)
					} else {
						type_ = enums.DataTypeNone
					}
					if v, ok := row[pos].([]byte); ok {
						if type_ != enums.DataTypeNone {
							row[pos], err = internal.ChangeTypeFromByteArray(settings, v, type_)
							if err != nil {
								return err
							}
							if dt, ok := row[pos].(types.GXDateTime); ok {
								lastDate = dt.Value
							}
						}
					} else if type_ == enums.DataTypeDateTime && row[pos] == nil && g.CapturePeriod != 0 {
						if !lastDate.IsZero() && len(g.Buffer) != 0 {
							lastDate = g.Buffer[len(g.Buffer)-1][pos].(types.GXDateTime).Value
						}
						if !lastDate.IsZero() {
							if g.SortMethod == enums.SortMethodFiFo || g.SortMethod == enums.SortMethodSmallest {
								lastDate = lastDate.Add(time.Duration(g.CapturePeriod) * time.Second)
							} else {
								lastDate = lastDate.Add(-time.Duration(g.CapturePeriod) * time.Second)
							}
							row[pos] = types.GXDateTime{Value: lastDate}
						}
					} else if type_ == enums.DataTypeDateTime {
						if _, ok := row[pos].(uint32); ok {
							row[pos] = types.GXDateTimeFromUnixTime(row[pos].(int64))
						} else if _, ok := row[pos].(uint64); ok {
							row[pos] = types.GXDateTimeFromHighResolutionTime(row[pos].(int64))
						}
					}
					if r, ok := cols[pos].Key.(*GXDLMSRegister); ok && index2 == 2 {
						scaler := r.Scaler()
						if scaler != 1 {
							row[pos] = internal.AnyToDouble(row[pos]) * scaler
						}
					} else if dr, ok := cols[pos].Key.(*GXDLMSDemandRegister); ok && (index2 == 2 || index2 == 3) {
						scaler := dr.Scaler()
						if scaler != 1 {
							row[pos] = internal.AnyToDouble(row[pos]) * scaler
						}
					} else if r, ok := cols[pos].Key.(*GXDLMSRegister); ok && index2 == 3 {
						v := internal.NewValueEventArgs3(r, 3, 0, nil)
						v.Value = row[pos]
						if err := r.SetValue(nil, v); err != nil {
							return err
						}
						row[pos] = []any{r.Scaler, r.Unit}
					}
				}
				g.Buffer = append(g.Buffer, row)
			}
			if settings.IsServer() {
				g.EntriesInUse = uint32(len(g.Buffer))
			}
		}
	}
	return nil
}

func (g *GXDLMSProfileGeneric) setCaptureObjects(parent any,
	settings *settings.GXDLMSSettings,
	list *[]types.GXKeyValuePair[IGXDLMSBase, *GXDLMSCaptureObject],
	array types.GXArray) error {
	for _, it := range array {
		tmp := it.(types.GXStructure)
		if len(tmp) != 4 {
			return errors.New("invalid structure format")
		}
		v := tmp[0].(uint16)
		if !internal.Contains(enums.AllObjectType(), enums.ObjectType(v)) {
			return errors.New("invalid object type")
		}
		type_ := enums.ObjectType(v)
		ln, err := helpers.ToLogicalName(tmp[1].([]byte))
		if err != nil {
			return err
		}
		attributeIndex := tmp[2].(int8)
		dataIndex := tmp[3].(uint16)
		var obj IGXDLMSBase
		if settings != nil && settings.Objects != nil {
			obj = getObjects(settings).FindByLN(type_, ln)
		}
		// Create a new instance to avoid circular references.
		if obj == nil || obj == parent.(IGXDLMSBase) {
			obj, err = CreateObject(type_, ln, 0)
			if err != nil {
				return err
			}
			/*TODO:
			if c == nil {
				c = GXDLMSConverter(enums.StandardDLMS if settings == nil else settings.Standard())
			}
			c.UpdateOBISCodeInformation(obj)
			*/
		}
		*list = append(*list, *types.NewGXKeyValuePair(obj, NewGXDLMSCaptureObject(int(attributeIndex), dataIndex)))
	}
	return nil
}

// SetValue returns the set value of given attribute.
// When raw parameter us not used example register multiplies value by scalar.
//
// Parameters:
//
//	settings: DLMS settings.
//	e: Set parameters.
func (g *GXDLMSProfileGeneric) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	if e.Index == 1 {
		ln, err := helpers.ToLogicalName(e.Value)
		if err != nil {
			e.Error = enums.ErrorCodeReadWriteDenied
		}
		return g.SetLogicalName(ln)
	} else if e.Index == 2 {
		return g.setBuffer(settings, e)
	} else if e.Index == 3 {
		if settings != nil && settings.IsServer() {
			g.reset()
		}
		// Clear file
		if e.Server != nil {
			list := []*internal.ValueEventArgs{internal.NewValueEventArgs3(g, 1, 0, nil)}
			e.Server.NotifyPreAction(list)
			e.Server.NotifyPostAction(list)
		}
		g.CaptureObjects = g.CaptureObjects[:0]
		if e.Value != nil {
			if err := g.setCaptureObjects(g, settings, &g.CaptureObjects, e.Value.(types.GXArray)); err != nil {
				return err
			}
		}
	} else if e.Index == 4 {
		// Any write access to one of the attributes will automatically call a resetand this call will propagate to all other profiles capturing this profile.
		if settings != nil && settings.IsServer() {
			g.reset()
		}
		g.CapturePeriod = e.Value.(uint32)
	} else if e.Index == 5 {
		// Any write access to one of the attributes will automatically call a resetand this call will propagate to all other profiles capturing this profile.
		if settings != nil && settings.IsServer() {
			g.reset()
		}
		g.SortMethod = enums.SortMethod(e.Value.(types.GXEnum).Value)
	} else if e.Index == 6 {
		// Any write access to one of the attributes will automatically call a resetand this call will propagate to all other profiles capturing this profile.
		if settings != nil && settings.IsServer() {
			g.reset()
		}
		tmp := e.Value.([]any)
		if tmp != nil {
			if len(tmp) != 4 {
				return errors.New("invalid structure format")
			}
			type_ := enums.ObjectType(tmp[0].(int16))
			if type_ != enums.ObjectTypeNone {
				ln, err := helpers.ToLogicalName(tmp[1].([]byte))
				if err != nil {
					return err
				}
				g.SortAttributeIndex = tmp[2].(int)
				g.SortDataIndex = tmp[3].(int)
				g.SortObject = nil
				for _, it := range g.CaptureObjects {
					if it.Key.Base().ObjectType() == type_ && it.Key.Base().LogicalName() == ln {
						g.SortObject = it.Key
						break
					}
				}
				if g.SortObject == nil {
					g.SortObject, err = CreateObject(type_, ln, 0)
					if err != nil {
						return err
					}
				}
			} else {
				g.SortObject = nil
				g.SortAttributeIndex = 0
				g.SortDataIndex = 0
			}
		} else {
			g.SortObject = nil
		}
	} else if e.Index == 7 {
		g.EntriesInUse = e.Value.(uint32)
	} else if e.Index == 8 {
		// Any write access to one of the attributes will automatically call a resetand this call will propagate to all other profiles capturing this profile.
		if settings != nil && settings.IsServer() {
			g.reset()
		}
		g.ProfileEntries = e.Value.(uint32)
	} else {
		e.Error = enums.ErrorCodeReadWriteDenied
	}
	return nil
}

// Load returns the load object content from XML.
//
// Parameters:
//
//	reader: XML reader.
func (g *GXDLMSProfileGeneric) Load(reader *GXXmlReader) error {
	var err error
	g.Buffer = g.Buffer[:0]
	if ret, err := reader.IsStartElementNamed("Buffer", true); ret && err == nil {
		for {
			ret, err = reader.IsStartElementNamed("Row", true)
			if err != nil {
				return err
			}
			if !ret {
				break
			}
			row := []any{}
			for {
				more, err := reader.IsStartElementNamed("Cell", false)
				if err != nil {
					return err
				}
				if !more {
					break
				}
				cell, err := reader.ReadElementContentAsObject("Cell", nil, nil, 0)
				if err != nil {
					return err
				}
				row = append(row, cell)
			}
			if err := reader.ReadEndElement("Row"); err != nil {
				return err
			}
			g.Buffer = append(g.Buffer, row)
		}
		if err := reader.ReadEndElement("Buffer"); err != nil {
			return err
		}
	}
	g.CaptureObjects = g.CaptureObjects[:0]
	if ret, err := reader.IsStartElementNamed("CaptureObjects", true); ret && err == nil {
		for {
			ret, err = reader.IsStartElementNamed("Item", true)
			if err != nil {
				return err
			}
			if !ret {
				break
			}
			ret, err := reader.ReadElementContentAsInt("ObjectType", 0)
			if err != nil {
				return err
			}
			ot := enums.ObjectType(ret)
			ln, err := reader.ReadElementContentAsString("LN", "")
			if err != nil {
				return err
			}
			ai, err := reader.ReadElementContentAsInt("Attribute", 0)
			if err != nil {
				return err
			}
			di, err := reader.ReadElementContentAsUInt16("Data", 0)
			if err != nil {
				return err
			}
			co := NewGXDLMSCaptureObject(ai, di)
			obj := reader.Objects.FindByLN(ot, ln)
			if obj == nil {
				obj, err = CreateObject(ot, ln, 0)
				if err != nil {
					return err
				}
			}
			g.CaptureObjects = append(g.CaptureObjects, *types.NewGXKeyValuePair(obj, co))
		}
		if err := reader.ReadEndElement("CaptureObjects"); err != nil {
			return err
		}
	}
	ret, err := reader.ReadElementContentAsInt("CapturePeriod", 0)
	if err != nil {
		return err
	}
	g.CapturePeriod = uint32(ret)
	ret, err = reader.ReadElementContentAsInt("SortMethod", 0)
	if err != nil {
		return err
	}
	g.SortMethod = enums.SortMethod(ret)
	if ret, err := reader.IsStartElementNamed("SortObject", true); ret && err == nil {
		ret, err := reader.ReadElementContentAsInt("ObjectType", 0)
		if err != nil {
			return err
		}
		ot := enums.ObjectType(ret)
		ln, err := reader.ReadElementContentAsString("LN", "")
		if err != nil {
			return err
		}
		g.SortObject = reader.Objects.FindByLN(ot, ln)
		if err := reader.ReadEndElement("SortObject"); err != nil {
			return err
		}
	}
	ret, err = reader.ReadElementContentAsInt("EntriesInUse", 0)
	if err != nil {
		return err
	}
	g.EntriesInUse = uint32(ret)
	ret, err = reader.ReadElementContentAsInt("ProfileEntries", 0)
	if err != nil {
		return err
	}
	g.ProfileEntries = uint32(ret)
	return err
}

// Save returns the save object content to XML.
//
// Parameters:
//
//	writer: XML writer.
func (g *GXDLMSProfileGeneric) Save(writer *GXXmlWriter) error {
	var err error
	if err := writer.WriteStartElement("Buffer"); err != nil {
		return err
	}
	if g.Buffer != nil {
		var lastdt *time.Time

		for _, row := range g.Buffer {
			if err := writer.WriteStartElement("Row"); err != nil {
				return err
			}
			pos := 0
			for _, it := range row {
				//If capture objects is not read.
				if len(g.CaptureObjects) > pos {
					c := g.CaptureObjects[pos]
					pos++
					if v, ok := c.Key.(*GXDLMSClock); ok && c.Value.AttributeIndex == 2 {
						if it != nil {
							lastdt = &v.Time.Value
						} else if lastdt != nil {
							//TODO: lastdt = types.NewGXDateTime(lastdt.Value.AddMinutes(add))
							//TODO: writer.WriteElementObject("Cell", lastdt)
							continue
						} else {
							if err := writer.WriteElementObject("Cell", nil, enums.DataTypeDateTime, enums.DataTypeDateTime); err != nil {
								return err
							}
						}
					}
				}
				if err := writer.WriteElementObject("Cell", it, enums.DataTypeNone, enums.DataTypeNone); err != nil {
					return err
				}
			}
			if err := writer.WriteEndElement(); err != nil {
				return err
			}
		}
	}
	if err := writer.WriteEndElement(); err != nil {
		return err
	}
	if err := writer.WriteStartElement("CaptureObjects"); err != nil {
		return err
	}
	if g.CaptureObjects != nil {
		for _, it := range g.CaptureObjects {
			if err := writer.WriteStartElement("Item"); err != nil {
				return err
			}
			if err := writer.WriteElementString("ObjectType", int(it.Key.Base().ObjectType())); err != nil {
				return err
			}
			if err := writer.WriteElementString("LN", it.Key.Base().LogicalName()); err != nil {
				return err
			}
			if err := writer.WriteElementString("Attribute", it.Value.AttributeIndex); err != nil {
				return err
			}
			if err := writer.WriteElementString("Data", it.Value.DataIndex); err != nil {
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
	err = writer.WriteElementString("CapturePeriod", g.CapturePeriod)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("SortMethod", int(g.SortMethod))
	if err != nil {
		return err
	}
	if err := writer.WriteStartElement("SortObject"); err != nil {
		return err
	}
	if g.SortObject != nil {
		err = writer.WriteElementString("ObjectType", int(g.SortObject.Base().ObjectType()))
		if err != nil {
			return err
		}
		err = writer.WriteElementString("LN", g.SortObject.Base().LogicalName)
		if err != nil {
			return err
		}
	}
	if err := writer.WriteEndElement(); err != nil {
		return err
	}
	err = writer.WriteElementString("EntriesInUse", g.EntriesInUse)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("ProfileEntries", g.ProfileEntries)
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
func (g *GXDLMSProfileGeneric) PostLoad(reader *GXXmlReader) error {
	//Upload capture objects after load.
	if len(g.CaptureObjects) != 0 {
		columns := []types.GXKeyValuePair[IGXDLMSBase, *GXDLMSCaptureObject]{}
		for _, it := range g.CaptureObjects {
			var obj = it.Key
			target := reader.Objects.FindByLN(obj.Base().ObjectType(), obj.Base().LogicalName())
			if target != nil && target != obj {
				obj = target
			}
			columns = append(columns, types.GXKeyValuePair[IGXDLMSBase, *GXDLMSCaptureObject]{Key: obj, Value: it.Value})
		}
		g.CaptureObjects = g.CaptureObjects[:0]
		g.CaptureObjects = append(g.CaptureObjects, columns...)
	}
	return nil
}

// GetValues returns an array containing the object's current attribute values.
func (g *GXDLMSProfileGeneric) GetValues() []any {
	return []any{g.LogicalName(), g.Buffer, g.CaptureObjects,
		g.CapturePeriod, g.SortMethod,
		g.SortObject, g.EntriesInUse, g.ProfileEntries,
	}
}

// GetCaptureObject returns the get captured objects.
func (g *GXDLMSProfileGeneric) GetCaptureObject() []IGXDLMSBase {
	list := []IGXDLMSBase{}
	for _, it := range g.CaptureObjects {
		list = append(list, it.Key)
	}
	return list
}

// Reset returns the clears the buffer.
//
// Parameters:
//
//	client: DLMS client.
//
// Returns:
//
//	Action bytes.
func (g *GXDLMSProfileGeneric) Reset(client IGXDLMSClient) ([][]byte, error) {
	return client.Method(g, 1, int8(0), enums.DataTypeInt8)
}

// Capture returns the copies the values of the objects to capture into the buffer by reading each capture object.
//
// Parameters:
//
//	client: DLMS client.
//
// Returns:
//
//	Action bytes.
func (g *GXDLMSProfileGeneric) Capture(client IGXDLMSClient) ([][]byte, error) {
	return client.Method(g, 2, int8(0), enums.DataTypeInt8)
}

// Reset returns the clears the buffer.
func (g *GXDLMSProfileGeneric) reset() {
}

// GetSelectedColumns returns the get selected columns from parameters.
//
// Parameters:
//
//	selector: Is read by entry or range.
//	parameters: Received parameters where columns information is found.
//
// Returns:
//
//	Selected columns.
func (g *GXDLMSProfileGeneric) GetSelectedColumns(selector int,
	parameters any) ([]types.GXKeyValuePair[IGXDLMSBase, *GXDLMSCaptureObject], error) {
	columns := []types.GXKeyValuePair[IGXDLMSBase, *GXDLMSCaptureObject]{}
	switch selector {
	case 0:
		columns = append(columns, g.CaptureObjects...)
		return columns, nil
	case 1:
		arr := parameters.([]any)
		return g.GetColumns(arr)
	case 2:
		arr := parameters.([]any)
		colStart := 1
		colCount := 0
		if len(arr) > 2 {
			colStart = arr[2].(int)
		}
		if len(arr) > 3 {
			colCount = arr[3].(int)
		} else if colStart != 1 {
			colCount = len(g.CaptureObjects)
		}
		if colStart != 1 || colCount != 0 {
			for pos := 0; pos != colCount; pos++ {
				columns = append(columns, g.CaptureObjects[colStart+pos-1])
			}
		} else {
			columns = append(columns, g.CaptureObjects...)
		}
		return columns, nil
	default:
		return nil, errors.New("invalid selector")
	}
}

// GetDataType returns the device data type_ of selected attribute index.
//
// Parameters:
//
//	index: Attribute index of the object.
//
// Returns:
//
//	Device data type_ of the object.
func (g *GXDLMSProfileGeneric) GetDataType(index int) (enums.DataType, error) {
	var ret enums.DataType
	switch index {
	case 1:
		ret = enums.DataTypeOctetString
	case 2:
		ret = enums.DataTypeArray
	case 3:
		ret = enums.DataTypeArray
	case 4:
		ret = enums.DataTypeUint32
	case 5:
		ret = enums.DataTypeEnum
	case 6:
		ret = enums.DataTypeStructure
	case 7:
		ret = enums.DataTypeUint32
	case 8:
		ret = enums.DataTypeUint32
	default:
		return 0, dlmserrors.ErrInvalidAttributeIndex
	}
	return ret, nil
}

// GetCaptureObjects returns the get capture objects.
//
// Parameters:
//
//	array: Received data.
func (g *GXDLMSProfileGeneric) GetCaptureObjects(array []any) []types.GXKeyValuePair[IGXDLMSBase, *GXDLMSCaptureObject] {
	list := []types.GXKeyValuePair[IGXDLMSBase, *GXDLMSCaptureObject]{}
	_ = g.setCaptureObjects(nil, nil, &list, array)
	return list
}

// NewGXDLMSProfileGeneric creates a new profile generic object instance.
//
// It initializes version one, FIFO ordering, empty row and capture collections,
// and the saved Last selection from local midnight to tomorrow at the current time.
// The function validates `ln` before creating the object.
// `ln` is the Logical Name and `sn` is the Short Name of the object.
func NewGXDLMSProfileGeneric(ln string, sn int16) (*GXDLMSProfileGeneric, error) {
	err := ValidateLogicalName(ln)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	return &GXDLMSProfileGeneric{
		GXDLMSObject: GXDLMSObject{
			Version:     1,
			objectType:  enums.ObjectTypeProfileGeneric,
			logicalName: ln,
			ShortName:   sn,
		},
		SortMethod:     enums.SortMethodFiFo,
		AccessSelector: enums.AccessRangeLast,
		From:           time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()),
		To:             now.AddDate(0, 0, 1),
		Buffer:         [][]any{},
		CaptureObjects: []types.GXKeyValuePair[IGXDLMSBase, *GXDLMSCaptureObject]{},
	}, nil
}

func (g *GXDLMSProfileGeneric) captureValues(s *settings.GXDLMSSettings, server internal.IGXDLMSServer) error {
	if g.ProfileEntries == 0 {
		return fmt.Errorf("profile capacity is zero")
	}
	row := make([]any, len(g.CaptureObjects))
	for i, capture := range g.CaptureObjects {
		e := internal.NewValueEventArgs(s, capture.Key, byte(capture.Value.AttributeIndex))
		e.Server = server
		if server != nil {
			server.NotifyRead([]*internal.ValueEventArgs{e})
		}
		value := e.Value
		if !e.Handled {
			var err error
			value, err = capture.Key.GetValue(s, e)
			if err != nil {
				return err
			}
		}
		if e.Error != 0 {
			return fmt.Errorf("capture failed: %v", e.Error)
		}
		if capture.Value.DataIndex != 0 {
			values, ok := value.([]any)
			index := int(capture.Value.DataIndex) - 1
			if !ok || index >= len(values) {
				return fmt.Errorf("invalid capture data index")
			}
			value = values[index]
		}
		if data, ok := value.([]byte); ok {
			value = append([]byte(nil), data...)
		}
		row[i] = value
	}
	if uint32(len(g.Buffer)) >= g.ProfileEntries {
		g.Buffer = g.Buffer[len(g.Buffer)-int(g.ProfileEntries)+1:]
	}
	g.Buffer = append(g.Buffer, row)
	g.EntriesInUse = uint32(len(g.Buffer))
	return nil
}
