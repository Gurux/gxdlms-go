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
	"math/big"

	"github.com/Gurux/gxdlms-go/enums"
)

// GXDLMSCertificateInfo certificate info.
type GXDLMSCertificateInfo struct {
	// Certificate issuer in ASN1 format.
	issuerRaw []byte

	// Certificate subject in ASN1 format.
	subjectRaw []byte

	// Certificate subject alt name in ASN1 format.
	subjectAltNameRaw []byte

	// Used certificate entity.
	Entity enums.CertificateEntity

	// Used certificate type.
	Type enums.CertificateType

	// Certificate serial number.
	SerialNumber *big.Int

	// Certificate issuer.
	Issuer string

	// Certificate subject.
	Subject string

	// Certificate subject alt name.
	SubjectAltName string
}
