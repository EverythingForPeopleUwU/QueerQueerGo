// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import { error, fail, redirect, type RequestEvent } from '@sveltejs/kit';
import { accountRequest, accountRole, setSession, signInMethods } from '#lib/server/accounts.ts';
import { clearEmailAttempt, emailAttempt, setEmailAttempt } from '#lib/server/email-sign-in.ts';
import { inviteCode } from '#lib/server/intake.ts';
import type { Actions, PageServerLoad } from './$types';

const pagePath = '/account/email';
const unavailable = 'Вход по почте временно недоступен. Попробуй чуть позже.';

function intendedPath(event: RequestEvent) {
  return event.url.searchParams.get('next') === 'suggest' ? '?next=suggest' : '';
}

export const load: PageServerLoad = async (event) => {
  event.setHeaders({ 'cache-control': 'no-store', 'referrer-policy': 'same-origin' });
  if (await accountRole(event)) redirect(303, '/account');
  const methods = await signInMethods(event);
  if (!methods.email) error(404, 'Вход по почте пока недоступен.');
  return { pending: Boolean(emailAttempt(event)), suggest: Boolean(intendedPath(event)) };
};

async function sendCode(event: RequestEvent, address: string) {
  if (await accountRole(event)) redirect(303, '/account');
  const response = await accountRequest(event, 'email/send', {
    address, client: event.getClientAddress(), previous: emailAttempt(event)?.attempt ?? ''
  });
  if (response?.status === 400) return fail(400, { error: 'Проверь адрес электронной почты.' });
  if (response?.status === 429) return fail(429, { error: 'Слишком много запросов. Попробуй чуть позже.' });
  if (!response?.ok) return fail(503, { error: unavailable });
  const { attempt } = await response.json();
  setEmailAttempt(event, { address, attempt });
  redirect(303, pagePath + intendedPath(event));
}

export const actions: Actions = {
  send: async (event) => {
    const address = String((await event.request.formData()).get('email') ?? '').trim();
    if (!address || address.length > 254) return fail(400, { error: 'Проверь адрес электронной почты.' });
    return sendCode(event, address);
  },
  resend: async (event) => {
    const pending = emailAttempt(event);
    if (!pending) redirect(303, pagePath + intendedPath(event));
    return sendCode(event, pending.address);
  },
  change: async (event) => {
    clearEmailAttempt(event);
    redirect(303, pagePath + intendedPath(event));
  },
  verify: async (event) => {
    if (await accountRole(event)) redirect(303, '/account');
    const pending = emailAttempt(event);
    if (!pending) redirect(303, pagePath + intendedPath(event));
    const code = String((await event.request.formData()).get('code') ?? '').trim();
    if (!/^[0-9]{6}$/.test(code)) return fail(400, { error: 'Введи шесть цифр из письма.' });
    const response = await accountRequest(event, 'email/verify', { ...pending, code });
    if (response?.status === 401) return fail(400, { error: 'Код не подошёл. Проверь цифры или запроси новый код.' });
    if (!response?.ok) return fail(503, { error: unavailable });
    const { token, maxAge } = await response.json();
    setSession(event, token, maxAge);
    clearEmailAttempt(event);
    if (inviteCode(event)) redirect(303, '/account/invitation');
    redirect(303, intendedPath(event) ? '/account/suggest' : '/account');
  }
};
