// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import { requireAccount } from '#lib/server/accounts.ts';
import { readPublicationOptions } from '#lib/server/publication.ts';
import type { LayoutServerLoad } from './$types';

export const load: LayoutServerLoad = async (event) => {
  const isEditor = event.route.id?.endsWith('/editor');
  const isAccount = event.params.workspace === 'account';
  if (isAccount && isEditor) event.setHeaders({ 'x-robots-tag': 'noindex, nofollow' });
  const session = isAccount ? await requireAccount(event, isEditor ? 'editor' : 'author') : null;
  return {
    founder: session?.founder ?? false,
    publicationOptions: isEditor ? null : await readPublicationOptions(event)
  };
};
