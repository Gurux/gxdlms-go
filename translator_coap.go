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
	"github.com/Gurux/gxdlms-go/internal/constants"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
	"strings"
)

// getCoAPData decodes RFC 7252 header and option extensions before exposing the
// DLMS payload. A partial datagram never reports a complete frame.
func getCoAPData(conf *settings.GXDLMSSettings, reply *types.GXByteBuffer, data *GXReplyData) error {
	if reply.Available() < 4 {
		data.SetIsComplete(false)
		return nil
	}
	first, err := reply.Uint8()
	if err != nil {
		return err
	}
	if first>>6 != 1 || first&15 > 8 {
		return fmt.Errorf("invalid CoAP header")
	}
	code, err := reply.Uint8()
	if err != nil {
		return err
	}
	id, err := reply.Uint16()
	if err != nil {
		return err
	}
	length := int(first & 15)
	if reply.Available() < length {
		data.SetIsComplete(false)
		return nil
	}
	if conf.Coap == nil {
		conf.Coap = &settings.GXCoAPSettings{}
	}
	c := conf.Coap
	c.Reset()
	c.Version = 1
	c.Type = constants.CoAPType((first >> 4) & 3)
	c.Class = constants.CoAPClass(code >> 5)
	c.MessageId = id
	switch c.Class {
	case constants.CoAPClassMethod:
		c.Method = constants.CoAPMethod(code & 31)
	case constants.CoAPClassSuccess:
		c.Success = constants.CoAPSuccess(code & 31)
	case constants.CoAPClassClientError:
		c.ClientError = constants.CoAPClientError(code & 31)
	case constants.CoAPClassServerError:
		c.ServerError = constants.CoAPServerError(code & 31)
	case constants.CoAPClassSignaling:
		c.Signaling = constants.CoAPSignaling(code & 31)
	}
	for i := 0; i < length; i++ {
		b, err := reply.Uint8()
		if err != nil {
			return err
		}
		c.Token = c.Token<<8 | uint64(b)
	}
	extended := func(value byte) (int, error) {
		switch value {
		case 13:
			b, err := reply.Uint8()
			return int(b) + 13, err
		case 14:
			v, err := reply.Uint16()
			return int(v) + 269, err
		case 15:
			return 0, fmt.Errorf("invalid CoAP option extension")
		default:
			return int(value), nil
		}
	}
	number := 0
	for reply.Available() > 0 {
		header, err := reply.Uint8()
		if err != nil {
			return err
		}
		if header == 0xff {
			if reply.Available() == 0 {
				return fmt.Errorf("empty CoAP payload marker")
			}
			break
		}
		delta, err := extended(header >> 4)
		if err != nil {
			return err
		}
		size, err := extended(header & 15)
		if err != nil {
			return err
		}
		number += delta
		if number > 65535 || size > reply.Available() {
			return fmt.Errorf("truncated CoAP option")
		}
		value := make([]byte, size)
		if err = reply.Get(value); err != nil {
			return err
		}
		var numeric uint64
		for _, b := range value {
			numeric = numeric<<8 | uint64(b)
		}
		switch number {
		case 3:
			c.Host = string(value)
		case 5:
			c.IfNoneMatch = enums.CoAPContentType(numeric)
		case 7:
			c.Port = uint16(numeric)
		case 11:
			c.Path = strings.Trim(c.Path+"/"+string(value), "/")
		case 12:
			c.ContentFormat = enums.CoAPContentType(numeric)
		case 14:
			c.MaxAge = uint16(numeric)
		case 23, 27:
			if size > 3 || numeric&7 == 7 {
				return fmt.Errorf("invalid CoAP block option")
			}
			c.HasBlock = true
			c.BlockNumber = uint32(numeric >> 4)
			c.BlockSize = 1 << ((numeric & 7) + 4)
			if numeric&8 != 0 {
				data.moreData |= enums.RequestTypesFrame
			}
		default:
			c.Options[uint16(number)] = value
		}
	}
	data.PacketLength = reply.Size()
	data.SetIsComplete(true)
	return nil
}
