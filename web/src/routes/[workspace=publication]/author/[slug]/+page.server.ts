// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import { fail, redirect } from '@sveltejs/kit';
import { apiRequest, readFields, readPublication } from '#lib/server/publication.ts';
import type { PublicationProfile } from '#lib/publication.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => ({
  profile: await readPublication<PublicationProfile>(event, 'author', '/' + encodeURIComponent(event.params.slug))
});

export const actions: Actions = {
  save: async (event) => {
    const form = await event.request.formData();
    const fields = readFields(form);
    const path = '/' + encodeURIComponent(event.params.slug);
    const result = await apiRequest<PublicationProfile>(event, 'author', path, 'PUT', { version: Number(form.get('version')), fields });
    if (!result.ok) return fail(result.status, { error: result.message, fields });
    redirect(303, '/' + event.params.workspace + '/author' + path);
  },
  submit: async (event) => {
    const form = await event.request.formData();
    const path = '/' + encodeURIComponent(event.params.slug);
    const result = await apiRequest<PublicationProfile>(event, 'author', path + '/submit', 'POST', {
      version: Number(form.get('version')), consent: form.get('consent') === 'on'
    });
    if (!result.ok) return fail(result.status, { error: result.message });
    redirect(303, '/' + event.params.workspace + '/author' + path);
  },
  hide: async (event) => {
    const path = '/' + encodeURIComponent(event.params.slug);
    const result = await apiRequest<PublicationProfile>(event, 'author', path + '/hide', 'POST');
    if (!result.ok) return fail(result.status, { error: result.message });
    redirect(303, '/' + event.params.workspace + '/author' + path);
  }
};
