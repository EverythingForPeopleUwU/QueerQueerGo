<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import { messages } from '#lib/i18n/index.ts';
  import { page } from '$app/state';
  const text = $derived(messages(page.data.locale));
</script>

<svelte:head>
  <title>{text.reloqueer.title} · {text.common.brand}</title>
  <meta name="description" content={text.reloqueer.description} />
</svelte:head>

<section class="subpage" aria-labelledby="reloqueer-title">
  <a class="back text-link" href="/"><span aria-hidden="true">←</span> {text.navigation.home}</a>
  <p class="status">{text.reloqueer.status}</p>
  <h1 class="page-title" id="reloqueer-title">{text.reloqueer.title}</h1>
  <p class="lead-text">{text.reloqueer.description}</p>
</section>

<style>
  .status { color:var(--plum);font-weight:700;margin-bottom:.5rem; }
</style>
