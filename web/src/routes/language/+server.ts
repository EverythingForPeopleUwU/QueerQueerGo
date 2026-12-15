// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import { redirect } from '@sveltejs/kit';
import { isLocale, localeCookie } from '#lib/i18n/index.ts';
import type { RequestHandler } from './$types';

export const POST: RequestHandler = async ({ request, cookies, url }) => {
  const form = await request.formData();
  const language = form.get('language');
  if (isLocale(language)) {
    cookies.set(localeCookie, language, { path: '/', sameSite: 'lax', maxAge: 60 * 60 * 24 * 365 });
  }
  let destination = new URL('/', url);
  const returnTo = form.get('returnTo');
  if (typeof returnTo === 'string' && returnTo.startsWith('/')) {
    try {
      const candidate = new URL(returnTo, url);
      if (candidate.origin === url.origin) destination = candidate;
    } catch {
      // Invalid return paths go to the homepage.
    }
  }
  redirect(303, destination.href);
};
