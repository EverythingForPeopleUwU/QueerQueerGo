// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import { messages } from '#lib/i18n/index.ts';
import { env } from 'node:process';
import { error, redirect, type RequestEvent } from '@sveltejs/kit';

export type AccountRole = 'member' | 'author' | 'editor';

export const staffSignInPath = '/staff/sign-in';
export const reviewEditorSignIn = () => env.QQG_REVIEW_EDITOR_SIGN_IN === '1';

export const accountEnabled = () => Boolean(env.QQG_AUTH_BRIDGE_KEY && env.QQG_WEB_ORIGIN);

function cookieSettings() {
  const secure = env.QQG_WEB_ORIGIN?.startsWith('https://') ?? false;
  const prefix = secure ? '__Host-' : '';
  const options = { secure, path: '/', httpOnly: true, sameSite: 'lax' as const };
  return { session: prefix + 'qqg-session', attempt: prefix + 'qqg-login', options };
}

export const accountToken = (event: RequestEvent) => event.cookies.get(cookieSettings().session);

export function setAttempt(event: RequestEvent, attempt: string) {
  const { attempt: name, options } = cookieSettings();
  event.cookies.set(name, attempt, { ...options, maxAge: 600 });
}

export function takeAttempt(event: RequestEvent): string {
  const { attempt, options } = cookieSettings();
  const value = event.cookies.get(attempt) ?? '';
  event.cookies.delete(attempt, options);
  return value;
}

export function setSession(event: RequestEvent, token: string, maxAge: number) {
  const { session, options } = cookieSettings();
  event.cookies.set(session, token, { ...options, maxAge });
}

export function clearSession(event: RequestEvent) {
  const { session, options } = cookieSettings();
  event.cookies.delete(session, options);
}

export async function accountRequest(event: RequestEvent, route: string, body?: object): Promise<Response | null> {
  if (!accountEnabled()) return null;
  const headers: Record<string, string> = { 'x-qqg-auth-key': env.QQG_AUTH_BRIDGE_KEY! };
  const token = accountToken(event);
  if (token) headers.authorization = `Bearer ${token}`;
  if (body) headers['content-type'] = 'application/json';
  return event.fetch(new URL('/api/v1/account/' + route, env.QQG_API_URL ?? 'http://127.0.0.1:8080'), {
    method: body ? 'POST' : 'GET', headers, body: body ? JSON.stringify(body) : undefined,
    credentials: 'omit', redirect: 'error', signal: AbortSignal.timeout(10_000)
  }).catch(() => null);
}

export async function signInMethods(event: RequestEvent): Promise<{ google: boolean; staffGoogle: boolean; staffPassword?: boolean; email: boolean; local: boolean }> {
  const response = await accountRequest(event, 'methods');
  if (!response?.ok) return { google: false, staffGoogle: false, email: false, local: false };
  return response.json();
}

export async function accountSession(event: RequestEvent): Promise<{ role: AccountRole; invitationID?: string; founder: boolean } | null> {
  if (!accountToken(event)) return null;
  const response = await accountRequest(event, 'session');
  if (response?.status === 401) {
    clearSession(event);
    return null;
  }
  if (!response?.ok) error(503, messages(event.locals.locale).errors.authUnavailable);
  const { role, invitationID, founder } = await response.json();
  if (role !== 'member' && role !== 'author' && role !== 'editor') error(503, messages(event.locals.locale).errors.authUnavailable);
  return { role, invitationID, founder: founder === true };
}

export async function accountRole(event: RequestEvent) {
  return (await accountSession(event))?.role ?? null;
}

export async function requireAccount(event: RequestEvent, expected: 'author' | 'editor') {
  const session = await accountSession(event);
  const role = session?.role;
  if (!role) redirect(303, expected === 'editor' ? staffSignInPath : '/account');
  if (expected === 'editor' ? role !== 'editor' : role === 'editor') error(403, messages(event.locals.locale).errors.forbiddenSection);
  return session;
}
