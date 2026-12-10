<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->
<script lang="ts">
  import { tick } from 'svelte';
  import { page } from '$app/state';
  import { catalogPath, filterKeys, type Creator } from '#lib/catalog.ts';
  import Cover from '#lib/components/Cover.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  let dialog: HTMLDialogElement;
  let selected = $state<Creator>();
  let opener: HTMLElement | null = null;
  const filterNames = { language: 'Язык контента', topic: 'Тема', platform: 'Площадка' };
  const facetNames = { language: 'languages', topic: 'topics', platform: 'platforms' } as const;

  function pathForView(view: 'cards' | 'list') {
    const params = new URLSearchParams(page.url.searchParams.toString());
    if (view === 'list') params.set('view', 'list');
    else params.delete('view');
    return catalogPath(params);
  }

  function clearFilter(key?: string) {
    const params = new URLSearchParams(page.url.searchParams.toString());
    if (key) params.delete(key);
    else for (const name of ['q', ...filterKeys]) params.delete(name);
    return catalogPath(params);
  }

  async function openPreview(creator: Creator, event: MouseEvent) {
    opener = event.currentTarget as HTMLElement;
    selected = creator;
    await tick();
    dialog.showModal();
  }

  function creatorPath(slug: string) {
    const from = catalogPath(page.url.searchParams);
    const search = new URLSearchParams();
    if (from !== '/') search.set('from', from);
    return '/creators/' + encodeURIComponent(slug) + (search.size ? '?' + search : '');
  }
</script>

<svelte:head>
  <title>QueerQueerGo · Каталог квир-автор_ок</title>
  <meta name="description" content="Квир-автор_ки и их работы. Поиск по интересам, языку контента и площадке." />
</svelte:head>

<section class="hero" aria-labelledby="catalog-title">
  <div>
    <h1 id="catalog-title">Квир-автор_ки</h1>
    <p>Найди, кого смотреть, слушать и читать.</p>
  </div>
  <div class="hero-media"><Cover cover="travel" /></div>
</section>

{#key JSON.stringify([data.query, data.filters, data.view])}
  <form class="catalog-form" method="GET" action="/">
    {#if data.view === 'list'}<input type="hidden" name="view" value="list" />{/if}
    <div class="search-line">
      <label for="catalog-query" class="sr-only">Поиск автор_ок</label>
      <input id="catalog-query" name="q" type="search" maxlength="120" placeholder="Имя, тема или слово" value={data.query} />
      <button type="submit" class="pill primary">Найти</button>
    </div>
    <details class="filters" open={filterKeys.some((key) => !!data.filters[key])}>
      <summary>Фильтры</summary>
      <div class="filter-panel">
        {#each filterKeys as key}
          <label>
            {filterNames[key]}
            <select name={key} value={data.filters[key]}>
              <option value="">Все</option>
              {#each data.facets[facetNames[key]] as option (option)}
                <option value={option}>{option}</option>
              {/each}
            </select>
          </label>
        {/each}
        <button class="pill" type="submit">Применить</button>
      </div>
    </details>
  </form>
{/key}

<section aria-labelledby="results-title">
  <div class="results-header">
    <div class="results-label">
      <h2 id="results-title">Автор_ки</h2>
      <p>Найдено {data.creators.length}</p>
    </div>
    <nav class="switch" aria-label="Вид каталога">
      <a href={pathForView('cards')} aria-current={data.view === 'cards' ? 'page' : undefined}>Карточки</a>
      <a href={pathForView('list')} aria-current={data.view === 'list' ? 'page' : undefined}>Список</a>
    </nav>
  </div>
  {#if filterKeys.some((key) => !!data.filters[key])}
    <div class="chips">
      {#each filterKeys as key}
        {#if data.filters[key]}
          <a class="pill" aria-label={'Убрать фильтр ' + data.filters[key]} href={clearFilter(key)}>{data.filters[key]} ×</a>
        {/if}
      {/each}
    </div>
  {/if}
  {#if data.creators.length}
    <ul class:list-view={data.view === 'list'} class="results">
      {#each data.creators as creator (creator.slug)}
        <li>
          <button class="author-result" type="button" onclick={(event) => openPreview(creator, event)}>
            <Cover cover={creator.cover} />
            <span class="author-copy">
              <strong>{creator.name}</strong>
              <span>{creator.description}</span>
              <span class="meta">{[...creator.languages, ...creator.topics, ...creator.platforms].join(' · ')}</span>
            </span>
          </button>
        </li>
      {/each}
    </ul>
  {:else}
    <div class="empty">
      <h3>Ничего не нашлось</h3>
      <p>Попробуй другое слово или сбрось фильтры.</p>
      <a class="pill" href={clearFilter()}>Сбросить поиск</a>
    </div>
  {/if}
</section>

<dialog bind:this={dialog} aria-labelledby="preview-title" onclose={() => opener?.focus()}>
  {#if selected}
    <div class="dialog-head">
      <span>Знакомство с автор_кой</span>
      <form method="dialog"><button class="pill" type="submit">Закрыть</button></form>
    </div>
    <div class="dialog-body">
      <Cover cover={selected.cover} />
      <h2 id="preview-title">{selected.name}</h2>
      <p>{selected.description}</p>
      <p class="meta">{[...selected.languages, ...selected.topics].join(' · ')}</p>
      <a class="pill primary" href={creatorPath(selected.slug)} onclick={() => dialog.close()}>Открыть страницу</a>
    </div>
  {/if}
</dialog>
