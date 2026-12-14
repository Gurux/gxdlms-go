package objects

import (
	"bytes"
	"testing"

	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
)

func TestProfileGetDataSelectedColumn(t *testing.T) {
	obj, err := NewGXDLMSData("1.0.0.0.0.255", 0)
	if err != nil {
		t.Fatal(err)
	}
	obj.Value = uint8(42)
	profile := GXDLMSProfileGeneric{CaptureObjects: []types.GXKeyValuePair[IGXDLMSBase, *GXDLMSCaptureObject]{
		{Key: obj, Value: NewGXDLMSCaptureObject(1, 0)},
		{Key: obj, Value: NewGXDLMSCaptureObject(2, 0)},
	}}
	rows := [][]any{{[]byte{1, 0, 0, 0, 0, 255}, uint8(42)}}
	want := []byte{byte(enums.DataTypeArray), 1, byte(enums.DataTypeStructure), 1, byte(enums.DataTypeUint8), 42}
	for _, end := range []uint16{0, 2} {
		e := &internal.ValueEventArgs{Selector: 2, Parameters: []any{uint32(1), uint32(1), uint16(2), end}}
		got, err := profile.GetData(settings.NewGXDLMSSettings(nil), e, rows, nil)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("end %d: got %x, want %x", end, got, want)
		}
	}
}
