// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import { env } from 'node:process';
import type { RequestEvent } from '@sveltejs/kit';

interface EmailAttempt {
  address: string;
  attempt: string;
}

function emailCookie() {
  const secure = env.QQG_WEB_ORIGIN?.startsWith('https://') ?? false;
  return {
    name: (secure ? '__Secure-' : '') + 'qqg-email-attempt',
    options: { secure, httpOnly: true, sameSite: 'lax' as const, path: '/account/email' }
  };
}

export function emailAttempt(event: RequestEvent): EmailAttempt | null {
  const value = event.cookies.get(emailCookie().name);
  if (!value) return null;
  try {
    const { address, attempt } = JSON.parse(value);
    if (typeof address === 'string' && address.length <= 254 &&
        typeof attempt === 'string' && /^[A-Za-z0-9_-]{43}$/.test(attempt)) return { address, attempt };
  } catch {
    // A malformed cookie is equivalent to an expired challenge.
  }
  return null;
}

export function setEmailAttempt(event: RequestEvent, value: EmailAttempt) {
  const { name, options } = emailCookie();
  event.cookies.set(name, JSON.stringify(value), { ...options, maxAge: 600 });
}

export function clearEmailAttempt(event: RequestEvent) {
  const { name, options } = emailCookie();
  event.cookies.delete(name, options);
}
