// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import { accountEnabled } from '#lib/server/accounts.ts';
import { sourceOffer } from '#lib/server/source.ts';
import type { LayoutServerLoad } from './$types';

export const load: LayoutServerLoad = ({ locals }) => ({ locale: locals.locale, source: sourceOffer(), accountEnabled: accountEnabled() });
