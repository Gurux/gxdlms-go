package dlms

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

import (
	"strconv"

	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal/constants"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
)

// HandleNewDeviceNotification returns the handle new device notification message.
//
// Parameters:
//
//	data: Received data
//	replyData: Reply data.
//	xml: XML settings.
func primeDcHandleNewDeviceNotification(data *types.GXByteBuffer, replyData *GXReplyData, xml *settings.GXDLMSTranslatorStructure) error {
	deviceId, err := data.Uint16()
	if err != nil {
		return err
	}
	capabilities, err := data.Uint16()
	if err != nil {
		return err
	}
	len, err := data.Uint8()
	if err != nil {
		return err
	}
	id := make([]byte, len)
	err = data.Get(id)
	if err != nil {
		return err
	}
	eui48 := make([]byte, 6)
	err = data.Get(eui48)
	if err != nil {
		return err
	}
	if replyData != nil {
		replyData.PrimeDc = new(GXDLMSPrimeDataConcentrator)
		replyData.PrimeDc.Type = enums.PrimeDcMsgTypeNewDeviceNotification
		replyData.PrimeDc.DeviceID = deviceId
		replyData.PrimeDc.Capabilities = capabilities
		replyData.PrimeDc.DlmsID = id
		replyData.PrimeDc.Eui48 = eui48
	}
	if xml != nil {
		xml.AppendLine("<DeviceId Value=\""+strconv.Itoa(int(deviceId))+"\" />", "", nil)
		xml.AppendLine("<Capabilities Value=\""+strconv.Itoa(int(capabilities))+"\" />", "", nil)
		if xml.Comments {
			xml.AppendComment("DLMS ID " + string(id))
		}
		xml.AppendLine("<DlmsId Value=\""+types.ToHex(id, false)+"\" />", "", nil)
		xml.AppendLine("<Eui48 Value=\""+types.ToHex(eui48, false)+"\" />", "", nil)
	}
	return nil
}

// HandleRemoveDeviceNotification returns the handle remove device notification message.
//
// Parameters:
//
//	data: Received data
//	replyData: Reply data.
//	xml: XML settings.
func primeDcHandleRemoveDeviceNotification(data *types.GXByteBuffer, replyData *GXReplyData, xml *settings.GXDLMSTranslatorStructure) error {
	deviceId, err := data.Uint16()
	if err != nil {
		return err
	}
	if replyData != nil {
		replyData.PrimeDc = new(GXDLMSPrimeDataConcentrator)
		replyData.PrimeDc.Type = enums.PrimeDcMsgTypeRemoveDeviceNotification
		replyData.PrimeDc.DeviceID = deviceId
	}
	if xml != nil {
		xml.AppendLine("<DeviceId Value=\""+strconv.Itoa(int(deviceId))+"\" />", "", nil)
	}
	return nil
}

// HandleStartReportingMeters returns the handle start reporting meters notification message.
//
// Parameters:
//
//	data: Received data
//	replyData: Reply data.
//	xml: XML settings.
func primeDcHandleStartReportingMeters(data *types.GXByteBuffer, replyData *GXReplyData, xml *settings.GXDLMSTranslatorStructure) error {
	if replyData != nil {
		replyData.PrimeDc = new(GXDLMSPrimeDataConcentrator)
		replyData.PrimeDc.Type = enums.PrimeDcMsgTypeStartReportingMeters
	}
	return nil
}

// HandleDeleteMeters returns the handle delete meters notification message.
//
// Parameters:
//
//	data: Received data
//	replyData: Reply data.
//	xml: XML settings.
func primeDcHandleDeleteMeters(data *types.GXByteBuffer, replyData *GXReplyData, xml *settings.GXDLMSTranslatorStructure) error {
	deviceId, err := data.Uint16()
	if err != nil {
		return err
	}
	if replyData != nil {
		replyData.PrimeDc = new(GXDLMSPrimeDataConcentrator)
		replyData.PrimeDc.Type = enums.PrimeDcMsgTypeDeleteMeters
		replyData.PrimeDc.DeviceID = deviceId
	}
	if xml != nil {
		xml.AppendLine("<DeviceId Value=\""+strconv.Itoa(int(deviceId))+"\" />", "", nil)
	}
	return nil
}

// HandleEnableAutoClose returns the handle enable auto close notification message.
//
// Parameters:
//
//	data: Received data
//	replyData: Reply data.
//	xml: XML settings.
func primeDcHandleEnableAutoClose(data *types.GXByteBuffer, replyData *GXReplyData, xml *settings.GXDLMSTranslatorStructure) error {
	deviceId, err := data.Uint16()
	if err != nil {
		return err
	}
	if replyData != nil {
		replyData.PrimeDc = new(GXDLMSPrimeDataConcentrator)
		replyData.PrimeDc.Type = enums.PrimeDcMsgTypeEnableAutoClose
		replyData.PrimeDc.DeviceID = deviceId
	}
	if xml != nil {
		xml.AppendLine("<DeviceId Value=\""+strconv.Itoa(int(deviceId))+"\" />", "", nil)
	}
	return nil
}

// HandleDisableAutoClose returns the handle disable auto close notification message.
//
// Parameters:
//
//	data: Received data
//	replyData: Reply data.
//	xml: XML settings.
func primeDcHandleDisableAutoClose(data *types.GXByteBuffer, replyData *GXReplyData, xml *settings.GXDLMSTranslatorStructure) error {
	deviceId, err := data.Uint16()
	if err != nil {
		return err
	}
	if replyData != nil {
		replyData.PrimeDc = new(GXDLMSPrimeDataConcentrator)
		replyData.PrimeDc.Type = enums.PrimeDcMsgTypeDisableAutoClose
		replyData.PrimeDc.DeviceID = deviceId
	}
	if xml != nil {
		xml.AppendLine("<DeviceId Value=\""+strconv.Itoa(int(deviceId))+"\" />", "", nil)
	}
	return nil
}

func primeDcHandleNotification(data *types.GXByteBuffer, replyData *GXReplyData, xml *settings.GXDLMSTranslatorStructure) (bool, error) {
	var err error
	ret, err := data.Uint8()
	if err != nil {
		return false, err
	}
	type_ := enums.PrimeDcMsgType(ret)
	switch type_ {
	case enums.PrimeDcMsgTypeNewDeviceNotification:
		if xml != nil {
			xml.AppendStartTag(int(constants.TranslatorGeneralTagsPrimeNewDeviceNotification), "", "", false)
		}
		err = primeDcHandleNewDeviceNotification(data, replyData, xml)
		if xml != nil {
			xml.AppendEndTag(int(constants.TranslatorGeneralTagsPrimeNewDeviceNotification), false)
		}
	case enums.PrimeDcMsgTypeRemoveDeviceNotification:
		if xml != nil {
			xml.AppendStartTag(int(constants.TranslatorGeneralTagsPrimeRemoveDeviceNotification), "", "", false)
		}
		err = primeDcHandleRemoveDeviceNotification(data, replyData, xml)
		if xml != nil {
			xml.AppendEndTag(int(constants.TranslatorGeneralTagsPrimeRemoveDeviceNotification), false)
		}
	case enums.PrimeDcMsgTypeStartReportingMeters:
		if xml != nil {
			xml.AppendStartTag(int(constants.TranslatorGeneralTagsPrimeStartReportingMeters), "", "", false)
		}
		err = primeDcHandleStartReportingMeters(data, replyData, xml)
		if xml != nil {
			xml.AppendEndTag(int(constants.TranslatorGeneralTagsPrimeStartReportingMeters), false)
		}
	case enums.PrimeDcMsgTypeDeleteMeters:
		if xml != nil {
			xml.AppendStartTag(int(constants.TranslatorGeneralTagsPrimeDeleteMeters), "", "", false)
		}
		err = primeDcHandleDeleteMeters(data, replyData, xml)
		if xml != nil {
			xml.AppendEndTag(int(constants.TranslatorGeneralTagsPrimeDeleteMeters), false)
		}
	case enums.PrimeDcMsgTypeEnableAutoClose:
		if xml != nil {
			xml.AppendStartTag(int(constants.TranslatorGeneralTagsPrimeEnableAutoClose), "", "", false)
		}
		err = primeDcHandleEnableAutoClose(data, replyData, xml)
		if xml != nil {
			xml.AppendEndTag(int(constants.TranslatorGeneralTagsPrimeEnableAutoClose), false)
		}
	case enums.PrimeDcMsgTypeDisableAutoClose:
		if xml != nil {
			xml.AppendStartTag(int(constants.TranslatorGeneralTagsPrimeDisableAutoClose), "", "", false)
		}
		err = primeDcHandleDisableAutoClose(data, replyData, xml)
		if xml != nil {
			xml.AppendEndTag(int(constants.TranslatorGeneralTagsPrimeDisableAutoClose), false)
		}
	default:
		if err := data.SetPosition(data.Position() - 1); err != nil {
			return false, err
		}
		return false, nil
	}
	return true, err
}
