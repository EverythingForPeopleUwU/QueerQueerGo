<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import { messages } from '#lib/i18n/index.ts';
  import { page } from '$app/state';
  import { creatorPath } from '#lib/catalog.ts';
  import Cover from '#lib/components/Cover.svelte';
  import type { PageProps } from './$types';
  const text = $derived(messages(page.data.locale));

  let { data }: PageProps = $props();
</script>

<svelte:head><title>{data.work.title} · {text.common.brand}</title></svelte:head>
<article class="subpage reader">
  <a class="back text-link" href={creatorPath(data.creator.slug, data.returnPath)}>
    <span aria-hidden="true">←</span> {text.profile.backToCreator}
  </a>
  <p class="eyebrow">{data.work.format} · {data.creator.name}</p>
  <h1 class="page-title">{data.work.title}</h1>
  <Cover cover={data.work.cover} />
  {#each data.work.paragraphs as paragraph}<p class="work-paragraph">{paragraph}</p>{/each}
</article>
