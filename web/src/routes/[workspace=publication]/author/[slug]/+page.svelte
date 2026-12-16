<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import { page } from '$app/state';
  import DraftFields from '#lib/components/publication/DraftFields.svelte';
  import { messages, formatMessage } from '#lib/i18n/index.ts';
  import VerificationContact from '#lib/components/publication/VerificationContact.svelte';
  import DraftPreview from '#lib/components/publication/DraftPreview.svelte';
  import type { PageProps } from './$types';
  const text = $derived(messages(page.data.locale));
  let { data, form }: PageProps = $props();
  const revision = $derived(data.profile.revision);
  const isAccount = $derived(page.params.workspace === 'account');
  const needsContact = $derived(isAccount && (!revision.fields.link || revision.fields.platforms.length !== 1));
  const copy = $derived(text.publication);
</script>

<svelte:head><title>{formatMessage(text.publication.detailTitle, { name: revision.fields.name })}</title></svelte:head>
<a class="text-link" href={'/' + page.params.workspace + '/author'}>← {text.publication.backToCards}</a>
<h1>{revision.fields.name}</h1>
<p>{formatMessage(text.publication.revisionSummary, { revision: revision.number, status: text.publication.revision[revision.state], visibility: text.publication.visibility[data.profile.visibility] })}</p>
{#if revision.state === 'submitted'}<p>{copy.dashboard.awaitingReview}</p>{/if}
{#if revision.consentAt}<p>{copy.dashboard.consentRecorded}</p>{/if}
{#if revision.reason}<p>{formatMessage(text.publication.decision, { reason: revision.reason })}</p>{/if}
{#if form?.error}<p role="alert">{form.error}</p>{/if}
{#if data.profile.visibility === 'published'}
  <a class="text-link" href={'/creators/' + encodeURIComponent(data.profile.slug)}>{text.publication.openPublic}</a>
  <form method="POST" action="?/hide"><button class="button" type="submit">{text.publication.hide}</button></form>
{/if}

<section class="demo-block" aria-labelledby="preview-heading">
  <h2 id="preview-heading">{formatMessage(text.publication.previewRevision, { revision: revision.number })}</h2>
  <DraftPreview fields={revision.fields} />
  {#if isAccount && revision.fields.link}<VerificationContact fields={revision.fields} />{/if}
  {#if revision.state === 'draft' && needsContact}
    <p>{copy.verification.completeDraft}</p>
  {:else if revision.state === 'draft'}
    <form class="demo-form" method="POST" action="?/submit">
      <input type="hidden" name="version" value={revision.number} />
      <label class="demo-consent"><input name="consent" type="checkbox" required /> {text.publication.consent}</label>
      <button class="button primary" type="submit">{text.publication.submitReview}</button>
    </form>
  {/if}
</section>

{#if revision.state !== 'submitted'}
  <section class="demo-block" aria-labelledby="edit-heading">
    <h2 id="edit-heading">{text.publication.edit}</h2>
    <form class="demo-form" method="POST" enctype="multipart/form-data" action="?/save">
      <input type="hidden" name="version" value={revision.number} />
      {#if data.publicationOptions}<DraftFields options={data.publicationOptions} requireLink={isAccount} fields={{ ...(form?.fields ?? revision.fields), cover: revision.fields.cover }} />{/if}
      <button class="button" type="submit">{text.publication.saveRevision}</button>
    </form>
  </section>
{/if}
