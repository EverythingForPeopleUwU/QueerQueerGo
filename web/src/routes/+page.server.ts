// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import { redirect } from '@sveltejs/kit';
import { catalogPath, filterKeys } from '#lib/catalog.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = ({ url }) => {
  if (['q', 'view', ...filterKeys].some((key) => url.searchParams.has(key))) {
    redirect(308, catalogPath(url.searchParams));
  }
};
