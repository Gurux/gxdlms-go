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
	"encoding/hex"

	"github.com/Gurux/gxdlms-go/dlmserrors"
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/settings"
)

// GXDLMSSmtpSetup represents the COSEM SmtpSetup interface.
type GXDLMSSmtpSetup struct {
	GXDLMSObject
	// ServerPort stores the ServerPort protocol attribute.
	ServerPort uint16
	// UserName stores the UserName protocol attribute.
	UserName []byte
	// LoginPassword stores the LoginPassword protocol attribute.
	LoginPassword []byte
	// ServerAddress stores the ServerAddress protocol attribute.
	ServerAddress []byte
	// SenderAddress stores the SenderAddress protocol attribute.
	SenderAddress []byte
}

// Base returns the embedded object metadata.
func (g *GXDLMSSmtpSetup) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// GetAttributeCount returns the number of COSEM attributes.
func (g *GXDLMSSmtpSetup) GetAttributeCount() int {
	return 6
}

// GetMaxSupportedVersion returns the highest implemented class version.
func (g *GXDLMSSmtpSetup) GetMaxSupportedVersion() int {
	return 0
}

// GetMethodCount returns the methods available in the selected version.
func (g *GXDLMSSmtpSetup) GetMethodCount() int {
	return 0
}

// GetMethodNames returns localized method labels.
func (g *GXDLMSSmtpSetup) GetMethodNames() []string {
	return nil
}

// GetNames returns localized attribute labels.
func (g *GXDLMSSmtpSetup) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "LogicalNameTxt", "CosemServerPort", "CosemUserName", "CosemLoginPassword", "CosemServerAddress", "CosemSenderAddress")
}

// GetAttributeIndexToRead returns attributes that remain readable.
func (g *GXDLMSSmtpSetup) GetAttributeIndexToRead(all bool) []int {
	var ret []int
	for i := 1; i <= g.GetAttributeCount(); i++ {
		if all || (i == 1 && g.LogicalName() == "") || (i != 1 && g.CanRead(i)) {
			ret = append(ret, i)
		}
	}
	return ret
}

// GetValues returns the current typed attribute values.
func (g *GXDLMSSmtpSetup) GetValues() []any {
	return []any{g.LogicalName(), g.ServerPort, g.UserName, g.LoginPassword, g.ServerAddress, g.SenderAddress}
}

// GetDataType returns the AXDR type or an invalid-index error.
func (g *GXDLMSSmtpSetup) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1:
		return enums.DataTypeOctetString, nil
	case 2:
		return enums.DataTypeUint16, nil
	case 3:
		return enums.DataTypeOctetString, nil
	case 4:
		return enums.DataTypeOctetString, nil
	case 5:
		return enums.DataTypeOctetString, nil
	case 6:
		return enums.DataTypeOctetString, nil
	}
	return 0, dlmserrors.ErrInvalidAttributeIndex
}

// GetValue returns an attribute in its protocol representation.
func (g *GXDLMSSmtpSetup) GetValue(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		return g.ServerPort, nil
	case 3:
		return g.UserName, nil
	case 4:
		return g.LoginPassword, nil
	case 5:
		return g.ServerAddress, nil
	case 6:
		return g.SenderAddress, nil
	}
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, dlmserrors.ErrInvalidAttributeIndex
}

// SetValue updates a validated attribute without unchecked type assertions.
func (g *GXDLMSSmtpSetup) SetValue(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) error {
	switch e.Index {
	case 1:
		ln, err := helpers.ToLogicalName(e.Value)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		return g.SetLogicalName(ln)
	case 2:
		v, err := cosemUint(e.Value, 16)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return err
		}
		g.ServerPort = uint16(v)
	case 3:
		v, ok := e.Value.([]byte)
		if !ok && e.Value != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return enums.ErrorCodeUnmatchedType
		}
		g.UserName = append([]byte(nil), v...)
	case 4:
		v, ok := e.Value.([]byte)
		if !ok && e.Value != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return enums.ErrorCodeUnmatchedType
		}
		g.LoginPassword = append([]byte(nil), v...)
	case 5:
		v, ok := e.Value.([]byte)
		if !ok && e.Value != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return enums.ErrorCodeUnmatchedType
		}
		g.ServerAddress = append([]byte(nil), v...)
	case 6:
		v, ok := e.Value.([]byte)
		if !ok && e.Value != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return enums.ErrorCodeUnmatchedType
		}
		g.SenderAddress = append([]byte(nil), v...)
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return dlmserrors.ErrInvalidAttributeIndex
	}
	return nil
}

// Invoke executes supported server actions and reports protocol errors.
func (g *GXDLMSSmtpSetup) Invoke(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	e.Error = enums.ErrorCodeReadWriteDenied
	return nil, nil
}

// Load loads the reference-compatible XML elements.
func (g *GXDLMSSmtpSetup) Load(r *GXXmlReader) error {
	var err error
	g.ServerPort, err = r.ReadElementContentAsUInt16("ServerPort", 0)
	if err != nil {
		return err
	}
	var UserName string
	UserName, err = r.ReadElementContentAsString("UserName", "")
	if err != nil {
		return err
	}
	g.UserName, err = hex.DecodeString(UserName)
	if err != nil {
		return err
	}
	var LoginPassword string
	LoginPassword, err = r.ReadElementContentAsString("LoginPassword", "")
	if err != nil {
		return err
	}
	g.LoginPassword, err = hex.DecodeString(LoginPassword)
	if err != nil {
		return err
	}
	var ServerAddress string
	ServerAddress, err = r.ReadElementContentAsString("ServerAddress", "")
	if err != nil {
		return err
	}
	g.ServerAddress, err = hex.DecodeString(ServerAddress)
	if err != nil {
		return err
	}
	var SenderAddress string
	SenderAddress, err = r.ReadElementContentAsString("SenderAddress", "")
	if err != nil {
		return err
	}
	g.SenderAddress, err = hex.DecodeString(SenderAddress)
	if err != nil {
		return err
	}
	return nil
}

// Save writes the reference-compatible XML elements.
func (g *GXDLMSSmtpSetup) Save(w *GXXmlWriter) error {
	if err := w.WriteElementString("ServerPort", g.ServerPort); err != nil {
		return err
	}
	if err := w.WriteElementString("UserName", hex.EncodeToString(g.UserName)); err != nil {
		return err
	}
	if err := w.WriteElementString("LoginPassword", hex.EncodeToString(g.LoginPassword)); err != nil {
		return err
	}
	if err := w.WriteElementString("ServerAddress", hex.EncodeToString(g.ServerAddress)); err != nil {
		return err
	}
	if err := w.WriteElementString("SenderAddress", hex.EncodeToString(g.SenderAddress)); err != nil {
		return err
	}
	return nil
}

// PostLoad completes loading; this class has no object references.
func (g *GXDLMSSmtpSetup) PostLoad(r *GXXmlReader) error {
	return nil
}

// NewGXDLMSSmtpSetup creates an object, validating its logical name. Empty names select the standard default.
func NewGXDLMSSmtpSetup(ln string, sn int16) (*GXDLMSSmtpSetup, error) {
	if ln == "" {
		ln = "0.0.25.5.0.255"
	}
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	g := &GXDLMSSmtpSetup{GXDLMSObject: GXDLMSObject{objectType: enums.ObjectTypeSMTPSetup, logicalName: ln, ShortName: sn, Version: 0}}
	g.ServerPort = 25
	g.UserName = []byte{}
	g.LoginPassword = []byte{}
	g.ServerAddress = []byte{}
	g.SenderAddress = []byte{}
	return g, nil
}
