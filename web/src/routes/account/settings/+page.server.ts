// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import { error, fail, redirect, type RequestEvent } from '@sveltejs/kit';
import { messages } from '#lib/i18n/index.ts';
import { accountRequest, accountRole, clearSession, setSession, signInMethods } from '#lib/server/accounts.ts';
import { clearInvitation } from '#lib/server/intake.ts';
import { clearEmailAttempt } from '#lib/server/email-sign-in.ts';
import { localFailure, privateAccountHeaders } from '#lib/server/local-sign-in.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  event.setHeaders(privateAccountHeaders);
  const role = await accountRole(event);
  if (!role) redirect(303, '/account');
  const response = await accountRequest(event, 'settings');
  if (!response?.ok) error(503, messages(event.locals.locale).errors.authUnavailable);
  const { username } = await response.json();
  return { username: username as string, editor: role === 'editor', local: (await signInMethods(event)).local };
};

async function updateCodes(event: RequestEvent, operation: 'attach' | 'codes') {
  const form = await event.request.formData();
  const response = await accountRequest(event, 'local/' + operation, {
    username: String(form.get('username') ?? ''),
    password: String(form.get('password') ?? ''),
    client: event.getClientAddress()
  });
  if (!response?.ok) return localFailure(event, response);
  const { codes } = await response.json();
  return { codes: codes as string[] };
}

async function end(event: RequestEvent, operation: 'sign-out-all' | 'delete') {
  if (operation === 'delete' && (await event.request.formData()).get('confirm') !== 'yes') {
    return fail(400, { error: messages(event.locals.locale).local.confirmDelete });
  }
  const response = await accountRequest(event, operation, {});
  if (!response?.ok) return localFailure(event, response);
  clearSession(event);
  clearInvitation(event);
  clearEmailAttempt(event);
  redirect(303, operation === 'delete' ? '/account?deleted=1' : '/account');
}

export const actions: Actions = {
  changePassword: async (event) => {
    const form = await event.request.formData();
    const response = await accountRequest(event, 'local/change-password', {
      password: String(form.get('password') ?? ''),
      newPassword: String(form.get('newPassword') ?? ''),
      client: event.getClientAddress()
    });
    if (!response?.ok) return localFailure(event, response);
    const { token, maxAge } = await response.json();
    setSession(event, token, maxAge);
    return { passwordChanged: true };
  },
  attach: (event) => updateCodes(event, 'attach'),
  renew: (event) => updateCodes(event, 'codes'),
  endAll: (event) => end(event, 'sign-out-all'),
  remove: (event) => end(event, 'delete')
};
