// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import { env } from 'node:process';
import { catalogReturnPath, type Profile } from '#lib/catalog.ts';
import { getCatalogData } from '#lib/server/api.ts';
import type { LayoutServerLoad } from './$types';

export const load: LayoutServerLoad = async ({ params, fetch, locals, url, setHeaders }) => {
  const creator = await getCatalogData<Profile>({ fetch, locals }, '/api/v1/creators/' + encodeURIComponent(params.slug));
  const returnPath = catalogReturnPath(url.searchParams.get('from'));
  setHeaders({ 'cache-control': 'no-store' });
  const address = env.QQG_EDITORIAL_EMAIL?.trim();
  const supportLink = address && /^[^\s@?:&#]+@[^\s@?:&#]+\.[^\s@?:&#]+$/.test(address)
    ? 'mailto:' + address + '?' + new URLSearchParams({ subject: 'CreAuthorix / ' + creator.slug }).toString().replaceAll('+', '%20')
    : null;
  return { creator, returnPath, supportLink };
};
