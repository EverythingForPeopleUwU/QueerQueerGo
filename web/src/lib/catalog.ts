// SPDX-License-Identifier: AGPL-3.0-or-later

export interface Creator {
  slug: string;
  name: string;
  description: string;
  languages: string[];
  topics: string[];
  platforms: string[];
  cover: 'culture' | 'games' | 'science' | 'audio' | 'cinema' | 'travel';
}

export interface CatalogResponse {
  creators: Creator[];
  facets: {
    languages: string[];
    topics: string[];
    platforms: string[];
  };
}

export const filterKeys = ['language', 'topic', 'platform'] as const;
export type FilterKey = (typeof filterKeys)[number];

export function catalogPath(params: Pick<URLSearchParams, 'toString'>): string {
  const query = params.toString();
  return query ? '/?' + query : '/';
}
