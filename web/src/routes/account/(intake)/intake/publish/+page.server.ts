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
    const form = await event.request.formData();
    const fields = readFields(form);
    const cover = await readImage(form, 'avatar');
    if (cover === null) return fail(400, { fields, error: messages(event.locals.locale).editorialConsent.avatarHint });
    const id = event.url.searchParams.get('entry');
    const path = id ? 'queue/' + encodeURIComponent(id) + '/preview' : 'editorial/preview';
    const result = await intakeRequest<{ preview: string; fields: PublicationFields }>(event, path, { ...fields, cover });
    if (!result.ok) return fail(result.status, { fields, error: result.message });
    return result.value;
  },
  publish: async (event) => {
    await requireAccount(event, 'editor');
    const copy = messages(event.locals.locale).editorialConsent;
    const form = await event.request.formData();
    const preview = String(form.get('preview') ?? '');
    if (!/^[0-9a-f-]{36}$/.test(preview)) return fail(400, { error: copy.previewError });
    const proof = await readImage(form, 'proof');
    if (!proof || !form.has('confirmed')) return fail(400, { error: !proof ? copy.proofHint : copy.confirm });
    const id = event.url.searchParams.get('entry');
    const result = await intakeRequest(event, id ? 'queue/' + encodeURIComponent(id) + '/publish' : 'editorial',
      { preview, proof, confirmed: true });
    if (!result.ok) return fail(result.status, { error: result.message });
    redirect(303, '/account/intake' + (id ? '/' + encodeURIComponent(id) : ''));
  }
};
