// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import { env } from 'node:process';
import { messages } from '#lib/i18n/index.ts';
import { error, type RequestEvent } from '@sveltejs/kit';

export async function getCatalogData<T>(
  event: Pick<RequestEvent, 'fetch' | 'locals'>,
  path: string,
  notFound?: keyof ReturnType<typeof messages>['errors']
): Promise<T> {
  const copy = messages(event.locals.locale).errors;
  const origin = env.QQG_API_URL ?? 'http://127.0.0.1:8080';
  const response = await event.fetch(new URL(path, origin), {
    credentials: 'omit',
    signal: AbortSignal.timeout(4_000)
  }).catch(() => error(503, copy.catalogUnavailable));
  if (response.status === 404) error(404, copy[notFound ?? 'cardNotFound']);
  if (response.status === 400) {
    const body = await response.json().catch(() => null);
    error(400, body?.error === 'query_too_long'
      ? copy.queryTooLong
      : copy.invalidQuery);
  }
  if (!response.ok) error(503, copy.catalogUnavailable);
  return response.json() as Promise<T>;
}
