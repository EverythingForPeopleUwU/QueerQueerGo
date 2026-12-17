// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import { fail, redirect } from '@sveltejs/kit';
import { requireAccount } from '#lib/server/accounts.ts';
import { intakeRequest, invitationLink, readIntake, type IntakeRecord, type Invitation } from '#lib/server/intake.ts';
import { readFields, readPublicationOptions } from '#lib/server/publication.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  await requireAccount(event, 'editor');
  const item = await readIntake<IntakeRecord>(event, 'queue/' + encodeURIComponent(event.params.id));
  const options = item.state === 'suggested' || item.state === 'invited' ? await readPublicationOptions(event) : null;
  return { item, options };
};

export const actions: Actions = {
  invite: async (event) => {
    const data = await event.request.formData();
    const values = readFields(data);
    const recipient = String(data.get('recipient') ?? '').trim();
    const result = await intakeRequest<Invitation>(event, 'queue/' + encodeURIComponent(event.params.id) + '/invite', { ...values, recipient });
    if (!result.ok) return fail(result.status, { error: result.message, values, recipient });
    return { invitation: invitationLink(result.value) };
  },
  transfer: async (event) => {
    await requireAccount(event, 'editor');
    const recipient = String((await event.request.formData()).get('recipient') ?? '').trim();
    const result = await intakeRequest<Invitation>(event, 'queue/' + encodeURIComponent(event.params.id) + '/transfer', { recipient });
    if (!result.ok) return fail(result.status, { error: result.message });
    return { transferLink: invitationLink(result.value) };
  },
  cancelTransfer: async (event) => {
    await requireAccount(event, 'editor');
    const result = await intakeRequest(event, 'queue/' + encodeURIComponent(event.params.id) + '/cancel-transfer', {});
    if (!result.ok) return fail(result.status, { error: result.message });
    return { transferCanceled: true };
  },
  hidePublication: async (event) => {
    await requireAccount(event, 'editor');
    const path = 'queue/' + encodeURIComponent(event.params.id);
    const result = await intakeRequest(event, path + '/hide-publication', {});
    if (!result.ok) return fail(result.status, { error: result.message });
    redirect(303, '/account/intake/' + encodeURIComponent(event.params.id));
  },
  close: async (event) => {
    const result = await intakeRequest(event, 'queue/' + encodeURIComponent(event.params.id) + '/close', {});
    if (!result.ok) return fail(result.status, { error: result.message });
    redirect(303, '/account/intake');
  }
};
