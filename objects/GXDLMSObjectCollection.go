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
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
)

// GXDLMSObjectCollection owns an ordered list of COSEM object references.
// Mutating the collection or its objects requires external synchronization.
type GXDLMSObjectCollection []IGXDLMSBase

// Clear removes all elements from the collection.
func (g *GXDLMSObjectCollection) Clear() {
	*g = (*g)[:0]
}

// Length returns the number of object references in the collection.
func (g *GXDLMSObjectCollection) Length() int {
	return len(*g)
}

// Add appends an object reference without copying its mutable state.
func (g *GXDLMSObjectCollection) Add(item IGXDLMSBase) {
	*g = append(*g, item)
}

// GetObjects returns references to objects of the selected class in collection order.
func (g *GXDLMSObjectCollection) GetObjects(objectType enums.ObjectType) GXDLMSObjectCollection {
	items := GXDLMSObjectCollection{}
	for _, it := range *g {
		if it.Base().objectType == objectType {
			items = append(items, it)
		}
	}
	return items
}

// GetObjects2 returns references matching any of the selected classes, preserving order.
func (g *GXDLMSObjectCollection) GetObjects2(objectTypes []enums.ObjectType) GXDLMSObjectCollection {
	items := GXDLMSObjectCollection{}
	for _, it := range *g {
		if internal.Contains(objectTypes, it.Base().objectType) {
			items = append(items, it)
		}
	}
	return items
}

// FindByLN searches the collection for an object with the given logical name (string).
// If objectType is enums.ObjectTypeNone the type check is skipped.
func (g *GXDLMSObjectCollection) FindByLN(objectType enums.ObjectType, ln string) IGXDLMSBase {
	for i := range *g {
		it := (*g)[i]
		if (objectType == enums.ObjectTypeNone || it.Base().objectType == objectType) && strings.TrimSpace(it.Base().LogicalName()) == ln {
			return it
		}
	}
	return nil
}

// FindByLNBytes searches the collection for an object with the logical name represented by the byte slice.
// The byte slice is converted to the dotted string representation (e.g. 1.0.1.8.0.255).
func (g *GXDLMSObjectCollection) FindByLNBytes(objectType enums.ObjectType, ln []byte) (IGXDLMSBase, error) {
	name, err := helpers.ToLogicalName(ln)
	if err == nil {
		for i := range *g {
			it := (*g)[i]
			if (objectType == enums.ObjectTypeNone || it.Base().objectType == objectType) && strings.TrimSpace(it.Base().LogicalName()) == name {
				return it, nil
			}
		}
	}
	return nil, err
}

// FindBySN searches the collection for an object with the given short name.
func (g *GXDLMSObjectCollection) FindBySN(sn uint16) IGXDLMSBase {
	for i := range *g {
		it := (*g)[i]
		// Use conversion to uint16 in case ShortName is an int-like type.
		if uint16(it.Base().ShortName) == sn {
			return it
		}
	}
	return nil
}

// String returns the string representation of the collection.
func (g *GXDLMSObjectCollection) String() string {
	var sb strings.Builder
	sb.WriteByte('[')
	for i, it := range *g {
		if i > 0 {
			sb.WriteString(", ")
		}
		fmt.Fprint(&sb, it.Base().Name())
	}
	sb.WriteByte(']')
	return sb.String()
}

// LoadFromFile returns collection of serialized COSEM objects.
func (g *GXDLMSObjectCollection) LoadFromFile(filename string) error {
	f, err := os.Open(filename)
	if err != nil {
		return err
	}
	reader := bufio.NewReader(f)
	defer func() { _ = f.Close() }()
	return g.LoadFromStream(reader)
}

// LoadFromStream returns new collection.
func (g *GXDLMSObjectCollection) LoadFromStream(stream *bufio.Reader) error {
	var obj IGXDLMSBase
	var shortName int16
	reader := NewGXXmlReaderFromStream(stream)
	if err := reader.Err(); err != nil {
		return err
	}
	defer func() { _ = reader.Close() }()
	g.Clear()
	reader.Objects = g
	var err error
	var ot enums.ObjectType
	for !reader.EOF() {
		if reader.IsStartElement() {
			target := reader.Name()

			if strings.EqualFold("Objects", target) {
				// Skip.
				if err := reader.Read(); err != nil {
					return err
				}
			} else if strings.HasPrefix(target, "GXDLMS") {
				obj = nil
				shortName = 0
				str := target[6:]
				if err := reader.Read(); err != nil {
					return err
				}
				ot, err = enums.ObjectTypeParse(str)
				if err != nil {
					return err
				}
			} else if strings.EqualFold("SN", target) {
				v, err := reader.ReadElementContentAsInt("SN", 0)
				if err != nil {
					return err
				}
				shortName = int16(v)
				if obj != nil {
					obj.Base().ShortName = shortName
				}
			} else if strings.EqualFold("LN", target) {
				s, err := reader.ReadElementContentAsString("LN", "")
				if err != nil {
					return err
				}
				obj, err = CreateObject(ot, s, shortName)
				ot = enums.ObjectTypeNone
				if err != nil {
					return err
				}
				if obj == nil {
					return fmt.Errorf("%w: COSEM class %s", errors.ErrUnsupported, target)
				}
				obj.Base().Version = 0
				if obj != nil && s != "" {
					err := obj.Base().SetLogicalName(s)
					if err != nil {
						return err
					}
					tmp := reader.Objects.FindByLN(obj.Base().ObjectType(), obj.Base().LogicalName())
					if tmp == nil {
						*g = append(*g, obj)
					} else {
						// Version must be updated because component might be added to association view.
						tmp.Base().Version = obj.Base().Version
						tmp.Base().ShortName = shortName
						obj = tmp
					}
				}
			} else if strings.EqualFold("Description", target) {
				s, err := reader.ReadElementContentAsString("Description", "")
				if err != nil {
					return err
				}
				if obj != nil && s != "" {
					obj.Base().Description = s
				}
			} else if strings.EqualFold("Version", target) {
				v, err := reader.ReadElementContentAsInt("Version", 0)
				if err != nil {
					return err
				}
				if obj != nil {
					obj.Base().Version = uint8(v)
				}
			} else if strings.EqualFold("Access", target) {
				s, err := reader.ReadElementContentAsString("Access", "")
				if err != nil {
					return err
				}
				if obj != nil && s != "" {
					pos := 0
					for i := 0; i < len(s); i++ {
						ch := s[i]
						pos++
						obj.Base().SetAccess(pos, enums.AccessMode(ch-0x30))
					}
				}
			} else if strings.EqualFold("Access3", target) {
				s, err := reader.ReadElementContentAsString("Access3", "")
				if err != nil {
					return err
				}
				if obj != nil && s != "" {
					tmp := s
					for pos := 0; pos != len(tmp)/4; pos++ {
						part := tmp[4*pos : 4*pos+4]
						v, err := strconv.ParseUint(part, 16, 32)
						if err != nil {
							return err
						}
						obj.Base().SetAccess3(1+pos, enums.AccessMode3(int(v)&^0x8000))
					}
				}
			} else if strings.EqualFold("MethodAccess", target) {
				s, err := reader.ReadElementContentAsString("MethodAccess", "")
				if err != nil {
					return err
				}
				if obj != nil && s != "" {
					pos := 0
					for i := 0; i < len(s); i++ {
						ch := s[i]
						pos++
						if err := obj.Base().SetMethodAccess(pos, enums.MethodAccessMode(ch-0x30)); err != nil {
							return err
						}
					}
				}
			} else if strings.EqualFold("MethodAccess3", target) {
				s, err := reader.ReadElementContentAsString("MethodAccess3", "")
				if err != nil {
					return err
				}
				if obj != nil && s != "" {
					tmp := s
					for pos := 0; pos != len(tmp)/4; pos++ {
						part := tmp[4*pos : 4*pos+4]
						v, err := strconv.ParseUint(part, 16, 32)
						if err != nil {
							return err
						}
						obj.Base().SetMethodAccess3(1+pos, enums.MethodAccessMode3(int(v)&^0x8000))
					}
				}
			} else if obj != nil {
				if err := obj.Load(reader); err != nil {
					return err
				}
				obj = nil
			} else {
				if err := reader.skipElement(); err != nil {
					return err
				}
			}
		} else {
			if err := reader.Read(); err != nil {
				return err
			}
		}
	}
	// PostLoad for all objects.
	for _, it := range *g {
		if err := it.PostLoad(reader); err != nil {
			return err
		}
	}
	return nil
}

// ----------------- Save methods on collection -----------------

// SaveToFile creates or truncates filename and writes the collection as XML.
// Filesystem and XML writer errors are returned.
func (c GXDLMSObjectCollection) SaveToFile(filename string, settings *GXXmlWriterSettings) error {
	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	writer := bufio.NewWriter(f)
	return c.SaveToStream(writer, settings)
}

// SaveToStream writes every object to the caller-owned stream and flushes XML
// output. The stream remains open; writer errors are returned to the caller.
func (c GXDLMSObjectCollection) SaveToStream(stream *bufio.Writer, settings *GXXmlWriterSettings) error {
	ignoreDescription := settings != nil && settings.IgnoreDescription
	omitXMLDeclaration := settings != nil && settings.OmitXmlDeclaration
	index := 0
	if settings != nil {
		index = settings.Index
	}
	lnVersion := 2
	for _, it := range c {
		if _, ok := any(it).(*GXDLMSAssociationLogicalName); ok {
			lnVersion = int(it.Base().Version)
			break
		}
	}
	writer := newGXXmlWriterStream(stream, settings)
	defer func() { _ = writer.close() }()

	if !omitXMLDeclaration && !ignoreDescription {
		if err := writer.WriteStartDocument(); err != nil {
			return err
		}
	}

	if err := writer.WriteStartElement("Objects"); err != nil {
		return err
	}
	for _, it := range c {
		base, ok := any(it).(IGXDLMSBase)
		if !ok {
			fmt.Printf("Type %T does NOT implement IGXDLMSBase\n", it)
			continue
		}
		if index < 2 {
			if err := writer.WriteStartElement(fmt.Sprintf("GXDLMS%s", it.Base().ObjectType())); err != nil {
				return err
			}
		}

		if index == 0 {
			// SN
			if it.Base().ShortName != 0 {
				if err := writer.WriteElementStringInt("SN", int(uint16(it.Base().ShortName))); err != nil {
					return err
				}
			}
			// LN
			if err := writer.WriteElementString("LN", it.Base().LogicalName()); err != nil {
				return err
			}
			// Version
			if it.Base().Version != 0 {
				if err := writer.WriteElementStringInt("Version", int(it.Base().Version)); err != nil {
					return err
				}
				if _, ok := any(it).(GXDLMSAssociationLogicalName); ok {
					lnVersion = int(it.Base().Version)
				}
			}
			// Description
			if !ignoreDescription && it.Base().Description != "" {
				if err := writer.WriteElementString("Description", it.Base().Description); err != nil {
					return err
				}
			}

			// Access rights
			if lnVersion < 3 || it.Base().ObjectType() == enums.ObjectTypeAssociationShortName {
				var sb strings.Builder
				for pos := 1; pos != base.GetAttributeCount()+1; pos++ {
					sb.WriteString(strconv.Itoa(int(it.Base().GetAccess(pos))))
				}
				if err := writer.WriteElementString("Access", sb.String()); err != nil {
					return err
				}

				sb.Reset()
				for pos := 1; pos != base.GetMethodCount()+1; pos++ {
					sb.WriteString(strconv.Itoa(int(it.Base().GetMethodAccess(pos))))
				}
				if err := writer.WriteElementString("MethodAccess", sb.String()); err != nil {
					return err
				}
			} else {
				var sb strings.Builder
				for pos := 1; pos != base.GetAttributeCount()+1; pos++ {
					// set highest bit; 4 hex chars
					value := 0x8000 | int(it.Base().GetAccess3(pos))
					fmt.Fprintf(&sb, "%04X", value)
				}
				if err := writer.WriteElementString("Access3", sb.String()); err != nil {
					return err
				}

				sb.Reset()
				for pos := 1; pos != base.GetMethodCount()+1; pos++ {
					value := 0x8000 | int(it.Base().GetMethodAccess3(pos))
					fmt.Fprintf(&sb, "%04X", value)
				}
				if err := writer.WriteElementString("MethodAccess3", sb.String()); err != nil {
					return err
				}
			}
		}
		if settings == nil || settings.Values {
			if err := base.Save(writer); err != nil {
				return err
			}
		}
		if index < 2 {
			if err := writer.WriteEndElement(); err != nil {
				return err
			}
		}
	}
	if err := writer.WriteEndElement(); err != nil {
		return err
	}
	if !omitXMLDeclaration && !ignoreDescription {
		if err := writer.WriteEndDocument(); err != nil {
			return err
		}
	}
	return writer.Flush()
}
