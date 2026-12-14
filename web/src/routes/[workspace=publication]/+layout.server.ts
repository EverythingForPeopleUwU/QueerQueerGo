// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import { requireAccount } from '#lib/server/accounts.ts';
import { readPublicationOptions } from '#lib/server/publication.ts';
import type { LayoutServerLoad } from './$types';

export const load: LayoutServerLoad = async (event) => {
  if (event.params.workspace === 'account') {
    await requireAccount(event, event.route.id?.endsWith('/editor') ? 'editor' : 'author');
  }
  const isEditor = event.route.id?.endsWith('/editor');
  return { publicationOptions: isEditor ? null : await readPublicationOptions(event) };
};
