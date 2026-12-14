// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import { fail, redirect } from '@sveltejs/kit';
import { accountRole } from '#lib/server/accounts.ts';
import { intakeRequest } from '#lib/server/intake.ts';
import { readFields, readPublicationOptions } from '#lib/server/publication.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  const role = await accountRole(event);
  const sent = event.url.searchParams.has('sent');
  const options = role && role !== 'editor' && !sent ? await readPublicationOptions(event) : null;
  return { role, sent, options };
};

export const actions: Actions = {
  suggest: async (event) => {
    const { name, description, languages, link } = readFields(await event.request.formData());
    const values = { name, description, languages, link };
    const result = await intakeRequest(event, 'suggestions', values);
    if (!result.ok) return fail(result.status, { error: result.message, values });
    redirect(303, '/account/suggest?sent');
  }
};
