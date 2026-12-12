// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import { fail, redirect } from '@sveltejs/kit';
import { accountEnabled, accountRequest, accountRole, accountToken, clearSession, setAttempt } from '#lib/server/accounts.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  event.setHeaders({ 'cache-control': 'no-store', 'referrer-policy': 'same-origin' });
  return { enabled: accountEnabled(), role: await accountRole(event), signInFailed: event.url.searchParams.has('sign-in-failed') };
};

export const actions: Actions = {
  signIn: async (event) => {
    const response = await accountRequest(event, 'start', {});
    if (!response?.ok) return fail(503, { error: 'Вход временно недоступен. Попробуй чуть позже.' });
    const result = await response.json();
    setAttempt(event, result.attempt);
    redirect(303, result.url, { external: true });
  },
  signOut: async (event) => {
    if (accountToken(event)) {
      const response = await accountRequest(event, 'sign-out', {});
      if (!response?.ok) return fail(503, { error: 'Не удалось завершить сессию. Попробуй ещё раз.' });
    }
    clearSession(event);
    redirect(303, '/account');
  }
};
