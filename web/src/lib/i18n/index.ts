// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import ru from './ru.json';
import en from './en.json';
import uz from './uz.json';

export const locales = ['ru', 'en', 'uz'] as const;
export type Locale = (typeof locales)[number];
export type Messages = typeof ru;
export const localeCookie = 'qqg-language';

export function isLocale(value: unknown): value is Locale {
  return typeof value === 'string' && locales.some((locale) => locale === value);
}

const dictionaries: Record<Locale, Messages> = { ru, en, uz };

export const messages = (locale: Locale = 'ru') => dictionaries[locale];
export const formatMessage = (message: string, values: Record<string, string | number>) =>
  message.replace(/\{(\w+)\}/g, (placeholder, key: string) => Object.hasOwn(values, key) ? String(values[key]) : placeholder);

export function formatCount(locale: Locale, forms: Partial<Record<Intl.LDMLPluralRule | 'zero', string>> & { other: string }, count: number) {
  const category = new Intl.PluralRules(locale).select(count);
  const template = (count === 0 ? forms.zero : undefined) ?? forms[category] ?? forms.other;
  return formatMessage(template, { count: new Intl.NumberFormat(locale).format(count) });
}

export function formatDate(locale: Locale, value: string) {
  return new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeStyle: 'short', timeZone: 'UTC' }).format(new Date(value));
}

export function facetLabel(text: Messages, kind: keyof Messages['facets'], value: string) {
  const labels: Record<string, string> = text.facets[kind];
  return Object.hasOwn(labels, value) ? labels[value] : value;
}

export function facetList(text: Messages, kind: keyof Messages['facets'], values: string[]) {
  return values.map((value) => facetLabel(text, kind, value)).join(' · ');
}
