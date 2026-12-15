// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

const providers = new Set(['mail.ru', 'yandex.ru']);

export function needsEmailWarning(address: string) {
  const normalized = address.trim().toLowerCase();
  const separator = normalized.lastIndexOf('@');
  return separator > 0 && providers.has(normalized.slice(separator + 1));
}
