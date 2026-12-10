// SPDX-License-Identifier: AGPL-3.0-or-later

import { getCatalogData } from '#lib/server/api.ts';
import type { Creator } from '#lib/catalog.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ params, fetch, url, setHeaders }) => {
  const creator = await getCatalogData<Creator>(fetch, '/api/v1/creators/' + encodeURIComponent(params.slug));
  const from = url.searchParams.get('from');
  setHeaders({ 'cache-control': 'no-store' });
  return { creator, returnPath: from?.startsWith('/?') ? from : '/' };
};
