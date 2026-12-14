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

import (
	_ "embed"
	"encoding/json"
	"strings"
)

//go:embed locales/en.json
var cosemEnglishJSON []byte

// The catalog is initialized once and is never mutated after initialization.
var cosemEnglish = func() map[string]string {
	var entries map[string]string
	if err := json.Unmarshal(cosemEnglishJSON, &entries); err != nil {
		panic(err)
	}
	return entries
}()

// SetLocale selects the caller's preferred locale for COSEM attribute and method
// labels. English is the fallback until a matching catalog is available. Like
// other object mutations, this requires external synchronization if shared.
func (g *GXDLMSObject) SetLocale(locale string) { g.locale = locale }

// Locale returns the caller-selected locale, or an empty string for English.
func (g *GXDLMSObject) Locale() string { return g.locale }

func cosemNames(base *GXDLMSObject, keys ...string) []string {
	// Only English ships currently. All caller locales deliberately use that
	// catalog, never the process locale. The per-object selection is retained.
	ret := make([]string, len(keys))
	for i, key := range keys {
		if value, ok := cosemEnglish[key]; ok {
			ret[i] = value
		} else {
			ret[i] = strings.TrimPrefix(key, "Cosem")
		}
	}
	return ret
}
