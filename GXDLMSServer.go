package dlms

import (
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/objects"
	"github.com/Gurux/gxdlms-go/settings"
)

//
// --------------------------------------------------------------------------
//  Gurux Ltd
//
//
//
// Filename:        $HeadURL$
//
// Version:         $Revision$,
//                  $Date$
//                  $Author$
//
// Copyright (c) Gurux Ltd
//
//---------------------------------------------------------------------------
//
//  DESCRIPTION
//
// This file is a part of Gurux Device Framework.
//
// Gurux Device Framework is Open Source software you can redistribute it
// and/or modify it under the terms of the GNU General Public License
// as published by the Free Software Foundation version 2 of the License.
// Gurux Device Framework is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.
// See the GNU General Public License for more details.
//
// More information of Gurux products: https://www.gurux.org
//
// This code is licensed under the GNU General Public License v2.
// Full text may be retrieved at http://www.gnu.org/licenses/gpl-2.0.txt
//---------------------------------------------------------------------------

// GXDLMSServer represents the server.
type GXDLMSServer struct {
	// WrapperSetup supplies the inactivity timeout for wrapper connections.
	WrapperSetup *objects.GXDLMSTcpUdpSetup
	// Disconnected runs before an inactive connection is reset.
	Disconnected                                                  func()
	executed                                                      map[objects.IGXDLMSBase]int64
	HdlcSetup                                                     *objects.GXDLMSHdlcSetup
	maximumInfoTX, maximumInfoRX                                  uint16
	RequiredSecurity                                              enums.Security
	ExpectedClientTitle                                           []byte
	transaction                                                   *gxDLMSLongTransaction
	session                                                       serverSession
	Target                                                        func(int, int) bool
	Settings                                                      *settings.GXDLMSSettings
	Objects                                                       objects.GXDLMSObjectCollection
	AttributeAccess                                               func(*internal.ValueEventArgs) int
	MethodAccess                                                  func(*internal.ValueEventArgs) int
	PreRead, PostRead, PreWrite, PostWrite, PreAction, PostAction func([]*internal.ValueEventArgs)
	FindObject                                                    func(enums.ObjectType, int, string) any
}

// NotifyGetMethodAccess queries the access rights for a method.
func (g *GXDLMSServer) NotifyGetMethodAccess(args *internal.ValueEventArgs) int {
	if g.MethodAccess != nil {
		return g.MethodAccess(args)
	}
	return 0
}

// NotifyGetAttributeAccess queries the access rights for an attribute.
func (g *GXDLMSServer) NotifyGetAttributeAccess(args *internal.ValueEventArgs) int {
	if g.AttributeAccess != nil {
		return g.AttributeAccess(args)
	}
	return 0
}

// NotifyRead calls the read handler.
func (g *GXDLMSServer) NotifyRead(args []*internal.ValueEventArgs) {
	if g.PreRead != nil {
		g.PreRead(args)
	}
}

// NotifyPostRead calls the post read handler.
func (g *GXDLMSServer) NotifyPostRead(args []*internal.ValueEventArgs) {
	if g.PostRead != nil {
		g.PostRead(args)
	}
}

// NotifyPostWrite calls the post write handler.
func (g *GXDLMSServer) NotifyPostWrite(args []*internal.ValueEventArgs) {
	if g.PostWrite != nil {
		g.PostWrite(args)
	}
}

// NotifyWrite calls the write handler.
func (g *GXDLMSServer) NotifyWrite(args []*internal.ValueEventArgs) {
	if g.PreWrite != nil {
		g.PreWrite(args)
	}
}

// NotifyFindObject asks the server to resolve an object.
func (g *GXDLMSServer) NotifyFindObject(objectType enums.ObjectType, sn int, ln string) interface{} {
	if g.FindObject != nil {
		return g.FindObject(objectType, sn, ln)
	}
	return g.Objects.FindByLN(objectType, ln)
}

// Items returns the items.
func (g *GXDLMSServer) Items() interface{} {
	return &g.Objects
}

// NotifyPreAction calls the pre action handler.
func (g *GXDLMSServer) NotifyPreAction(args []*internal.ValueEventArgs) {
	if g.PreAction != nil {
		g.PreAction(args)
	}
}

// NotifyPostAction calls the post action handler.
func (g *GXDLMSServer) NotifyPostAction(args []*internal.ValueEventArgs) {
	if g.PostAction != nil {
		g.PostAction(args)
	}
}

// NotifyConnected signals that a connection was established.
func (g *GXDLMSServer) NotifyConnected(connectionInfo *GXDLMSConnectionEventArgs) {
}

// NotifyInvalidConnection signals a rejected connection.
func (g *GXDLMSServer) NotifyInvalidConnection(connectionInfo *GXDLMSConnectionEventArgs) {
}

// Transaction returns the transaction.
func (g *GXDLMSServer) Transaction() interface{} {
	if g.transaction == nil {
		return nil
	}
	return g.transaction
}

// SetTransaction sets transaction.
func (g *GXDLMSServer) SetTransaction(value interface{}) {
	if value == nil {
		g.transaction = nil
	} else {
		g.transaction = value.(*gxDLMSLongTransaction)
	}
}

// GenerateConfirmedServiceError returns the generate confirmed service error.
//
// Parameters:
//
//	service: Confirmed service error.
//	type: Service error.
//	code: code
func GenerateConfirmedServiceError(service enums.ConfirmedServiceError, type_ enums.ServiceError, code uint8) []byte {
	return []byte{uint8(enums.CommandConfirmedServiceError), uint8(service), uint8(type_), code}
}
