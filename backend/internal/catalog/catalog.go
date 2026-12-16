// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

package catalog

// Creator contains only data intended for the public catalog.
type SocialLink struct {
	Platform string `json:"platform"`
	URL      string `json:"url"`
}

type Creator struct {
	Link          string       `json:"link,omitempty"`
	SocialLinks   []SocialLink `json:"socialLinks,omitempty"`
	Slug          string       `json:"slug"`
	Name          string       `json:"name"`
	Description   string       `json:"description"`
	Languages     []string     `json:"languages"`
	Topics        []string     `json:"topics"`
	Platforms     []string     `json:"platforms"`
	Cover         string       `json:"cover"`
	FeaturedTitle string       `json:"featuredTitle,omitempty"`
}

type Profile struct {
	Creator
	About string `json:"about,omitempty"`
	Work  *Work  `json:"work,omitempty"`
}

type Work struct {
	Title      string   `json:"title"`
	Format     string   `json:"format"`
	Summary    string   `json:"summary"`
	Cover      string   `json:"cover"`
	Paragraphs []string `json:"paragraphs"`
}

type CollectionSeed struct {
	Title        string   `json:"title"`
	Description  string   `json:"description"`
	CreatorSlugs []string `json:"creatorSlugs"`
}

type Collection struct {
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Creators    []Creator `json:"creators"`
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
	Creators        []Creator `json:"creators"`
	Facets          Facets    `json:"facets"`
	CollectionTitle string    `json:"collectionTitle"`
}
