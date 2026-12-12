// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import { accountRequest, accountToken, setSession, takeAttempt } from '#lib/server/accounts.ts';
import type { RequestHandler } from './$types';

function moved(path: string) {
  return new Response(null, {
    status: 303, headers: { location: path, 'cache-control': 'no-store', 'referrer-policy': 'no-referrer' }
  });
}

export const GET: RequestHandler = async (event) => {
  const code = event.url.searchParams.get('code') ?? '';
  const state = event.url.searchParams.get('state') ?? '';
  const attempt = takeAttempt(event);
  if (!code || !state || !attempt) return moved('/account?sign-in-failed');
  const response = await accountRequest(event, 'finish', { attempt, state, code });
  if (!response?.ok) return moved('/account?sign-in-failed');
  const { token, maxAge, role } = await response.json();
  if (accountToken(event)) {
    const ended = await accountRequest(event, 'sign-out', {});
    if (!ended?.ok) return moved('/account?sign-in-failed');
  }
  setSession(event, token, maxAge);
  return moved(role === 'editor' ? '/account/editor' : '/account');
};
