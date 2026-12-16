// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import { fail, type RequestEvent } from '@sveltejs/kit';
import { messages } from '#lib/i18n/index.ts';

export const privateAccountHeaders = { 'cache-control': 'no-store' };

export async function localFailure(event: RequestEvent, response: Response | null) {
  const text = messages(event.locals.locale);
  const body = await response?.json().catch(() => null);
  switch (body?.error) {
    case 'account_invalid_username': return fail(400, { error: text.local.invalidUsername });
    case 'account_invalid_password': return fail(400, { error: text.local.invalidPassword });
    case 'account_username_taken': return fail(409, { error: text.local.usernameTaken });
    case 'account_recent_sign_in': return fail(403, { error: text.local.recentSignIn });
    case 'account_sign_in_required': return fail(401, { error: text.local.invalidCredentials });
    case 'account_rate_limited': return fail(429, { error: text.errors.tooManyRequests });
    case 'account_access_denied': return fail(403, { error: text.errors.forbiddenSection });
    default: return fail(503, { error: text.errors.signInTryLater });
  }
}
