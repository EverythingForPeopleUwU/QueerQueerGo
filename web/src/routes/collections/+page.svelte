<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import { collectionPath } from '#lib/catalog.ts';
  import CreatorResults from '#lib/components/CreatorResults.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
</script>

<svelte:head><title>{data.collection.title} · QueerQueerGo</title></svelte:head>
<section class="subpage" aria-labelledby="collection-title">
  <a class="back text-link" href="/creauthorix"><span aria-hidden="true">←</span> К каталогу</a>
  <p class="eyebrow">Подборка редакции</p>
  <h1 class="page-title" id="collection-title">{data.collection.title}</h1>
  <p class="lead-text">{data.collection.description}</p>
  <CreatorResults creators={data.collection.creators} from={collectionPath} />
</section>
