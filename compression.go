package dlms

import (
	"errors"
	"github.com/Gurux/gxdlms-go/compression"
	"github.com/Gurux/gxdlms-go/settings"
)

// CompressionOptions returns the live compression settings for this client.
func (g *GXDLMSClient) CompressionOptions() *compression.GXCompressionOptions {
	return &g.settings.CompressionOptions
}

// CompressionOptions returns the live compression settings for this server.
func (g *GXDLMSServer) CompressionOptions() *compression.GXCompressionOptions {
	return &g.Settings.CompressionOptions
}

// SetCompressionOptions copies the supplied options into the client.
func (g *GXDLMSClient) SetCompressionOptions(options *compression.GXCompressionOptions) error {
	return setCompressionOptions(g.settings, options)
}

// SetCompressionOptions copies the supplied options into the server.
func (g *GXDLMSServer) SetCompressionOptions(options *compression.GXCompressionOptions) error {
	return setCompressionOptions(g.Settings, options)
}

func setCompressionOptions(conf *settings.GXDLMSSettings, options *compression.GXCompressionOptions) error {
	if options == nil {
		return errors.New("compression options cannot be nil")
	}
	conf.CompressionOptions = *options
	return nil
}

// SetOnCompression registers the handler for compression and decompression.
func (g *GXDLMSServer) SetOnCompression(handler settings.CompressionEventHandler) {
	g.Settings.CompressionHandler = handler
}
