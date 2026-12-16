// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import { fail, redirect } from '@sveltejs/kit';
import { apiRequest, readPublication } from '#lib/server/publication.ts';
import type { PublicationProfile } from '#lib/publication.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => ({ profiles: await readPublication<PublicationProfile[]>(event, 'editor') });

export const actions: Actions = {
  decide: async (event) => {
    const data = await event.request.formData();
    const slug = String(data.get('slug') ?? '');
    const reason = String(data.get('reason') ?? '');
    const result = await apiRequest<PublicationProfile>(event, 'editor', '/' + encodeURIComponent(slug) + '/decision', 'POST', {
      version: Number(data.get('version')), decision: String(data.get('decision') ?? ''), reason,
      verified: data.get('verified') === 'on'
    });
    if (!result.ok) return fail(result.status, { error: result.message, slug, reason });
    redirect(303, '/' + event.params.workspace + '/editor');
  }
};
