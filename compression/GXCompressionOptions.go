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
	enableCompression   bool
	defaultCodewordSize int
	defaultOrdinalSize  int
	maxCodewords        uint16
	maximumStringLength enums.MaximumStringLength
	maxDictionarySize   uint32
}

// NewGXCompressionOptions creates compression options with C# default values.
func NewGXCompressionOptions() *GXCompressionOptions {
	return &GXCompressionOptions{
		defaultCodewordSize: 6,
		defaultOrdinalSize:  7,
		maxCodewords:        1024,
		maximumStringLength: enums.MaximumStringLength255,
		maxDictionarySize:   3072,
	}
}

// EnableCompression reports whether V.44 compression is enabled.
func (g *GXCompressionOptions) EnableCompression() bool {
	return g.enableCompression
}

// SetEnableCompression enables or disables V.44 compression.
func (g *GXCompressionOptions) SetEnableCompression(value bool) {
	g.enableCompression = value
}

// DefaultCodewordSize returns the default codeword size.
func (g *GXCompressionOptions) DefaultCodewordSize() int {
	return g.defaultCodewordSize
}

// SetDefaultCodewordSize sets the default codeword size.
func (g *GXCompressionOptions) SetDefaultCodewordSize(value int) error {
	if value < 6 || value > 120 {
		return fmt.Errorf("default codeword size must be between 6 and 120")
	}
	g.defaultCodewordSize = value
	return nil
}

// DefaultOrdinalSize returns the default ordinal size.
func (g *GXCompressionOptions) DefaultOrdinalSize() int {
	return g.defaultOrdinalSize
}

// SetDefaultOrdinalSize sets the default ordinal size.
func (g *GXCompressionOptions) SetDefaultOrdinalSize(value int) error {
	if value < 7 || value > 8 {
		return fmt.Errorf("default ordinal size must be between 7 and 8")
	}
	g.defaultOrdinalSize = value
	return nil
}

// MaxCodewords returns the maximum number of codewords that can be processed.
func (g *GXCompressionOptions) MaxCodewords() uint16 {
	return g.maxCodewords
}

// SetMaxCodewords sets the maximum number of codewords that can be processed.
func (g *GXCompressionOptions) SetMaxCodewords(value uint16) {
	g.maxCodewords = value
}

// MaximumStringLength returns the configured maximum string length.
func (g *GXCompressionOptions) MaximumStringLength() enums.MaximumStringLength {
	return g.maximumStringLength
}

// SetMaximumStringLength sets the configured maximum string length.
func (g *GXCompressionOptions) SetMaximumStringLength(value enums.MaximumStringLength) {
	g.maximumStringLength = value
}

// MaxDictionarySize returns the maximum dictionary size.
func (g *GXCompressionOptions) MaxDictionarySize() uint32 {
	return g.maxDictionarySize
}

// SetMaxDictionarySize sets the maximum dictionary size.
func (g *GXCompressionOptions) SetMaxDictionarySize(value uint32) {
	g.maxDictionarySize = value
}
