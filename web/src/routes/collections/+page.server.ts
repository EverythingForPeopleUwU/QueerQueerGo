// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import type { Collection } from '#lib/catalog.ts';
import { getCatalogData } from '#lib/server/api.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ fetch, setHeaders }) => {
  const collection = await getCatalogData<Collection>(fetch, '/api/v1/collections/featured', 'Подборка не найдена.');
  setHeaders({ 'cache-control': 'no-store' });
  return { collection };
};
