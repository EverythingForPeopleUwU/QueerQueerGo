// SPDX-License-Identifier: AGPL-3.0-or-later

import { fail, redirect } from '@sveltejs/kit';
import { apiRequest, localRole, readPublication } from '#lib/server/publication.ts';
import type { PublicationProfile } from '#lib/publication.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => ({ profiles: await readPublication<PublicationProfile[]>(event, 'editor') });

export const actions: Actions = {
  decide: async (event) => {
    localRole(event, 'editor');
    const data = await event.request.formData();
    const slug = String(data.get('slug') ?? '');
    const reason = String(data.get('reason') ?? '');
    const result = await apiRequest<PublicationProfile>(event, 'editor', '/' + encodeURIComponent(slug) + '/decision', 'POST', {
      version: Number(data.get('version')), decision: String(data.get('decision') ?? ''), reason
    });
    if (!result.ok) return fail(result.status, { error: result.message, slug, reason });
    redirect(303, '/demo/editor');
  }
};
