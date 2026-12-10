// SPDX-License-Identifier: AGPL-3.0-or-later

import { error } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ parent }) => {
  const { creator } = await parent();
  if (!creator.work) error(404, 'Работа не найдена.');
  return { work: creator.work };
};
