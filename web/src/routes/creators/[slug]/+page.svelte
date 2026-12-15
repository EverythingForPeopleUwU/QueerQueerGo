<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import text from '#lib/i18n/ru.json';
  import { collectionPath, creatorPath } from '#lib/catalog.ts';
  import Cover from '#lib/components/Cover.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
</script>

<svelte:head><title>{data.creator.name} · QueerQueerGo</title></svelte:head>
<article class="subpage">
  <a class="back text-link" href={data.returnPath}>
    <span aria-hidden="true">←</span> {data.returnPath === collectionPath ? 'К подборке' : 'К каталогу'}
  </a>
  <header class="profile-header">
    <div class="profile-intro">
      <h1>{data.creator.name}</h1>
      <p class="about">{data.creator.about ?? data.creator.description}</p>
      <p class="card-meta"><span class="topic">{data.creator.topics.join(' · ')}</span><span>{data.creator.languages.join(' · ')}</span></p>
    </div>
    <Cover cover={data.creator.cover} />
  </header>
  <div class="profile-content" class:with-work={!!data.creator.work}>
    {#if data.creator.work}
      <section aria-labelledby="start-title">
        <h2 id="start-title">С чего начать</h2>
        <article class="work">
          <Cover cover={data.creator.work.cover} />
          <div>
            <p class="eyebrow">{data.creator.work.format}</p>
            <h3 class="work-display">{data.creator.work.title}</h3>
            <p>{data.creator.work.summary}</p>
            <a class="text-link" href={creatorPath(data.creator.slug, data.returnPath, true)}>Читать фрагмент <span aria-hidden="true">→</span></a>
          </div>
        </article>
      </section>
    {/if}
    <aside class="side-notes" aria-labelledby="profile-meta-title">
      <h2 id="profile-meta-title">О профиле</h2>
      {#if data.creator.link}
        <a class="text-link" href={data.creator.link} rel="noreferrer">Открыть аккаунт на площадке</a>
      {/if}
      <dl>
        <dt>Языки</dt><dd>{data.creator.languages.join(' · ')}</dd>
        <dt>Темы</dt><dd>{data.creator.topics.join(' · ')}</dd>
        <dt>Площадки</dt><dd>{data.creator.platforms.join(' · ')}</dd>
      </dl>
      {#if data.supportLink}<a class="text-link" href={data.supportLink}>{text.publication.support}</a>{/if}
    </aside>
  </div>
</article>
