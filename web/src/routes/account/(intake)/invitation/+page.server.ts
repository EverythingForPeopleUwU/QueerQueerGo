// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import { messages } from '#lib/i18n/index.ts';
import { fail, redirect } from '@sveltejs/kit';
import { accountRole } from '#lib/server/accounts.ts';
import { clearInvitation, intakeRequest, inviteCode, rememberInvitation, type IntakeRecord } from '#lib/server/intake.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  const code = inviteCode(event);
  const role = await accountRole(event);
  const declined = event.url.searchParams.has('declined');
  if (!code || !role || role === 'editor') return { pending: Boolean(code), role, declined };

  const result = await intakeRequest<IntakeRecord>(event, 'invitations/inspect', { code });
  if (!result.ok) return { pending: true, role, declined, error: result.message };
  return { pending: true, role, declined, item: result.value };
};

export const actions: Actions = {
  open: async (event) => {
    const code = String((await event.request.formData()).get('code') ?? '').trim();
    if (!rememberInvitation(event, code)) return fail(400, { error: messages(event.locals.locale).errors.invitationCode });
    redirect(303, '/account/invitation');
  },
  respond: async (event) => {
    const decision = String((await event.request.formData()).get('decision') ?? '');
    const result = await intakeRequest<{ slug: string }>(event, 'invitations/respond', { code: inviteCode(event), decision });
    if (!result.ok) return fail(result.status, { error: result.message });
    clearInvitation(event);
    if (decision === 'decline') redirect(303, '/account/invitation?declined');
    redirect(303, '/account/author/' + encodeURIComponent(result.value.slug));
  }
};
