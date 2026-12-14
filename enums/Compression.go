package enums

// Compression selects the compression algorithm for protected DLMS messages.
type Compression int

// Values for Compression.
const (
	CompressionNone Compression = iota
	CompressionV44
)
