// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

package publication

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"strings"
	"testing"
)

func TestCoverUploadStoresOnlyBoundedJPEG(t *testing.T) {
	var original bytes.Buffer
	if err := png.Encode(&original, image.NewRGBA(image.Rect(0, 0, 1600, 20))); err != nil {
		t.Fatal(err)
	}
	original.WriteString("private original metadata")
	cover, ok := normalizeCover(coverUploadPrefix + base64.StdEncoding.EncodeToString(original.Bytes()))
	if !ok || !strings.HasPrefix(cover, coverPrefix) {
		t.Fatal("expected a JPEG cover")
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(cover, coverPrefix))
	if err != nil || len(raw) > maxCoverOutput || bytes.Contains(raw, []byte("private original metadata")) {
		t.Fatal("expected bounded re-encoded bytes without original metadata", err)
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil || format != "jpeg" || cfg.Width != 1200 {
		t.Fatalf("unexpected cover: %v %s %v", cfg, format, err)
	}
	if _, ok := normalizeCover("upload:" + base64.StdEncoding.EncodeToString([]byte("<svg/>"))); ok {
		t.Fatal("non-raster cover accepted")
	}
}
