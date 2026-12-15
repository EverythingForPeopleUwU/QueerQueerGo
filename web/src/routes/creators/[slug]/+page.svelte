<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import { facetList, messages } from '#lib/i18n/index.ts';
  import { page } from '$app/state';
  import { collectionPath, creatorPath } from '#lib/catalog.ts';
  import Cover from '#lib/components/Cover.svelte';
  import type { PageProps } from './$types';
  const text = $derived(messages(page.data.locale));

  let { data }: PageProps = $props();
</script>

<svelte:head><title>{data.creator.name} · {text.common.brand}</title></svelte:head>
<article class="subpage">
  <a class="back text-link" href={data.returnPath}>
    <span aria-hidden="true">←</span> {data.returnPath === collectionPath ? text.profile.backToCollection : text.common.backToCatalog}
  </a>
  <header class="profile-header">
    <div class="profile-intro">
      <h1>{data.creator.name}</h1>
      <p class="about">{data.creator.about ?? data.creator.description}</p>
      <p class="card-meta"><span class="topic">{facetList(text, 'topic', data.creator.topics)}</span><span>{facetList(text, 'language', data.creator.languages)}</span></p>
    </div>
    <Cover cover={data.creator.cover} />
  </header>
  <div class="profile-content" class:with-work={!!data.creator.work}>
    {#if data.creator.work}
      <section aria-labelledby="start-title">
        <h2 id="start-title">{text.profile.featured}</h2>
        <article class="work">
          <Cover cover={data.creator.work.cover} />
          <div>
            <p class="eyebrow">{data.creator.work.format}</p>
            <h3 class="work-display">{data.creator.work.title}</h3>
            <p>{data.creator.work.summary}</p>
            <a class="text-link" href={creatorPath(data.creator.slug, data.returnPath, true)}>{text.profile.readExcerpt} <span aria-hidden="true">→</span></a>
          </div>
        </article>
      </section>
    {/if}
    <aside class="side-notes" aria-labelledby="profile-meta-title">
      <h2 id="profile-meta-title">{text.profile.about}</h2>
      {#if data.creator.link}
        <a class="text-link" href={data.creator.link} rel="noreferrer">{text.common.openPlatform}</a>
      {/if}
      <dl>
        <dt>{text.common.languages}</dt><dd>{facetList(text, 'language', data.creator.languages)}</dd>
        <dt>{text.common.topics}</dt><dd>{facetList(text, 'topic', data.creator.topics)}</dd>
        <dt>{text.common.platforms}</dt><dd>{facetList(text, 'platform', data.creator.platforms)}</dd>
      </dl>
      {#if data.supportLink}<a class="text-link" href={data.supportLink}>{text.publication.support}</a>{/if}
    </aside>
  </div>
</article>
