package enums

import (
	"fmt"
	"strings"

	"github.com/Gurux/gxcommon-go"
)

// MaximumStringLength enumerates supported maximum string lengths.
type MaximumStringLength byte

const (
	// MaximumStringLength46 defines a maximum length of 46 characters.
	MaximumStringLength46 MaximumStringLength = 46
	// MaximumStringLength78 defines a maximum length of 78 characters.
	MaximumStringLength78 MaximumStringLength = 78
	// MaximumStringLength142 defines a maximum length of 142 characters.
	MaximumStringLength142 MaximumStringLength = 142
	// MaximumStringLength255 defines a maximum length of 255 characters.
	MaximumStringLength255 MaximumStringLength = 255
)

// MaximumStringLengthParse converts a string to a MaximumStringLength value.
func MaximumStringLengthParse(value string) (MaximumStringLength, error) {
	var ret MaximumStringLength
	var err error
	switch {
	case strings.EqualFold(value, "46"):
		ret = MaximumStringLength46
	case strings.EqualFold(value, "78"):
		ret = MaximumStringLength78
	case strings.EqualFold(value, "142"):
		ret = MaximumStringLength142
	case strings.EqualFold(value, "255"):
		ret = MaximumStringLength255
	default:
		err = fmt.Errorf("%w: %q", gxcommon.ErrUnknownEnum, value)
	}
	return ret, err
}

// String returns the XML-compatible numeric value.
func (g MaximumStringLength) String() string {
	var ret string
	switch g {
	case MaximumStringLength46:
		ret = "46"
	case MaximumStringLength78:
		ret = "78"
	case MaximumStringLength142:
		ret = "142"
	case MaximumStringLength255:
		ret = "255"
	default:
		ret = fmt.Sprintf("MaximumStringLength(%d)", byte(g))
	}
	return ret
}
