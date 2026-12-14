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

package enums

import (
	"fmt"
	"strings"

	"github.com/Gurux/gxcommon-go"
)

// AddressState Defines whether or not the device has been assigned an address
//
//	since last power up of the device.
type AddressState int

const (
	// AddressStateNone defines that the not assigned an address yet.
	AddressStateNone AddressState = iota
	// AddressStateAssigned defines that the assigned an address either by manual setting, or by automated method.
	AddressStateAssigned
)

// AddressStateParse converts the given string into a AddressState value.
//
// It returns the corresponding AddressState constant if the string matches
// a known level name, or an error if the input is invalid.
func AddressStateParse(value string) (AddressState, error) {
	var ret AddressState
	var err error
	switch {
	case strings.EqualFold(value, "None"):
		ret = AddressStateNone
	case strings.EqualFold(value, "Assigned"):
		ret = AddressStateAssigned
	default:
		err = fmt.Errorf("%w: %q", gxcommon.ErrUnknownEnum, value)
	}
	return ret, err
}

// String returns the canonical name of the AddressState.
// It satisfies fmt.Stringer.
func (g AddressState) String() string {
	var ret string
	switch g {
	case AddressStateNone:
		ret = "None"
	case AddressStateAssigned:
		ret = "Assigned"
	}
	return ret
}

// AllAddressState returns a slice containing all defined AddressState values.
func AllAddressState() []AddressState {
	return []AddressState{
		AddressStateNone,
		AddressStateAssigned,
	}
}

// AddressStateAssined preserves the original reference spelling of Assigned.
const AddressStateAssined = AddressStateAssigned
