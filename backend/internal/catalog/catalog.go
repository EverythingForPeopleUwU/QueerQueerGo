// SPDX-License-Identifier: AGPL-3.0-or-later

package catalog

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Creator contains only data intended for the public catalog.
type Creator struct {
	Slug        string   `json:"slug"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Languages   []string `json:"languages"`
	Topics      []string `json:"topics"`
	Platforms   []string `json:"platforms"`
	Cover       string   `json:"cover"`
}

type Filter struct {
	Query    string
	Language string
	Topic    string
	Platform string
}

type Facets struct {
	Languages []string `json:"languages"`
	Topics    []string `json:"topics"`
	Platforms []string `json:"platforms"`
}

type Result struct {
	Creators []Creator `json:"creators"`
	Facets   Facets    `json:"facets"`
}

type Catalog struct {
	creators []Creator
	bySlug   map[string]Creator
	facets   Facets
}

func New(creators []Creator) (*Catalog, error) {
	c := &Catalog{creators: slices.Clone(creators), bySlug: make(map[string]Creator, len(creators))}
	languages, topics, platforms := map[string]struct{}{}, map[string]struct{}{}, map[string]struct{}{}
	for _, creator := range c.creators {
		if creator.Slug == "" || creator.Name == "" {
			return nil, fmt.Errorf("catalog fixture must have a slug and name")
		}
		if _, exists := c.bySlug[creator.Slug]; exists {
			return nil, fmt.Errorf("duplicate catalog slug %q", creator.Slug)
		}
		c.bySlug[creator.Slug] = creator
		for _, lang := range creator.Languages {
			languages[lang] = struct{}{}
		}
		for _, topic := range creator.Topics {
			topics[topic] = struct{}{}
		}
		for _, platform := range creator.Platforms {
			platforms[platform] = struct{}{}
		}
	}
	c.facets = Facets{
		Languages: slices.Sorted(maps.Keys(languages)),
		Topics:    slices.Sorted(maps.Keys(topics)),
		Platforms: slices.Sorted(maps.Keys(platforms)),
	}
	return c, nil
}

func (c *Catalog) List(filter Filter) Result {
	result := Result{Creators: make([]Creator, 0), Facets: c.facets}
	terms := strings.Fields(normalize(filter.Query))
	for _, creator := range c.creators {
		if !includes(creator.Languages, filter.Language) || !includes(creator.Topics, filter.Topic) || !includes(creator.Platforms, filter.Platform) {
			continue
		}
		fields := []string{creator.Name, creator.Description, strings.Join(creator.Topics, " ")}
		content := normalize(strings.Join(fields, " "))
		if slices.ContainsFunc(terms, func(term string) bool { return !strings.Contains(content, term) }) {
			continue
		}
		result.Creators = append(result.Creators, creator)
	}
	return result
}

func (c *Catalog) Find(slug string) (Creator, bool) {
	creator, ok := c.bySlug[slug]
	return creator, ok
}

func normalize(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	return strings.ReplaceAll(value, "ё", "е")
}

func includes(values []string, expected string) bool {
	if expected == "" {
		return true
	}
	return slices.ContainsFunc(values, func(value string) bool {
		return normalize(value) == normalize(expected)
	})
}
