import { env } from 'node:process';
import { error } from '@sveltejs/kit';
import { accountToken, requireAccount } from '#lib/server/accounts.ts';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = async (event) => {
  await requireAccount(event, 'editor');
  const path = '/api/v1/intake/queue/' + encodeURIComponent(event.params.id) + '/evidence';
  const response = await event.fetch(new URL(path, env.QQG_API_URL ?? 'http://127.0.0.1:8080'), {
    headers: { authorization: 'Bearer ' + accountToken(event) },
    redirect: 'error', signal: AbortSignal.timeout(5000)
  }).catch(() => null);
  if (!response?.ok) error(response?.status === 404 ? 404 : 503);
  return new Response(response.body, { headers: {
    'content-type': 'image/jpeg', 'cache-control': 'no-store', 'x-content-type-options': 'nosniff'
  } });
};
