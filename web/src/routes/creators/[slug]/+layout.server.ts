// SPDX-License-Identifier: AGPL-3.0-or-later

import { catalogReturnPath, type Profile } from '#lib/catalog.ts';
import { getCatalogData } from '#lib/server/api.ts';
import type { LayoutServerLoad } from './$types';

export const load: LayoutServerLoad = async ({ params, fetch, url, setHeaders }) => {
  const creator = await getCatalogData<Profile>(fetch, '/api/v1/creators/' + encodeURIComponent(params.slug));
  const returnPath = catalogReturnPath(url.searchParams.get('from'));
  setHeaders({ 'cache-control': 'no-store' });
  return { creator, returnPath };
};
