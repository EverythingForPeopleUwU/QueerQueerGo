// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import { fail } from '@sveltejs/kit';
import { requireAccount } from '#lib/server/accounts.ts';
import { intakeRequest, invitationLink, readIntake, type IntakeRecord, type Invitation } from '#lib/server/intake.ts';
import { readFields, readPublicationOptions } from '#lib/server/publication.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  await requireAccount(event, 'editor');
  const index = Number(event.url.searchParams.get('page') ?? '1');
  const page = Number.isInteger(index) && index > 0 && index <= 10001 ? index : 1;
  const isNew = event.url.searchParams.has('new');
  return {
    page, items: await readIntake<IntakeRecord[]>(event, 'queue?page=' + (page - 1)),
    isNew, options: isNew ? await readPublicationOptions(event) : null
  };
};

export const actions: Actions = {
  invite: async (event) => {
    const data = await event.request.formData();
    const values = readFields(data);
    const recipient = String(data.get('recipient') ?? '').trim();
    const result = await intakeRequest<Invitation>(event, 'invitations', { ...values, recipient });
    if (!result.ok) return fail(result.status, { error: result.message, values, recipient });
    return { invitation: invitationLink(result.value) };
  }
};
