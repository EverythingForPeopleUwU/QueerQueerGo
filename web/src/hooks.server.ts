// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import type { Handle, HandleServerError } from '@sveltejs/kit/hooks';
import { isLocale, localeCookie, messages } from '#lib/i18n/index.ts';

export const handle: Handle = ({ event, resolve }) => {
  if (event.route.id !== '/auth/callback') {
    event.setHeaders({ 'referrer-policy': 'same-origin' });
  }
  if (event.url.pathname === '/account' || event.url.pathname.startsWith('/account/')) {
    event.setHeaders({ 'x-robots-tag': 'noindex, nofollow' });
  }
  if (event.url.pathname.startsWith('/staff/')) {
    event.setHeaders({ 'cache-control': 'no-store', 'x-robots-tag': 'noindex, nofollow' });
  }
  const preference = event.cookies.get(localeCookie);
  event.locals.locale = isLocale(preference) ? preference : 'ru';
  return resolve(event, {
    transformPageChunk: ({ html }) => html.replace('<html lang="ru">', `<html lang="${event.locals.locale}">`)
  });
};

export const handleError: HandleServerError = ({ event, kind, error }) => {
  if (kind === 'app') return;
  if (kind === 'unknown') console.error('Request failed', { route: event.route.id });
  const copy = messages(event.locals.locale).errors;
  return { message: kind === 'framework' && error.status === 404 ? copy.pageNotFound : copy.generic };
};
