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

import "github.com/Gurux/gxdlms-go/enums"

// GXCompressionArgs contains compression or decompression input and output.
type GXCompressionArgs struct {
	operation  enums.CompressionOperation
	options    *GXCompressionOptions
	inputData  []byte
	outputData []byte
}

// NewGXCompressionArgs creates compression arguments for the given operation.
func NewGXCompressionArgs(operation enums.CompressionOperation, options *GXCompressionOptions, inputData []byte) *GXCompressionArgs {
	return &GXCompressionArgs{
		operation: operation,
		options:   options,
		inputData: inputData,
	}
}

// Operation returns the compression operation to perform.
func (g *GXCompressionArgs) Operation() enums.CompressionOperation {
	return g.operation
}

// Options returns the compression options used for the operation.
func (g *GXCompressionArgs) Options() *GXCompressionOptions {
	return g.options
}

// InputData returns the input payload.
func (g *GXCompressionArgs) InputData() []byte {
	return g.inputData
}

// OutputData returns the resulting payload.
func (g *GXCompressionArgs) OutputData() []byte {
	return g.outputData
}

// SetOutputData stores the resulting payload.
func (g *GXCompressionArgs) SetOutputData(value []byte) {
	g.outputData = value
}
