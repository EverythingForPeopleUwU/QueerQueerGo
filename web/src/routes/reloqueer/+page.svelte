<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import { messages } from '#lib/i18n/index.ts';
  import ProjectArtwork from '#lib/components/ProjectArtwork.svelte';
  import { page } from '$app/state';
  const text = $derived(messages(page.data.locale));
</script>

<svelte:head>
  <title>{text.reloqueer.title} · {text.common.brand}</title>
  <meta name="description" content={text.reloqueer.description} />
</svelte:head>

<section class="subpage relocation" aria-labelledby="reloqueer-title">
  <a class="back text-link" href="/#projects"><span aria-hidden="true">←</span> {text.navigation.projects}</a>
  <div class="relocation-intro">
    <div>
      <p class="eyebrow">{text.reloqueer.status}</p>
      <h1 class="page-title" id="reloqueer-title">{text.reloqueer.title}</h1>
      <p class="lead-text">{text.reloqueer.description}</p>
    </div>
    <ProjectArtwork project="relocation" />
  </div>
  <section class="relocation-topics" aria-labelledby="reloqueer-topics">
    <h2 id="reloqueer-topics">{text.reloqueer.inProgress}</h2>
    <ul>
      <li>{text.reloqueer.relocation}</li>
      <li>{text.reloqueer.protection}</li>
      <li>{text.reloqueer.support}</li>
    </ul>
  </section>
</section>
