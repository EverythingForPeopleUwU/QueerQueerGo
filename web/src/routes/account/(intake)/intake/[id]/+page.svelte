<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import { messages, facetList, formatDate, formatMessage } from '#lib/i18n/index.ts';
  import { page } from '$app/state';
  import DraftFields from '#lib/components/publication/DraftFields.svelte';
  import InvitationLink from '#lib/components/publication/InvitationLink.svelte';
  import type { PageProps } from './$types';
  const text = $derived(messages(page.data.locale));
  let { data, form }: PageProps = $props();
  let active = $derived(data.item.state === 'suggested' || data.item.state === 'invited');
</script>

<svelte:head><title>{text.intake.itemTitle} · {text.common.brand}</title></svelte:head>
<div><a class="back" href="/account/intake">← {text.intake.queue}</a></div>
<h1>{data.item.fields.name}</h1>
<p class="intake-muted">{text.publication.origin[data.item.origin]} · {text.intake.states[data.item.state]}</p>
{#if data.item.state === 'invited' && data.item.expiresAt}
  <p class="intake-muted">{formatMessage(text.intake.expires, { date: formatDate(page.data.locale, data.item.expiresAt) })}</p>
{/if}
<p>{data.item.fields.description} · {facetList(text, 'language', data.item.fields.languages ?? []) || text.intake.noLanguagesKnown}</p>
<a class="intake-row" href={data.item.fields.link} rel="noreferrer">{data.item.fields.link}</a>
{#if form?.error}<p role="alert">{form.error}</p>{/if}
{#if form?.invitation}
  <InvitationLink url={form.invitation.url} />
{:else if active && data.options}
  <h2>{data.item.state === 'invited' ? text.intake.replaceInvitation : text.intake.prepareInvitation}</h2>
  {#if data.item.state === 'invited'}<p>{text.intake.replacementHint}</p>{/if}
  <form class="intake-form" method="POST" action="?/invite">
    <DraftFields options={data.options} fields={form?.values ?? data.item.fields} requireLink editorialInvitation />
    <label>{text.intake.recipient}<input name="recipient" required maxlength="36" value={form?.recipient ?? ''} autocomplete="off" /></label>
    <p class="intake-muted">{text.intake.recipientHint}</p>
    <div class="intake-actions"><button class="button primary" type="submit">{data.item.state === 'invited' ? text.intake.replaceLink : text.intake.createLink}</button></div>
  </form>
{/if}
{#if data.item.editorialSlug}
  <p>{data.item.editorialHidden ? text.editorialConsent.hidden : text.editorialConsent.published}</p>
  <a class="button" href={'/account/intake/' + data.item.id + '/evidence'}>{text.editorialConsent.viewProof}</a>
  {#if !data.item.editorialHidden}
    <a class="button" href={'/creators/' + data.item.editorialSlug}>{text.catalog.preview.openProfile}</a>
    {#if !data.item.transferred}
      <form method="POST" action="?/hidePublication"><button class="button">{text.editorialConsent.hide}</button></form>
      <form class="intake-form" method="POST" action="?/transfer">
        <label>{text.intake.recipient}<input name="recipient" required maxlength="36" autocomplete="off" /></label>
        <p>{text.intake.recipientHint}</p>
        <button class="button">{text.editorialConsent.transfer}</button>
      </form>
      {#if form?.transferLink}<InvitationLink url={form.transferLink.url} />{/if}
      <form method="POST" action="?/cancelTransfer"><button class="button">{text.editorialConsent.cancelTransfer}</button></form>
      {#if form?.transferCanceled}<p role="status">{text.editorialConsent.transferCanceled}</p>{/if}
    {/if}
  {/if}
{/if}
{#if active}
  <a class="button" href={'/account/intake/publish?' + new URLSearchParams({ entry: data.item.id })}>{text.editorialConsent.title}</a>
  <form method="POST" action="?/close"><button class="button" type="submit">{text.intake.closeEntry}</button></form>
{:else if data.item.state === 'claimed'}
  <p>{text.intake.awaitConsent}</p>
  <div><a href="/account/editor">{text.intake.openReview}</a></div>
{/if}
