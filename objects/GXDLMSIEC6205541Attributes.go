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

// GXDLMSMeterPrimaryAccountNumber contains meter PAN information.
type GXDLMSMeterPrimaryAccountNumber struct {
	IssuerId               uint32
	DecoderReferenceNumber uint64
	PanCheckDigit          uint8
}

// GXDLMSIec6205541Attributes represents the corresponding COSEM account or register interface.
type GXDLMSIec6205541Attributes struct {
	GXDLMSObject
	// MeterPan stores the MeterPan protocol attribute.
	MeterPan GXDLMSMeterPrimaryAccountNumber
	// Commodity stores the Commodity protocol attribute.
	Commodity string
	// TokenCarrierTypes stores the TokenCarrierTypes protocol attribute.
	TokenCarrierTypes []byte
	// EncryptionAlgorithm stores the EncryptionAlgorithm protocol attribute.
	EncryptionAlgorithm uint8
	// SupplyGroupCode stores the SupplyGroupCode protocol attribute.
	SupplyGroupCode uint32
	// TariffIndex stores the TariffIndex protocol attribute.
	TariffIndex uint8
	// KeyRevisionNumber stores the KeyRevisionNumber protocol attribute.
	KeyRevisionNumber uint8
	// KeyType stores the KeyType protocol attribute.
	KeyType uint8
	// KeyExpiryNumber stores the KeyExpiryNumber protocol attribute.
	KeyExpiryNumber uint8
	// KctSupported stores the KctSupported protocol attribute.
	KctSupported uint8
	// StsCertificate stores the StsCertificate protocol attribute.
	StsCertificate string
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSIec6205541Attributes) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// Invoke executes supported server actions and reports protocol errors.
func (g *GXDLMSIec6205541Attributes) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// GetAttributeIndexToRead returns readable attributes in their required read order.
func (g *GXDLMSIec6205541Attributes) GetAttributeIndexToRead(all bool) []int {
	var a []int
	if all || g.LogicalName() == "" {
		a = append(a, 1)
	}
	for i := 2; i <= 12; i++ {
		if all || g.CanRead(i) {
			a = append(a, i)
		}
	}
	return a
}

// GetNames returns localized attribute labels.
func (g *GXDLMSIec6205541Attributes) GetNames() []string {
	return cosemNames(g.Base(), "LogicalNameTxt", "CosemAccountRegisterMeterPan", "CosemAccountRegisterCommodity", "CosemAccountRegisterTokenCarrierTypes", "CosemAccountRegisterEncryptionAlgorithm", "CosemAccountRegisterSupplyGroupCode", "CosemAccountRegisterTariffIndex", "CosemAccountRegisterKeyRevisionNumber", "CosemAccountRegisterKeyType", "CosemAccountRegisterKeyExpiryNumber", "CosemAccountRegisterKctSupported", "CosemAccountRegisterStsCertificate")
}

// GetMethodNames returns the method labels; this interface exposes no methods.
func (g *GXDLMSIec6205541Attributes) GetMethodNames() []string { return cosemNames(g.Base()) }

// GetAttributeCount returns the COSEM attribute count.
func (g *GXDLMSIec6205541Attributes) GetAttributeCount() int { return 12 }

// GetMethodCount returns zero because this interface exposes no methods.
func (g *GXDLMSIec6205541Attributes) GetMethodCount() int { return 0 }

// GetDataType returns the wire type or an invalid-index error.
func (g *GXDLMSIec6205541Attributes) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1:
		return enums.DataTypeOctetString, nil
	case 2:
		return enums.DataTypeStructure, nil
	case 3, 12:
		return enums.DataTypeString, nil
	case 4:
		return enums.DataTypeArray, nil
	case 5, 7, 8, 9, 10, 11:
		return enums.DataTypeUint8, nil
	case 6:
		return enums.DataTypeUint32, nil
	default:
		return 0, dlmserrors.ErrInvalidAttributeIndex
	}
}

// GetValue returns a value in its COSEM protocol representation.
func (g *GXDLMSIec6205541Attributes) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		bb := types.NewGXByteBuffer()
		if err := bb.SetUint8(uint8(enums.DataTypeStructure)); err != nil {
			return nil, err
		}
		if err := bb.SetUint8(3); err != nil {
			return nil, err
		}
		if err := internal.SetData(settings, bb, enums.DataTypeUint32, g.MeterPan.IssuerId); err != nil {
			return nil, err
		}
		if err := internal.SetData(settings, bb, enums.DataTypeUint64, g.MeterPan.DecoderReferenceNumber); err != nil {
			return nil, err
		}
		if err := internal.SetData(settings, bb, enums.DataTypeUint8, g.MeterPan.PanCheckDigit); err != nil {
			return nil, err
		}
		return bb.Array(), nil
	case 3:
		return g.Commodity, nil
	case 4:
		bb := types.NewGXByteBuffer()
		if err := bb.SetUint8(uint8(enums.DataTypeArray)); err != nil {
			return nil, err
		}
		if err := types.SetObjectCount(len(g.TokenCarrierTypes), bb); err != nil {
			return nil, err
		}
		for _, it := range g.TokenCarrierTypes {
			if err := internal.SetData(settings, bb, enums.DataTypeUint8, it); err != nil {
				return nil, err
			}
		}
		return bb.Array(), nil
	case 5:
		return g.EncryptionAlgorithm, nil
	case 6:
		return g.SupplyGroupCode, nil
	case 7:
		return g.TariffIndex, nil
	case 8:
		return g.KeyRevisionNumber, nil
	case 9:
		return g.KeyType, nil
	case 10:
		return g.KeyExpiryNumber, nil
	case 11:
		return g.KctSupported, nil
	case 12:
		return g.StsCertificate, nil
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, nil
	}
}

// SetValue validates a complete protocol value before updating object state.
func (g *GXDLMSIec6205541Attributes) SetValue(conf *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	err := g.setAccountRegisterValue(conf, e)
	if err != nil && e.Error == enums.ErrorCodeOk {
		e.Error = enums.ErrorCodeUnmatchedType
	}
	return err
}
func (g *GXDLMSIec6205541Attributes) setAccountRegisterValue(conf *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	switch e.Index {
	case 1:
		return cosemSetLogicalName(g.Base(), e)
	case 2:
		if e.Value == nil {
			g.MeterPan = GXDLMSMeterPrimaryAccountNumber{}
			return nil
		}
		f, err := cosemStructure(e.Value, 3)
		if err != nil {
			return err
		}
		issuer, err := cosemUint(f[0], 32)
		if err != nil {
			return err
		}
		decoder, err := cosemUint(f[1], 64)
		if err != nil {
			return err
		}
		check, err := cosemUint(f[2], 8)
		if err != nil {
			return err
		}
		g.MeterPan = GXDLMSMeterPrimaryAccountNumber{IssuerId: uint32(issuer), DecoderReferenceNumber: decoder, PanCheckDigit: uint8(check)}
	case 3, 12:
		var text string
		switch v := e.Value.(type) {
		case nil:
		case string:
			text = v
		case []byte:
			text = string(v)
		default:
			return enums.ErrorCodeUnmatchedType
		}
		if e.Index == 3 {
			g.Commodity = text
		} else {
			g.StsCertificate = text
		}
	case 4:
		rows, err := cosemArray(e.Value)
		if err != nil {
			return err
		}
		items := make([]byte, len(rows))
		for i, row := range rows {
			n, err := cosemUint(row, 8)
			if err != nil {
				return err
			}
			items[i] = byte(n)
		}
		g.TokenCarrierTypes = items
	case 5:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			return err
		}
		g.EncryptionAlgorithm = uint8(v)
	case 7:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			return err
		}
		g.TariffIndex = uint8(v)
	case 8:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			return err
		}
		g.KeyRevisionNumber = uint8(v)
	case 9:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			return err
		}
		g.KeyType = uint8(v)
	case 10:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			return err
		}
		g.KeyExpiryNumber = uint8(v)
	case 11:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			return err
		}
		g.KctSupported = uint8(v)
	case 6:
		v, err := cosemUint(e.Value, 32)
		if err != nil {
			return err
		}
		g.SupplyGroupCode = uint32(v)
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return enums.ErrorCodeReadWriteDenied
	}
	return nil
}

// Load restores the reference-compatible XML fields.
func (g *GXDLMSIec6205541Attributes) Load(reader *GXXmlReader) error {
	var err error
	g.MeterPan.IssuerId, err = reader.ReadElementContentAsUInt32("IssuerId", 0)
	if err != nil {
		return err
	}
	g.MeterPan.DecoderReferenceNumber, err = reader.ReadElementContentAsULong("DecoderReferenceNumber", 0)
	if err != nil {
		return err
	}
	g.MeterPan.PanCheckDigit, err = reader.ReadElementContentAsUInt8("PanCheckDigit", 0)
	if err != nil {
		return err
	}
	g.Commodity, err = reader.ReadElementContentAsString("Commodity", "")
	if err != nil {
		return err
	}
	g.TokenCarrierTypes = g.TokenCarrierTypes[:0]
	ok, err := reader.IsStartElementNamed("TokenCarrierTypes", true)
	if err != nil {
		return err
	}
	if ok {
		for {
			ok, err = reader.IsStartElementNamed("Value", false)
			if err != nil {
				return err
			}
			if !ok {
				break
			}
			v, err := reader.ReadElementContentAsUInt8("Value", 0)
			if err != nil {
				return err
			}
			g.TokenCarrierTypes = append(g.TokenCarrierTypes, v)
		}
		if err = reader.ReadEndElement("TokenCarrierTypes"); err != nil {
			return err
		}
	}
	g.EncryptionAlgorithm, err = reader.ReadElementContentAsUInt8("EncryptionAlgorithm", 0)
	if err != nil {
		return err
	}
	g.SupplyGroupCode, err = reader.ReadElementContentAsUInt32("SupplyGroupCode", 0)
	if err != nil {
		return err
	}
	g.TariffIndex, err = reader.ReadElementContentAsUInt8("TariffIndex", 0)
	if err != nil {
		return err
	}
	g.KeyRevisionNumber, err = reader.ReadElementContentAsUInt8("KeyRevisionNumber", 0)
	if err != nil {
		return err
	}
	g.KeyType, err = reader.ReadElementContentAsUInt8("KeyType", 0)
	if err != nil {
		return err
	}
	g.KeyExpiryNumber, err = reader.ReadElementContentAsUInt8("KeyExpiryNumber", 0)
	if err != nil {
		return err
	}
	g.KctSupported, err = reader.ReadElementContentAsUInt8("KctSupported", 0)
	if err != nil {
		return err
	}
	g.StsCertificate, err = reader.ReadElementContentAsString("StsCertificate", "")
	return err
}

// Save writes the reference-compatible XML fields.
func (g *GXDLMSIec6205541Attributes) Save(writer *GXXmlWriter) error {
	if err := writer.WriteElementString("IssuerId", g.MeterPan.IssuerId); err != nil {
		return err
	}
	if err := writer.WriteElementString("DecoderReferenceNumber", g.MeterPan.DecoderReferenceNumber); err != nil {
		return err
	}
	if err := writer.WriteElementString("PanCheckDigit", g.MeterPan.PanCheckDigit); err != nil {
		return err
	}
	if err := writer.WriteElementString("Commodity", g.Commodity); err != nil {
		return err
	}
	if err := writer.WriteStartElement("TokenCarrierTypes"); err != nil {
		return err
	}
	for _, it := range g.TokenCarrierTypes {
		if err := writer.WriteElementString("Value", it); err != nil {
			return err
		}
	}
	if err := writer.WriteEndElement(); err != nil {
		return err
	}
	if err := writer.WriteElementString("EncryptionAlgorithm", g.EncryptionAlgorithm); err != nil {
		return err
	}
	if err := writer.WriteElementString("SupplyGroupCode", g.SupplyGroupCode); err != nil {
		return err
	}
	if err := writer.WriteElementString("TariffIndex", g.TariffIndex); err != nil {
		return err
	}
	if err := writer.WriteElementString("KeyRevisionNumber", g.KeyRevisionNumber); err != nil {
		return err
	}
	if err := writer.WriteElementString("KeyType", g.KeyType); err != nil {
		return err
	}
	if err := writer.WriteElementString("KeyExpiryNumber", g.KeyExpiryNumber); err != nil {
		return err
	}
	if err := writer.WriteElementString("KctSupported", g.KctSupported); err != nil {
		return err
	}
	return writer.WriteElementString("StsCertificate", g.StsCertificate)
}

// PostLoad resolves references after XML loading.
func (g *GXDLMSIec6205541Attributes) PostLoad(reader *GXXmlReader) error { return nil }

// GetValues returns the current attributes in protocol order.
func (g *GXDLMSIec6205541Attributes) GetValues() []any {
	return []any{
		g.LogicalName(),
		g.MeterPan,
		g.Commodity,
		g.TokenCarrierTypes,
		g.EncryptionAlgorithm,
		g.SupplyGroupCode,
		g.TariffIndex,
		g.KeyRevisionNumber,
		g.KeyType,
		g.KeyExpiryNumber,
		g.KctSupported,
		g.StsCertificate,
	}
}

// NewGXDLMSIec6205541Attributes creates a new IEC 62055-41 attributes object instance.
func NewGXDLMSIec6205541Attributes(ln string, sn int16) (*GXDLMSIec6205541Attributes, error) {
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSIec6205541Attributes{
		GXDLMSObject: GXDLMSObject{
			objectType:  enums.ObjectTypeIEC6205541Attributes,
			logicalName: ln,
			ShortName:   sn,
		},
		TokenCarrierTypes: make([]byte, 0),
	}, nil
}

// GetMaxSupportedVersion returns the supported COSEM class version.
func (g *GXDLMSIec6205541Attributes) GetMaxSupportedVersion() int { return 0 }
