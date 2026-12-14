package objects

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
// Gurux Device Framework is Open Source software; you can redistribute it
// and/or modify it under the terms of the GNU General Public License
// as published by the Free Software Foundation; version 2 of the License.
// Gurux Device Framework is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.
// See the GNU General Public License for more details.
//
// More information of Gurux products: https://www.gurux.org
//
// This code is licensed under the GNU General Public License v2.
// Full text may be retrieved at http://www.gnu.org/licenses/gpl-2.0.txt
//---------------------------------------------------------------------------

import (
	"fmt"

	"github.com/Gurux/gxdlms-go/enums"
)

// GXDLMSObjectDefinition identifies an object for register activation.
type GXDLMSObjectDefinition struct {
	objectType enums.ObjectType

	// Logical name of the object.
	LogicalName string
}

// ObjectType returns the objectType.
func (g *GXDLMSObjectDefinition) ObjectType() enums.ObjectType {
	return g.objectType
}

// SetObjectType sets the objectType.
func (g *GXDLMSObjectDefinition) SetObjectType(value enums.ObjectType) error {
	g.objectType = value
	return nil
}

func (g *GXDLMSObjectDefinition) String() string {
	return fmt.Sprintf("%s %s", g.objectType.String(), g.LogicalName)
}
