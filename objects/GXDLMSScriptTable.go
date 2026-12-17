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
	"fmt"
	"reflect"

	"github.com/Gurux/gxdlms-go/dlmserrors"
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
)

// GXDLMSScriptTable stores ordered scripts, each identified by a selector and a sequence of typed actions.
type GXDLMSScriptTable struct {
	GXDLMSObject
	// Scripts stores the scripts protocol value.
	Scripts []GXDLMSScript
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSScriptTable) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// Invoke returns the invokes method.
//
// Parameters:
//
//	settings: DLMS settings.
//	e: Invoke parameters.
func (g *GXDLMSScriptTable) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	if e.Index != 1 {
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
func (g *GXDLMSScriptTable) GetAttributeIndexToRead(all bool) []int {
	var attributes []int
	// LN is static and read only once.
	if all || g.LogicalName() == "" {
		attributes = append(attributes, 1)
	}
	// Scripts
	if all || g.CanRead(2) {
		attributes = append(attributes, 2)
	}
	return attributes
}

// GetNames returns the names of attribute indexes.
func (g *GXDLMSScriptTable) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "AuditScriptTableAttributeLogicalName", "AuditScriptTableAttributeScripts")
}

// GetMethodNames returns the names of method indexes.
func (g *GXDLMSScriptTable) GetMethodNames() []string {
	return cosemNames(&g.GXDLMSObject, "AuditScriptTableMethodExecute")
}

// GetAttributeCount returns the amount of attributes.
//
// Returns:
//
//	Count of attributes.
func (g *GXDLMSScriptTable) GetAttributeCount() int {
	return 2
}

// GetMethodCount returns the amount of methods.
func (g *GXDLMSScriptTable) GetMethodCount() int {
	return 1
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
func (g *GXDLMSScriptTable) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	var err error
	if e.Index == 1 {
		return helpers.LogicalNameToBytes(g.LogicalName())
	}
	if e.Index == 2 {
		cnt := len(g.Scripts)
		data := types.NewGXByteBuffer()
		err = data.SetUint8(uint8(enums.DataTypeArray))
		if err != nil {
			return nil, err
		}
		err = types.SetObjectCount(cnt, data)
		if err != nil {
			return nil, err
		}
		for _, it := range g.Scripts {
			err = data.SetUint8(uint8(enums.DataTypeStructure))
			if err != nil {
				return nil, err
			}
			err = data.SetUint8(2)
			if err != nil {
				return nil, err
			}
			err = internal.SetData(settings, data, enums.DataTypeUint16, it.Id)
			if err != nil {
				return nil, err
			}
			err = data.SetUint8(uint8(enums.DataTypeArray))
			if err != nil {
				return nil, err
			}
			err = types.SetObjectCount(len(it.Actions), data)
			if err != nil {
				return nil, err
			}
			for _, a := range it.Actions {
				err = data.SetUint8(uint8(enums.DataTypeStructure))
				if err != nil {
					return nil, err
				}
				err = data.SetUint8(5)
				if err != nil {
					return nil, err
				}
				err = internal.SetData(settings, data, enums.DataTypeEnum, a.Type)
				if err != nil {
					return nil, err
				}
				err = internal.SetData(settings, data, enums.DataTypeUint16, uint16(a.Target.Base().ObjectType()))
				if err != nil {
					return nil, err
				}
				ln, err := helpers.LogicalNameToBytes(a.Target.Base().LogicalName())
				if err != nil {
					return nil, err
				}
				err = internal.SetData(settings, data, enums.DataTypeOctetString, ln)
				if err != nil {
					return nil, err
				}
				err = internal.SetData(settings, data, enums.DataTypeInt8, a.Index)
				if err != nil {
					return nil, err
				}
				// parameter
				tp := a.ParameterDataType
				if tp == enums.DataTypeNone {
					tp, err = internal.GetDLMSDataType(reflect.TypeOf(a.Parameter))
					if err != nil {
						return nil, err
					}
				}
				err = internal.SetData(settings, data, tp, a.Parameter)
				if err != nil {
					return nil, err
				}
			}
		}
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
func (g *GXDLMSScriptTable) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (retErr error) {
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
		e.Error = enums.ErrorCodeUnmatchedType
		return err
	}
	scripts := make([]GXDLMSScript, 0, len(rows))
	for _, row := range rows {
		a, x := cosemStructure(row, 2)
		if x != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return x
		}
		id, x := cosemUint(a[0], 16)
		if x != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return x
		}
		actions, x := cosemArray(a[1])
		if x != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return x
		}
		script := GXDLMSScript{Id: uint16(id)}
		for _, action := range actions {
			f, x := cosemStructure(action, 5)
			if x != nil {
				e.Error = enums.ErrorCodeUnmatchedType
				return x
			}
			actionType, x := cosemUint(f[0], 8)
			if x != nil {
				return x
			}
			class, x := cosemUint(f[1], 16)
			if x != nil {
				return x
			}
			ln, x := helpers.ToLogicalName(f[2])
			if x != nil {
				return x
			}
			index, x := cosemInt(f[3], 8)
			if x != nil {
				return x
			}
			var target IGXDLMSBase
			if settings != nil {
				target = getObjectCollection(settings.Objects).FindByLN(enums.ObjectType(class), ln)
			}
			if target == nil {
				target, x = CreateObject(enums.ObjectType(class), ln, 0)
				if x != nil {
					return x
				}
			}
			dt, x := internal.GetDLMSDataType(reflect.TypeOf(f[4]))
			if x != nil {
				return x
			}
			script.Actions = append(script.Actions, GXDLMSScriptAction{Type: enums.ScriptActionType(actionType), Target: target, Index: int8(index), Parameter: f[4], ParameterDataType: dt})
		}
		scripts = append(scripts, script)
	}
	g.Scripts = scripts
	return nil
}

// Load returns the load object content from XML.
//
// Parameters:
//
//	reader: XML reader.
func (g *GXDLMSScriptTable) Load(reader *GXXmlReader) error {
	g.Scripts = g.Scripts[:0]
	var err error
	if ret, err := reader.IsStartElementNamed("Scripts", true); ret && err == nil {
		for {
			ret, err = reader.IsStartElementNamed("Script", true)
			if err != nil {
				return err
			}
			if !ret {
				break
			}
			it := GXDLMSScript{}
			ret, err := reader.ReadElementContentAsInt("ID", 0)
			if err != nil {
				return err
			}
			it.Id = uint16(ret)
			if ret, err := reader.IsStartElementNamed("Actions", true); ret && err == nil {
				for {
					ret, err = reader.IsStartElementNamed("Action", true)
					if err != nil {
						return err
					}
					if !ret {
						break
					}
					a := GXDLMSScriptAction{}
					ret, err := reader.ReadElementContentAsInt("Type", 0)
					if err != nil {
						return err
					}
					a.Type = enums.ScriptActionType(ret)
					ret, err = reader.ReadElementContentAsInt("ObjectType", 0)
					if err != nil {
						return err
					}
					ot := enums.ObjectType(ret)
					ln, err := reader.ReadElementContentAsString("LN", "")
					if err != nil {
						return err
					}
					ret, err = reader.ReadElementContentAsInt("Index", 0)
					if err != nil {
						return err
					}
					a.Index = int8(ret)
					if reader.Objects != nil {
						a.Target = reader.Objects.FindByLN(ot, ln)
					}
					if a.Target == nil {
						a.Target, err = CreateObject(ot, ln, 0)
						if err != nil {
							return err
						}
					}
					ret, err = reader.ReadElementContentAsInt("ParameterDataType", 0)
					if err != nil {
						return err
					}
					a.ParameterDataType = enums.DataType(ret)
					a.Parameter, err = reader.ReadElementContentAsString("Parameter", "")
					if err != nil {
						return err
					}
					if a.ParameterDataType != enums.DataTypeNone {
						a.Parameter, err = internal.Convert(a.Parameter, a.ParameterDataType)
						if err != nil {
							return err
						}
					}
					it.Actions = append(it.Actions, a)
				}
				if err := reader.ReadEndElement("Actions"); err != nil {
					return err
				}
			}
			g.Scripts = append(g.Scripts, it)
		}
		if err := reader.ReadEndElement("Scripts"); err != nil {
			return err
		}
	}
	return err
}

// Save returns the save object content to XML.
//
// Parameters:
//
//	writer: XML writer.
func (g *GXDLMSScriptTable) Save(writer *GXXmlWriter) error {
	var err error
	if g.Scripts != nil {
		if err := writer.WriteStartElement("Scripts"); err != nil {
			return err
		}
		for _, it := range g.Scripts {
			if err := writer.WriteStartElement("Script"); err != nil {
				return err
			}
			err = writer.WriteElementString("ID", it.Id)
			if err != nil {
				return err
			}
			if err := writer.WriteStartElement("Actions"); err != nil {
				return err
			}
			for _, a := range it.Actions {
				if err := writer.WriteStartElement("Action"); err != nil {
					return err
				}
				err = writer.WriteElementString("Type", int(a.Type))
				if err != nil {
					return err
				}
				if a.Target == nil {
					err = writer.WriteElementString("ObjectType", int(enums.ObjectTypeNone))
					if err != nil {
						return err
					}
					err = writer.WriteElementString("LN", "0.0.0.0.0.0")
					if err != nil {
						return err
					}
					err = writer.WriteElementString("Index", "0")
					if err != nil {
						return err
					}
					err = writer.WriteElementString("ParameterDataType", int(enums.DataTypeNone))
					if err != nil {
						return err
					}
					err = writer.WriteElementString("Parameter", "")
					if err != nil {
						return err
					}
				} else {
					err = writer.WriteElementString("ObjectType", int(a.Target.Base().ObjectType()))
					if err != nil {
						return err
					}
					err = writer.WriteElementString("LN", a.Target.Base().LogicalName())
					if err != nil {
						return err
					}
					err = writer.WriteElementString("Index", a.Index)
					if err != nil {
						return err
					}
					err = writer.WriteElementString("ParameterDataType", int(a.ParameterDataType))
					if err != nil {
						return err
					}
					if v, ok := a.Parameter.([]byte); ok {
						err = writer.WriteElementString("Parameter", types.ToHex(v, false))
						if err != nil {
							return err
						}
					} else {
						parameter := a.Parameter
						switch v := parameter.(type) {
						case types.GXEnum:
							parameter = v.Value
						case *types.GXEnum:
							parameter = v.Value
						}
						err = writer.WriteElementString("Parameter", fmt.Sprint(parameter))
						if err != nil {
							return err
						}
					}
				}
				if err := writer.WriteEndElement(); err != nil {
					return err
				}
			}
			if err := writer.WriteEndElement(); err != nil {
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
func (g *GXDLMSScriptTable) PostLoad(reader *GXXmlReader) error {
	return nil
}

// GetValues returns an array containing the object's current attribute values.
func (g *GXDLMSScriptTable) GetValues() []any {
	return []any{g.LogicalName(), g.Scripts}
}

// Execute executes selected script.
//
// Parameters:
//
//	client: DLMS client.
//	script: Executed script.
//
// Returns:
//
//	Action bytes.
func (g *GXDLMSScriptTable) Execute(client IGXDLMSClient, script *GXDLMSScript) ([][]byte, error) {
	return client.Method(g, 1, uint16(script.Id), enums.DataTypeUint16)
}

// ExecuteById  executes selected script by id.
//
// Parameters:
//
//	client: DLMS client.
//	scriptId: Executed script id.
//
// Returns:
//
//	Action bytes.
func (g *GXDLMSScriptTable) ExecuteById(client IGXDLMSClient, scriptId uint16) ([][]byte, error) {
	return client.Method(g, 1, scriptId, enums.DataTypeUint16)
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
func (g *GXDLMSScriptTable) GetDataType(index int) (enums.DataType, error) {
	if index == 1 {
		return enums.DataTypeOctetString, nil
	}
	if index == 2 {
		return enums.DataTypeArray, nil
	}
	return enums.DataTypeNone, dlmserrors.ErrInvalidAttributeIndex
}

// NewGXDLMSScriptTable creates a new script table object instance.
//
// The function validates `ln` before creating the object.
// `ln` is the Logical Name and `sn` is the Short Name of the object.
func NewGXDLMSScriptTable(ln string, sn int16) (*GXDLMSScriptTable, error) {
	err := ValidateLogicalName(ln)
	if err != nil {
		return nil, err
	}
	return &GXDLMSScriptTable{
		GXDLMSObject: GXDLMSObject{
			objectType:  enums.ObjectTypeScriptTable,
			logicalName: ln,
			ShortName:   sn,
		},
	}, nil
}

// GetMaxSupportedVersion returns the highest implemented interface version.
func (g *GXDLMSScriptTable) GetMaxSupportedVersion() int { return 0 }
