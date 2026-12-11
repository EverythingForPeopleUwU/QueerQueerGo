// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import { env } from 'node:process';
import { error, type RequestEvent } from '@sveltejs/kit';
import type { Creator } from '#lib/catalog.ts';
import type { PublicationFields } from '#lib/publication.ts';

const prefix = '/api/v1/demo/publication/profiles';
const loopback = new Set(['localhost', '127.0.0.1', '::1', '[::1]', '::ffff:127.0.0.1']);

const messages: Record<string, string> = {
  publication_invalid: 'Проверь поля формы. Для возврата на правку или отклонения укажи причину.',
  publication_consent_required: 'Подтверди согласие на публикацию этой версии.',
  publication_conflict: 'Адрес уже занят или версия изменилась. Обнови страницу и попробуй снова.',
  publication_not_found: 'Профиль не найден.',
  publication_unavailable: 'Раздел публикации временно недоступен.'
};

type Role = 'author' | 'editor';
type Result<T> = { ok: true; value: T } | { ok: false; status: number; message: string };

export function localRole(event: RequestEvent, role: Role): string {
  const token = role === 'author' ? env.QQG_DEMO_AUTHOR_TOKEN : env.QQG_DEMO_EDITOR_TOKEN;
  if (!token || !loopback.has(event.url.hostname) || !loopback.has(event.getClientAddress())) {
    error(404, 'Раздел не найден.');
  }
  return token;
}

export async function apiRequest<T>(event: RequestEvent, role: Role, suffix = '', method = 'GET', body?: object): Promise<Result<T>> {
  const token = localRole(event, role);
  const origin = env.QQG_API_URL ?? 'http://127.0.0.1:8080';
  const headers: Record<string, string> = { authorization: `Bearer ${token}` };
  if (body) headers['content-type'] = 'application/json';
  const response = await event.fetch(new URL(prefix + suffix, origin), {
    method, headers, body: body === undefined ? undefined : JSON.stringify(body),
    redirect: 'error', signal: AbortSignal.timeout(4_000)
  }).catch(() => null);
  if (response?.ok) return { ok: true, value: await response.json() as T };
  const data = response ? await response.json().catch(() => null) : null;
  const status = response && [400, 404, 409, 503].includes(response.status) ? response.status : 503;
  return { ok: false, status, message: messages[data?.error] ?? messages.publication_unavailable };
}

export async function readPublication<T>(event: RequestEvent, role: Role, suffix = ''): Promise<T> {
  const result = await apiRequest<T>(event, role, suffix);
  if (!result.ok) error(result.status, result.message);
  event.setHeaders({ 'cache-control': 'no-store' });
  return result.value;
}

export function readFields(form: FormData): PublicationFields {
  const text = (name: string) => String(form.get(name) ?? '');
  const list = (name: string) => text(name).split(',').map((part) => part.trim()).filter(Boolean);
  return {
    name: text('name'), description: text('description'), about: text('about'), cover: text('cover') as Creator['cover'],
    languages: list('languages'), topics: list('topics'), platforms: list('platforms')
  };
}
