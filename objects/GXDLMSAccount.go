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
	"time"

	"github.com/Gurux/gxdlms-go/dlmserrors"
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
)

// GXDLMSAccount represents the corresponding COSEM account or register interface.
type GXDLMSAccount struct {
	GXDLMSObject
	// PaymentMode payment mode.
	// Online help:
	// https://www.gurux.fi/Gurux.DLMS.Objects.GXDLMSAccount
	PaymentMode enums.PaymentMode

	// AccountStatus account status.
	// Online help:
	// https://www.gurux.fi/Gurux.DLMS.Objects.GXDLMSAccount
	AccountStatus enums.AccountStatus

	// CurrentCreditInUse index into the credit reference list indicating which Credit object is In use
	// Online help:
	// https://www.gurux.fi/Gurux.DLMS.Objects.GXDLMSAccount
	CurrentCreditInUse uint8

	// CurrentCreditStatus current credit status.
	// Online help:
	// https://www.gurux.fi/Gurux.DLMS.Objects.GXDLMSAccount
	CurrentCreditStatus enums.AccountCreditStatus

	// AvailableCredit the available_credit attribute is the sum of the positive current credit amount values in the instances of the Credit class.
	// Online help:
	// https://www.gurux.fi/Gurux.DLMS.Objects.GXDLMSAccount
	AvailableCredit int32

	// AmountToClear amount to clear.
	// Online help:
	// https://www.gurux.fi/Gurux.DLMS.Objects.GXDLMSAccount
	AmountToClear int32

	// ClearanceThreshold conjunction with the amount to clear, and is included in the description of that attribute.
	// Online help:
	// https://www.gurux.fi/Gurux.DLMS.Objects.GXDLMSAccount
	ClearanceThreshold int32

	// AggregatedDebt simple sum of total_amount_remaining of all the Charge objects which are listed in the Account object.
	// Online help:
	// https://www.gurux.fi/Gurux.DLMS.Objects.GXDLMSAccount
	AggregatedDebt int32

	// CreditReferences credit references.
	// Online help:
	// https://www.gurux.fi/Gurux.DLMS.Objects.GXDLMSAccount
	CreditReferences []string

	// ChargeReferences charge references.
	// Online help:
	// https://www.gurux.fi/Gurux.DLMS.Objects.GXDLMSAccount
	ChargeReferences []string

	// CreditChargeConfigurations credit charge configurations
	// Online help:
	// https://www.gurux.fi/Gurux.DLMS.Objects.GXDLMSAccount
	CreditChargeConfigurations []GXCreditChargeConfiguration

	// TokenGatewayConfigurations token gateway configurations.
	// Online help:
	// https://www.gurux.fi/Gurux.DLMS.Objects.GXDLMSAccount
	TokenGatewayConfigurations []GXTokenGatewayConfiguration

	// AccountActivationTime account activation time.
	// Online help:
	// https://www.gurux.fi/Gurux.DLMS.Objects.GXDLMSAccount
	AccountActivationTime types.GXDateTime

	// AccountClosureTime account closure time.
	// Online help:
	// https://www.gurux.fi/Gurux.DLMS.Objects.GXDLMSAccount
	AccountClosureTime types.GXDateTime

	// Currency currency settings.
	// Online help:
	// https://www.gurux.fi/Gurux.DLMS.Objects.GXDLMSAccount
	Currency GXCurrency

	// LowCreditThreshold low credit threshold.
	// Online help:
	// https://www.gurux.fi/Gurux.DLMS.Objects.GXDLMSAccount
	LowCreditThreshold int32

	// NextCreditAvailableThreshold next credit available threshold.
	// Online help:
	// https://www.gurux.fi/Gurux.DLMS.Objects.GXDLMSAccount
	NextCreditAvailableThreshold int32

	// MaxProvision max provision.
	// Online help:
	// https://www.gurux.fi/Gurux.DLMS.Objects.GXDLMSAccount
	MaxProvision uint16

	// MaxProvisionPeriod online help:
	// https://www.gurux.fi/Gurux.DLMS.Objects.GXDLMSAccount
	MaxProvisionPeriod int32
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSAccount) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// Invoke returns the invokes method.
//
// Parameters:
//
//	settings: DLMS settings.
//	e: Invoke parameters.
func (g *GXDLMSAccount) Invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	switch e.Index {
	case 1:
		g.AccountStatus = enums.AccountStatusAccountActive
		g.AccountActivationTime = types.GXDateTime{Value: time.Now()}
	case 2:
		g.AccountStatus = enums.AccountStatusAccountClosed
		g.AccountClosureTime = types.GXDateTime{Value: time.Now()}
	case 3:
		//Meter must handle this.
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
func (g *GXDLMSAccount) GetAttributeIndexToRead(all bool) []int {
	var attributes []int
	// LN is static and read only once.
	if all || g.LogicalName() == "" {
		attributes = append(attributes, 1)
	}
	// PaymentMode, AccountStatus
	if all || g.CanRead(2) {
		attributes = append(attributes, 2)
	}
	// CurrentCreditInUse
	if all || g.CanRead(3) {
		attributes = append(attributes, 3)
	}
	// CurrentCreditStatus
	if all || g.CanRead(4) {
		attributes = append(attributes, 4)
	}
	// AvailableCredit
	if all || g.CanRead(5) {
		attributes = append(attributes, 5)
	}
	// AmountToClear
	if all || g.CanRead(6) {
		attributes = append(attributes, 6)
	}
	// ClearanceThreshold
	if all || g.CanRead(7) {
		attributes = append(attributes, 7)
	}
	// AggregatedDebt
	if all || g.CanRead(8) {
		attributes = append(attributes, 8)
	}
	// CreditReferences
	if all || g.CanRead(9) {
		attributes = append(attributes, 9)
	}
	// ChargeReferences
	if all || g.CanRead(10) {
		attributes = append(attributes, 10)
	}
	// CreditChargeConfigurations
	if all || g.CanRead(11) {
		attributes = append(attributes, 11)
	}
	// TokenGatewayConfigurations
	if all || g.CanRead(12) {
		attributes = append(attributes, 12)
	}
	// AccountActivationTime
	if all || g.CanRead(13) {
		attributes = append(attributes, 13)
	}
	// AccountClosureTime
	if all || g.CanRead(14) {
		attributes = append(attributes, 14)
	}
	// Currency
	if all || g.CanRead(15) {
		attributes = append(attributes, 15)
	}
	// LowCreditThreshold
	if all || g.CanRead(16) {
		attributes = append(attributes, 16)
	}
	// NextCreditAvailableThreshold
	if all || g.CanRead(17) {
		attributes = append(attributes, 17)
	}
	// MaxProvision
	if all || g.CanRead(18) {
		attributes = append(attributes, 18)
	}
	// MaxProvisionPeriod
	if all || g.CanRead(19) {
		attributes = append(attributes, 19)
	}
	return attributes
}

// GetNames returns the names of attribute indexes.
func (g *GXDLMSAccount) GetNames() []string {
	return cosemNames(g.Base(), "LogicalNameTxt", "CosemAccountRegisterPaymentmode", "CosemAccountRegisterCurrentcreditinuse", "CosemAccountRegisterCurrentcreditstatus", "CosemAccountRegisterAvailablecredit", "CosemAccountRegisterAmounttoclear", "CosemAccountRegisterClearancethreshold", "CosemAccountRegisterAggregateddebt", "CosemAccountRegisterCreditreferences", "CosemAccountRegisterChargereferences", "CosemAccountRegisterCreditchargeconfigurations", "CosemAccountRegisterTokengatewayconfigurations", "CosemAccountRegisterAccountactivationtime", "CosemAccountRegisterAccountclosuretime", "CosemAccountRegisterCurrency", "CosemAccountRegisterLowcreditthreshold", "CosemAccountRegisterNextcreditavailablethreshold", "CosemAccountRegisterMaxprovision", "CosemAccountRegisterMaxprovisionperiod")
}

// GetMethodNames returns the names of method indexes.
func (g *GXDLMSAccount) GetMethodNames() []string {
	return cosemNames(g.Base(), "CosemAccountRegisterActivateaccount", "CosemAccountRegisterCloseaccount", "CosemAccountRegisterResetaccount")
}

// GetAttributeCount returns the amount of attributes.
//
// Returns:
//
//	Count of attributes.
func (g *GXDLMSAccount) GetAttributeCount() int {
	return 19
}

// GetMethodCount returns the amount of methods.
func (g *GXDLMSAccount) GetMethodCount() int {
	return 3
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
func (g *GXDLMSAccount) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		data := types.NewGXByteBuffer()
		if err := data.SetUint8(uint8(enums.DataTypeStructure)); err != nil {
			return nil, err
		}
		if err := data.SetUint8(2); err != nil {
			return nil, err
		}
		if err := internal.SetData(settings, data, enums.DataTypeEnum, uint8(g.PaymentMode)); err != nil {
			return nil, err
		}
		if err := internal.SetData(settings, data, enums.DataTypeEnum, uint8(g.AccountStatus)); err != nil {
			return nil, err
		}
		return data.Array(), nil
	case 3:
		return g.CurrentCreditInUse, nil
	case 4:
		bs, err := types.NewGXBitStringFromInteger(int(g.CurrentCreditStatus), 8)
		if err != nil {
			return nil, err
		}
		return *bs, nil
	case 5:
		return g.AvailableCredit, nil
	case 6:
		return g.AmountToClear, nil
	case 7:
		return g.ClearanceThreshold, nil
	case 8:
		return g.AggregatedDebt, nil
	case 9:
		data := types.NewGXByteBuffer()
		if err := data.SetUint8(uint8(enums.DataTypeArray)); err != nil {
			return nil, err
		}
		if err := types.SetObjectCount(len(g.CreditReferences), data); err != nil {
			return nil, err
		}
		for _, it := range g.CreditReferences {
			ln, err := helpers.LogicalNameToBytes(it)
			if err != nil {
				return nil, err
			}
			if err = internal.SetData(settings, data, enums.DataTypeOctetString, ln); err != nil {
				return nil, err
			}
		}
		return data.Array(), nil
	case 10:
		data := types.NewGXByteBuffer()
		if err := data.SetUint8(uint8(enums.DataTypeArray)); err != nil {
			return nil, err
		}
		if err := types.SetObjectCount(len(g.ChargeReferences), data); err != nil {
			return nil, err
		}
		for _, it := range g.ChargeReferences {
			ln, err := helpers.LogicalNameToBytes(it)
			if err != nil {
				return nil, err
			}
			if err = internal.SetData(settings, data, enums.DataTypeOctetString, ln); err != nil {
				return nil, err
			}
		}
		return data.Array(), nil
	case 11:
		data := types.NewGXByteBuffer()
		if err := data.SetUint8(uint8(enums.DataTypeArray)); err != nil {
			return nil, err
		}
		if err := types.SetObjectCount(len(g.CreditChargeConfigurations), data); err != nil {
			return nil, err
		}
		for _, it := range g.CreditChargeConfigurations {
			if err := data.SetUint8(uint8(enums.DataTypeStructure)); err != nil {
				return nil, err
			}
			if err := data.SetUint8(3); err != nil {
				return nil, err
			}
			creditLN, err := helpers.LogicalNameToBytes(it.CreditReference)
			if err != nil {
				return nil, err
			}
			if err = internal.SetData(settings, data, enums.DataTypeOctetString, creditLN); err != nil {
				return nil, err
			}
			chargeLN, err := helpers.LogicalNameToBytes(it.ChargeReference)
			if err != nil {
				return nil, err
			}
			if err = internal.SetData(settings, data, enums.DataTypeOctetString, chargeLN); err != nil {
				return nil, err
			}
			bs, err := types.NewGXBitStringFromInteger(int(it.CollectionConfiguration), 3)
			if err != nil {
				return nil, err
			}
			if err = internal.SetData(settings, data, enums.DataTypeBitString, bs); err != nil {
				return nil, err
			}
		}
		return data.Array(), nil
	case 12:
		data := types.NewGXByteBuffer()
		if err := data.SetUint8(uint8(enums.DataTypeArray)); err != nil {
			return nil, err
		}
		if err := types.SetObjectCount(len(g.TokenGatewayConfigurations), data); err != nil {
			return nil, err
		}
		for _, it := range g.TokenGatewayConfigurations {
			if err := data.SetUint8(uint8(enums.DataTypeStructure)); err != nil {
				return nil, err
			}
			if err := data.SetUint8(2); err != nil {
				return nil, err
			}
			creditLN, err := helpers.LogicalNameToBytes(it.CreditReference)
			if err != nil {
				return nil, err
			}
			if err = internal.SetData(settings, data, enums.DataTypeOctetString, creditLN); err != nil {
				return nil, err
			}
			if err = internal.SetData(settings, data, enums.DataTypeUint8, it.TokenProportion); err != nil {
				return nil, err
			}
		}
		return data.Array(), nil
	case 13:
		return g.AccountActivationTime, nil
	case 14:
		return g.AccountClosureTime, nil
	case 15:
		data := types.NewGXByteBuffer()
		if err := data.SetUint8(uint8(enums.DataTypeStructure)); err != nil {
			return nil, err
		}
		if err := data.SetUint8(3); err != nil {
			return nil, err
		}
		if err := internal.SetData(settings, data, enums.DataTypeStringUTF8, g.Currency.Name); err != nil {
			return nil, err
		}
		if err := internal.SetData(settings, data, enums.DataTypeInt8, g.Currency.Scale); err != nil {
			return nil, err
		}
		if err := internal.SetData(settings, data, enums.DataTypeEnum, uint8(g.Currency.Unit)); err != nil {
			return nil, err
		}
		return data.Array(), nil
	case 16:
		return g.LowCreditThreshold, nil
	case 17:
		return g.NextCreditAvailableThreshold, nil
	case 18:
		return g.MaxProvision, nil
	case 19:
		return g.MaxProvisionPeriod, nil
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, nil
	}
}

// SetValue returns the set value of given attribute.
// When raw parameter us not used example register multiplies value by scalar.
//
// Parameters:
//
//	settings: DLMS settings.
//	e: Set parameters.
func (g *GXDLMSAccount) SetValue(conf *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	err := g.setAccountRegisterValue(conf, e)
	if err != nil && e.Error == enums.ErrorCodeOk {
		e.Error = enums.ErrorCodeUnmatchedType
	}
	return err
}
func (g *GXDLMSAccount) setAccountRegisterValue(conf *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	switch e.Index {
	case 1:
		return cosemSetLogicalName(g.Base(), e)
	case 3:
		v, err := cosemUint(e.Value, 8)
		if err != nil {
			return err
		}
		g.CurrentCreditInUse = uint8(v)
	case 5:
		v, err := cosemInt(e.Value, 32)
		if err != nil {
			return err
		}
		g.AvailableCredit = int32(v)
	case 6:
		v, err := cosemInt(e.Value, 32)
		if err != nil {
			return err
		}
		g.AmountToClear = int32(v)
	case 7:
		v, err := cosemInt(e.Value, 32)
		if err != nil {
			return err
		}
		g.ClearanceThreshold = int32(v)
	case 8:
		v, err := cosemInt(e.Value, 32)
		if err != nil {
			return err
		}
		g.AggregatedDebt = int32(v)
	case 16:
		v, err := cosemInt(e.Value, 32)
		if err != nil {
			return err
		}
		g.LowCreditThreshold = int32(v)
	case 17:
		v, err := cosemInt(e.Value, 32)
		if err != nil {
			return err
		}
		g.NextCreditAvailableThreshold = int32(v)
	case 19:
		v, err := cosemInt(e.Value, 32)
		if err != nil {
			return err
		}
		g.MaxProvisionPeriod = int32(v)
	case 18:
		v, err := cosemUint(e.Value, 16)
		if err != nil {
			return err
		}
		g.MaxProvision = uint16(v)
	case 2:
		if e.Value == nil {
			g.PaymentMode = enums.PaymentModeCredit
			g.AccountStatus = enums.AccountStatusNewInactiveAccount
			return nil
		}
		f, err := cosemStructure(e.Value, 2)
		if err != nil {
			return err
		}
		mode, err := cosemUint(f[0], 8)
		if err != nil {
			return err
		}
		status, err := cosemUint(f[1], 8)
		if err != nil {
			return err
		}
		g.PaymentMode = enums.PaymentMode(mode)
		g.AccountStatus = enums.AccountStatus(status)
	case 4:
		v, err := registerAccountBits(e.Value)
		if err != nil {
			return err
		}
		g.CurrentCreditStatus = enums.AccountCreditStatus(v.ToInteger())
	case 9, 10:
		rows, err := cosemArray(e.Value)
		if err != nil {
			return err
		}
		refs := make([]string, 0, len(rows))
		for _, row := range rows {
			ln, err := helpers.ToLogicalName(row)
			if err != nil {
				return err
			}
			refs = append(refs, ln)
		}
		if e.Index == 9 {
			g.CreditReferences = refs
		} else {
			g.ChargeReferences = refs
		}
	case 11:
		rows, err := cosemArray(e.Value)
		if err != nil {
			return err
		}
		items := make([]GXCreditChargeConfiguration, 0, len(rows))
		for _, row := range rows {
			f, err := cosemStructure(row, 3)
			if err != nil {
				return err
			}
			credit, err := helpers.ToLogicalName(f[0])
			if err != nil {
				return err
			}
			charge, err := helpers.ToLogicalName(f[1])
			if err != nil {
				return err
			}
			bits, err := registerAccountBits(f[2])
			if err != nil {
				return err
			}
			items = append(items, GXCreditChargeConfiguration{CreditReference: credit, ChargeReference: charge, CollectionConfiguration: enums.CreditCollectionConfiguration(bits.ToInteger())})
		}
		g.CreditChargeConfigurations = items
	case 12:
		rows, err := cosemArray(e.Value)
		if err != nil {
			return err
		}
		items := make([]GXTokenGatewayConfiguration, 0, len(rows))
		for _, row := range rows {
			f, err := cosemStructure(row, 2)
			if err != nil {
				return err
			}
			credit, err := helpers.ToLogicalName(f[0])
			if err != nil {
				return err
			}
			proportion, err := cosemUint(f[1], 8)
			if err != nil {
				return err
			}
			items = append(items, GXTokenGatewayConfiguration{CreditReference: credit, TokenProportion: uint8(proportion)})
		}
		g.TokenGatewayConfigurations = items
	case 13, 14:
		v, err := registerAccountDate(conf, e.Value)
		if err != nil {
			return err
		}
		if e.Index == 13 {
			g.AccountActivationTime = v
		} else {
			g.AccountClosureTime = v
		}
	case 15:
		if e.Value == nil {
			g.Currency = GXCurrency{}
			return nil
		}
		f, err := cosemStructure(e.Value, 3)
		if err != nil {
			return err
		}
		var name string
		switch v := f[0].(type) {
		case string:
			name = v
		case []byte:
			name = string(v)
		default:
			return enums.ErrorCodeUnmatchedType
		}
		scale, err := cosemInt(f[1], 8)
		if err != nil {
			return err
		}
		unit, err := cosemUint(f[2], 8)
		if err != nil {
			return err
		}
		g.Currency = GXCurrency{Name: name, Scale: int8(scale), Unit: enums.Currency(unit)}
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return enums.ErrorCodeReadWriteDenied
	}
	return nil
}

// LoadReferences reads logical-name references and replaces the matching account list. The list argument is retained for API compatibility; the receiver owns the restored slice.
func (g *GXDLMSAccount) LoadReferences(reader *GXXmlReader, name string, _ []string) error {
	list := make([]string, 0)
	var err error
	if ret, err := reader.IsStartElementNamed(name, true); ret && err == nil {
		for {
			ret, err = reader.IsStartElementNamed("Item", true)
			if err != nil {
				return err
			}
			if !ret {
				break
			}
			ret, err := reader.ReadElementContentAsString("Name", "")
			if err != nil {
				return err
			}
			list = append(list, ret)
		}
		if err := reader.ReadEndElement(name); err != nil {
			return err
		}
	}
	switch name {
	case "CreditReferences":
		g.CreditReferences = list
	case "ChargeReferences":
		g.ChargeReferences = list
	}
	return err
}

// LoadCreditChargeConfigurations reads and replaces the account credit-charge configurations. The list argument is retained for compatibility; the receiver owns the restored slice.
func (g *GXDLMSAccount) LoadCreditChargeConfigurations(reader *GXXmlReader, _ []GXCreditChargeConfiguration) error {
	var err error
	list := make([]GXCreditChargeConfiguration, 0)
	if ret, err := reader.IsStartElementNamed("CreditChargeConfigurations", true); ret && err == nil {
		for {
			ret, err = reader.IsStartElementNamed("Item", true)
			if err != nil {
				return err
			}
			if !ret {
				break
			}
			it := GXCreditChargeConfiguration{}
			it.CreditReference, err = reader.ReadElementContentAsString("Credit", "")
			if err != nil {
				return err
			}
			it.ChargeReference, err = reader.ReadElementContentAsString("Charge", "")
			if err != nil {
				return err
			}
			ret, err := reader.ReadElementContentAsInt("Configuration", 0)
			if err != nil {
				return err
			}
			it.CollectionConfiguration = enums.CreditCollectionConfiguration(ret)
			list = append(list, it)
		}
		if err := reader.ReadEndElement("CreditChargeConfigurations"); err != nil {
			return err
		}
	}
	g.CreditChargeConfigurations = list
	return err
}

// LoadTokenGatewayConfigurations reads and replaces the account token-gateway configurations. The list argument is retained for compatibility; the receiver owns the restored slice.
func (g *GXDLMSAccount) LoadTokenGatewayConfigurations(reader *GXXmlReader, _ []GXTokenGatewayConfiguration) error {
	var err error
	list := make([]GXTokenGatewayConfiguration, 0)
	if ret, err := reader.IsStartElementNamed("TokenGatewayConfigurations", true); ret && err == nil {
		for {
			ret, err = reader.IsStartElementNamed("Item", true)
			if err != nil {
				return err
			}
			if !ret {
				break
			}
			it := GXTokenGatewayConfiguration{}
			it.CreditReference, err = reader.ReadElementContentAsString("Credit", "")
			if err != nil {
				return err
			}
			it.TokenProportion, err = reader.ReadElementContentAsUInt8("Token", 0)
			if err != nil {
				return err
			}
			list = append(list, it)
		}
		if err := reader.ReadEndElement("TokenGatewayConfigurations"); err != nil {
			return err
		}
	}
	g.TokenGatewayConfigurations = list
	return err
}

// Load returns the load object content from XML.
//
// Parameters:
//
//	reader: XML reader.
func (g *GXDLMSAccount) Load(reader *GXXmlReader) error {
	ret, err := reader.ReadElementContentAsInt("PaymentMode", 0)
	if err != nil {
		return err
	}
	g.PaymentMode = enums.PaymentMode(ret)
	ret, err = reader.ReadElementContentAsInt("AccountStatus", 0)
	if err != nil {
		return err
	}
	g.AccountStatus = enums.AccountStatus(ret)
	g.CurrentCreditInUse, err = reader.ReadElementContentAsUInt8("CurrentCreditInUse", 0)
	if err != nil {
		return err
	}
	ret, err = reader.ReadElementContentAsInt("CurrentCreditStatus", 0)
	if err != nil {
		return err
	}
	g.CurrentCreditStatus = enums.AccountCreditStatus(ret)
	g.AvailableCredit, err = reader.ReadElementContentAsInt32("AvailableCredit", 0)
	if err != nil {
		return err
	}
	g.AmountToClear, err = reader.ReadElementContentAsInt32("AmountToClear", 0)
	if err != nil {
		return err
	}
	g.ClearanceThreshold, err = reader.ReadElementContentAsInt32("ClearanceThreshold", 0)
	if err != nil {
		return err
	}
	g.AggregatedDebt, err = reader.ReadElementContentAsInt32("AggregatedDebt", 0)
	if err != nil {
		return err
	}
	err = g.LoadReferences(reader, "CreditReferences", g.CreditReferences)
	if err != nil {
		return err
	}
	err = g.LoadReferences(reader, "ChargeReferences", g.ChargeReferences)
	if err != nil {
		return err
	}
	err = g.LoadCreditChargeConfigurations(reader, g.CreditChargeConfigurations)
	if err != nil {
		return err
	}
	err = g.LoadTokenGatewayConfigurations(reader, g.TokenGatewayConfigurations)
	if err != nil {
		return err
	}
	g.AccountActivationTime, err = reader.ReadElementContentAsDateTime("AccountActivationTime", nil)
	if err != nil {
		return err
	}
	g.AccountClosureTime, err = reader.ReadElementContentAsDateTime("AccountClosureTime", nil)
	if err != nil {
		return err
	}
	g.Currency.Name, err = reader.ReadElementContentAsString("CurrencyName", "")
	if err != nil {
		return err
	}
	g.Currency.Scale, err = reader.ReadElementContentAsInt8("CurrencyScale", 0)
	if err != nil {
		return err
	}
	ret, err = reader.ReadElementContentAsInt("CurrencyUnit", 0)
	if err != nil {
		return err
	}
	g.Currency.Unit = enums.Currency(ret)
	g.LowCreditThreshold, err = reader.ReadElementContentAsInt32("LowCreditThreshold", 0)
	if err != nil {
		return err
	}
	g.NextCreditAvailableThreshold, err = reader.ReadElementContentAsInt32("NextCreditAvailableThreshold", 0)
	if err != nil {
		return err
	}
	g.MaxProvision, err = reader.ReadElementContentAsUInt16("MaxProvision", 0)
	if err != nil {
		return err
	}
	g.MaxProvisionPeriod, err = reader.ReadElementContentAsInt32("MaxProvisionPeriod", 0)
	return err
}

// SaveReferences writes the supplied logical-name list under the requested XML element.
func (g *GXDLMSAccount) SaveReferences(writer *GXXmlWriter, list []string, name string) error {
	var err error
	if err := writer.WriteStartElement(name); err != nil {
		return err
	}
	for _, it := range list {
		if err := writer.WriteStartElement("Item"); err != nil {
			return err
		}
		err = writer.WriteElementString("Name", it)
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
	return err
}

// SaveCreditChargeConfigurations writes the supplied credit-charge relationships in reference XML order.
func (g *GXDLMSAccount) SaveCreditChargeConfigurations(writer *GXXmlWriter, list []GXCreditChargeConfiguration) error {
	var err error
	if err := writer.WriteStartElement("CreditChargeConfigurations"); err != nil {
		return err
	}
	for _, it := range list {
		if err := writer.WriteStartElement("Item"); err != nil {
			return err
		}
		err = writer.WriteElementString("Credit", it.CreditReference)
		if err != nil {
			return err
		}
		err = writer.WriteElementString("Charge", it.ChargeReference)
		if err != nil {
			return err
		}
		err = writer.WriteElementString("Configuration", int(it.CollectionConfiguration))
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
	return err
}

// SaveTokenGatewayConfigurations writes the supplied token proportions in reference XML order.
func (g *GXDLMSAccount) SaveTokenGatewayConfigurations(writer *GXXmlWriter, list []GXTokenGatewayConfiguration) error {
	var err error
	if list != nil {
		if err := writer.WriteStartElement("TokenGatewayConfigurations"); err != nil {
			return err
		}
		for _, it := range list {
			if err := writer.WriteStartElement("Item"); err != nil {
				return err
			}
			err = writer.WriteElementString("Credit", it.CreditReference)
			if err != nil {
				return err
			}
			err = writer.WriteElementString("Token", it.TokenProportion)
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

// Save returns the save object content to XML.
//
// Parameters:
//
//	writer: XML writer.
func (g *GXDLMSAccount) Save(writer *GXXmlWriter) error {
	err := writer.WriteElementString("PaymentMode", int(g.PaymentMode))
	if err != nil {
		return err
	}
	err = writer.WriteElementString("AccountStatus", int(g.AccountStatus))
	if err != nil {
		return err
	}
	err = writer.WriteElementString("CurrentCreditInUse", g.CurrentCreditInUse)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("CurrentCreditStatus", uint8(g.CurrentCreditStatus))
	if err != nil {
		return err
	}
	err = writer.WriteElementString("AvailableCredit", g.AvailableCredit)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("AmountToClear", g.AmountToClear)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("ClearanceThreshold", g.ClearanceThreshold)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("AggregatedDebt", g.AggregatedDebt)
	if err != nil {
		return err
	}
	if err := g.SaveReferences(writer, g.CreditReferences, "CreditReferences"); err != nil {
		return err
	}
	if err := g.SaveReferences(writer, g.ChargeReferences, "ChargeReferences"); err != nil {
		return err
	}
	if err := g.SaveCreditChargeConfigurations(writer, g.CreditChargeConfigurations); err != nil {
		return err
	}
	if err := g.SaveTokenGatewayConfigurations(writer, g.TokenGatewayConfigurations); err != nil {
		return err
	}
	err = writer.WriteElementString("AccountActivationTime", g.AccountActivationTime)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("AccountClosureTime", g.AccountClosureTime)
	if err != nil {
		return err
	}
	if err := writer.WriteElementString("CurrencyName", g.Currency.Name); err != nil {
		return err
	}
	if err := writer.WriteElementString("CurrencyScale", g.Currency.Scale); err != nil {
		return err
	}
	if err := writer.WriteElementString("CurrencyUnit", int(g.Currency.Unit)); err != nil {
		return err
	}
	err = writer.WriteElementString("LowCreditThreshold", g.LowCreditThreshold)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("NextCreditAvailableThreshold", g.NextCreditAvailableThreshold)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("MaxProvision", g.MaxProvision)
	if err != nil {
		return err
	}
	err = writer.WriteElementString("MaxProvisionPeriod", g.MaxProvisionPeriod)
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
func (g *GXDLMSAccount) PostLoad(reader *GXXmlReader) error {
	return nil
}

// GetValues returns an array containing the object's current attribute values.
func (g *GXDLMSAccount) GetValues() []any {
	return []any{g.LogicalName(), []any{g.PaymentMode, g.AccountStatus}, g.CurrentCreditInUse, g.CurrentCreditStatus,
		g.AvailableCredit, g.AmountToClear, g.ClearanceThreshold, g.AggregatedDebt,
		g.CreditReferences, g.ChargeReferences, g.CreditChargeConfigurations,
		g.TokenGatewayConfigurations, g.AccountActivationTime,
		g.AccountClosureTime, g.Currency, g.LowCreditThreshold, g.NextCreditAvailableThreshold,
		g.MaxProvision, g.MaxProvisionPeriod}
}

// Activate returns the activate account.
//
// Parameters:
//
//	client: DLMS client.
//
// Returns:
//
//	Action bytes.
func (g *GXDLMSAccount) Activate(client IGXDLMSClient) ([][]uint8, error) {
	return client.Method(g, 1, int8(0), enums.DataTypeInt8)
}

// Close returns the close account.
//
// Parameters:
//
//	client: DLMS client.
//
// Returns:
//
//	Action bytes.
func (g *GXDLMSAccount) Close(client IGXDLMSClient) ([][]uint8, error) {
	return client.Method(g, 2, int8(0), enums.DataTypeInt8)
}

// Reset returns the reset account.
//
// Parameters:
//
//	client: DLMS client.
//
// Returns:
//
//	Action bytes.
func (g *GXDLMSAccount) Reset(client IGXDLMSClient) ([][]uint8, error) {
	return client.Method(g, 3, int8(0), enums.DataTypeInt8)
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
func (g *GXDLMSAccount) GetUIDataType(index int) enums.DataType {
	// AccountActivationTime or AccountClosureTime
	if index == 13 || index == 14 {
		return enums.DataTypeDateTime
	}
	return g.Base().GetUIDataType(index)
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
func (g *GXDLMSAccount) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1:
		return enums.DataTypeOctetString, nil
	case 2:
		return enums.DataTypeStructure, nil
	case 3:
		return enums.DataTypeUint8, nil
	case 4:
		return enums.DataTypeBitString, nil
	case 5:
		return enums.DataTypeInt32, nil
	case 6:
		return enums.DataTypeInt32, nil
	case 7:
		return enums.DataTypeInt32, nil
	case 8:
		return enums.DataTypeInt32, nil
	case 9:
		return enums.DataTypeArray, nil
	case 10:
		return enums.DataTypeArray, nil
	case 11:
		return enums.DataTypeArray, nil
	case 12:
		return enums.DataTypeArray, nil
	case 13:
		return enums.DataTypeOctetString, nil
	case 14:
		return enums.DataTypeOctetString, nil
	case 15:
		return enums.DataTypeStructure, nil
	case 16:
		return enums.DataTypeInt32, nil
	case 17:
		return enums.DataTypeInt32, nil
	case 18:
		return enums.DataTypeUint16, nil
	case 19:
		return enums.DataTypeInt32, nil
	default:
		return 0, dlmserrors.ErrInvalidAttributeIndex
	}
}

// NewGXDLMSAccount creates a new Account object instance.
//
// The function validates `ln` before creating the object.
// `ln` is the Logical Name and `sn` is the Short Name of the object.
func NewGXDLMSAccount(ln string, sn int16) (*GXDLMSAccount, error) {
	err := ValidateLogicalName(ln)
	if err != nil {
		return nil, err
	}
	return &GXDLMSAccount{
		GXDLMSObject: GXDLMSObject{
			objectType:  enums.ObjectTypeAccount,
			logicalName: ln,
			ShortName:   sn,
		},
		PaymentMode: enums.PaymentModeCredit, AccountStatus: enums.AccountStatusNewInactiveAccount, CreditReferences: []string{}, ChargeReferences: []string{}, CreditChargeConfigurations: []GXCreditChargeConfiguration{}, TokenGatewayConfigurations: []GXTokenGatewayConfiguration{},
	}, nil
}

// GetMaxSupportedVersion returns the supported COSEM class version.
func (g *GXDLMSAccount) GetMaxSupportedVersion() int { return 0 }
