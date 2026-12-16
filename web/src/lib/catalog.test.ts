// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import assert from 'node:assert/strict';
import { test } from 'node:test';
import { catalogPath, catalogReturnPath, creatorPath } from './catalog.ts';

test('return from a profile retains the catalog query, filters, and view', () => {
  const from = catalogPath(new URLSearchParams({
    q: 'Лола',
    language: 'Узбекский',
    view: 'list'
  }));
  const profile = new URL(creatorPath('lola', from), 'http://localhost');
  assert.equal(profile.pathname, '/creators/lola');
  assert.equal(catalogReturnPath(profile.searchParams.get('from')), from);
});

test('return from a work excerpt retains the collection route', () => {
  const work = new URL(creatorPath('lola', '/collections', true), 'http://localhost');
  assert.equal(work.pathname, '/creators/lola/work');
  assert.equal(catalogReturnPath(work.searchParams.get('from')), '/collections');
});

test('catalog return paths stay within supported catalog routes', () => {
  for (const from of [null, 'https://example.org', '//example.org', '/account', '/creauthorix-other']) {
    assert.equal(catalogReturnPath(from), '/creauthorix');
  }
  assert.equal(catalogReturnPath('/?view=list'), '/creauthorix?view=list');
});
