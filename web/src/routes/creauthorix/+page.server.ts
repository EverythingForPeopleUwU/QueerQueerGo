// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import { filterKeys, type CatalogResponse } from '#lib/catalog.ts';
import { getCatalogData } from '#lib/server/api.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ fetch, url, locals, setHeaders }) => {
  const query = url.searchParams.get('q')?.trim() ?? '';
  const filters = {
    language: url.searchParams.get('language')?.trim() ?? '',
    topic: url.searchParams.get('topic')?.trim() ?? '',
    platform: url.searchParams.get('platform')?.trim() ?? ''
  };
  const params = new URLSearchParams();
  if (query) params.set('q', query);
  for (const key of filterKeys) if (filters[key]) params.set(key, filters[key]);

  const catalog = await getCatalogData<CatalogResponse>({ fetch, locals }, '/api/v1/creators?' + params);
  setHeaders({ 'cache-control': 'no-store' });
  return {
    ...catalog,
    query,
    filters,
    view: url.searchParams.get('view') === 'list' ? 'list' as const : 'cards' as const
  };
};
