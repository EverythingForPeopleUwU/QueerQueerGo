// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import { fail, redirect } from '@sveltejs/kit';
import { apiRequest, localRole, readFields, readPublication } from '#lib/server/publication.ts';
import type { PublicationProfile } from '#lib/publication.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => ({ profiles: await readPublication<PublicationProfile[]>(event, 'author') });

export const actions: Actions = {
  create: async (event) => {
    localRole(event, 'author');
    const data = await event.request.formData();
    const values = { slug: String(data.get('slug') ?? '').trim(), fields: readFields(data) };
    const result = await apiRequest<PublicationProfile>(event, 'author', '', 'POST', values);
    if (!result.ok) return fail(result.status, { error: result.message, values });
    redirect(303, '/demo/author/' + encodeURIComponent(result.value.slug));
  }
};
