// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import { readFile } from 'node:fs/promises';
import { deepStrictEqual, ok } from 'node:assert/strict';

/**
 * @param {Record<string, unknown>} dictionary
 * @param {string} parent
 * @returns {Array<[string, string[]]>}
 */
function messagePaths(dictionary, parent = '') {
  /** @type {Array<[string, string[]]>} */
  const entries = [];
  for (const [key, value] of Object.entries(dictionary)) {
    const path = parent ? parent + '.' + key : key;
    if (typeof value === 'string') {
      ok(value.trim(), `Empty message: ${path}`);
      entries.push([path, [...new Set(value.match(/\{\w+\}/g) ?? [])].sort()]);
    } else {
      ok(value && typeof value === 'object' && !Array.isArray(value), `Invalid message: ${path}`);
      entries.push(...messagePaths(/** @type {Record<string, unknown>} */ (value), path));
    }
  }
  return entries.sort(([a], [b]) => a.localeCompare(b));
}

/** @param {string} locale */
async function inspect(locale) {
  const file = new URL(`./src/lib/i18n/${locale}.json`, import.meta.url);
  return messagePaths(JSON.parse(await readFile(file, 'utf8')));
}

const reference = await inspect('ru');
for (const locale of ['en', 'uz']) {
  deepStrictEqual(await inspect(locale), reference, `Mismatched keys or placeholders in ${locale}.json`);
}
console.log(`${reference.length} message keys validated across ru, en and uz`);
