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
	"strconv"

	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/types"
)

// GXxDLMSContextType holds the association's negotiated conformance and PDU limits.
type GXxDLMSContextType struct {
	// Conformance contains the negotiated services.
	Conformance enums.Conformance

	// MaxReceivePduSize is the receive PDU limit, or zero when unspecified.
	MaxReceivePduSize uint16

	// MaxSendPduSize is the transmit PDU limit, or zero when unspecified.
	MaxSendPduSize uint16

	// DlmsVersionNumber is the xDLMS protocol version, normally six.
	DlmsVersionNumber uint8

	// QualityOfService contains the negotiated quality of service.
	QualityOfService int8

	// CypheringInfo contains the optional ciphering information octets.
	CypheringInfo []byte
}

// NewGXxDLMSContextType returns an unspecified xDLMS context with protocol version six.
func NewGXxDLMSContextType() *GXxDLMSContextType {
	return &GXxDLMSContextType{DlmsVersionNumber: 6}
}

// String returns string presentation of GXxDLMSContextType struct.
func (g *GXxDLMSContextType) String() string {
	return g.Conformance.String() + " " + strconv.Itoa(int(g.MaxReceivePduSize)) + " " + strconv.Itoa(int(g.MaxSendPduSize)) + " " + strconv.Itoa(int(g.DlmsVersionNumber)) + " " + strconv.Itoa(int(g.QualityOfService)) + " " + types.ToHex(g.CypheringInfo, true)
}
