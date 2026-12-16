// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import { text } from '@sveltejs/kit';
import terms from '../../../../../ADDITIONAL_TERMS.md?raw';

export const GET = () => text(terms);
