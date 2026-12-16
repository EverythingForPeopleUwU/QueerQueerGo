// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import { env } from 'node:process';
import { error, redirect, type RequestEvent } from '@sveltejs/kit';
import type { Creator } from '#lib/catalog.ts';
import type { PublicationFields, PublicationOptions } from '#lib/publication.ts';

import { getCatalogData } from '#lib/server/api.ts';
import { messages } from '#lib/i18n/index.ts';
import { accountToken, staffSignInPath } from '#lib/server/accounts.ts';

const prefix = '/api/v1/publication/profiles';
const loopback = new Set(['localhost', '127.0.0.1', '::1', '[::1]', '::ffff:127.0.0.1']);

function errorMessages(text: ReturnType<typeof messages>): Record<string, string> {
  return {
    publication_verification_contact_required: text.publication.verification.required,
    publication_verification_required: text.publication.errors.verificationRequired,
    publication_forbidden: text.publication.errors.forbidden,
    publication_invalid: text.publication.errors.invalid,
    publication_consent_required: text.publication.errors.consentRequired,
    publication_conflict: text.publication.errors.conflict,
    publication_not_found: text.publication.errors.notFound,
    publication_unavailable: text.publication.errors.unavailable
  };
}

type Role = 'author' | 'editor';
type Result<T> = { ok: true; value: T } | { ok: false; status: number; message: string };

export function localRole(event: RequestEvent, role: Role): string {
  const token = role === 'author' ? env.QQG_DEMO_AUTHOR_TOKEN : env.QQG_DEMO_EDITOR_TOKEN;
  if (!token || !loopback.has(event.url.hostname) || !loopback.has(event.getClientAddress())) {
    error(404, messages(event.locals.locale).errors.sectionNotFound);
  }
  return token;
}

export async function apiRequest<T>(event: RequestEvent, role: Role, suffix = '', method = 'GET', body?: object): Promise<Result<T>> {
  const workspace = event.params.workspace;
  const token = workspace === 'demo' ? localRole(event, role) : accountToken(event);
  const signInPath = role === 'editor' ? staffSignInPath : '/account';
  if (!token) redirect(303, signInPath);
  const origin = env.QQG_API_URL ?? 'http://127.0.0.1:8080';
  const headers: Record<string, string> = { authorization: `Bearer ${token}` };
  if (body) headers['content-type'] = 'application/json';
  const response = await event.fetch(new URL((workspace === 'demo' ? prefix.replace('/v1/', '/v1/demo/') : prefix) + suffix, origin), {
    method, headers, body: body === undefined ? undefined : JSON.stringify(body),
    redirect: 'error', signal: AbortSignal.timeout(4_000)
  }).catch(() => null);
  if (response?.ok) return { ok: true, value: await response.json() as T };
  const data = response ? await response.json().catch(() => null) : null;
  if (workspace === 'account' && response?.status === 401) redirect(303, signInPath);
  const status = response && [400, 403, 404, 409, 503].includes(response.status) ? response.status : 503;
  return { ok: false, status, message: errorMessages(messages(event.locals.locale))[data?.error] ?? messages(event.locals.locale).publication.errors.unavailable };
}

export async function readPublication<T>(event: RequestEvent, role: Role, suffix = ''): Promise<T> {
  const result = await apiRequest<T>(event, role, suffix);
  if (!result.ok) error(result.status, result.message);
  event.setHeaders({ 'cache-control': 'no-store' });
  return result.value;
}

export function readPublicationOptions(event: RequestEvent) {
  return getCatalogData<PublicationOptions>(event, '/api/v1/publication/options');
}

export function readFields(form: FormData): PublicationFields {
  const text = (name: string) => String(form.get(name) ?? '');
  const list = (name: string) => form.getAll(name).filter((part): part is string => typeof part === 'string').map((part) => part.trim()).filter(Boolean);
  const socialPlatforms = form.getAll('socialPlatform');
  const socialLinks = form.getAll('socialURL').map((url, index) => ({
    platform: String(socialPlatforms[index] ?? ''), url: String(url).trim()
  })).filter(({ url }) => url) as PublicationFields['socialLinks'];
  const contact = text('verificationChannel');
  return {
    name: text('name'), description: text('description'), about: text('about'), link: text('link'), socialLinks, cover: '',
    languages: list('languages'), topics: list('topics'), platforms: list('platforms'),
    verificationChannel: contact ? contact as PublicationFields['verificationChannel'] : undefined,
    verificationNote: text('verificationNote') || undefined,
    selfLabels: list('selfLabels') as PublicationFields['selfLabels']
  };
}

export async function readImage(form: FormData, field: string) {
  const file = form.get(field);
  if (file instanceof File && file.size > 0) {
    if (file.size > 4 * 1024 * 1024 || !['image/jpeg', 'image/png'].includes(file.type)) return null;
    return 'upload:' + Buffer.from(await file.arrayBuffer()).toString('base64');
  }
  return '';
}

export async function readCover(form: FormData, editing = false) {
  const image = await readImage(form, 'coverUpload');
  return image === '' && editing && !form.has('removeCover') ? 'keep' : image;
}
