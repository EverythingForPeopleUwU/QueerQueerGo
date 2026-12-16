// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

package demodata

import (
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/catalog"
)

//go:embed creators.json
var creatorsJSON []byte

//go:embed collection.json
var collectionJSON []byte

func Load() ([]catalog.Profile, catalog.CollectionSeed, error) {
	var collection catalog.CollectionSeed
	var creators []catalog.Profile
	if err := json.Unmarshal(creatorsJSON, &creators); err != nil {
		return nil, collection, fmt.Errorf("decode catalog fixtures: %w", err)
	}
	if err := json.Unmarshal(collectionJSON, &collection); err != nil {
		return nil, collection, fmt.Errorf("decode featured collection fixture: %w", err)
	}
	return creators, collection, nil
}
