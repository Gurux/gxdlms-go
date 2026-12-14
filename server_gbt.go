package dlms

import (
	"fmt"

	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/types"
)

func (g *GXDLMSServer) addGeneralBlock(out *types.GXByteBuffer, control byte, payload []byte) error {
	q := &g.session
	if q.gbtTX == 0xffff {
		return fmt.Errorf("GBT block number exhausted")
	}
	q.gbtTX++
	packet := types.NewGXByteBuffer()
	if err := packet.SetUint8(byte(enums.CommandGeneralBlockTransfer)); err != nil {
		return err
	}
	if err := packet.SetUint8(control); err != nil {
		return err
	}
	if err := packet.SetUint16(q.gbtTX); err != nil {
		return err
	}
	if err := packet.SetUint16(q.gbtRX); err != nil {
		return err
	}
	if err := types.SetObjectCount(len(payload), packet); err != nil {
		return err
	}
	if err := packet.Set(payload); err != nil {
		return err
	}
	q.gbtLast = append([]byte(nil), packet.Array()...)
	q.gbtLastTX = q.gbtTX
	if useHdlc(g.Settings.InterfaceType) {
		if err := out.Set([]byte{0xe6, 0xe7, 0}); err != nil {
			return err
		}
	}
	if err := out.Set(packet.Array()); err != nil {
		return err
	}
	return nil
}
func (g *GXDLMSServer) nextGeneralBlock(out *types.GXByteBuffer) error {
	q := &g.session
	capacity := int(g.Settings.MaxPduSize()) - 9
	if capacity < 1 {
		return fmt.Errorf("PDU too small for GBT")
	}
	count := min(capacity, len(q.gbtOutput))
	control := byte(1)
	if count == len(q.gbtOutput) {
		control |= 0x80
	}
	payload := q.gbtOutput[:count]
	if err := g.addGeneralBlock(out, control, payload); err != nil {
		return err
	}
	q.gbtOutput = q.gbtOutput[count:]
	return nil
}
func (g *GXDLMSServer) generalBlock(data, out *types.GXByteBuffer) error {
	s := g.Settings
	q := &g.session
	if s.NegotiatedConformance&enums.ConformanceGeneralBlockTransfer == 0 || s.Connected&enums.ConnectionStateDlms == 0 {
		return fmt.Errorf("GBT was not negotiated")
	}
	control, err := data.Uint8()
	if err != nil || control&0x3f == 0 {
		return fmt.Errorf("invalid GBT control")
	}
	number, err := data.Uint16()
	if err != nil {
		return err
	}
	ack, err := data.Uint16()
	if err != nil {
		return err
	}
	n, err := types.GetObjectCount(data)
	if err != nil || n != data.Available() {
		return fmt.Errorf("invalid GBT length")
	}
	if n == 0 {
		if len(q.gbtOutput) == 0 {
			return nil
		}
		if ack == q.gbtLastTX-1 {
			if useHdlc(s.InterfaceType) {
				if err := out.Set([]byte{0xe6, 0xe7, 0}); err != nil {
					return err
				}
			}
			if err := out.Set(q.gbtLast); err != nil {
				return err
			}
			return nil
		}
		if ack != q.gbtLastTX {
			return fmt.Errorf("invalid GBT acknowledgement")
		}
		q.gbtRX = number
		return g.nextGeneralBlock(out)
	}
	if len(q.gbtInput) == 0 && number == 1 {
		q.gbtRX = 0
		q.gbtTX = 0
		q.gbtLastTX = 0
		q.gbtOutput = nil
	}
	if number == q.gbtRX {
		if useHdlc(s.InterfaceType) {
			if err := out.Set([]byte{0xe6, 0xe7, 0}); err != nil {
				return err
			}
		}
		if err := out.Set(q.gbtLast); err != nil {
			return err
		}
		return nil
	}
	if number != q.gbtRX+1 || ack > q.gbtTX || len(q.gbtInput)+n > 4*1024*1024 {
		return fmt.Errorf("invalid GBT sequence or size")
	}
	part := make([]byte, n)
	if err := data.Get(part); err != nil {
		return err
	}
	q.gbtInput = append(q.gbtInput, part...)
	q.gbtRX = number
	if control&0x80 == 0 {
		return g.addGeneralBlock(out, 0x81, nil)
	}
	complete := append([]byte(nil), q.gbtInput...)
	info := NewGXReplyData()
	info.Data = types.NewGXByteBufferWithData(complete)
	info.SetIsComplete(true)
	if err = GetPdu(s, info); err != nil {
		return err
	}
	if err = g.service(info.Command(), info.Data, out, info.CipheredCommand()); err != nil {
		return err
	}
	raw := out.Array()
	if useHdlc(s.InterfaceType) && len(raw) >= 3 {
		raw = raw[3:]
	}
	if len(raw) > 0 && raw[0] != byte(enums.CommandGeneralBlockTransfer) {
		q.gbtOutput = append([]byte(nil), raw...)
		out.Clear()
		if err = g.nextGeneralBlock(out); err != nil {
			return err
		}
	}
	q.gbtInput = nil
	return nil
}
