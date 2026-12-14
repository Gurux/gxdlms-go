package compression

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
// Gurux Device Framework is Open Source software; you can redistribute it
// and/or modify it under the terms of the GNU General Public License
// as published by the Free Software Foundation; version 2 of the License.
// Gurux Device Framework is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.
// See the GNU General Public License for more details.
//
// More information of Gurux products: https://www.gurux.org
//
// This code is licensed under the GNU General Public License v2.
// Full text may be retrieved at http://www.gnu.org/licenses/gpl-2.0.txt
//---------------------------------------------------------------------------

import (
	"fmt"

	"github.com/Gurux/gxdlms-go/enums"
)

// GXCompressionOptions contains configurable V.44 compression settings.
type GXCompressionOptions struct {
	algorithm enums.Compression
	GXV44CompressionOptions
}

// GXV44CompressionOptions holds the parameters supplied to the V.44 handler.
type GXV44CompressionOptions struct {
	defaultCodewordSize int
	defaultOrdinalSize  int
	maxCodewords        uint16
	maximumStringLength enums.MaximumStringLength
	historyLimit        int
}

// NewGXCompressionOptions creates compression options with C# default values.
func NewGXCompressionOptions() *GXCompressionOptions {
	return &GXCompressionOptions{GXV44CompressionOptions: *NewGXV44CompressionOptions()}
}

// NewGXV44CompressionOptions creates V.44 compression options.
func NewGXV44CompressionOptions() *GXV44CompressionOptions {
	return &GXV44CompressionOptions{
		defaultCodewordSize: 6,
		defaultOrdinalSize:  7,
		maxCodewords:        1024,
		maximumStringLength: enums.MaximumStringLength255,
		historyLimit:        3072,
	}
}

// EnableCompression reports whether V.44 compression is enabled.
func (g *GXCompressionOptions) EnableCompression() bool {
	return g.algorithm == enums.CompressionV44
}

// SetEnableCompression enables or disables V.44 compression.
func (g *GXCompressionOptions) SetEnableCompression(value bool) {
	if value {
		g.algorithm = enums.CompressionV44
	} else {
		g.algorithm = enums.CompressionNone
	}
}

// Algorithm returns the algorithm.
func (g *GXCompressionOptions) Algorithm() enums.Compression { return g.algorithm }

// SetAlgorithm sets algorithm.
func (g *GXCompressionOptions) SetAlgorithm(value enums.Compression) error {
	if value != enums.CompressionNone && value != enums.CompressionV44 {
		return fmt.Errorf("unsupported compression algorithm %d", value)
	}
	g.algorithm = value
	return nil
}

// V44 returns the V.44 compression options.
func (g *GXCompressionOptions) V44() *GXV44CompressionOptions { return &g.GXV44CompressionOptions }

// HistoryLimit returns the history limit.
func (g *GXV44CompressionOptions) HistoryLimit() int { return g.historyLimit }

// SetHistoryLimit sets history limit.
func (g *GXV44CompressionOptions) SetHistoryLimit(value int) { g.historyLimit = value }

// DefaultCodewordSize returns the default codeword size.
func (g *GXV44CompressionOptions) DefaultCodewordSize() int {
	return g.defaultCodewordSize
}

// SetDefaultCodewordSize sets the default codeword size.
func (g *GXV44CompressionOptions) SetDefaultCodewordSize(value int) error {
	if value < 6 || value > 120 {
		return fmt.Errorf("default codeword size must be between 6 and 120")
	}
	g.defaultCodewordSize = value
	return nil
}

// DefaultOrdinalSize returns the default ordinal size.
func (g *GXV44CompressionOptions) DefaultOrdinalSize() int {
	return g.defaultOrdinalSize
}

// SetDefaultOrdinalSize sets the default ordinal size.
func (g *GXV44CompressionOptions) SetDefaultOrdinalSize(value int) error {
	if value < 7 || value > 8 {
		return fmt.Errorf("default ordinal size must be between 7 and 8")
	}
	g.defaultOrdinalSize = value
	return nil
}

// MaxCodewords returns the maximum number of codewords that can be processed.
func (g *GXV44CompressionOptions) MaxCodewords() uint16 {
	return g.maxCodewords
}

// SetMaxCodewords sets the maximum number of codewords that can be processed.
func (g *GXV44CompressionOptions) SetMaxCodewords(value uint16) {
	g.maxCodewords = value
}

// MaximumStringLength returns the configured maximum string length.
func (g *GXV44CompressionOptions) MaximumStringLength() enums.MaximumStringLength {
	return g.maximumStringLength
}

// SetMaximumStringLength sets the configured maximum string length.
func (g *GXV44CompressionOptions) SetMaximumStringLength(value enums.MaximumStringLength) {
	g.maximumStringLength = value
}

// MaxDictionarySize returns the maximum dictionary size.
func (g *GXV44CompressionOptions) MaxDictionarySize() uint32 {
	return uint32(g.historyLimit)
}

// SetMaxDictionarySize sets the maximum dictionary size.
func (g *GXV44CompressionOptions) SetMaxDictionarySize(value uint32) {
	g.historyLimit = int(value)
}
