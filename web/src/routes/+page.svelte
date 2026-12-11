<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import { page } from '$app/state';
  import { catalogPath, collectionPath, filterKeys } from '#lib/catalog.ts';
  import CreatorResults from '#lib/components/CreatorResults.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  let filtersOpen = $state(false);
  const filterNames = { language: 'Язык контента', topic: 'Тема', platform: 'Площадка' };
  const facetNames = { language: 'languages', topic: 'topics', platform: 'platforms' } as const;
  const activeFilters = $derived(filterKeys.filter((key) => !!data.filters[key]));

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
</script>

<svelte:head>
  <title>QueerQueerGo · Каталог квир-автор_ок</title>
  <meta name="description" content="Квир-автор_ки и их работы. Поиск по интересам, языку контента и площадке." />
</svelte:head>

<div class="intro">
  <div>
    <h1>Квир-автор_ки</h1>
    <p>Найди, кого смотреть, читать и слушать.</p>
  </div>
  {#key data.query}
    <form class="search" role="search" method="GET" action="/">
      <label class="sr-only" for="catalog-query">Имя, тема или слово</label>
      <input id="catalog-query" name="q" type="search" maxlength="120" placeholder="Имя, тема или слово" value={data.query} />
      {#if data.view === 'list'}<input type="hidden" name="view" value="list" />{/if}
      {#each activeFilters as key}
        <input type="hidden" name={key} value={data.filters[key]} />
      {/each}
      <button class="button primary" type="submit">Найти</button>
    </form>
  {/key}
</div>

<section class="catalog" aria-labelledby="results-title">
  <div class="catalog-bar">
    <div class="results-title">
      <h2 id="results-title">{data.query || activeFilters.length ? 'Результаты поиска' : 'Все автор_ки'}</h2>
      <span class="result-count" aria-live="polite">Найдено {data.creators.length}</span>
    </div>
    <div class="controls">
      <button class="button filter-toggle" type="button" aria-expanded={filtersOpen} aria-controls="filters" onclick={() => (filtersOpen = !filtersOpen)}>
        Фильтры{#if activeFilters.length} <span>{activeFilters.length}</span>{/if}
      </button>
      <nav class="switch" aria-label="Вид каталога">
        <a href={pathForView('cards')} aria-current={data.view === 'cards' ? 'page' : undefined}>Карточки</a>
        <a href={pathForView('list')} aria-current={data.view === 'list' ? 'page' : undefined}>Список</a>
      </nav>
    </div>
  </div>
  {#if data.collectionTitle && !data.query && !activeFilters.length}
    <div class="collection-entry">
      <a href={collectionPath}><span class="collection-label">Подборка</span>
        <span class="collection-link">{data.collectionTitle}<span aria-hidden="true">&nbsp;→</span></span>
      </a>
    </div>
  {/if}
  {#key JSON.stringify(data.filters)}
    <form id="filters" class="filters" method="GET" action="/" hidden={!filtersOpen}>
      {#if data.query}<input type="hidden" name="q" value={data.query} />{/if}
      {#if data.view === 'list'}<input type="hidden" name="view" value="list" />{/if}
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
      <button class="button" type="submit">Применить</button>
    </form>
  {/key}
  {#if activeFilters.length}
    <div class="chips">
      {#each activeFilters as key}
        <a class="button" aria-label={'Убрать фильтр ' + data.filters[key]} href={clearFilter(key)}>{data.filters[key]} ×</a>
      {/each}
    </div>
  {/if}
  {#if data.creators.length}
    <CreatorResults creators={data.creators} list={data.view === 'list'} from={catalogPath(page.url.searchParams)} />
  {:else}
    <div class="empty">
      <h3>Ничего не нашлось</h3>
      <p>Попробуй другое слово или сбрось фильтры.</p>
      <a class="button" href={clearFilter()}>Сбросить поиск</a>
    </div>
  {/if}
</section>
