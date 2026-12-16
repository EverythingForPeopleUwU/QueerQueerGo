// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import { defineParams } from '@sveltejs/kit/params';

export const params = defineParams({
  publication: (value) => value === 'demo' || value === 'account' ? value : undefined
});
