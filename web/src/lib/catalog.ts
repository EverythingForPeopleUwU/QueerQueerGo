// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

export type SocialPlatform = 'instagram' | 'tiktok' | 'youtube' | 'other';
export interface SocialLink { platform: SocialPlatform; url: string }

export interface Creator {
  link?: string;
  socialLinks?: SocialLink[];
  slug: string;
  name: string;
  description: string;
  languages: string[];
  topics: string[];
  platforms: string[];
  cover: string;
  featuredTitle?: string;
}

export interface Work {
  title: string;
  format: string;
  summary: string;
  cover: Creator['cover'];
  paragraphs: string[];
}

export interface Profile extends Creator {
  about?: string;
  work?: Work;
}

export interface Collection {
  title: string;
  description: string;
  creators: Creator[];
}

export interface CatalogResponse {
  creators: Creator[];
  collectionTitle: string;
  facets: {
    languages: string[];
    topics: string[];
    platforms: string[];
  };
}

export const filterKeys = ['language', 'topic', 'platform'] as const;
export type FilterKey = (typeof filterKeys)[number];
export const catalogRoot = '/creauthorix';
export const collectionPath = '/collections';

export function catalogPath(params: Pick<URLSearchParams, 'toString'>): string {
  const query = params.toString();
  return query ? catalogRoot + '?' + query : catalogRoot;
}

export function creatorPath(slug: string, from: string, work = false): string {
  const path = '/creators/' + encodeURIComponent(slug) + (work ? '/work' : '');
  return from === catalogRoot ? path : path + '?' + new URLSearchParams({ from });
}

export function catalogReturnPath(from: string | null): string {
  if (from === collectionPath || from?.startsWith(catalogRoot + '?')) return from;
  if (from?.startsWith('/?')) return catalogRoot + from.slice(1);
  return catalogRoot;
}


export function socialLinks(creator: Pick<Creator, 'link' | 'socialLinks'>): SocialLink[] {
  const extra = (creator.socialLinks ?? []).filter(({ url }) => {
    try {
      const parsed = new URL(url);
      return parsed.protocol === 'https:' && !parsed.username && !parsed.password;
    } catch {
      return false;
    }
  });
  if (!creator.link) return extra;
  try {
    const url = new URL(creator.link);
    if (url.protocol !== 'https:' || url.username || url.password) return extra;
    const host = url.hostname;
    const platform = (['instagram', 'tiktok', 'youtube'] as const).find((p) =>
      host === p + '.com' || host.endsWith('.' + p + '.com') || (p === 'youtube' && host === 'youtu.be'));
    return [{ platform: platform ?? 'other', url: creator.link }, ...extra];
  } catch {
    return extra;
  }
}
