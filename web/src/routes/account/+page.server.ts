// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import { messages } from '#lib/i18n/index.ts';
import { fail, redirect } from '@sveltejs/kit';
import { accountEnabled, accountRequest, accountSession, accountToken, clearSession, reviewEditorSignIn, signInMethods } from '#lib/server/accounts.ts';
import { clearInvitation, inviteCode } from '#lib/server/intake.ts';
import { clearEmailAttempt } from '#lib/server/email-sign-in.ts';
import { startOIDCSignIn } from '#lib/server/oidc-sign-in.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  event.setHeaders({ 'cache-control': 'no-store' });
  const session = await accountSession(event);
  const role = session?.role ?? null;
  if (role === 'editor') redirect(303, '/account/editor');
  const methods = role ? null : await signInMethods(event);
  if (methods && reviewEditorSignIn()) methods.google = false;
  return { enabled: accountEnabled(), role, methods, invitationID: session?.invitationID, signInFailed: event.url.searchParams.has('sign-in-failed'),
    deleted: event.url.searchParams.get('deleted') === '1', suggest: event.url.searchParams.get('next') === 'suggest', invitationPending: Boolean(inviteCode(event)) };
};

export const actions: Actions = {
  signIn: async (event) => {
    if (reviewEditorSignIn()) return fail(403, { error: messages(event.locals.locale).errors.signInTryLater });
    const intent = (await event.request.formData()).get('next') === 'suggest' ? 'suggest' : undefined;
    return startOIDCSignIn(event, intent);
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
