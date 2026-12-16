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
  import { formatMessage, messages, locales } from '#lib/i18n/index.ts';
  import ThemeIcon from '#lib/components/ThemeIcon.svelte';
  import type { LayoutProps } from './$types';
  const text = $derived(messages(page.data.locale));

  let { children, data }: LayoutProps = $props();
  let projects: HTMLDetailsElement;
  let projectsToggle: HTMLElement;
  const themes = ['system', 'dark', 'light'] as const;
  let theme = $state<(typeof themes)[number]>('system');
  let themeChanged = $state(false);
  let main: HTMLElement;
  let reveal: Animation | undefined;
  const nextTheme = $derived(themes[(themes.indexOf(theme) + 1) % themes.length]);
  const themeLabel = $derived(formatMessage(text.navigation.themeCycle, { current: text.navigation[theme], next: text.navigation[nextTheme] }));
  let mobileOpen = $state(false);
  let mobileToggle: HTMLButtonElement;
  let navigation: HTMLElement;
  let ready = $state(false);
  const isHome = $derived(page.url.pathname === '/');

  onMount(() => {
    theme = themes.find((option) => option === document.documentElement.dataset.theme) ?? 'system';
    ready = true;
  });

  afterNavigate(({ from, to }) => {
    projects.open = false;
    mobileOpen = false;

    if (!from || !to || window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;

    const target = from.url.pathname !== to.url.pathname
      ? main
      : from.url.search !== to.url.search
        ? main.querySelector('[data-motion-results]')
        : null;

    if (target) {
      reveal?.cancel();
      reveal = target.animate([{ opacity: 0.76 }, { opacity: 1 }], { duration: 170, easing: 'ease-out' });
    }
  });

  function cycleTheme() {
    themeChanged = true;
    theme = nextTheme;
    document.documentElement.dataset.theme = theme;
    try {
      localStorage.setItem('qqg-theme', theme);
    } catch {
      // The current page can still switch themes if browser storage is disabled.
    }
  }

  function dismissProjects(event: MouseEvent) {
    const path = event.composedPath();
    if (projects.open && !path.includes(projects)) projects.open = false;
    if (mobileOpen && !path.includes(navigation) && !path.includes(mobileToggle)) mobileOpen = false;
  }

  function handleEscape(event: KeyboardEvent) {
    if (event.key !== 'Escape') return;
    if (projects.open) {
      projects.open = false;
      projectsToggle.focus();
    } else if (mobileOpen) {
      mobileOpen = false;
      mobileToggle.focus();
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
    <button class="mobile-toggle button" type="button" hidden={!ready} bind:this={mobileToggle} aria-label={text.navigation.menu} aria-expanded={mobileOpen} aria-controls="main-navigation" onclick={() => (mobileOpen = !mobileOpen)}>
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" aria-hidden="true"><path d="M4 6h16M4 12h16M4 18h16"/></svg>
    </button>
    <nav class="main-nav" class:ready class:mobileOpen id="main-navigation" bind:this={navigation} aria-label={text.navigation.label}>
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
      <form class="language-picker" method="POST" action="/language">
        <label class="sr-only" for="site-language">{text.navigation.language}</label>
        <input type="hidden" name="returnTo" value={page.url.pathname + page.url.search + page.url.hash} />
        <select id="site-language" name="language" value={data.locale} onchange={(event) => event.currentTarget.form?.requestSubmit()}>
          {#each locales as locale (locale)}
            <option value={locale} lang={locale}>{messages(locale).navigation.languageName}</option>
          {/each}
        </select>
        <button type="submit" class="button" hidden={ready}>{text.navigation.applyLanguage}</button>
      </form>
      <button class="theme-cycle" class:has-changed={themeChanged} type="button" hidden={!ready} aria-label={themeLabel} title={themeLabel} onclick={cycleTheme}>
        {#key theme}<ThemeIcon {theme} />{/key}
      </button>
    </nav>
  </div>
</header>
<main bind:this={main} class:wrap={!isHome} id="main" tabindex="-1">
  {@render children()}
</main>
<footer class="wrap site-footer">
  <div class="footer-groups">
    <nav aria-label={text.navigation.projects} class="footer-links">
      <a href={catalogRoot}>{text.catalog.title}</a>
      <a href="/reloqueer">{text.reloqueer.title}</a>
      <a href="/#encyclopedia">{text.encyclopedia.title}</a>
    </nav>
    <nav class="footer-links" aria-label={text.footer.label}>
      <a href={data.source.url}>{data.source.corresponding ? text.footer.source : text.footer.repository}</a>
      <a href="/legal">{text.footer.license}</a>
    </nav>
  </div>
  <p lang="en">{text.footer.attribution}</p>
</footer>
