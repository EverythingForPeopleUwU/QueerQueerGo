<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import { page } from '$app/state';
  import { messages } from '#lib/i18n/index.ts';
  import { socialLinks, type Creator } from '#lib/catalog.ts';

  let { creator, profileURL }: { creator: Pick<Creator, 'link' | 'socialLinks'>; profileURL?: string } = $props();
  const copy = $derived(messages(page.data.locale).social);
  const links = $derived(socialLinks(creator));
  const shown = $derived(profileURL ? links.slice(0, 3) : links);

  function label(platform: keyof typeof copy, url: string) {
    const { hostname, pathname } = new URL(url);
    return copy[platform] + ' · ' + hostname + (pathname === '/' ? '' : pathname);
  }
</script>

{#if links.length}
  <ul class="social-links" class:overlay={!!profileURL} aria-label={copy.all}>
    {#each shown as link (link.url)}
      <li>
        <a href={link.url} rel="noreferrer" aria-label={label(link.platform, link.url)} title={label(link.platform, link.url)}>
            <svg viewBox="0 0 24 24" aria-hidden="true" class="glyph" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              {#if link.platform === 'instagram'}
                <rect x="3" y="3" width="18" height="18" rx="5" />
                <circle cx="12" cy="12" r="4" />
                <circle cx="17.4" cy="6.8" r="1" fill="currentColor" stroke="none" />
              {:else if link.platform === 'tiktok'}
                <path fill="currentColor" stroke="none" d="M14 2h3c.3 2.7 1.9 4.4 4 4.7V10a9 9 0 0 1-4-1.6V16a6 6 0 1 1-6-6v3.2a2.8 2.8 0 1 0 3 2.8z" />
              {:else if link.platform === 'youtube'}
                <rect x="2" y="5" width="20" height="14" rx="4" />
                <path d="m10 9 5 3-5 3z" fill="currentColor" stroke="none" />
              {:else}
                <path d="m10 14 4-4m-6 6-1 1a3 3 0 1 1-4-4l4-4a3 3 0 0 1 4 0m2 6a3 3 0 0 0 4 0l4-4a3 3 0 1 0-4-4l-1 1" />
              {/if}
            </svg>
          {#if !profileURL}
            <span>{label(link.platform, link.url)}</span>
          {/if}
        </a>
      </li>
    {/each}
    {#if profileURL && links.length > shown.length}
      <li><a href={profileURL + '#social-links'} class="more" aria-label={copy.all}><span class="glyph">+{links.length - shown.length}</span></a></li>
    {/if}
  </ul>
{/if}

<style>
  .social-links { list-style:none;padding:0;margin:0;display:grid;gap:.4rem; }
  .social-links:not(.overlay) a { display:inline-flex;align-items:center;gap:.5rem;overflow-wrap:anywhere; }
  .social-links:not(.overlay) .glyph { flex:none; }
  .overlay { position:relative;isolation:isolate;display:flex;align-items:center;justify-content:flex-end;gap:0; }
  .overlay::before {
    content:"";position:absolute;z-index:-1;pointer-events:none;
    inset:calc(-1 * var(--social-inset, 3px)) calc(-1 * var(--social-inset, 3px)) -12px -14px;
    border-start-end-radius:var(--social-radius, 12px);
    background:radial-gradient(ellipse 100% 105% at 100% 0%,rgb(0 0 0 / .55),rgb(0 0 0 / .30) 48%,transparent 100%);
  }
  .overlay a { display:grid;place-items:center;width:44px;height:44px;color:white;text-decoration:none;border-radius:6px; }
  .overlay a:focus-visible { outline:2px solid white;outline-offset:-3px;box-shadow:0 0 0 2px #221d22; }
  .glyph { width:20px;height:20px; }
  .overlay .glyph { opacity:.75;filter:drop-shadow(0 1px 2px #000) drop-shadow(0 0 1px #000); }
  .overlay a:is(:hover,:focus-visible) .glyph { opacity:1; }
  .more .glyph { width:auto;height:auto;font-size:.85rem;font-weight:700; }
</style>
