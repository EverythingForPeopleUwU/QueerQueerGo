<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import { tick } from 'svelte';
  import { creatorPath, type Creator } from '#lib/catalog.ts';
  import { facetList, messages } from '#lib/i18n/index.ts';
  import { page } from '$app/state';
  import SocialLinks from '#lib/components/SocialLinks.svelte';
  import Cover from '#lib/components/Cover.svelte';
  const text = $derived(messages(page.data.locale));

  let { creators, from, list = false }: { creators: Creator[]; from: string; list?: boolean } = $props();
  const copy = $derived(text.catalog.preview);
  const gridTopicLimit = 2;
  let selected = $state<Creator>();
  let dialog: HTMLDialogElement;
  let opener: HTMLButtonElement | null = null;
  let backdropPointer: number | null = null;

  async function openPreview(creator: Creator, button: HTMLButtonElement) {
    selected = creator;
    opener = button;
    await tick();
    dialog.showModal();
  }

  function isBackdrop(event: PointerEvent): boolean {
    if (event.target !== dialog) return false;
    const { left, right, top, bottom } = dialog.getBoundingClientRect();
    return event.clientX < left || event.clientX >= right || event.clientY < top || event.clientY >= bottom;
  }

  function startBackdropPress(event: PointerEvent) {
    if (!event.isPrimary) return;
    backdropPointer = event.button === 0 && isBackdrop(event) ? event.pointerId : null;
  }

  function finishBackdropPress(event: PointerEvent) {
    if (event.pointerId !== backdropPointer) return;
    backdropPointer = null;
    if (isBackdrop(event)) dialog.close();
  }

  function cancelBackdropPress(event: PointerEvent) {
    if (event.pointerId === backdropPointer) backdropPointer = null;
  }

  function restoreFocus() {
    backdropPointer = null;
    if (opener?.isConnected) opener.focus({ preventScroll: true });
    opener = null;
  }
</script>

{#snippet metadata(creator: Creator, compact: boolean)}
  {#if creator.topics.length || creator.languages.length}
    <span class="card-meta">
      {#if creator.topics.length}
        <span class="topic">{facetList(text, 'topic', compact ? creator.topics.slice(0, gridTopicLimit) : creator.topics)}</span>
      {/if}
      {#if creator.languages.length}<span>{facetList(text, 'language', creator.languages)}</span>{/if}
    </span>
  {/if}
{/snippet}

<ul class="results" class:list>
  {#each creators as creator (creator.slug)}
    <li class="creator-card">
      <button class="card-button" type="button" aria-haspopup="dialog" onclick={(event) => openPreview(creator, event.currentTarget)}>
        <Cover cover={creator.cover} />
        <span class="card-name">{creator.name}</span>
        {#if list}<span class="card-description">{creator.description}</span>{/if}
        {@render metadata(creator, !list)}
      </button>
      <div class:card-social={!!creator.cover}>
        <SocialLinks {creator} profileURL={creator.cover ? creatorPath(creator.slug, from) : undefined} />
      </div>
    </li>
  {/each}
</ul>

<dialog
  class="preview"
  bind:this={dialog}
  aria-labelledby="preview-title"
  onpointerdown={startBackdropPress}
  onpointerup={finishBackdropPress}
  onpointercancel={cancelBackdropPress}
  onclose={restoreFocus}
>
  <div class="preview-head">
    <p class="eyebrow">{copy.title}</p>
    <form method="dialog"><button class="button preview-close" type="submit">{copy.close}</button></form>
  </div>
  {#if selected}
    <div class="preview-body">
      <Cover cover={selected.cover} fullPhoto />
      <h2 id="preview-title">{selected.name}</h2>
      <p>{selected.description}</p>
      {@render metadata(selected, false)}
      <SocialLinks creator={selected} />
      {#if selected.featuredTitle}<p class="teaser">{copy.featured} <strong>{selected.featuredTitle}</strong></p>{/if}
      <a class="button primary" href={creatorPath(selected.slug, from)} onclick={() => dialog.close()}>
        {copy.openProfile} <span aria-hidden="true">→</span>
      </a>
    </div>
  {/if}
</dialog>


<style>
  .creator-card { position:relative; }
  .card-social { position:absolute;top:3px;right:3px;max-width:calc(100% - 6px); }
  .list .card-social { --social-inset:2px; left:2px;right:auto;width:106px;top:2px; }
  .list .creator-card + .creator-card .card-social { top:14px; }
  .list .card-social :global(.overlay) { flex-wrap:wrap; }
  .list .card-social :global(.overlay::before) { left:-2px; }
  .list .card-social :global(.overlay a) { width:34px;height:32px; }
</style>
