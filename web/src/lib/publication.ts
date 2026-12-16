// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import type { CatalogResponse, Creator, SocialLink } from './catalog.ts';
import type { Messages } from './i18n/index.ts';

export type PublicationOptions = CatalogResponse['facets'];

export interface PublicationFields {
  name: string;
  description: string;
  about: string;
  link?: string;
  socialLinks?: SocialLink[];
  verificationChannel?: 'platform' | 'public_contact';
  verificationNote?: string;
  selfLabels?: ('queer' | 'friendly' | 'ally')[];
  languages: string[];
  topics: string[];
  platforms: string[];
  cover: Creator['cover'];
}

export interface PublicationProfile {
  slug: string;
  origin?: 'self' | 'community' | 'editor';
  visibility: keyof Messages['publication']['visibility'];
  publishedRevision?: number;
  revision: {
    number: number;
    state: keyof Messages['publication']['revision'];
    fields: PublicationFields;
    consentAt?: string;
    decidedAt?: string;
    decidedBy?: string;
    reason?: string;
  };
}
