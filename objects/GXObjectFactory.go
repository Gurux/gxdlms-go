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
	"github.com/Gurux/gxdlms-go/enums"
)

// CreateObject creates a COSEM object based on the object type.
func CreateObject(objectType enums.ObjectType, ln string, sn int16) (IGXDLMSBase, error) {
	var ret IGXDLMSBase
	var err error
	switch objectType {
	case enums.ObjectTypeAttestation:
		ret, err = NewGXDLMSAttestation(ln, sn)
	case enums.ObjectTypeDataProtection:
		ret, err = NewGXDLMSDataProtection(ln, sn)
	case enums.ObjectTypeG3PlcHybrid6LoWPANAdaptationLayerSetup:
		ret, err = NewGXDLMSG3PlcHybrid6LoWPANAdaptationLayerSetup(ln, sn)
	case enums.ObjectTypeG3PlcHybridRfMacLayerCounters:
		ret, err = NewGXDLMSG3PlcHybridRfMacLayerCounters(ln, sn)
	case enums.ObjectTypeG3PlcHybridRfMacSetup:
		ret, err = NewGXDLMSG3PlcHybridRfMacSetup(ln, sn)
	case enums.ObjectTypeHsplcCpasSetup:
		ret, err = NewGXDLMSHsplcCpasSetup(ln, sn)
	case enums.ObjectTypeHsplcHdlcSsasSetup:
		ret, err = NewGXDLMSHsplcHdlcSsasSetup(ln, sn)
	case enums.ObjectTypeHsplcIpSsasSetup:
		ret, err = NewGXDLMSHsplcIpSsasSetup(ln, sn)
	case enums.ObjectTypeHsplcMacSetup:
		ret, err = NewGXDLMSHsplcMacSetup(ln, sn)
	case enums.ObjectTypeIec61334_4_32LlcSetup:
		ret, err = NewGXDLMSIec61334432LlcSetup(ln, sn)
	case enums.ObjectTypeIsoIec14908Diagnostic:
		ret, err = NewGXDLMSIsoIec14908Diagnostic(ln, sn)
	case enums.ObjectTypeIsoIec14908Identification:
		ret, err = NewGXDLMSIsoIec14908Identification(ln, sn)
	case enums.ObjectTypeIsoIec14908ProtocolSetup:
		ret, err = NewGXDLMSIsoIec14908ProtocolSetup(ln, sn)
	case enums.ObjectTypeIsoIec14908Status:
		ret, err = NewGXDLMSIsoIec14908Status(ln, sn)
	case enums.ObjectTypeLoRaWanDiagnostic:
		ret, err = NewGXDLMSLoRaWanDiagnostic(ln, sn)
	case enums.ObjectTypeLoRaWanSetup:
		ret, err = NewGXDLMSLoRaWanSetup(ln, sn)
	case enums.ObjectTypeMeasurementDataMonitoring:
		ret, err = NewGXDLMSMeasurementDataMonitoring(ln, sn)
	case enums.ObjectTypeMplDiagnostic:
		ret, err = NewGXDLMSMplDiagnostic(ln, sn)
	case enums.ObjectTypeRegisterTable:
		ret, err = NewGXDLMSRegisterTable(ln, sn)
	case enums.ObjectTypeRplDiagnostic:
		ret, err = NewGXDLMSRPLDiagnostic(ln, sn)
	case enums.ObjectTypeSchcLpwanDiagnostic:
		ret, err = NewGXDLMSSchcLpwanDiagnostic(ln, sn)
	case enums.ObjectTypeSchcLpwanSetup:
		ret, err = NewGXDLMSSchcLpwanSetup(ln, sn)
	case enums.ObjectTypeSensorManager:
		ret, err = NewGXDLMSSensorManager(ln, sn)
	case enums.ObjectTypeSMTPSetup:
		ret, err = NewGXDLMSSmtpSetup(ln, sn)
	case enums.ObjectTypeStatusMapping:
		ret, err = NewGXDLMSStatusMapping(ln, sn)
	case enums.ObjectTypeWirelessModeQchannel:
		ret, err = NewGXDLMSWirelessModeQchannel(ln, sn)
	case enums.ObjectTypeWiSunDiagnostic:
		ret, err = NewGXDLMSWiSunDiagnostic(ln, sn)
	case enums.ObjectTypeWiSunSetup:
		ret, err = NewGXDLMSWiSunSetup(ln, sn)
	case enums.ObjectTypeZigBeeNetworkControl:
		ret, err = NewGXDLMSZigBeeNetworkControl(ln, sn)
	case enums.ObjectTypeZigBeeSasApsFragmentation:
		ret, err = NewGXDLMSZigBeeSasApsFragmentation(ln, sn)
	case enums.ObjectTypeZigBeeSasJoin:
		ret, err = NewGXDLMSZigBeeSasJoin(ln, sn)
	case enums.ObjectTypeZigBeeSasStartup:
		ret, err = NewGXDLMSZigBeeSasStartup(ln, sn)
	case enums.ObjectTypeZigBeeTunnelSetup:
		ret, err = NewGXDLMSZigBeeTunnelSetup(ln, sn)
	case enums.ObjectTypeTariffPlan:
		ret, err = NewGXDLMSTariffPlan(ln, sn)

	case enums.ObjectTypeActionSchedule:
		ret, err = NewGXDLMSActionSchedule(ln, sn)
	case enums.ObjectTypeActivityCalendar:
		ret, err = NewGXDLMSActivityCalendar(ln, sn)
	case enums.ObjectTypeAssociationLogicalName:
		ret, err = NewGXDLMSAssociationLogicalName(ln, sn)
	case enums.ObjectTypeAssociationShortName:
		ret, err = NewGXDLMSAssociationShortName(ln, sn)
	case enums.ObjectTypeAutoAnswer:
		ret, err = NewGXDLMSAutoAnswer(ln, sn)
	case enums.ObjectTypeAutoConnect:
		ret, err = NewGXDLMSAutoConnect(ln, sn)
	case enums.ObjectTypeClock:
		ret, err = NewGXDLMSClock(ln, sn)
	case enums.ObjectTypeData:
		ret, err = NewGXDLMSData(ln, sn)
	case enums.ObjectTypeDemandRegister:
		ret, err = NewGXDLMSDemandRegister(ln, sn)
	case enums.ObjectTypeMacAddressSetup:
		ret, err = NewGXDLMSMacAddressSetup(ln, sn)
	case enums.ObjectTypeExtendedRegister:
		ret, err = NewGXDLMSExtendedRegister(ln, sn)
	case enums.ObjectTypeGprsSetup:
		ret, err = NewGXDLMSGprsSetup(ln, sn)
	case enums.ObjectTypeIecHdlcSetup:
		ret, err = NewGXDLMSHdlcSetup(ln, sn)
	case enums.ObjectTypeIecLocalPortSetup:
		ret, err = NewGXDLMSIECLocalPortSetup(ln, sn)
	case enums.ObjectTypeIecTwistedPairSetup:
		ret, err = NewGXDLMSIecTwistedPairSetup(ln, sn)
	case enums.ObjectTypeIP4Setup:
		ret, err = NewGXDLMSIp4Setup(ln, sn)
	case enums.ObjectTypeIP6Setup:
		ret, err = NewGXDLMSIp6Setup(ln, sn)
	case enums.ObjectTypeMBusSlavePortSetup:
		ret, err = NewGXDLMSMBusSlavePortSetup(ln, sn)
	case enums.ObjectTypeImageTransfer:
		ret, err = NewGXDLMSImageTransfer(ln, sn)
	case enums.ObjectTypeSecuritySetup:
		ret, err = NewGXDLMSSecuritySetup(ln, sn)
	case enums.ObjectTypeDisconnectControl:
		ret, err = NewGXDLMSDisconnectControl(ln, sn)
	case enums.ObjectTypeLimiter:
		ret, err = NewGXDLMSLimiter(ln, sn)
	case enums.ObjectTypeMBusClient:
		ret, err = NewGXDLMSMBusClient(ln, sn)
	case enums.ObjectTypeModemConfiguration:
		ret, err = NewGXDLMSModemConfiguration(ln, sn)
	case enums.ObjectTypePppSetup:
		ret, err = NewGXDLMSPppSetup(ln, sn)
	case enums.ObjectTypeProfileGeneric:
		ret, err = NewGXDLMSProfileGeneric(ln, sn)
	case enums.ObjectTypeRegister:
		ret, err = NewGXDLMSRegister(ln, sn)
	case enums.ObjectTypeRegisterActivation:
		ret, err = NewGXDLMSRegisterActivation(ln, sn)
	case enums.ObjectTypeRegisterMonitor:
		ret, err = NewGXDLMSRegisterMonitor(ln, sn)
	case enums.ObjectTypeSapAssignment:
		ret, err = NewGXDLMSSapAssignment(ln, sn)
	case enums.ObjectTypeSchedule:
		ret, err = NewGXDLMSSchedule(ln, sn)
	case enums.ObjectTypeScriptTable:
		ret, err = NewGXDLMSScriptTable(ln, sn)
	case enums.ObjectTypeSpecialDaysTable:
		ret, err = NewGXDLMSSpecialDaysTable(ln, sn)
	case enums.ObjectTypeTCPUDPSetup:
		ret, err = NewGXDLMSTcpUdpSetup(ln, sn)
	case enums.ObjectTypeUtilityTables:
		ret, err = NewGXDLMSUtilityTables(ln, sn)
	case enums.ObjectTypePushSetup:
		ret, err = NewGXDLMSPushSetup(ln, sn)
	case enums.ObjectTypeMBusMasterPortSetup:
		ret, err = NewGXDLMSMBusMasterPortSetup(ln, sn)
	case enums.ObjectTypeGSMDiagnostic:
		ret, err = NewGXDLMSGSMDiagnostic(ln, sn)
	case enums.ObjectTypeAccount:
		ret, err = NewGXDLMSAccount(ln, sn)
	case enums.ObjectTypeCredit:
		ret, err = NewGXDLMSCredit(ln, sn)
	case enums.ObjectTypeCharge:
		ret, err = NewGXDLMSCharge(ln, sn)
	case enums.ObjectTypeTokenGateway:
		ret, err = NewGXDLMSTokenGateway(ln, sn)
	case enums.ObjectTypeParameterMonitor:
		ret, err = NewGXDLMSParameterMonitor(ln, sn)
	case enums.ObjectTypeCompactData:
		ret, err = NewGXDLMSCompactData(ln, sn)
	case enums.ObjectTypeLlcSscsSetup:
		ret, err = NewGXDLMSLlcSscsSetup(ln, sn)
	case enums.ObjectTypePrimeNbOfdmPlcPhysicalLayerCounters:
		ret, err = NewGXDLMSPrimeNbOfdmPlcPhysicalLayerCounters(ln, sn)
	case enums.ObjectTypePrimeNbOfdmPlcMacSetup:
		ret, err = NewGXDLMSPrimeNbOfdmPlcMacSetup(ln, sn)
	case enums.ObjectTypePrimeNbOfdmPlcMacFunctionalParameters:
		ret, err = NewGXDLMSPrimeNbOfdmPlcMacFunctionalParameters(ln, sn)
	case enums.ObjectTypePrimeNbOfdmPlcMacCounters:
		ret, err = NewGXDLMSPrimeNbOfdmPlcMacCounters(ln, sn)
	case enums.ObjectTypePrimeNbOfdmPlcMacNetworkAdministrationData:
		ret, err = NewGXDLMSPrimeNbOfdmPlcMacNetworkAdministrationData(ln, sn)
	case enums.ObjectTypePrimeNbOfdmPlcApplicationsIdentification:
		ret, err = NewGXDLMSPrimeNbOfdmPlcApplicationsIdentification(ln, sn)
	case enums.ObjectTypeIec8802LlcType1Setup:
		ret, err = NewGXDLMSIec8802LlcType1Setup(ln, sn)
	case enums.ObjectTypeIec8802LlcType2Setup:
		ret, err = NewGXDLMSIec8802LlcType2Setup(ln, sn)
	case enums.ObjectTypeIec8802LlcType3Setup:
		ret, err = NewGXDLMSIec8802LlcType3Setup(ln, sn)
	case enums.ObjectTypeSFSKReportingSystemList:
		ret, err = NewGXDLMSSFSKReportingSystemList(ln, sn)
	case enums.ObjectTypeArbitrator:
		ret, err = NewGXDLMSArbitrator(ln, sn)
	case enums.ObjectTypeSFSKMacCounters:
		ret, err = NewGXDLMSSFSKMacCounters(ln, sn)
	case enums.ObjectTypeSFSKMacSynchronizationTimeouts:
		ret, err = NewGXDLMSSFSKMacSynchronizationTimeouts(ln, sn)
	case enums.ObjectTypeSFSKActiveInitiator:
		ret, err = NewGXDLMSSFSKActiveInitiator(ln, sn)
	case enums.ObjectTypeSFSKPhyMacSetUp:
		ret, err = NewGXDLMSSFSKPhyMacSetup(ln, sn)
	case enums.ObjectTypeNtpSetup:
		ret, err = NewGXDLMSNtpSetup(ln, sn)
	case enums.ObjectTypeCommunicationPortProtection:
		ret, err = NewGXDLMSCommunicationPortProtection(ln, sn)
	case enums.ObjectTypeG3PlcMacLayerCounters:
		ret, err = NewGXDLMSG3PlcMacLayerCounters(ln, sn)
	case enums.ObjectTypeG3Plc6LoWPan:
		ret, err = NewGXDLMSG3Plc6LoWPan(ln, sn)
	case enums.ObjectTypeG3PlcMacSetup:
		ret, err = NewGXDLMSG3PlcMacSetup(ln, sn)
	case enums.ObjectTypeArrayManager:
		ret, err = NewGXDLMSArrayManager(ln, sn)
	case enums.ObjectTypeLteMonitoring:
		ret, err = NewGXDLMSLteMonitoring(ln, sn)
	case enums.ObjectTypeFunctionControl:
		ret, err = NewGXDLMSFunctionControl(ln, sn)
	case enums.ObjectTypeCoAPSetup:
		ret, err = NewGXDLMSCoAPSetup(ln, sn)
	case enums.ObjectTypeCoAPDiagnostic:
		ret, err = NewGXDLMSCoAPDiagnostic(ln, sn)
	case enums.ObjectTypeMBusPortSetup:
		ret, err = NewGXDLMSMBusPortSetup(ln, sn)
	case enums.ObjectTypeMBusDiagnostic:
		ret, err = NewGXDLMSMBusDiagnostic(ln, sn)
	case enums.ObjectTypeIEC6205541Attributes:
		ret, err = NewGXDLMSIec6205541Attributes(ln, sn)
	default:
	}
	return ret, err
}
