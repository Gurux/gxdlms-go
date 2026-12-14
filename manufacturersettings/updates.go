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

package manufacturersettings

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ProfileSource downloads manufacturer profiles. The zero value uses the
// Gurux catalog and a 30-second timeout for each HTTP request.
type ProfileSource struct {
	// BaseURL is the directory containing files.xml and the OBX profiles.
	BaseURL string
	// Client optionally supplies a caller-owned HTTP client.
	Client *http.Client
}

type profileManifest struct {
	XMLName xml.Name `xml:"Files"`
	Files   []struct {
		Name     string `xml:",chardata"`
		Modified string `xml:"Modified,attr"`
	} `xml:"File"`
}

func parseManifest(raw []byte) (map[string]string, error) {
	var manifest profileManifest
	if err := xml.Unmarshal(raw, &manifest); err != nil {
		return nil, err
	}
	dates := make(map[string]string)
	for _, entry := range manifest.Files {
		name := strings.TrimSpace(entry.Name)
		if !filepath.IsLocal(name) || strings.ContainsAny(name, "/\\:") || !strings.EqualFold(filepath.Ext(name), ".obx") {
			return nil, fs.ErrInvalid
		}
		if _, err := time.Parse("02-01-2006", entry.Modified); err != nil {
			return nil, err
		}
		if _, ok := dates[name]; ok {
			return nil, fs.ErrInvalid
		}
		dates[name] = entry.Modified
	}
	if len(dates) == 0 {
		return nil, fs.ErrInvalid
	}
	return dates, nil
}

// IsFirstRun reports whether dir lacks a local manifest. Other filesystem
// errors are returned so an unreadable catalog is not treated as missing.
func IsFirstRun(dir string) (bool, error) {
	_, err := os.Stat(filepath.Join(dir, "files.xml"))
	if errors.Is(err, fs.ErrNotExist) {
		return true, nil
	}
	return false, err
}

func (s ProfileSource) fetch(ctx context.Context, name string) ([]byte, error) {
	base := s.BaseURL
	if base == "" {
		base = "https://www.gurux.fi/obis"
	}
	client := s.Client
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(base, "/")+"/"+url.PathEscape(name), nil)
	if err != nil {
		return nil, err
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return nil, &url.Error{Op: http.MethodGet, URL: req.URL.String(), Err: errors.New(res.Status)}
	}
	const limit = 16 << 20
	raw, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if len(raw) > limit {
		return nil, io.ErrShortBuffer
	}
	return raw, err
}

// UpdatesAvailable compares the local manifest with the remote one.
// Missing profiles also count as updates. Network and parsing errors are
// returned, including cancellation through ctx.
func (s ProfileSource) UpdatesAvailable(ctx context.Context, dir string) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	local, err := os.ReadFile(filepath.Join(dir, "files.xml"))
	if errors.Is(err, fs.ErrNotExist) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	installed, err := parseManifest(local)
	if err != nil {
		return false, err
	}
	raw, err := s.fetch(ctx, "files.xml")
	if err != nil {
		return false, err
	}
	available, err := parseManifest(raw)
	if err != nil {
		return false, err
	}
	for name, date := range available {
		if installed[name] != date {
			return true, nil
		}
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return true, nil
			}
			return false, err
		}
	}
	return false, nil
}

// Update downloads and validates the catalog before replacing files in dir.
// Individual downloads are limited to 16 MiB. Cancellation through ctx or
// invalid input aborts staging. A filesystem error during installation may
// leave some new profiles in place. The manifest is installed last.
// Callers must serialize updates to the same directory.
func (s ProfileSource) Update(ctx context.Context, dir string) error {
	raw, err := s.fetch(ctx, "files.xml")
	if err != nil {
		return err
	}
	available, err := parseManifest(raw)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(dir, ".profiles-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(stage) }()
	if err = os.WriteFile(filepath.Join(stage, "files.xml"), raw, 0600); err != nil {
		return err
	}
	for name := range available {
		body, err := s.fetch(ctx, name)
		if err != nil {
			return err
		}
		if _, err = ReadManufacturer(bytes.NewReader(body)); err != nil {
			return &os.PathError{Op: "decode", Path: name, Err: err}
		}
		if err = os.WriteFile(filepath.Join(stage, name), body, 0600); err != nil {
			return err
		}
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	for name := range available {
		if err = os.Rename(filepath.Join(stage, name), filepath.Join(dir, name)); err != nil {
			return err
		}
	}
	return os.Rename(filepath.Join(stage, "files.xml"), filepath.Join(dir, "files.xml"))
}
