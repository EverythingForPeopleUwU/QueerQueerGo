// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import { accountRequest, accountToken, setSession, staffSignInPath, takeAttempt } from '#lib/server/accounts.ts';
import { inviteCode } from '#lib/server/intake.ts';
import { takeSignInIntent } from '#lib/server/oidc-sign-in.ts';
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
  const intent = takeSignInIntent(event);
  const editorOnly = intent === 'editor';
  const failurePath = (editorOnly ? staffSignInPath : '/account') + '?sign-in-failed';
  if (!code || !state || !attempt) return moved(failurePath);
  const response = await accountRequest(event, 'finish', { attempt, state, code, editorOnly });
  if (!response?.ok) return moved(failurePath);
  const { token, maxAge, role } = await response.json();
  if (accountToken(event)) {
    const ended = await accountRequest(event, 'sign-out', {});
    if (!ended?.ok) return moved(failurePath);
  }
  setSession(event, token, maxAge);
  if (role === 'editor') return moved('/account/editor');
  if (inviteCode(event)) return moved('/account/invitation');
  return moved(intent === 'suggest' ? '/account/suggest' : '/account');
};
