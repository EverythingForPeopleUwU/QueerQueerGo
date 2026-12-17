<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import { messages } from '#lib/i18n/index.ts';
  import { page } from '$app/state';
  import { replaceState } from '$app/navigation';
  import { onMount } from 'svelte';
  import DraftPreview from '#lib/components/publication/DraftPreview.svelte';
  import type { PageProps } from './$types';
  const text = $derived(messages(page.data.locale));
  let { data, form }: PageProps = $props();
  let opener: HTMLFormElement;
  let codeInput: HTMLInputElement;

  onMount(() => {
    const code = window.location.hash.slice(1);
    if (/^[A-Za-z0-9_-]{43}$/.test(code)) {
      // Drop the personal link fragment before submitting the code.
      replaceState(window.location.pathname + window.location.search, page.state);
      codeInput.value = code;
      opener.requestSubmit();
    }
  });
</script>

<svelte:head><title>{text.intake.invitationTitle} · {text.common.brand}</title></svelte:head>
<h1>{text.intake.invitationTitle}</h1>
{#if form?.error}<p role="alert">{form.error}</p>{/if}
<form method="POST" action="?/open" hidden bind:this={opener}>
  <input type="hidden" name="code" bind:this={codeInput} />
</form>
{#if data.declined}
  <p>{text.intake.declined}</p>
  <div><a class="button" href="/creauthorix">{text.common.returnToCatalog}</a></div>
{:else if !data.pending}
  <p class="intake-muted">{text.intake.enterInvitationCode}</p>
  <form class="intake-form" method="POST" action="?/open">
    <label>{text.intake.invitationCode}<input name="code" required maxlength="43" autocomplete="off" /></label>
    <div><button class="button primary" type="submit">{text.intake.openInvitation}</button></div>
  </form>
{:else if !data.role}
  <p>{text.intake.signInToView}</p>
  <div><a class="button primary" href="/account">{text.intake.signIntoAccount}</a></div>
{:else if data.role === 'editor'}
  <p>{text.intake.regularAccount}</p>
  <div><a class="button" href="/account">{text.intake.returnToAccount}</a></div>
{:else if data.error}
  <p role="alert">{data.error}</p>
  <p>{text.intake.accessHint}</p>
{:else if data.item}
  {#if data.item.profileSlug && !data.item.transfer}
    <p>{text.intake.accepted}</p>
    <div><a class="button primary" href={'/account/author/' + data.item.profileSlug}>{text.intake.openDraft}</a></div>
  {:else}
    <p>{text.intake.afterAcceptance}</p>
    {#if data.item.transfer}<p>{text.editorialConsent.transferExplain}</p>{/if}
    <DraftPreview fields={data.item.fields} />
    <form class="intake-actions" method="POST" action="?/respond">
      <button class="button primary" type="submit" name="decision" value="accept">{data.item.transfer ? text.editorialConsent.acceptTransfer : text.intake.accept}</button>
      <button class="button" type="submit" name="decision" value="decline">{text.intake.decline}</button>
    </form>
  {/if}
{/if}
