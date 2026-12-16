// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

package publication

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/png"
	"strings"
)

const coverPrefix = "data:image/jpeg;base64,"
const coverUploadPrefix = "upload:"
const maxCoverInput = 4 * 1024 * 1024
const maxCoverOutput = 120 * 1024

// Uploaded originals are decoded and discarded. Only a bounded raster without original metadata is stored.
func normalizeCover(value string) (string, bool) {
	switch value {
	case "", "culture", "games", "science", "audio", "cinema", "travel":
		return value, true
	}
	return normalizeImage(value, 1200, maxCoverOutput)
}

// ConsentProof requires real image content and strips metadata before private storage.
func ConsentProof(value string) ([]byte, bool) {
	normalized, ok := normalizeImage(value, 2400, 512*1024)
	if !ok {
		return nil, false
	}
	image, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(normalized, coverPrefix))
	return image, err == nil
}

func normalizeImage(value string, maxDimension, maxOutput int) (string, bool) {
	encoded, ok := strings.CutPrefix(value, coverUploadPrefix)
	if !ok || len(encoded) > base64.StdEncoding.EncodedLen(maxCoverInput) {
		return "", false
	}
	raw, err := base64.StdEncoding.Strict().DecodeString(encoded)
	if err != nil || len(raw) > maxCoverInput {
		return "", false
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 8192 || cfg.Height > 8192 || cfg.Width*cfg.Height > 24_000_000 {
		return "", false
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return "", false
	}
	bounds := img.Bounds()
	maxSide := max(bounds.Dx(), bounds.Dy())
	if maxSide > maxDimension {
		width := max(1, bounds.Dx()*maxDimension/maxSide)
		height := max(1, bounds.Dy()*maxDimension/maxSide)
		resized := image.NewRGBA(image.Rect(0, 0, width, height))
		for y := range height {
			for x := range width {
				pixel := color.RGBAModel.Convert(img.At(bounds.Min.X+x*bounds.Dx()/width, bounds.Min.Y+y*bounds.Dy()/height)).(color.RGBA)
				resized.SetRGBA(x, y, pixel)
			}
		}
		img = resized
	}
	var output bytes.Buffer
	for _, quality := range []int{82, 65, 45, 30} {
		output.Reset()
		if err := jpeg.Encode(&output, img, &jpeg.Options{Quality: quality}); err != nil {
			return "", false
		}
		if output.Len() <= maxOutput {
			return coverPrefix + base64.StdEncoding.EncodeToString(output.Bytes()), true
		}
	}
	return "", false
}
