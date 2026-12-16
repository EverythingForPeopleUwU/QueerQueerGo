<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import type { Creator } from '#lib/catalog.ts';

  let { cover }: { cover: Creator['cover'] } = $props();
</script>

{#if cover.startsWith('data:image/jpeg;base64,')}
  <img class="cover photo-cover" src={cover} alt="" loading="lazy" />
{:else if cover}
  <span class="cover" data-cover={cover} aria-hidden="true"></span>
{/if}

<style>
  .photo-cover { display:block; width:100%; object-fit:cover; border-radius:10px; }
</style>
