// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import { error, redirect, type RequestEvent } from '@sveltejs/kit';
import { messages } from '#lib/i18n/index.ts';
import { accountRequest, accountRole, clearSession, setSession, signInMethods } from '#lib/server/accounts.ts';
import { inviteCode } from '#lib/server/intake.ts';
import { localFailure, privateAccountHeaders } from '#lib/server/local-sign-in.ts';
import type { Actions, PageServerLoad } from './$types';

const suggest = (event: RequestEvent) => event.url.searchParams.get('next') === 'suggest';
const destination = (event: RequestEvent) => inviteCode(event) ? '/account/invitation' : suggest(event) ? '/account/suggest' : '/account';

export const load: PageServerLoad = async (event) => {
  event.setHeaders(privateAccountHeaders);
  const role = await accountRole(event);
  // Registration displays its one-time codes in the action response after creating the session.
  if (!(await signInMethods(event)).local) error(404, messages(event.locals.locale).errors.sectionNotFound);
  const mode = event.url.searchParams.get('mode');
  return {
    mode: mode === 'register' || mode === 'recover' ? mode : 'sign-in',
    suggest: suggest(event), destination: destination(event), signedIn: Boolean(role),
    recovered: event.url.searchParams.get('recovered') === '1'
  };
};

async function submit(event: RequestEvent, operation: 'register' | 'sign-in' | 'recover') {
  if (await accountRole(event)) redirect(303, '/account/settings');
  const form = await event.request.formData();
  const response = await accountRequest(event, 'local/' + operation, {
    username: String(form.get('username') ?? ''),
    password: String(form.get('password') ?? ''),
    code: String(form.get('code') ?? '').trim(),
    client: event.getClientAddress()
  });
  if (!response?.ok) return localFailure(event, response);
  if (operation === 'recover') {
    clearSession(event);
    redirect(303, '/account/local?recovered=1' + (suggest(event) ? '&next=suggest' : ''));
  }
  const { token, maxAge, codes } = await response.json();
  setSession(event, token, maxAge);
  if (operation === 'register') return { codes: codes as string[] };
  redirect(303, destination(event));
}

export const actions: Actions = {
  register: (event) => submit(event, 'register'),
  signIn: (event) => submit(event, 'sign-in'),
  recover: (event) => submit(event, 'recover')
};
