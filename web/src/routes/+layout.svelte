<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import '../app.css';
  import { afterNavigate } from '$app/navigation';
  import { page } from '$app/state';
  import { onMount } from 'svelte';
  import { catalogRoot, collectionPath } from '#lib/catalog.ts';
  import { messages, locales } from '#lib/i18n/index.ts';
  import type { LayoutProps } from './$types';
  const text = $derived(messages(page.data.locale));

  let { children, data }: LayoutProps = $props();
  let projects: HTMLDetailsElement;
  let projectsToggle: HTMLElement;
  let theme = $state('system');
  let ready = $state(false);
  const isHome = $derived(page.url.pathname === '/');

  onMount(() => {
    theme = document.documentElement.dataset.theme ?? 'system';
    ready = true;
  });

  afterNavigate(() => { projects.open = false; });

  function selectTheme(event: Event & { currentTarget: HTMLSelectElement }) {
    theme = event.currentTarget.value;
    document.documentElement.dataset.theme = theme;
    try {
      localStorage.setItem('qqg-theme', theme);
    } catch {
      // The current page can still switch themes if browser storage is disabled.
    }
  }

  function dismissProjects(event: MouseEvent) {
    if (projects.open && event.target instanceof Node && !projects.contains(event.target)) {
      projects.open = false;
    }
  }

  function handleEscape(event: KeyboardEvent) {
    if (event.key === 'Escape' && projects.open) {
      projects.open = false;
      projectsToggle.focus();
    }
  }
</script>

<svelte:window onclick={dismissProjects} onkeydown={handleEscape} />

<a class="skip" href="#main">{text.navigation.skip}</a>
<header class="site-header">
  <div class="platform-wrap header-inner">
    <a class="brand" href="/" aria-current={isHome ? 'page' : undefined}>
      <span class="wordmark" lang="en">{text.common.brand} <span class="marks">{text.common.wordmark}</span></span>
    </a>
    <nav class="main-nav" aria-label={text.navigation.label}>
      <details class="projects-menu" bind:this={projects}>
        <summary bind:this={projectsToggle}>{text.navigation.projects}</summary>
        <ul class="projects-panel">
          <li><a href={catalogRoot} aria-current={page.url.pathname === catalogRoot ? 'page' : undefined}>{text.catalog.title}</a></li>
          <li><a href={collectionPath} aria-current={page.url.pathname === collectionPath ? 'page' : undefined}>{text.navigation.collections}</a></li>
          <li>
            <a href="/reloqueer" aria-current={page.url.pathname === '/reloqueer' ? 'page' : undefined}>
              {text.reloqueer.title} <small>{text.reloqueer.status}</small>
            </a>
          </li>
          <li><a href="/#encyclopedia" onclick={() => (projects.open = false)}>{text.encyclopedia.title}</a></li>
        </ul>
      </details>
      {#if data.accountEnabled}<a href="/account">{text.navigation.account}</a>{/if}
      <div class="theme-picker" hidden={!ready}>
        <label class="sr-only" for="site-theme">{text.navigation.theme}</label>
        <select id="site-theme" value={theme} onchange={selectTheme}>
          <option value="system">{text.navigation.system}</option>
          <option value="light">{text.navigation.light}</option>
          <option value="dark">{text.navigation.dark}</option>
        </select>
      </div>
    </nav>
  </div>
</header>
<main class:wrap={!isHome} id="main" tabindex="-1">
  {@render children()}
</main>
<footer class="wrap site-footer">
  <p lang="en">{text.footer.attribution}</p>
  <nav class="footer-links" aria-label={text.footer.label}>
    <a href={data.source.url}>{data.source.corresponding ? text.footer.source : text.footer.repository}</a>
    <a href="/legal">{text.footer.license}</a>
    </nav>
  <form class="language-picker" method="POST" action="/language">
    <label for="site-language">{text.navigation.language}</label>
    <input type="hidden" name="returnTo" value={page.url.pathname + page.url.search} />
    <select id="site-language" name="language" value={data.locale}>
      {#each locales as locale (locale)}
        <option value={locale} lang={locale}>{messages(locale).navigation.languageName}</option>
      {/each}
    </select>
    <button type="submit" class="button">{text.navigation.applyLanguage}</button>
  </form>
</footer>

<style>
  .language-picker { display: flex; align-items: center; flex-wrap: wrap; gap: .5rem; }
  .language-picker select { min-height: 44px; }
</style>
