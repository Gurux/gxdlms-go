package dlms

import (
	"fmt"
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/objects"
	"github.com/Gurux/gxdlms-go/types"
)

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
	case enums.CommandSetRequest:
		err = handleSetRequest(s, g, data, out, nil, ciphered)
	case enums.CommandMethodRequest:
		err = handleMethodRequest(s, g, data, nil, out, nil, ciphered)
	case enums.CommandAccessRequest:
		err = g.access(data, out, ciphered)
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

func (g *GXDLMSServer) access(data, out *types.GXByteBuffer, ciphered enums.Command) error {
	s := g.Settings
	invoke, err := data.Uint32()
	if err != nil {
		return err
	}
	n, err := types.GetObjectCount(data)
	if err != nil || n > data.Available() || n != 0 && n != 12 {
		return fmt.Errorf("invalid access timestamp")
	}
	if n != 0 {
		date := make([]byte, n)
		if err := data.Get(date); err != nil {
			return err
		}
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
	items := make([]item, count)
	for i := range items {
		kind, err := data.Uint8()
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
	if err := body.SetUint8(0); err != nil {
		return err
	}
	if err := types.SetObjectCount(count, body); err != nil {
		return err
	}
	results := types.NewGXByteBuffer()
	if err := types.SetObjectCount(count, results); err != nil {
		return err
	}
	var keyActions []*internal.ValueEventArgs
	for _, it := range items {
		err = nil
		e := internal.NewValueEventArgs(s, it.object, it.index)
		e.Server = g
		e.Parameters = it.value
		e.Value = it.value
		encoded := types.NewGXByteBuffer()
		if it.object == nil {
			e.Error = enums.ErrorCodeUndefinedObject
		} else {
			switch it.kind {
			case 1:
				if g.NotifyGetAttributeAccess(e)&int(enums.AccessModeRead) == 0 {
					e.Error = enums.ErrorCodeReadWriteDenied
				} else {
					g.NotifyRead([]*internal.ValueEventArgs{e})
					value := e.Value
					if !e.Handled {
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
				if g.NotifyGetAttributeAccess(e)&int(enums.AccessModeWrite) == 0 || it.index == 1 {
					e.Error = enums.ErrorCodeReadWriteDenied
				} else {
					g.NotifyWrite([]*internal.ValueEventArgs{e})
					if !e.Handled {
						if err = it.object.SetValue(s, e); err != nil {
							e.Error = enums.ErrorCodeUnmatchedType
						}
					}
					g.NotifyPostWrite([]*internal.ValueEventArgs{e})
				}
			case 3:
				e.Action = true
				if g.NotifyGetMethodAccess(e)&int(enums.MethodAccessModeAccess) == 0 {
					e.Error = enums.ErrorCodeReadWriteDenied
				} else {
					g.NotifyPreAction([]*internal.ValueEventArgs{e})
					var raw []byte
					if e.Handled {
						raw, _ = e.Value.([]byte)
					} else {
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
	if err := body.Set(results.Array()); err != nil {
		return err
	}
	if err = getLNPdu(NewGXDLMSLNParameters(s, invoke, enums.CommandAccessResponse, 0xff, nil, body, 0xff, ciphered), out); err != nil {
		return err
	}
	for _, e := range keyActions {
		if err := e.Target.(*objects.GXDLMSSecuritySetup).ApplyKeys(s, e); err != nil {
			return err
		}
	}
	return nil
}
