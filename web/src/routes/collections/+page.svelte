<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import { messages } from '#lib/i18n/index.ts';
  import { page } from '$app/state';
  import { collectionPath } from '#lib/catalog.ts';
  import Cover from '#lib/components/Cover.svelte';
  import CreatorResults from '#lib/components/CreatorResults.svelte';
  import type { PageProps } from './$types';
  const text = $derived(messages(page.data.locale));

  let { data }: PageProps = $props();
</script>

<svelte:head><title>{data.collection.title} · {text.common.brand}</title></svelte:head>
<section class="subpage" aria-labelledby="collection-title">
  <a class="back text-link" href="/creauthorix"><span aria-hidden="true">←</span> {text.common.backToCatalog}</a>
  <div class="collection-hero">
    <div>
      <p class="eyebrow">{text.collections.eyebrow}</p>
      <h1 class="page-title" id="collection-title">{data.collection.title}</h1>
      <p class="lead-text">{data.collection.description}</p>
    </div>
    <Cover cover="culture" />
  </div>
  <CreatorResults creators={data.collection.creators} from={collectionPath} />
</section>
