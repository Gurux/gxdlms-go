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
	"fmt"
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/types"
)

// accessResponseToXML retains the optional request descriptors and status choices
// rather than assuming every response starts immediately with its data list.
func (g *GXDLMSTranslator) accessResponseToXML(ctx *pduToXMLContext) error {
	data, x := ctx.value, ctx.xml
	invoke, err := data.Uint32()
	if err != nil {
		return err
	}
	length, err := types.GetObjectCount(data)
	if err != nil {
		return err
	}
	if length != 0 && length != 12 {
		return fmt.Errorf("invalid access response time")
	}
	timestamp := make([]byte, length)
	if err = data.Get(timestamp); err != nil {
		return err
	}
	x.AppendStartTag(int(ctx.cmd), "", "", false)
	x.AppendLineFromTag(int(internal.TranslatorTagsLongInvokeId), "", x.IntegerToHex(invoke, 8, false))
	x.AppendLineFromTag(int(internal.TranslatorTagsDateTime), "", types.ToHex(timestamp, false))
	x.AppendStartTag(int(internal.TranslatorTagsAccessResponseBody), "", "", false)
	present, err := data.Uint8()
	if err != nil {
		return err
	}
	if present > 1 {
		return fmt.Errorf("invalid access descriptor presence")
	}
	if present == 1 {
		count, err := types.GetObjectCount(data)
		if err != nil {
			return err
		}
		x.AppendStartTag(int(internal.TranslatorTagsListOfAccessRequestSpecification), "Qty", x.IntegerToHex(count, 2, false), false)
		for i := 0; i < count; i++ {
			service, err := data.Uint8()
			if err != nil {
				return err
			}
			if service < 1 || service > 3 {
				return fmt.Errorf("invalid access service")
			}
			class, err := data.Uint16()
			if err != nil {
				return err
			}
			ln := make([]byte, 6)
			if err = data.Get(ln); err != nil {
				return err
			}
			id, err := data.Uint8()
			if err != nil {
				return err
			}
			x.AppendStartTag(int(internal.TranslatorTagsAccessRequestSpecification), "", "", false)
			x.AppendStartTag(int(enums.CommandAccessRequest)<<8|int(service), "", "", false)
			if service == 3 {
				err = AppendMethodDescriptor(x, int(class), ln, id)
			} else {
				err = appendAttributeDescriptor(x, int(class), ln, id)
			}
			if err != nil {
				return err
			}
			x.AppendEndTag(int(enums.CommandAccessRequest)<<8|int(service), false)
			x.AppendEndTag(int(internal.TranslatorTagsAccessRequestSpecification), false)
		}
		x.AppendEndTag(int(internal.TranslatorTagsListOfAccessRequestSpecification), false)
	}
	count, err := types.GetObjectCount(data)
	if err != nil {
		return err
	}
	x.AppendStartTag(int(internal.TranslatorTagsAccessResponseListOfData), "Qty", x.IntegerToHex(count, 2, false), false)
	for i := 0; i < count; i++ {
		if x.OutputType() == enums.TranslatorOutputTypeStandardXML {
			x.AppendStartTag(int(enums.CommandWriteRequest)<<8, "", "", false)
		}
		info := internal.GXDataInfo{Xml: x}
		if _, err = internal.GetData(ctx.settings, data, &info); err != nil {
			return err
		}
		if !info.Complete {
			return fmt.Errorf("incomplete access response data")
		}
		if x.OutputType() == enums.TranslatorOutputTypeStandardXML {
			x.AppendEndTag(int(enums.CommandWriteRequest)<<8, false)
		}
	}
	x.AppendEndTag(int(internal.TranslatorTagsAccessResponseListOfData), false)
	count, err = types.GetObjectCount(data)
	if err != nil {
		return err
	}
	x.AppendStartTag(int(internal.TranslatorTagsListOfAccessResponseSpecification), "Qty", x.IntegerToHex(count, 2, false), false)
	for i := 0; i < count; i++ {
		service, err := data.Uint8()
		if err != nil {
			return err
		}
		status, err := data.Uint8()
		if err != nil {
			return err
		}
		if service < 1 || service > 3 {
			return fmt.Errorf("invalid access response status")
		}
		code := status
		text, err := ErrorCodeToString(x.OutputType(), enums.ErrorCode(code))
		if err != nil {
			return err
		}
		x.AppendStartTag(int(internal.TranslatorTagsAccessResponseSpecification), "", "", false)
		x.AppendStartTag(int(ctx.cmd)<<8|int(service), "", "", false)
		x.AppendLineFromTag(int(internal.TranslatorTagsResult), "", text)
		x.AppendEndTag(int(ctx.cmd)<<8|int(service), false)
		x.AppendEndTag(int(internal.TranslatorTagsAccessResponseSpecification), false)
	}
	x.AppendEndTag(int(internal.TranslatorTagsListOfAccessResponseSpecification), false)
	x.AppendEndTag(int(internal.TranslatorTagsAccessResponseBody), false)
	x.AppendEndTag(int(ctx.cmd), false)
	return nil
}
