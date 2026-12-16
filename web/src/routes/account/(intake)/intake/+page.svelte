<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import { messages } from '#lib/i18n/index.ts';
  import { page } from '$app/state';
  import DraftFields from '#lib/components/publication/DraftFields.svelte';
  import InvitationLink from '#lib/components/publication/InvitationLink.svelte';
  import type { PageProps } from './$types';
  const text = $derived(messages(page.data.locale));
  let { data, form }: PageProps = $props();
</script>

<svelte:head><title>{text.intake.queue} · {text.common.brand}</title></svelte:head>
<div><a class="back" href="/account/editor">← {text.editor.title}</a></div>
<h1>{text.intake.queue}</h1>
<a class="button" href="/account/intake/publish">{text.editorialConsent.title}</a>
{#if form?.invitation}<InvitationLink url={form.invitation.url} />{/if}
{#if data.isNew && data.options && !form?.invitation}
  <h2>{text.intake.inviteFromEditorial}</h2>
  {#if form?.error}<p role="alert">{form.error}</p>{/if}
  <form class="intake-form" method="POST" action="?/invite&new">
    <DraftFields options={data.options} fields={form?.values} requireLink editorialInvitation />
    <label>{text.intake.recipient}<input name="recipient" required maxlength="36" value={form?.recipient ?? ''} autocomplete="off" /></label>
    <p class="intake-muted">{text.intake.recipientHint}</p>
    <div class="intake-actions"><button class="button primary" type="submit">{text.intake.createLink}</button><a href="/account/intake">{text.common.cancel}</a></div>
  </form>
{:else}
  <div class="intake-actions"><a class="button" href="/account/intake?new">{text.intake.inviteFromEditorial}</a></div>
{/if}
{#if !data.items.length}<p>{text.intake.emptyQueue}</p>{/if}
{#each data.items as item (item.id)}
  <article class="intake-row">
    <h2><a href={'/account/intake/' + item.id}>{item.fields.name}</a></h2>
    <p class="intake-muted">{text.publication.origin[item.origin]} · {item.editorialSlug ? (item.editorialHidden ? text.editorialConsent.hidden : text.editorialConsent.published) : text.intake.states[item.state]}</p>
  </article>
{/each}
{#if data.page > 1 || data.items.length === 30}
  <nav class="intake-actions" aria-label={text.intake.queuePages}>
    {#if data.page > 1}<a href={'?page=' + (data.page - 1)}>{text.intake.previousPage}</a>{/if}
    {#if data.items.length === 30}<a href={'?page=' + (data.page + 1)}>{text.intake.nextPage}</a>{/if}
  </nav>
{/if}
