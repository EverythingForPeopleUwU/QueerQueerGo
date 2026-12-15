<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import { catalogRoot } from '#lib/catalog.ts';
  import { messages } from '#lib/i18n/index.ts';
  import { page } from '$app/state';
  const text = $derived(messages(page.data.locale));
</script>

<svelte:head>
  <title>{text.common.brand} {text.common.wordmark}</title>
  <meta name="description" content={text.home.description} />
</svelte:head>

<section class="home-hero" aria-labelledby="home-title">
  <div class="platform-wrap hero-inner">
    <div class="hero-copy">
      <h1 id="home-title" lang={text.home.greetingLanguage}>
        <span>{text.home.greeting}</span>
        <span>{text.home.place} <small>{text.home.smile}</small></span>
      </h1>
      <p class="hero-lead">{text.home.description}</p>
      <a class="button primary" href={catalogRoot}>{text.home.openCatalog}</a>
    </div>
    <a class="text-link hero-explore" href="#projects">{text.home.aboutProjects} <span aria-hidden="true">↓</span></a>
  </div>
</section>
<div class="platform-wrap" id="projects" tabindex="-1">
  <section class="project" aria-labelledby="catalog-heading">
    <h2 id="catalog-heading">{text.catalog.title}</h2>
    <div>
      <p>{text.catalog.description}</p>
      <a class="text-link" href={catalogRoot}>{text.catalog.open}</a>
    </div>
  </section>
  <section class="project" aria-labelledby="reloqueer-heading">
    <h2 id="reloqueer-heading">{text.reloqueer.title}</h2>
    <div>
      <p class="project-status">{text.reloqueer.status}</p>
      <p>{text.reloqueer.description}</p>
      <a class="text-link" href="/reloqueer">{text.reloqueer.open}</a>
    </div>
  </section>
  <section class="project" id="encyclopedia" aria-labelledby="encyclopedia-heading">
    <h2 id="encyclopedia-heading">{text.encyclopedia.title}</h2>
    <div>
      <p class="project-status">{text.encyclopedia.status}</p>
      <p>{text.encyclopedia.description}</p>
    </div>
  </section>
</div>

<style>
  .home-hero { background:var(--white); }
  .hero-inner {
    display:grid;
    grid-template-rows:1fr auto;
    min-block-size:calc(100svh - var(--header-height));
    padding-block:clamp(1.3rem,5svh,3.8rem) 1rem;
  }
  .hero-copy { align-self:center;text-align:center; }
  h1 { font-size:clamp(2.35rem,7.8vw,7.3rem);font-weight:440;line-height:1.06;letter-spacing:-.049em; }
  h1 > span { display:block; }
  h1 small { color:var(--plum);font-weight:390;font-size:.68em;white-space:nowrap; }
  .hero-lead { max-width:43ch;margin:1rem auto 0;color:var(--muted);font-size:clamp(1rem,1.9vw,1.2rem); }
  .hero-copy > a { margin-top:1.35rem; }
  .hero-explore { justify-self:center;margin-top:.55rem; }
  .project {
    display:grid;
    grid-template-columns:minmax(0,.82fr) minmax(0,1fr);
    gap:clamp(.85rem,5vw,4rem);
    padding-block:clamp(1.35rem,4vw,3.25rem);
    border-top:1px solid var(--line);
  }
  .project:first-child { border-top:0; }
  .project p { color:var(--muted); }
  .project .project-status { color:var(--plum);font-weight:700;margin-bottom:.3rem; }
  @media (max-width:620px) {
    .project { grid-template-columns:1fr; }
  }
  @media (max-width:365px) {
    h1 { font-size:clamp(1.9rem,11vw,2.35rem); }
  }
</style>
