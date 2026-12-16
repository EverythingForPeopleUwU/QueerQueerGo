// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.


import { redirect } from '@sveltejs/kit';
import { accountRole, reviewEditorSignIn, signInMethods } from '#lib/server/accounts.ts';
import { startOIDCSignIn } from '#lib/server/oidc-sign-in.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  event.setHeaders({ 'cache-control': 'no-store', 'x-robots-tag': 'noindex, nofollow' });
  if (await accountRole(event) === 'editor') redirect(303, '/account/editor');
  return {
    available: (await signInMethods(event)).staffGoogle,
    review: reviewEditorSignIn(),
    failed: event.url.searchParams.has('sign-in-failed')
  };
};

export const actions: Actions = {
  signIn: (event) => startOIDCSignIn(event, 'editor')
};
