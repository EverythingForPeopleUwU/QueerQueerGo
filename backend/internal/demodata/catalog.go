// SPDX-License-Identifier: AGPL-3.0-or-later

package demodata

import (
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/catalog"
)

//go:embed creators.json
var fixtures []byte

func Catalog() (*catalog.Catalog, error) {
	var creators []catalog.Creator
	if err := json.Unmarshal(fixtures, &creators); err != nil {
		return nil, fmt.Errorf("decode catalog fixtures: %w", err)
	}
	return catalog.New(creators)
}
