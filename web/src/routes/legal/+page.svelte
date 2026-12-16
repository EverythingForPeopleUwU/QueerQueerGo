<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import { page } from '$app/state';
  import { messages } from '#lib/i18n/index.ts';
  import type { PageProps } from './$types';
  const text = $derived(messages(page.data.locale));

  let { data }: PageProps = $props();
  const copy = $derived(text.legal);
  const documents = import.meta.glob('/src/lib/legal/*/*.txt', { eager: true, query: '?raw', import: 'default' }) as Record<string, string>;
  function section(locale: string, name: string) {
    const [heading, ...body] = documents[`/src/lib/legal/${locale}/${name}.txt`].trimEnd().split('\n');
    return { heading, body: body.join('\n').replace(/^\n/, '') };
  }
  const mission = $derived(section(page.data.locale, 'mission'));
  const policy = $derived(section(page.data.locale, 'data'));
  const license = $derived(section(page.data.locale, 'license'));
</script>

<svelte:head><title>{copy.title} · {text.common.brand}</title></svelte:head>
<article class="subpage legal-page" aria-labelledby="legal-title">
  <header class="legal-intro">
    <h1 id="legal-title">{copy.title}</h1>
  </header>

  <div class="legal-layout">
    <nav class="legal-contents" aria-label={copy.contents}>
      <p>{copy.contents}</p>
      <ul>
        <li><a href="#mission">{copy.contentsMission}</a></li>
        <li><a href="#data">{copy.contentsData}</a></li>
        <li><a href="#license">{copy.contentsLicense}</a></li>
      </ul>
    </nav>

    <div class="legal-copy">
      <section id="principles" aria-labelledby="mission">
        <h2 id="mission">{mission.heading}</h2>
        <div class="legal-prose">{mission.body}</div>
      </section>

      <section aria-labelledby="data">
        <h2 id="data">{policy.heading}</h2>
        <div class="legal-prose">{policy.body}</div>
        <div class="legal-contact">
          {#if data.editorialEmail}<a class="text-link" href={'mailto:' + data.editorialEmail}>{copy.contact}</a>{/if}
          <a class="text-link" href={data.bugTracker}>{copy.bugs}</a>
          <p>{copy.bugsHint}</p>
        </div>
      </section>

      <section aria-labelledby="license">
        <h2 id="license">{license.heading}</h2>
        <div class="legal-prose">{license.body}</div>
        <p lang="en">{text.footer.attribution}</p>
        <ul class="legal-links">
          <li><a class="text-link" href="/legal/license" data-sveltekit-reload>{copy.license}</a></li>
          <li><a class="text-link" href="/legal/terms" data-sveltekit-reload>{copy.terms}</a></li>
          <li><a class="text-link" href={data.source.url}>{data.source.corresponding ? text.footer.source : text.footer.repository}</a></li>
          <li><a class="text-link" href={data.credits}>{copy.credits}</a></li>
        </ul>
      </section>
    </div>
  </div>
</article>

<style>
  .legal-page { padding-block:clamp(1.75rem,4vw,3.75rem); }
  .legal-intro { padding-bottom:clamp(1.2rem,3vw,2rem);border-bottom:1px solid var(--line); }
  .legal-intro h1 { max-width:23ch;font-size:clamp(2rem,4.5vw,3.65rem);letter-spacing:-.035em;overflow-wrap:anywhere; }
  .legal-layout { display:grid;grid-template-columns:minmax(9rem,13rem) minmax(0,66ch);gap:clamp(1.5rem,4vw,4rem);align-items:start;margin-top:clamp(1.4rem,3vw,2.4rem); }
  .legal-contents { border-inline-start:1px solid var(--line);padding-inline-start:1rem; }
  .legal-contents p { color:var(--muted);font-size:.86rem; }
  .legal-contents ul,.legal-links { list-style:none;margin:0;padding:0; }
  .legal-contents a { display:inline-flex;align-items:center;min-height:44px;color:var(--plum);text-underline-offset:.24em; }
  .legal-contents a:hover,.legal-links a:hover,.legal-contact a:hover { color:var(--ink); }
  .legal-copy { min-width:0;line-height:1.72;overflow-wrap:anywhere; }
  .legal-prose { white-space:pre-wrap; }
  .legal-copy section { display:grid;gap:.95rem; }
  .legal-copy section + section { border-top:1px solid var(--line);margin-top:clamp(1.65rem,4vw,2.8rem);padding-top:clamp(1.35rem,3vw,2.15rem); }
  .legal-copy h2 { scroll-margin-top:1.25rem;font-size:clamp(1.38rem,2.6vw,2.15rem);letter-spacing:-.035em;line-height:1.25; }
  .legal-contact { display:grid;justify-items:start;gap:.25rem;background:var(--blush);border-radius:12px;padding:.7rem 1rem; }
  .legal-contact p { color:var(--muted);font-size:.9rem; }
  .legal-links { display:grid;grid-template-columns:repeat(auto-fit,minmax(min(14rem,100%),1fr));gap:0 1rem; }
  @media(max-width:680px) {
    .legal-layout { grid-template-columns:minmax(0,1fr);gap:1.65rem; }
  }
</style>
