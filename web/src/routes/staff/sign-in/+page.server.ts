// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.


import { fail, redirect, type RequestEvent } from '@sveltejs/kit';
import { accountRequest, accountRole, reviewEditorSignIn, setSession, signInMethods } from '#lib/server/accounts.ts';
import { messages } from '#lib/i18n/index.ts';
import { startOIDCSignIn } from '#lib/server/oidc-sign-in.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  if (await accountRole(event) === 'editor') redirect(303, '/account/editor');
  const methods = await signInMethods(event);
  return {
    password: methods.staffPassword === true,
    available: methods.staffGoogle,
    review: reviewEditorSignIn(),
    failed: event.url.searchParams.has('sign-in-failed')
  };
};

async function passwordSignIn(event: RequestEvent, activate: boolean) {
  const text = messages(event.locals.locale);
  const data = await event.request.formData();
  const response = await accountRequest(event, 'staff/' + (activate ? 'activate' : 'sign-in'), {
    email: String(data.get('email') ?? ''),
    password: String(data.get('password') ?? ''),
    newPassword: String(data.get('newPassword') ?? ''),
    client: event.getClientAddress()
  });
  if (response?.status === 401) return fail(401, { error: text.staffPassword.invalid, activate });
  if (response?.status === 400) return fail(400, { error: text.staffPassword.passwordHint, activate });
  if (response?.status === 429) return fail(429, { error: text.errors.tooManyRequests, activate });
  if (!response?.ok) return fail(503, { error: text.errors.signInTryLater, activate });
  const { token, maxAge } = await response.json();
  setSession(event, token, maxAge);
  redirect(303, '/account/editor');
}

export const actions: Actions = {
  signIn: (event) => startOIDCSignIn(event, 'editor'),
  password: (event) => passwordSignIn(event, false),
  activate: (event) => passwordSignIn(event, true)
};
