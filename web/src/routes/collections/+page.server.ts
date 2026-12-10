// SPDX-License-Identifier: AGPL-3.0-or-later

import type { Collection } from '#lib/catalog.ts';
import { getCatalogData } from '#lib/server/api.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ fetch, setHeaders }) => {
  const collection = await getCatalogData<Collection>(fetch, '/api/v1/collections/featured', 'Подборка не найдена.');
  setHeaders({ 'cache-control': 'no-store' });
  return { collection };
};
