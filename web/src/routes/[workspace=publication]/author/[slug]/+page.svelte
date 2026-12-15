<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import { page } from '$app/state';
  import DraftFields from '#lib/components/publication/DraftFields.svelte';
  import text from '#lib/i18n/ru.json';
  import VerificationContact from '#lib/components/publication/VerificationContact.svelte';
  import DraftPreview from '#lib/components/publication/DraftPreview.svelte';
  import { revisionLabels, visibilityLabels } from '#lib/publication.ts';
  import type { PageProps } from './$types';
  let { data, form }: PageProps = $props();
  const revision = $derived(data.profile.revision);
  const isAccount = $derived(page.params.workspace === 'account');
  const needsContact = $derived(isAccount && (!revision.fields.link || revision.fields.platforms.length !== 1));
  const copy = text.publication;
</script>

<svelte:head><title>{revision.fields.name} · Карточка автор_ки</title></svelte:head>
<a class="text-link" href={'/' + page.params.workspace + '/author'}>← К карточкам</a>
<h1>{revision.fields.name}</h1>
<p>Версия {revision.number} · {revisionLabels[revision.state]} · {visibilityLabels[data.profile.visibility]}</p>
{#if revision.state === 'submitted'}<p>{copy.dashboard.awaitingReview}</p>{/if}
{#if revision.consentAt}<p>{copy.dashboard.consentRecorded}</p>{/if}
{#if revision.reason}<p>Решение редакции: {revision.reason}</p>{/if}
{#if form?.error}<p role="alert">{form.error}</p>{/if}
{#if data.profile.visibility === 'published'}
  <a class="text-link" href={'/creators/' + encodeURIComponent(data.profile.slug)}>Посмотреть публичную карточку</a>
  <form method="POST" action="?/hide"><button class="button" type="submit">Скрыть профиль</button></form>
{/if}

<section class="demo-block" aria-labelledby="preview-heading">
  <h2 id="preview-heading">Предпросмотр версии {revision.number}</h2>
  <DraftPreview fields={revision.fields} />
  {#if isAccount && revision.fields.link}<VerificationContact fields={revision.fields} />{/if}
  {#if revision.state === 'draft' && needsContact}
    <p>{copy.verification.completeDraft}</p>
  {:else if revision.state === 'draft'}
    <form class="demo-form" method="POST" action="?/submit">
      <input type="hidden" name="version" value={revision.number} />
      <label class="demo-consent"><input name="consent" type="checkbox" required /> Согласна опубликовать данные именно этой версии после одобрения редакцией.</label>
      <button class="button primary" type="submit">Отправить на проверку</button>
    </form>
  {/if}
</section>

{#if revision.state !== 'submitted'}
  <section class="demo-block" aria-labelledby="edit-heading">
    <h2 id="edit-heading">Изменить карточку</h2>
    <form class="demo-form" method="POST" action="?/save">
      <input type="hidden" name="version" value={revision.number} />
      {#if data.publicationOptions}<DraftFields options={data.publicationOptions} requireLink={isAccount} fields={form?.fields ?? revision.fields} />{/if}
      <button class="button" type="submit">Сохранить новую версию</button>
    </form>
  </section>
{/if}
