// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import { messages } from '#lib/i18n/index.ts';
import { fail, redirect } from '@sveltejs/kit';
import { apiRequest, localRole, readCover, readFields, readPublication } from '#lib/server/publication.ts';
import type { PublicationProfile } from '#lib/publication.ts';
import { requireAccount } from '#lib/server/accounts.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => ({ profiles: await readPublication<PublicationProfile[]>(event, 'author') });

export const actions: Actions = {
  create: async (event) => {
    if (event.params.workspace === 'account') await requireAccount(event, 'author');
    else localRole(event, 'author');
    const data = await event.request.formData();
    const cover = await readCover(data);
    const values = { slug: String(data.get('slug') ?? '').trim(), fields: { ...readFields(data), cover: cover ?? '' } };
    if (cover === null) return fail(400, { error: messages(event.locals.locale).publication.fields.coverHint, values });
    const result = await apiRequest<PublicationProfile>(event, 'author', '', 'POST', values);
    if (!result.ok) return fail(result.status, { error: result.message, values: { ...values, fields: { ...values.fields, cover: '' } } });
    redirect(303, '/' + event.params.workspace + '/author/' + encodeURIComponent(result.value.slug));
  }
};
