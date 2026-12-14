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
)

// GXDLMSPrimeNbOfdmPlcMacCounters represents PRIME NB OFDM PLC MAC counters.
type GXDLMSPrimeNbOfdmPlcMacCounters struct {
	GXDLMSObject
	TxDataPktCount  uint32
	RxDataPktCount  uint32
	TxCtrlPktCount  uint32
	RxCtrlPktCount  uint32
	CsmaFailCount   uint32
	CsmaChBusyCount uint32
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSPrimeNbOfdmPlcMacCounters) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// Invoke executes the reference server action or reports denied access.
func (g *GXDLMSPrimeNbOfdmPlcMacCounters) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	if e.Index == 1 {
		g.TxDataPktCount, g.RxDataPktCount, g.TxCtrlPktCount, g.RxCtrlPktCount, g.CsmaFailCount, g.CsmaChBusyCount = 0, 0, 0, 0, 0, 0
	} else {
		e.Error = enums.ErrorCodeReadWriteDenied
	}
	return nil, nil
}

// GetAttributeIndexToRead selects attributes using the reference read rules.
func (g *GXDLMSPrimeNbOfdmPlcMacCounters) GetAttributeIndexToRead(all bool) []int {
	var attributes []int
	if all || g.LogicalName() == "" {
		attributes = append(attributes, 1)
	}
	for i := 2; i <= 7; i++ {
		if all || g.CanRead(i) {
			attributes = append(attributes, i)
		}
	}
	return attributes
}

// GetNames returns localized attribute labels with English fallback.
func (g *GXDLMSPrimeNbOfdmPlcMacCounters) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemPlcLegacyTxDataPktCount", "CosemPlcLegacyRxDataPktCount", "CosemPlcLegacyTxCtrlPktCount", "CosemPlcLegacyRxCtrlPktCount", "CosemPlcLegacyCsmaFailCount", "CosemPlcLegacyCsmaChBusyCount")
}

// GetMethodNames returns localized method labels with English fallback.
func (g *GXDLMSPrimeNbOfdmPlcMacCounters) GetMethodNames() []string {
	return cosemNames(&g.GXDLMSObject, "CosemPlcLegacyReset")
}

// GetAttributeCount returns the number of attributes in class version zero.
func (g *GXDLMSPrimeNbOfdmPlcMacCounters) GetAttributeCount() int { return 7 }

// GetMethodCount returns the number of actions in class version zero.
func (g *GXDLMSPrimeNbOfdmPlcMacCounters) GetMethodCount() int { return 1 }

// GetDataType returns the attribute wire type or ErrInvalidAttributeIndex.
func (g *GXDLMSPrimeNbOfdmPlcMacCounters) GetDataType(index int) (enums.DataType, error) {
	if index == 1 {
		return enums.DataTypeOctetString, nil
	}
	if index >= 2 && index <= 7 {
		return enums.DataTypeUint32, nil
	}
	return 0, dlmserrors.ErrInvalidAttributeIndex
}

// GetValue reads a scalar or a complete A-XDR composite value.
func (g *GXDLMSPrimeNbOfdmPlcMacCounters) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	dt, _ := g.GetDataType(int(e.Index))
	e.ByteArray = dt == enums.DataTypeArray || dt == enums.DataTypeStructure

	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		return g.TxDataPktCount, nil
	case 3:
		return g.RxDataPktCount, nil
	case 4:
		return g.TxCtrlPktCount, nil
	case 5:
		return g.RxCtrlPktCount, nil
	case 6:
		return g.CsmaFailCount, nil
	case 7:
		return g.CsmaChBusyCount, nil
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, nil
	}
}
func (g *GXDLMSPrimeNbOfdmPlcMacCounters) setLegacyValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	switch e.Index {
	case 1:
		ln, err := helpers.ToLogicalName(e.Value)
		if err != nil {
			e.Error = enums.ErrorCodeReadWriteDenied
			return err
		}
		return g.SetLogicalName(ln)
	case 2:
		v, err := plcU32(e.Value)
		if err != nil {
			return err
		}
		g.TxDataPktCount = v
	case 3:
		v, err := plcU32(e.Value)
		if err != nil {
			return err
		}
		g.RxDataPktCount = v
	case 4:
		v, err := plcU32(e.Value)
		if err != nil {
			return err
		}
		g.TxCtrlPktCount = v
	case 5:
		v, err := plcU32(e.Value)
		if err != nil {
			return err
		}
		g.RxCtrlPktCount = v
	case 6:
		v, err := plcU32(e.Value)
		if err != nil {
			return err
		}
		g.CsmaFailCount = v
	case 7:
		v, err := plcU32(e.Value)
		if err != nil {
			return err
		}
		g.CsmaChBusyCount = v
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
	}
	return nil
}

// Load loads the reference XML fields and returns parsing errors.
func (g *GXDLMSPrimeNbOfdmPlcMacCounters) Load(reader *GXXmlReader) error {
	var err error
	g.TxDataPktCount, err = plcLegacyReadU32(reader, "TxDataPktCount", 0)
	if err != nil {
		return err
	}
	g.RxDataPktCount, err = plcLegacyReadU32(reader, "RxDataPktCount", 0)
	if err != nil {
		return err
	}
	g.TxCtrlPktCount, err = plcLegacyReadU32(reader, "TxCtrlPktCount", 0)
	if err != nil {
		return err
	}
	g.RxCtrlPktCount, err = plcLegacyReadU32(reader, "RxCtrlPktCount", 0)
	if err != nil {
		return err
	}
	g.CsmaFailCount, err = plcLegacyReadU32(reader, "CsmaFailCount", 0)
	if err != nil {
		return err
	}
	g.CsmaChBusyCount, err = plcLegacyReadU32(reader, "CsmaChBusyCount", 0)
	return err
}

// Save writes the reference XML fields and returns writer errors.
func (g *GXDLMSPrimeNbOfdmPlcMacCounters) Save(writer *GXXmlWriter) error {
	if err := writer.WriteElementString("TxDataPktCount", g.TxDataPktCount); err != nil {
		return err
	}
	if err := writer.WriteElementString("RxDataPktCount", g.RxDataPktCount); err != nil {
		return err
	}
	if err := writer.WriteElementString("TxCtrlPktCount", g.TxCtrlPktCount); err != nil {
		return err
	}
	if err := writer.WriteElementString("RxCtrlPktCount", g.RxCtrlPktCount); err != nil {
		return err
	}
	if err := writer.WriteElementString("CsmaFailCount", g.CsmaFailCount); err != nil {
		return err
	}
	return writer.WriteElementString("CsmaChBusyCount", g.CsmaChBusyCount)
}

// PostLoad completes loading this self-contained object.
func (g *GXDLMSPrimeNbOfdmPlcMacCounters) PostLoad(reader *GXXmlReader) error { return nil }

// GetValues returns the current typed attributes in protocol order.
func (g *GXDLMSPrimeNbOfdmPlcMacCounters) GetValues() []any {
	return []any{g.LogicalName(), g.TxDataPktCount, g.RxDataPktCount, g.TxCtrlPktCount, g.RxCtrlPktCount, g.CsmaFailCount, g.CsmaChBusyCount}
}

// Reset builds the reference reset action request.
func (g *GXDLMSPrimeNbOfdmPlcMacCounters) Reset(client IGXDLMSClient) ([][]byte, error) {
	return client.Method(g, 1, int8(0), enums.DataTypeInt8)
}

// NewGXDLMSPrimeNbOfdmPlcMacCounters validates the logical name and creates the reference class defaults.
func NewGXDLMSPrimeNbOfdmPlcMacCounters(ln string, sn int16) (*GXDLMSPrimeNbOfdmPlcMacCounters, error) {
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSPrimeNbOfdmPlcMacCounters{GXDLMSObject: GXDLMSObject{objectType: enums.ObjectTypePrimeNbOfdmPlcMacCounters, logicalName: ln, ShortName: sn}}, nil
}

// SetValue validates the complete decoded value before replacing an attribute.
// Unsupported indexes set ReadWriteDenied; malformed values set UnmatchedType.
func (g *GXDLMSPrimeNbOfdmPlcMacCounters) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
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
func (g *GXDLMSPrimeNbOfdmPlcMacCounters) GetMaxSupportedVersion() int { return 0 }
