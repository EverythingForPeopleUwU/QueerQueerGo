// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import { fail, redirect } from '@sveltejs/kit';
import { accountRole } from '#lib/server/accounts.ts';
import { intakeRequest } from '#lib/server/intake.ts';
import { readFields } from '#lib/server/publication.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => ({
  role: await accountRole(event), sent: event.url.searchParams.has('sent')
});

export const actions: Actions = {
  suggest: async (event) => {
    const { name, description, languages, link } = readFields(await event.request.formData());
    const values = { name, description, languages, link };
    const result = await intakeRequest(event, 'suggestions', values);
    if (!result.ok) return fail(result.status, { error: result.message, values });
    redirect(303, '/account/suggest?sent');
  }
};
