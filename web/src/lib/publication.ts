// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import type { CatalogResponse, Creator } from './catalog.ts';

export const covers = {
  culture: 'Культура', games: 'Игры', science: 'Наука', audio: 'Аудио', cinema: 'Кино', travel: 'Путешествия'
} satisfies Record<Creator['cover'], string>;

export type PublicationOptions = CatalogResponse['facets'];

export interface PublicationFields {
  name: string;
  description: string;
  about: string;
  link?: string;
  verificationChannel?: 'platform' | 'public_contact';
  verificationNote?: string;
  selfLabels?: ('queer' | 'friendly' | 'ally')[];
  languages: string[];
  topics: string[];
  platforms: string[];
  cover: Creator['cover'];
}

export const revisionLabels = {
  draft: 'Черновик', submitted: 'На проверке', approved: 'Одобрена', changes_requested: 'На правке',
  rejected: 'Отклонена', withdrawn: 'Отозвана'
} as const;

export const visibilityLabels = {
  unpublished: 'Ожидает публикации', published: 'Опубликован', hidden: 'Скрыт'
} as const;

export interface PublicationProfile {
  slug: string;
  origin?: 'self' | 'community' | 'editor';
  visibility: keyof typeof visibilityLabels;
  publishedRevision?: number;
  revision: {
    number: number;
    state: keyof typeof revisionLabels;
    fields: PublicationFields;
    consentAt?: string;
    decidedAt?: string;
    decidedBy?: string;
    reason?: string;
  };
}
