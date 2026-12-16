// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import { error, fail, redirect, type RequestEvent } from '@sveltejs/kit';
import { messages } from '#lib/i18n/index.ts';
import { accountRequest, staffSignInPath } from '#lib/server/accounts.ts';
import type { Actions, PageServerLoad } from './$types';

type EditorEntry = { id: string; status: 'active' | 'pending'; expiresAt?: string };

export const load: PageServerLoad = async (event) => {
  event.setHeaders({ 'cache-control': 'no-store', 'x-robots-tag': 'noindex, nofollow' });
  const text = messages(event.locals.locale);
  const response = await accountRequest(event, 'editors');
  if (response?.status === 401) redirect(303, staffSignInPath);
  if (response?.status === 403) error(403, text.errors.forbiddenSection);
  if (!response?.ok) error(503, text.errors.authUnavailable);
  const editors: EditorEntry[] = await response.json();
  const dates = new Intl.DateTimeFormat(event.locals.locale, { dateStyle: 'medium', timeStyle: 'short', timeZone: 'UTC' });
  return {
    editors: editors.map((entry) => ({
      ...entry, expiry: entry.expiresAt ? dates.format(new Date(entry.expiresAt)) + ' UTC' : undefined
    }))
  };
};

async function changeEditor(event: RequestEvent, action: 'invite' | 'revoke') {
  const text = messages(event.locals.locale);
  const code = String((await event.request.formData()).get('code') ?? '').trim();
  const response = await accountRequest(event, 'editors/' + action, { code });
  if (response?.status === 401) redirect(303, staffSignInPath);
  if (response?.status === 403) error(403, text.errors.forbiddenSection);
  if (response?.status === 400) return fail(400, { error: text.editor.team.invalidCode });
  if (!response?.ok) return fail(503, { error: text.errors.authUnavailable });
  return { saved: action };
}

export const actions: Actions = {
  invite: (event) => changeEditor(event, 'invite'),
  revoke: (event) => changeEditor(event, 'revoke')
};
