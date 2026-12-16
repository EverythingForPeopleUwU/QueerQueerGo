<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import { page } from '$app/state';
  import { catalogPath, catalogRoot, collectionPath, filterKeys, type FilterKey } from '#lib/catalog.ts';
  import { messages, formatCount, formatMessage, facetLabel } from '#lib/i18n/index.ts';
  import Cover from '#lib/components/Cover.svelte';
  import CreatorResults from '#lib/components/CreatorResults.svelte';
  import type { PageProps } from './$types';
  const text = $derived(messages(page.data.locale));

  let { data }: PageProps = $props();
  let filtersOpen = $state(false);
  const copy = $derived(text.catalog);
  const facetNames = { language: 'languages', topic: 'topics', platform: 'platforms' } as const;
  const activeFilters = $derived(filterKeys.filter((key) => !!data.filters[key]));

  function pathForView(view: 'cards' | 'list') {
    const params = new URLSearchParams(page.url.searchParams.toString());
    if (view === 'list') params.set('view', 'list');
    else params.delete('view');
    return catalogPath(params);
  }

  function clearCriteria(keys: readonly (FilterKey | 'q')[]) {
    const params = new URLSearchParams(page.url.searchParams.toString());
    for (const key of keys) params.delete(key);
    return catalogPath(params);
  }
</script>

<svelte:head>
  <title>{text.catalog.title} · {text.common.brand}</title>
  <meta name="description" content={text.catalog.description} />
</svelte:head>

<div class="intro">
  <div>
    <h1>{text.catalog.title}</h1>
    <p>{copy.intro}</p>
  </div>
  <div class="search-row">
    {#key data.query}
      <form class="search" role="search" method="GET" action={catalogRoot}>
        <label class="sr-only" for="catalog-query">{copy.searchHint}</label>
        <input id="catalog-query" name="q" type="search" maxlength="120" placeholder={copy.searchPlaceholder} value={data.query} />
        {#if data.view === 'list'}<input type="hidden" name="view" value="list" />{/if}
        {#each activeFilters as key}
          <input type="hidden" name={key} value={data.filters[key]} />
        {/each}
        <button class="button primary" type="submit" aria-label={copy.search}>
          <span class="search-label">{copy.search}</span>
          <svg viewBox="0 0 24 24" class="search-icon" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" aria-hidden="true"><circle cx="10" cy="10" r="5.5"/><path d="m14 14 5 5"/></svg>
        </button>
      </form>
    {/key}
    <button class="filter-toggle" type="button" aria-expanded={filtersOpen} aria-controls="filters" onclick={() => (filtersOpen = !filtersOpen)}>
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" aria-hidden="true"><path d="M3 6h18M3 12h18M3 18h18"/><path d="M8 4v4m8 2v4m-7 2v4"/></svg>
      {copy.filterToggle}{#if activeFilters.length} <span>{activeFilters.length}</span>{/if}
    </button>
  </div>
</div>

<section class="catalog" aria-labelledby="results-title">
  {#key JSON.stringify(data.filters)}
    <form id="filters" class="filters" method="GET" action={catalogRoot} hidden={!filtersOpen}>
      {#if data.query}<input type="hidden" name="q" value={data.query} />{/if}
      {#if data.view === 'list'}<input type="hidden" name="view" value="list" />{/if}
      {#each filterKeys as key}
        <label>
          {copy.filterNames[key]}
          <select name={key} value={data.filters[key]}>
            <option value="">{copy.allOptions}</option>
            {#if data.filters[key] && !data.facets[facetNames[key]].includes(data.filters[key])}
              <option value={data.filters[key]}>{facetLabel(text, key, data.filters[key])}</option>
            {/if}
            {#each data.facets[facetNames[key]] as option (option)}
              <option value={option}>{facetLabel(text, key, option)}</option>
            {/each}
          </select>
        </label>
      {/each}
      <button class="button" type="submit">{copy.applyFilters}</button>
    </form>
  {/key}
  {#if activeFilters.length}
    <div class="chips">
      {#each activeFilters as key}
        <a class="button" aria-label={formatMessage(copy.removeFilter, { name: facetLabel(text, key, data.filters[key]) })} href={clearCriteria([key])}>{facetLabel(text, key, data.filters[key])} ×</a>
      {/each}
      <a class="text-link" href={clearCriteria(filterKeys)}>{copy.resetFilters}</a>
    </div>
  {/if}
  {#if data.collectionTitle && !data.query && !activeFilters.length}
    <div class="collection-entry">
      <a href={collectionPath}>
        <Cover cover="culture" />
        <span><small class="collection-label">{copy.collection}</small><strong>{data.collectionTitle}</strong></span>
        <span aria-hidden="true">→</span>
      </a>
    </div>
  {/if}
  <div class="catalog-bar">
    <div class="results-title">
      <h2 id="results-title">{data.query || activeFilters.length ? copy.searchResults : copy.allCreators}</h2>
      <span class="result-count" aria-live="polite">{formatCount(page.data.locale, copy.resultCount, data.creators.length)}</span>
    </div>
    <div class="controls">
      <nav class="switch" aria-label={copy.viewLabel}>
        <a href={pathForView('cards')} aria-current={data.view === 'cards' ? 'page' : undefined}>{copy.cards}</a>
        <a href={pathForView('list')} aria-current={data.view === 'list' ? 'page' : undefined}>{copy.list}</a>
      </nav>
    </div>
  </div>
  <div data-motion-results>
    {#if data.creators.length}
      <CreatorResults creators={data.creators} list={data.view === 'list'} from={catalogPath(page.url.searchParams)} />
    {:else if data.query || activeFilters.length}
      <div class="empty">
        <h3>{copy.noResults}</h3>
        <p>{copy.noResultsHint}</p>
        {#if data.query}
          <a class="button" href={clearCriteria(['q', ...filterKeys])}>{copy.resetSearch}</a>
        {/if}
      </div>
    {:else}
      <div class="empty">
        <h3>{copy.emptyCatalog}</h3>
        <p>{copy.emptyCatalogHint}</p>
      </div>
    {/if}
  </div>
</section>
