import { error, fail, redirect } from '@sveltejs/kit';
import { requireAccount } from '#lib/server/accounts.ts';
import { intakeRequest, readIntake, type IntakeRecord } from '#lib/server/intake.ts';
import { readFields, readImage, readPublicationOptions } from '#lib/server/publication.ts';
import { messages } from '#lib/i18n/index.ts';
import type { PublicationFields } from '#lib/publication.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  await requireAccount(event, 'editor');
  const id = event.url.searchParams.get('entry');
  const item = id ? await readIntake<IntakeRecord>(event, 'queue/' + encodeURIComponent(id)) : null;
  if (item && !['suggested', 'invited'].includes(item.state)) error(409);
  return { item, options: await readPublicationOptions(event) };
};
export const actions: Actions = {
  preview: async (event) => {
    await requireAccount(event, 'editor');
    return { fields: readFields(await event.request.formData()), preview: true };
  },
  publish: async (event) => {
    await requireAccount(event, 'editor');
    const copy = messages(event.locals.locale).editorialConsent;
    const form = await event.request.formData();
    let fields: PublicationFields;
    try {
      fields = JSON.parse(String(form.get('fields')));
      if (!fields || typeof fields.name !== 'string') return fail(400, { error: copy.previewError });
    } catch {
      return fail(400, { error: copy.previewError });
    }
    const proof = await readImage(form, 'proof');
    if (!proof || !form.has('confirmed')) return fail(400, { fields, preview: true, error: !proof ? copy.proofHint : copy.confirm });
    const id = event.url.searchParams.get('entry');
    const result = await intakeRequest(event, id ? 'queue/' + encodeURIComponent(id) + '/publish' : 'editorial',
      { fields, proof, confirmed: true });
    if (!result.ok) return fail(result.status, { fields, preview: true, error: result.message });
    redirect(303, '/account/intake' + (id ? '/' + encodeURIComponent(id) : ''));
  }
};
