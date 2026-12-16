<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import { afterNavigate, replaceState } from '$app/navigation';
  import { page } from '$app/state';
  import { catalogRoot } from '#lib/catalog.ts';
  import { formatMessage, messages } from '#lib/i18n/index.ts';
  import HeroArtwork from '#lib/components/HeroArtwork.svelte';
  import ProjectArtwork from '#lib/components/ProjectArtwork.svelte';

  const text = $derived(messages(page.data.locale));
  const projects = $derived([
    { art: 'catalog', title: text.catalog.title, description: text.catalog.description, href: catalogRoot, label: text.catalog.open },
    { art: 'relocation', ...text.reloqueer, href: '/reloqueer', label: text.reloqueer.open },
    { art: 'encyclopedia', ...text.encyclopedia }
  ] as const);
  let selected = $state(0);
  let hasInteracted = $state(false);
  const project = $derived(projects[selected]);
  let touchStart: { x: number; y: number } | undefined;

  function selectFromHash(hash: string) {
    if (hash === '#encyclopedia') selected = 2;
  }

  afterNavigate(({ to }) => {
    if (to) selectFromHash(to.url.hash);
  });

  function handleProjectLink(event: MouseEvent) {
    if (event.defaultPrevented || event.button !== 0 || event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return;
    const link = event.target instanceof Element ? event.target.closest('a') : null;
    if (link?.pathname === '/') selectFromHash(link.hash);
  }

  function choose(index: number) {
    if (index !== selected) hasInteracted = true;
    selected = index;
    if (window.location.hash === '#encyclopedia' && index !== 2) replaceState('/#projects', page.state);
  }

  function move(step: number) {
    choose((selected + step + projects.length) % projects.length);
  }

  function startSwipe(event: TouchEvent) {
    const touch = event.touches.length === 1 ? event.touches[0] : undefined;
    touchStart = touch && { x: touch.clientX, y: touch.clientY };
  }

  function finishSwipe(event: TouchEvent) {
    const touch = event.changedTouches[0];
    if (touchStart && touch) {
      const x = touch.clientX - touchStart.x;
      const y = touch.clientY - touchStart.y;
      if (Math.abs(x) > 55 && Math.abs(x) > Math.abs(y) * 1.4) move(x < 0 ? 1 : -1);
    }
    touchStart = undefined;
  }
</script>

<svelte:window onclick={handleProjectLink} onhashchange={() => selectFromHash(window.location.hash)} />

<svelte:head>
  <title>{text.common.brand} {text.common.wordmark}</title>
  <meta name="description" content={text.home.description} />
</svelte:head>

<section class="home-hero" aria-labelledby="home-title">
  <div class="platform-wrap hero-copy">
    <svg class="rays" viewBox="0 0 42 26" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" aria-hidden="true"><path d="m7 17 4 6M21 3v14m14 0-4 6"/></svg>
    <h1 id="home-title" lang={text.home.greetingLanguage}>
      <span>{text.home.greeting}</span>
      <span>{text.home.place} <small>{text.home.smile}</small></span>
    </h1>
    <p class="hero-lead">{text.home.description}</p>
    <a class="button primary" href="#projects">{text.home.explore} <span aria-hidden="true">↓</span></a>
  </div>
  <HeroArtwork />
</section>

<section class="platform-wrap projects-showcase" id="projects" aria-labelledby="projects-heading" tabindex="-1">
  <span id="encyclopedia"></span>
  <h2 id="projects-heading">{text.navigation.projects}</h2>
  <div class="project-picker">
    {#each projects as item, index (item.art)}
      <button type="button" aria-pressed={selected === index} onclick={() => choose(index)}>{item.title}</button>
    {/each}
  </div>
  <article class="project-feature" class:has-interacted={hasInteracted} ontouchstart={startSwipe} ontouchend={finishSwipe} ontouchcancel={() => (touchStart = undefined)}>
    {#each projects as item, index (item.art)}
      <div class="project-slide" class:is-current={index === selected} inert={index !== selected}>
        <div>
          {#if 'status' in item}<p class="eyebrow">{item.status}</p>{/if}
          <h3>{item.title}</h3>
          <p>{item.description}</p>
          {#if 'href' in item}<a class="text-link" href={item.href}>{item.label} <span aria-hidden="true">→</span></a>{/if}
        </div>
        <ProjectArtwork project={item.art} />
      </div>
    {/each}
  </article>
  <div class="project-controls">
    <button type="button" aria-label={text.home.previous} onclick={() => move(-1)}><svg viewBox="0 0 24 24" aria-hidden="true"><path d="M20 12H4m6-6-6 6 6 6"/></svg></button>
    <span class="sr-only" aria-live="polite" aria-atomic="true">
      {project.title} · {formatMessage(text.home.position, { position: selected + 1, total: projects.length })}
    </span>
    <span aria-hidden="true" class="project-dots">
      {#each projects as item, index (item.art)}<span class:active={selected === index}></span>{/each}
    </span>
    <button type="button" aria-label={text.home.next} onclick={() => move(1)}><svg viewBox="0 0 24 24" aria-hidden="true"><path d="M4 12h16m-6-6 6 6-6 6"/></svg></button>
  </div>
</section>
