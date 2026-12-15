// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import { env } from 'node:process';
import { error, redirect, type RequestEvent } from '@sveltejs/kit';
import { accountToken } from '#lib/server/accounts.ts';
import text from '#lib/i18n/ru.json';
import type { PublicationFields } from '#lib/publication.ts';

export interface IntakeRecord {
  id: string;
  origin: 'community' | 'editor';
  state: 'suggested' | 'invited' | 'claimed' | 'declined' | 'closed';
  fields: PublicationFields;
  expiresAt?: string;
  profileSlug?: string;
}

export interface Invitation {
  code: string;
  expiresAt: string;
}

const messages: Record<string, string> = {
  intake_recipient_unavailable: text.intake.recipientNotFound,
  publication_invalid: 'Проверь поля и укажи публичную ссылку, начинающуюся с https://.',
  publication_conflict: 'У этой ссылки уже есть активная запись в очереди.',
  publication_forbidden: 'У этого аккаунта нет доступа к действию.',
  publication_not_found: 'Запись недоступна. Она могла быть закрыта или срок её действия истёк.',
  intake_rate_limited: 'Достигнут лимит предложений. Попробуй через час.'
};

export async function intakeRequest<T>(event: RequestEvent, path: string, body?: object) {
  const token = accountToken(event);
  if (!token) redirect(303, '/account');
  const headers: Record<string, string> = { authorization: `Bearer ${token}` };
  if (body) headers['content-type'] = 'application/json';
  const response = await event.fetch(new URL('/api/v1/intake/' + path, env.QQG_API_URL ?? 'http://127.0.0.1:8080'), {
    method: body ? 'POST' : 'GET', headers, body: body ? JSON.stringify(body) : undefined,
    redirect: 'error', signal: AbortSignal.timeout(5_000)
  }).catch(() => null);
  if (response?.ok) return { ok: true as const, value: await response.json() as T };
  if (response?.status === 401) redirect(303, '/account');
  const data = response ? await response.json().catch(() => null) : null;
  const status = response && [400, 403, 404, 409, 429].includes(response.status) ? response.status : 503;
  return { ok: false as const, status, message: messages[data?.error] ?? 'Раздел временно недоступен. Попробуй позже.' };
}

export async function readIntake<T>(event: RequestEvent, path: string) {
  const result = await intakeRequest<T>(event, path);
  if (!result.ok) error(result.status, result.message);
  return result.value;
}

const codePattern = /^[A-Za-z0-9_-]{43}$/;
const secure = () => env.QQG_WEB_ORIGIN?.startsWith('https://') ?? false;
const cookieName = () => (secure() ? '__Host-' : '') + 'qqg-invitation';
export const inviteCode = (event: RequestEvent) => event.cookies.get(cookieName()) ?? '';

export function rememberInvitation(event: RequestEvent, code: string) {
  if (!codePattern.test(code)) return false;
  event.cookies.set(cookieName(), code, { secure: secure(), path: '/', httpOnly: true, sameSite: 'lax', maxAge: 1800 });
  return true;
}

export function clearInvitation(event: RequestEvent) {
  event.cookies.delete(cookieName(), { path: '/', secure: secure() });
}

export function invitationLink(invitation: Invitation) {
  const url = new URL('/account/invitation', env.QQG_WEB_ORIGIN);
  url.hash = invitation.code;
  return { url: url.href };
}
