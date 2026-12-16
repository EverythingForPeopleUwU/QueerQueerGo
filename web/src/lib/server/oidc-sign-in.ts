// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.


import { fail, redirect, type RequestEvent } from '@sveltejs/kit';
import { messages } from '#lib/i18n/index.ts';
import { accountRequest, setAttempt } from '#lib/server/accounts.ts';

const intentCookie = 'qqg-after-login';
const callbackPath = '/auth/callback';

export async function startOIDCSignIn(event: RequestEvent, intent?: 'suggest' | 'editor') {
  const response = await accountRequest(event, 'start', { editorOnly: intent === 'editor', client: event.getClientAddress() });
  if (!response?.ok) return fail(response?.status === 429 ? 429 : 503, { error: messages(event.locals.locale).errors.signInTryLater });
  const result = await response.json();
  setAttempt(event, result.attempt);
  if (intent) {
    event.cookies.set(intentCookie, intent, {
      path: callbackPath, httpOnly: true, sameSite: 'lax', maxAge: 600,
      secure: event.url.protocol === 'https:'
    });
  } else {
    event.cookies.delete(intentCookie, { path: callbackPath });
  }
  redirect(303, result.url, { external: true });
}

export function takeSignInIntent(event: RequestEvent) {
  const intent = event.cookies.get(intentCookie);
  event.cookies.delete(intentCookie, { path: callbackPath });
  return intent;
}
