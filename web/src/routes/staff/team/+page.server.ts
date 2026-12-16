// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import { error, fail, redirect, type RequestEvent } from '@sveltejs/kit';
import { messages } from '#lib/i18n/index.ts';
import { accountRequest, signInMethods, staffSignInPath } from '#lib/server/accounts.ts';
import type { Actions, PageServerLoad } from './$types';

type EditorEntry = { id?: string; email?: string; status: 'active' | 'pending' | 'expired'; expiresAt?: string };

export const load: PageServerLoad = async (event) => {
  const text = messages(event.locals.locale);
  const passwordMode = (await signInMethods(event)).staffPassword === true;
  const response = await accountRequest(event, passwordMode ? 'staff/editors' : 'editors');
  if (response?.status === 401) redirect(303, staffSignInPath);
  if (response?.status === 403) error(403, text.errors.forbiddenSection);
  if (!response?.ok) error(503, text.errors.authUnavailable);
  const editors: EditorEntry[] = await response.json();
  const dates = new Intl.DateTimeFormat(event.locals.locale, { dateStyle: 'medium', timeStyle: 'short', timeZone: 'UTC' });
  return {
    passwordMode,
    editors: editors.map((entry) => ({
      ...entry, expiry: entry.expiresAt ? dates.format(new Date(entry.expiresAt)) + ' UTC' : undefined
    }))
  };
};

async function changeEditor(event: RequestEvent, action: 'invite' | 'reset' | 'revoke') {
  const text = messages(event.locals.locale);
  const passwordMode = (await signInMethods(event)).staffPassword === true;
  const data = await event.request.formData();
  const response = passwordMode
    ? await accountRequest(event, 'staff/editors/' + action, { email: String(data.get('email') ?? '') })
    : await accountRequest(event, 'editors/' + action, { code: String(data.get('code') ?? '').trim() });
  if (response?.status === 401) redirect(303, staffSignInPath);
  if (response?.status === 403) error(403, text.errors.forbiddenSection);
  if (response?.status === 400) return fail(400, { error: passwordMode ? text.staffPassword.invalidTarget : text.editor.team.invalidCode });
  if (!response?.ok) return fail(503, { error: text.errors.authUnavailable });
  if (passwordMode && action !== 'revoke') {
    const { password, expiresAt } = await response.json();
    const expires = new Intl.DateTimeFormat(event.locals.locale, {
      dateStyle: 'medium', timeStyle: 'short', timeZone: 'UTC'
    }).format(new Date(expiresAt)) + ' UTC';
    return { saved: action, temporaryPassword: String(password), expires };
  }
  return { saved: action };
}

export const actions: Actions = {
  invite: (event) => changeEditor(event, 'invite'),
  reset: (event) => changeEditor(event, 'reset'),
  revoke: (event) => changeEditor(event, 'revoke')
};
