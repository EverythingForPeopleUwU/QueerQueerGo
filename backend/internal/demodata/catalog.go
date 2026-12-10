// SPDX-License-Identifier: AGPL-3.0-or-later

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

func Catalog() (*catalog.Catalog, error) {
	var creators []catalog.Profile
	if err := json.Unmarshal(creatorsJSON, &creators); err != nil {
		return nil, fmt.Errorf("decode catalog fixtures: %w", err)
	}
	var collection catalog.CollectionSeed
	if err := json.Unmarshal(collectionJSON, &collection); err != nil {
		return nil, fmt.Errorf("decode featured collection fixture: %w", err)
	}
	return catalog.New(creators, collection)
}
