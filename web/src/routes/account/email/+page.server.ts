// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import { needsEmailWarning } from '#lib/email-domains.ts';
import { messages } from '#lib/i18n/index.ts';
import { error, fail, redirect, type RequestEvent } from '@sveltejs/kit';
import { accountRequest, accountRole, setSession, signInMethods } from '#lib/server/accounts.ts';
import { clearEmailAttempt, emailAttempt, setEmailAttempt } from '#lib/server/email-sign-in.ts';
import { inviteCode } from '#lib/server/intake.ts';
import type { Actions, PageServerLoad } from './$types';

const pagePath = '/account/email';

function intendedPath(event: RequestEvent) {
  return event.url.searchParams.get('next') === 'suggest' ? '?next=suggest' : '';
}

export const load: PageServerLoad = async (event) => {
  event.setHeaders({ 'cache-control': 'no-store' });
  if (await accountRole(event)) redirect(303, '/account');
  const methods = await signInMethods(event);
  if (!methods.email) error(404, messages(event.locals.locale).errors.emailDisabled);
  return { pending: Boolean(emailAttempt(event)), suggest: Boolean(intendedPath(event)) };
};

async function sendCode(event: RequestEvent, address: string) {
  if (await accountRole(event)) redirect(303, '/account');
  const response = await accountRequest(event, 'email/send', {
    address, client: event.getClientAddress(), previous: emailAttempt(event)?.attempt ?? ''
  });
  if (response?.status === 400) return fail(400, { error: messages(event.locals.locale).errors.invalidAddress });
  if (response?.status === 429) return fail(429, { error: messages(event.locals.locale).errors.tooManyRequests });
  if (!response?.ok) return fail(503, { error: messages(event.locals.locale).errors.emailUnavailable });
  const { attempt } = await response.json();
  setEmailAttempt(event, { address, attempt });
  redirect(303, pagePath + intendedPath(event));
}

export const actions: Actions = {
  send: async (event) => {
    const form = await event.request.formData();
    const address = String(form.get('email') ?? '').trim();
    if (!address || address.length > 254) return fail(400, { error: messages(event.locals.locale).errors.invalidAddress });
    if (needsEmailWarning(address) && form.get('confirmProvider') !== 'yes') {
      return fail(400, { emailWarning: true, address });
    }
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
    if (!/^[0-9]{6}$/.test(code)) return fail(400, { error: messages(event.locals.locale).errors.codeFormat });
    const response = await accountRequest(event, 'email/verify', { ...pending, code });
    if (response?.status === 401) return fail(400, { error: messages(event.locals.locale).errors.codeRejected });
    if (!response?.ok) return fail(503, { error: messages(event.locals.locale).errors.emailUnavailable });
    const { token, maxAge } = await response.json();
    setSession(event, token, maxAge);
    clearEmailAttempt(event);
    if (inviteCode(event)) redirect(303, '/account/invitation');
    redirect(303, intendedPath(event) ? '/account/suggest' : '/account');
  }
};
