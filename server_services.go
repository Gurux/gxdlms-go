package dlms

import (
	"fmt"
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/objects"
	"github.com/Gurux/gxdlms-go/types"
)

// Merge the per-object signing requirements into this ACCESS response only.
func (g *GXDLMSServer) allowAccessProtection(obj objects.IGXDLMSBase, e *internal.ValueEventArgs, kind byte, all bool, command enums.Command, response *int) bool {
	index := int(e.Index)
	var mode int
	association, _ := g.Settings.AssignedAssociation().(*objects.GXDLMSAssociationLogicalName)
	if kind == 3 {
		e.Action = true
		mode = g.NotifyGetMethodAccess(e)
		if mode&int(enums.MethodAccessModeAccess) == 0 {
			return false
		}
		mode |= int(obj.Base().GetMethodAccess3(index))
		if association != nil && association.Version >= 3 {
			mode |= int(association.GetObjectMethodAccess3(obj, index))
		}
	} else {
		mode = g.NotifyGetAttributeAccess(e)
		if kind == 1 && mode&int(enums.AccessModeRead) == 0 ||
			kind == 2 && (index == 1 || mode&int(enums.AccessModeWrite) == 0) {
			return false
		}
		mode |= int(obj.Base().GetAccess3(index))
		if all {
			name := g.NotifyGetAttributeAccess(internal.NewValueEventArgs2(g, obj, 1))
			if name&int(enums.AccessModeRead) == 0 {
				return false
			}
			mode |= name | int(obj.Base().GetAccess3(1))
		}
		if association != nil && association.Version >= 3 {
			mode |= int(association.GetObjectAccess3(obj, index))
			if all {
				mode |= int(association.GetObjectAccess3(obj, 1))
			}
		}
	}
	security := 0
	if g.Settings.Cipher != nil {
		security = int(g.Settings.Cipher.Security())
	}
	request, reply := (mode&0x0c)<<2, (mode&0x60)>>1
	if request != 0 && (command == enums.CommandNone || security&request != request) || security&reply != reply {
		return false
	}
	if mode&enums.AccessMode3DigitallySignedRequest != 0 && command != enums.CommandGeneralSigning {
		return false
	}
	if command == enums.CommandGeneralSigning {
		mode |= enums.AccessMode3DigitallySignedRequest | enums.AccessMode3DigitallySignedResponse
	}
	if (mode|*response)&enums.AccessMode3DigitallySignedResponse != 0 {
		if !canSignAccess(g.Settings) {
			return false
		}
		*response |= enums.AccessMode3DigitallySignedResponse
	}
	*response |= mode & enums.AccessMode3DigitallySignedRequest
	return true
}

// service builds one complete service response before optional GBT segmentation.
func (g *GXDLMSServer) service(command enums.Command, data, out *types.GXByteBuffer, ciphered enums.Command) error {
	s := g.Settings
	if s.Connected&enums.ConnectionStateDlms == 0 && command != enums.CommandMethodRequest {
		return fmt.Errorf("application association is not established")
	}
	if g.RequiredSecurity != 0 && ciphered == 0 {
		return fmt.Errorf("protected request required")
	}
	needed := enums.ConformanceGet
	switch command {
	case enums.CommandSetRequest:
		needed = enums.ConformanceSet
	case enums.CommandMethodRequest:
		needed = enums.ConformanceAction
	case enums.CommandAccessRequest:
		needed = enums.ConformanceAccess
	}
	if s.Connected&enums.ConnectionStateDlms != 0 && s.NegotiatedConformance&needed == 0 {
		return fmt.Errorf("service was not negotiated")
	}
	conformance, pdu := s.NegotiatedConformance, s.MaxPduSize()
	gbt := conformance&enums.ConformanceGeneralBlockTransfer != 0
	defer func() { s.NegotiatedConformance = conformance; _ = s.SetMaxPduSize(pdu) }()
	if gbt {
		s.NegotiatedConformance &^= enums.ConformanceGeneralBlockTransfer
		if err := s.SetMaxPduSize(65535); err != nil {
			return err
		}
	}
	var err error
	switch command {
	case enums.CommandGetRequest:
		err = handleGetRequest(s, g, data, out, nil, ciphered)
	case enums.CommandSetRequest, enums.CommandMethodRequest:
		if data.Available() < 2 {
			return fmt.Errorf("missing request type")
		}
		kind := data.Array()[data.Position()]
		if command == enums.CommandMethodRequest && kind == 3 || command == enums.CommandSetRequest && kind == 4 {
			if s.Connected&enums.ConnectionStateDlms == 0 {
				return fmt.Errorf("application association is not established")
			}
			err = g.operationList(data, out, ciphered, command)
		} else if command == enums.CommandSetRequest {
			err = handleSetRequest(s, g, data, out, nil, ciphered)
		} else {
			err = handleMethodRequest(s, g, data, nil, out, nil, ciphered)
		}
	case enums.CommandAccessRequest:
		err = g.operationList(data, out, ciphered, command)
	default:
		err = fmt.Errorf("unsupported service")
	}
	s.NegotiatedConformance = conformance
	if err := s.SetMaxPduSize(pdu); err != nil {
		return err
	}
	if err != nil {
		return err
	}
	if gbt && g.transaction != nil {
		g.transaction = nil
		s.Count = 0
		s.Index = 0
		return fmt.Errorf("complete GBT response exceeds server buffer")
	}
	raw := out.Array()
	if useHdlc(s.InterfaceType) && len(raw) >= 3 {
		raw = raw[3:]
	}
	if gbt && len(raw) > int(pdu) {
		g.transaction = nil
		s.Count = 0
		s.Index = 0
		g.session.gbtOutput = append([]byte(nil), raw...)
		if g.session.gbtInput == nil {
			g.session.gbtTX = 0
			g.session.gbtRX = 0
		}
		out.Clear()
		return g.nextGeneralBlock(out)
	}
	return nil
}

func (g *GXDLMSServer) operationList(data, out *types.GXByteBuffer, ciphered, command enums.Command) error {
	s := g.Settings
	var invoke uint32
	var err error
	access := command == enums.CommandAccessRequest
	action := command == enums.CommandMethodRequest
	if access {
		invoke, err = data.Uint32()
		if err != nil {
			return err
		}
		n, err := types.GetObjectCount(data)
		if err != nil || n > data.Available() || n != 0 && n != 4 && n != 5 && n != 12 {
			return fmt.Errorf("invalid access timestamp")
		}
		if n != 0 {
			date := make([]byte, n)
			if err := data.Get(date); err != nil {
				return err
			}
		}
	} else {
		_, _ = data.Uint8()
		id, err := data.Uint8()
		if err != nil {
			return err
		}
		invoke = uint32(id)
	}
	count, err := types.GetObjectCount(data)
	if err != nil || count < 1 || count > 256 {
		return fmt.Errorf("invalid access item count")
	}
	type item struct {
		kind   byte
		object objects.IGXDLMSBase
		index  byte
		value  any
	}
	descriptors := data.Position()
	items := make([]item, count)
	for i := range items {
		kind := byte(2)
		if access {
			kind, err = data.Uint8()
		} else if action {
			kind = 3
		}
		if err != nil || kind < 1 || kind > 3 {
			return fmt.Errorf("invalid access operation")
		}
		class, err := data.Uint16()
		if err != nil {
			return err
		}
		name := make([]byte, 6)
		if err = data.Get(name); err != nil {
			return err
		}
		ln, err := helpers.ToLogicalName(name)
		if err != nil {
			return err
		}
		index, err := data.Uint8()
		if err != nil {
			return err
		}
		if !access && !action {
			selection, err := data.Uint8()
			if err != nil || selection != 0 {
				return fmt.Errorf("unsupported SET list selection")
			}
		}
		object := g.Objects.FindByLN(enums.ObjectType(class), ln)
		if class == 15 && ln == "0.0.40.0.0.255" {
			object, _ = s.AssignedAssociation().(objects.IGXDLMSBase)
		}
		items[i] = item{kind: kind, object: object, index: index}
	}
	values, err := types.GetObjectCount(data)
	if err != nil || values != count {
		return fmt.Errorf("access data count differs")
	}
	for i := range items {
		info := internal.GXDataInfo{}
		items[i].value, err = internal.GetData(s, data, &info)
		if err != nil || !info.Complete {
			return fmt.Errorf("incomplete access value")
		}
	}
	if data.Available() != 0 {
		return fmt.Errorf("trailing access data")
	}
	body := types.NewGXByteBuffer()
	if access {
		if invoke&0x10000000 != 0 {
			if err := body.SetUint8(1); err != nil {
				return err
			}
			if err := types.SetObjectCount(count, body); err != nil {
				return err
			}
			if err := body.Set(data.Array()[descriptors : descriptors+10*count]); err != nil {
				return err
			}
		} else if err := body.SetUint8(0); err != nil {
			return err
		}
	}
	if err := types.SetObjectCount(count, body); err != nil {
		return err
	}
	results := types.NewGXByteBuffer()
	if err := types.SetObjectCount(count, results); err != nil {
		return err
	}
	var keyActions []*internal.ValueEventArgs
	signingAccess := 0
	if ciphered == enums.CommandGeneralSigning || s.Cipher != nil && s.Cipher.Signing() == enums.SigningGeneralSigning {
		signingAccess = enums.AccessMode3DigitallySignedResponse
	}
	stopped := false
	for pos, it := range items {
		err = nil
		all := it.kind == 1 && it.index == 0 && it.object != nil && it.object.Base().ObjectType() == enums.ObjectTypeData
		if all {
			it.index = 2
		}
		e := internal.NewValueEventArgs(s, it.object, it.index)
		e.Server = g
		e.Parameters = it.value
		e.Value = it.value
		encoded := types.NewGXByteBuffer()
		if stopped {
			e.Error = enums.ErrorCodeReadWriteDenied
		} else if it.object == nil {
			e.Error = enums.ErrorCodeUnavailableObject
		} else if it.index == 0 || it.kind == 3 && int(it.index) > it.object.GetMethodCount() ||
			it.kind != 3 && int(it.index) > it.object.GetAttributeCount() {
			e.Error = enums.ErrorCodeReadWriteDenied
		} else if !g.allowAccessProtection(it.object, e, it.kind, all, ciphered, &signingAccess) {
			e.Error = enums.ErrorCodeReadWriteDenied
		} else {
			switch it.kind {
			case 1:
				{
					if all {
						if err := encoded.Set([]byte{byte(enums.DataTypeStructure), 2, byte(enums.DataTypeOctetString), 6}); err != nil {
							return err
						}
						start := descriptors + 10*pos + 3
						if err := encoded.Set(data.Array()[start : start+6]); err != nil {
							return err
						}
					}
					g.NotifyRead([]*internal.ValueEventArgs{e})
					value := e.Value
					if !e.Handled && e.Error == 0 {
						value, err = it.object.GetValue(s, e)
					}
					if err != nil {
						e.Error = enums.ErrorCodeReadWriteDenied
					} else if e.Error == 0 {
						if e.ByteArray {
							raw, ok := value.([]byte)
							if !ok {
								return fmt.Errorf("invalid encoded access value")
							}
							if err := encoded.Set(raw); err != nil {
								return err
							}
						} else {
							if err = appendData(s, it.object, it.index, encoded, value); err != nil {
								e.Error = enums.ErrorCodeReadWriteDenied
							}
						}
					}
					g.NotifyPostRead([]*internal.ValueEventArgs{e})
				}
			case 2:
				{
					g.NotifyWrite([]*internal.ValueEventArgs{e})
					if !e.Handled && e.Error == 0 {
						if err = it.object.SetValue(s, e); err != nil {
							e.Error = enums.ErrorCodeUnmatchedType
						}
					}
					g.NotifyPostWrite([]*internal.ValueEventArgs{e})
				}
			case 3:
				{
					g.NotifyPreAction([]*internal.ValueEventArgs{e})
					var raw []byte
					if e.Handled {
						raw, _ = e.Value.([]byte)
					} else if e.Error == 0 {
						raw, err = it.object.Invoke(s, e)
					}
					if err != nil {
						e.Error = enums.ErrorCodeReadWriteDenied
					} else if len(raw) != 0 {
						if e.ByteArray {
							if err := encoded.Set(raw); err != nil {
								return err
							}
						} else {
							if err := internal.SetData(s, encoded, enums.DataTypeOctetString, raw); err != nil {
								return err
							}
						}
					}
					g.NotifyPostAction([]*internal.ValueEventArgs{e})
					if _, ok := it.object.(*objects.GXDLMSSecuritySetup); ok && it.index == 2 && e.Error == 0 {
						keyActions = append(keyActions, e)
					}
				}
			}
		}
		if e.Error != 0 && invoke&0x20000000 != 0 {
			stopped = true
		}
		if !access {
			if err := body.SetUint8(byte(e.Error)); err != nil {
				return err
			}
			if action {
				if e.Error == 0 && encoded.Size() != 0 {
					if err := body.Set([]byte{1, 0}); err != nil {
						return err
					}
					if err := body.Set(encoded.Array()); err != nil {
						return err
					}
				} else if err := body.SetUint8(0); err != nil {
					return err
				}
			}
			continue
		}
		if e.Error != 0 || encoded.Size() == 0 {
			if err := body.SetUint8(0); err != nil {
				return err
			}
		} else {
			if err := body.Set(encoded.Array()); err != nil {
				return err
			}
		}
		if err := results.SetUint8(it.kind); err != nil {
			return err
		}
		if err := results.SetUint8(byte(e.Error)); err != nil {
			return err
		}
	}
	responseType := byte(0xff)
	responseCommand := enums.Command(enums.CommandAccessResponse)
	if action {
		responseType = 3
		responseCommand = enums.CommandMethodResponse
	} else if !access {
		responseType = 5
		responseCommand = enums.CommandSetResponse
	} else if err := body.Set(results.Array()); err != nil {
		return err
	}
	if !access || invoke&0x40000000 != 0 {
		response := NewGXDLMSLNParameters(s, invoke, responseCommand, responseType, nil, body, 0xff, ciphered)
		response.AccessMode = signingAccess
		if err = getLNPdu(response, out); err != nil {
			return err
		}
	}
	for _, e := range keyActions {
		if err := e.Target.(*objects.GXDLMSSecuritySetup).ApplyKeys(s, e); err != nil {
			return err
		}
	}
	return nil
}
