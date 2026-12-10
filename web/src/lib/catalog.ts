// SPDX-License-Identifier: AGPL-3.0-or-later

export interface Creator {
  slug: string;
  name: string;
  description: string;
  languages: string[];
  topics: string[];
  platforms: string[];
  cover: 'culture' | 'games' | 'science' | 'audio' | 'cinema' | 'travel';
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
export const collectionPath = '/collections';

export function catalogPath(params: Pick<URLSearchParams, 'toString'>): string {
  const query = params.toString();
  return query ? '/?' + query : '/';
}

export function creatorPath(slug: string, from: string, work = false): string {
  const path = '/creators/' + encodeURIComponent(slug) + (work ? '/work' : '');
  return from === '/' ? path : path + '?' + new URLSearchParams({ from });
}

export function catalogReturnPath(from: string | null): string {
  return from === collectionPath || from?.startsWith('/?') ? from : '/';
}
