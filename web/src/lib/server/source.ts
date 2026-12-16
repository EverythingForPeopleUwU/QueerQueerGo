// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import { env } from 'node:process';

export const projectRepository = 'https://github.com/EverythingForPeopleUwU/QueerQueerGo';

export function sourceOffer(): { url: string; corresponding: boolean } {
  const configured = env.QQG_SOURCE_URL?.trim();
  if (!configured) {
    if (env.QQG_PUBLIC_DEPLOYMENT === '1') throw new Error('Set QQG_SOURCE_URL for a public deployment.');
    return { url: projectRepository, corresponding: false };
  }
  let url: URL;
  try {
    url = new URL(configured);
  } catch {
    throw new Error('QQG_SOURCE_URL must be an absolute HTTP(S) URL.');
  }
  if (!['https:', 'http:'].includes(url.protocol) || url.username || url.password) {
    throw new Error('QQG_SOURCE_URL must be a public HTTP(S) URL without credentials.');
  }
  return { url: url.href, corresponding: true };
}
