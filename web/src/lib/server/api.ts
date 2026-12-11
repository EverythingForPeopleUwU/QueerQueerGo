// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import { env } from 'node:process';
import { error } from '@sveltejs/kit';

export async function getCatalogData<T>(
  fetch: typeof globalThis.fetch,
  path: string,
  notFound = 'Карточка не найдена.'
): Promise<T> {
  const origin = env.QQG_API_URL ?? 'http://127.0.0.1:8080';
  const response = await fetch(new URL(path, origin), {
    signal: AbortSignal.timeout(4_000)
  }).catch(() => error(503, 'Каталог временно недоступен. Попробуй обновить страницу.'));
  if (response.status === 404) error(404, notFound);
  if (response.status === 400) {
    const body = await response.json().catch(() => null);
    error(400, body?.error === 'query_too_long'
      ? 'Запрос слишком длинный. Попробуй сократить его.'
      : 'В запросе есть недопустимые символы. Попробуй изменить его.');
  }
  if (!response.ok) error(503, 'Каталог временно недоступен. Попробуй обновить страницу.');
  return response.json() as Promise<T>;
}
