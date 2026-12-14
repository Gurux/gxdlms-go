// --------------------------------------------------------------------------
// Gurux Ltd
//
// Copyright (c) Gurux Ltd.
//
// This file is part of Gurux Device Framework.
//
// Commit: $Format:%H$
// Date:   $Format:%cI$
//
// This software is available under either of the following licenses:
//
// 1. GNU General Public License, version 2 only (GPL-2.0-only).
//    See the LICENSE file included with this distribution.
//
// 2. A commercial license granted by Gurux Ltd under a separate written
//    agreement. Use under this option requires a valid commercial license
//    and is governed by the terms of that agreement.
//
// If you have not obtained a commercial license from Gurux Ltd,
// use of this software is governed by GPL-2.0-only.
//
// Commercial licensing: https://www.gurux.fi/
//
// SPDX-License-Identifier: GPL-2.0-only OR LicenseRef-Gurux-Commercial
// --------------------------------------------------------------------------

package objects

import "bufio"

// GXXMLReader is the Go initialism spelling of the existing XML reader type.
// Both names have identical type identity and share the same implementation.
type GXXMLReader = GXXmlReader

// GXXMLWriter is the Go initialism spelling of the existing XML writer type.
type GXXMLWriter = GXXmlWriter

// GXXMLWriterSettings is the Go initialism spelling of XML persistence settings.
// Existing mutable field names remain unchanged for source compatibility.
type GXXMLWriterSettings = GXXmlWriterSettings

// GXDLMSDataProtectionWrappedKey corrects the historical wrapped-key spelling
// while retaining the same type identity and mutable key fields.
type GXDLMSDataProtectionWrappedKey = GXDLMSDataProtectionWrappeddKey

// NewGXXMLReaderFromStream creates a reader over the caller-owned input stream.
// Closing the reader does not close the stream.
func NewGXXMLReaderFromStream(stream *bufio.Reader) *GXXMLReader {
	return NewGXXmlReaderFromStream(stream)
}
