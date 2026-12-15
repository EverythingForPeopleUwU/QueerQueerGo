// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import { messages } from '#lib/i18n/index.ts';
import { fail, redirect } from '@sveltejs/kit';
import { accountEnabled, accountRequest, accountSession, accountToken, clearSession, setAttempt, signInMethods } from '#lib/server/accounts.ts';
import { clearInvitation, inviteCode } from '#lib/server/intake.ts';
import { clearEmailAttempt } from '#lib/server/email-sign-in.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  event.setHeaders({ 'cache-control': 'no-store' });
  const session = await accountSession(event);
  const role = session?.role ?? null;
  const methods = role ? null : await signInMethods(event);
  return { enabled: accountEnabled(), role, methods, invitationID: role !== 'editor' ? session?.invitationID : undefined, signInFailed: event.url.searchParams.has('sign-in-failed'),
    deleted: event.url.searchParams.get('deleted') === '1', suggest: event.url.searchParams.get('next') === 'suggest', invitationPending: Boolean(inviteCode(event)) };
};

export const actions: Actions = {
  signIn: async (event) => {
    const response = await accountRequest(event, 'start', {});
    if (!response?.ok) return fail(503, { error: messages(event.locals.locale).errors.signInTryLater });
    const result = await response.json();
    setAttempt(event, result.attempt);
    const suggest = (await event.request.formData()).get('next') === 'suggest';
    if (suggest) event.cookies.set('qqg-after-login', 'suggest', {
      path: '/auth/callback', httpOnly: true, sameSite: 'lax', maxAge: 600,
      secure: event.url.protocol === 'https:'
    });
    redirect(303, result.url, { external: true });
  },
  signOut: async (event) => {
    if (accountToken(event)) {
      const response = await accountRequest(event, 'sign-out', {});
      if (!response?.ok) return fail(503, { error: messages(event.locals.locale).errors.signOutFailed });
    }
    clearSession(event);
    clearEmailAttempt(event);
    clearInvitation(event);
    redirect(303, '/account');
  }
};
