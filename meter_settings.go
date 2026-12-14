package dlms

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/objects"
	"github.com/Gurux/gxdlms-go/types"
)

type meterClock struct {
	value types.GXDateTime
	tick  time.Time
}

func (m *MeterState) loadSettings() error {
	m.saved = map[string]map[string]string{}
	m.clocks = map[string]meterClock{}
	if !m.config.PersistSettings {
		return nil
	}
	info, err := os.Stat("meter-settings.json")
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if info.Size() > 4*1024*1024 {
		return fmt.Errorf("meter settings are too large")
	}
	data, err := os.ReadFile("meter-settings.json")
	if err != nil {
		return err
	}
	if err = json.Unmarshal(data, &m.saved); err != nil {
		return err
	}
	if m.saved == nil {
		return fmt.Errorf("invalid meter settings")
	}
	return nil
}
func (m *MeterState) initializeSettings(g *GXDLMSServer, local map[string]objects.IGXDLMSBase) error {
	for ln, attributes := range m.saved {
		o := local[ln]
		if o == nil || m.objects[ln] != nil && !m.clocks[ln].tick.IsZero() {
			continue
		}
		for index, encoded := range attributes {
			i, err := strconv.Atoi(index)
			if err != nil || i < 2 || i > o.GetAttributeCount() {
				return fmt.Errorf("invalid persisted attribute")
			}
			raw, err := hex.DecodeString(encoded)
			if err != nil {
				return err
			}
			info := internal.GXDataInfo{}
			v, err := internal.GetData(g.Settings, types.NewGXByteBufferWithData(raw), &info)
			if err != nil {
				return err
			}
			e := internal.NewValueEventArgs(g.Settings, o, byte(i))
			e.Value = v
			if err = o.SetValue(g.Settings, e); err != nil || e.Error != 0 {
				return fmt.Errorf("invalid persisted value for %s/%d", ln, i)
			}
		}
	}
	for ln, o := range local {
		if clock, ok := o.(*objects.GXDLMSClock); ok {
			if _, exists := m.clocks[ln]; !exists {
				m.clocks[ln] = meterClock{value: clock.Time, tick: time.Now()}
			}
		}
	}
	g.PreRead = func(events []*internal.ValueEventArgs) {
		for _, e := range events {
			if clock, ok := e.Target.(*objects.GXDLMSClock); ok && e.Index == 2 {
				anchor := m.clocks[clock.LogicalName()]
				clock.Time = anchor.value
				clock.Time.Value = anchor.value.Value.Add(time.Since(anchor.tick))
			}
		}
	}
	checkpoint := func(events []*internal.ValueEventArgs) {
		changed := false
		for _, e := range events {
			if e.Error != 0 {
				continue
			}
			o, ok := e.Target.(objects.IGXDLMSBase)
			if !ok || o.Base().ObjectType() == 15 || o.Base().ObjectType() == 64 {
				continue
			}
			ln := o.Base().LogicalName()
			if clock, ok := o.(*objects.GXDLMSClock); ok {
				m.clocks[ln] = meterClock{value: clock.Time, tick: time.Now()}
			}
			if !e.Action {
				read := internal.NewValueEventArgs(g.Settings, o, e.Index)
				value, err := o.GetValue(g.Settings, read)
				if err != nil {
					e.Error = 1
					continue
				}
				b := types.NewGXByteBuffer()
				if read.ByteArray {
					raw, ok := value.([]byte)
					if !ok {
						e.Error = 1
						continue
					}
					_ = b.Set(raw)
				} else {
					if err = appendData(g.Settings, o, e.Index, b, value); err != nil {
						e.Error = 1
						continue
					}
				}
				if m.saved[ln] == nil {
					m.saved[ln] = map[string]string{}
				}
				m.saved[ln][strconv.Itoa(int(e.Index))] = hex.EncodeToString(b.Array())
				changed = true
			}
		}
		if changed && m.config.PersistSettings {
			if err := m.saveSettings(); err != nil {
				for _, e := range events {
					e.Error = 1
				}
			}
		}
	}
	g.PostWrite = checkpoint
	g.PostAction = func(events []*internal.ValueEventArgs) {
		for _, e := range events {
			e.Action = true
		}
		checkpoint(events)
	}
	return nil
}
func (m *MeterState) saveSettings() error {
	data, err := json.Marshal(m.saved)
	if err != nil {
		return err
	}
	f, err := os.OpenFile("meter-settings.json.tmp", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	ce := f.Close()
	if err != nil {
		return err
	}
	if ce != nil {
		return ce
	}
	return os.Rename("meter-settings.json.tmp", "meter-settings.json")
}
