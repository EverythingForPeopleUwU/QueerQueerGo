<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->
<script lang="ts">
  import Cover from '#lib/components/Cover.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
</script>

<svelte:head><title>{data.creator.name} · QueerQueerGo</title></svelte:head>

<article class="profile">
  <a class="pill" href={data.returnPath}>К каталогу</a>
  <div class="profile-intro">
    <Cover cover={data.creator.cover} />
    <div>
      <h1>{data.creator.name}</h1>
      <p>{data.creator.description}</p>
      <p class="meta">{[...data.creator.languages, ...data.creator.topics].join(' · ')}</p>
    </div>
  </div>
  <section aria-labelledby="platforms">
    <h2 id="platforms">Площадки</h2>
    <ul class="chips chips-list">
      {#each data.creator.platforms as platform (platform)}<li class="pill">{platform}</li>{/each}
    </ul>
  </section>
</article>
