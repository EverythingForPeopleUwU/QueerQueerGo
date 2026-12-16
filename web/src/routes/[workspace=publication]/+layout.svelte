<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import { messages } from '#lib/i18n/index.ts';
  import { page } from '$app/state';
  import type { LayoutProps } from './$types';
  const text = $derived(messages(page.data.locale));
  let { children }: LayoutProps = $props();
</script>

<div class="demo-page subpage">
  {#if page.params.workspace === 'demo'}
  <p class="eyebrow">{text.publication.demoTitle}</p>
  <nav class="demo-links" aria-label={text.publication.demoRoles}>
    <a class="text-link" href="/demo/author">{text.publication.demoAuthor}</a>
    <a class="text-link" href="/demo/editor">{text.publication.demoEditor}</a>
    <a class="text-link" href="/creauthorix">{text.publication.demoGuest}</a>
  </nav>
  {:else if !page.route.id?.endsWith('/editor')}
  <nav class="demo-links" aria-label={text.common.account}>
    <a class="text-link" href="/account">{text.common.backToAccount}</a>
  </nav>
  {/if}
  {@render children()}
</div>

<style>
  .demo-page { max-width: 800px; }
  .demo-links { display: flex; flex-wrap: wrap; gap: 16px; margin-bottom: 12px; }
  .demo-page :global(.demo-block) { border-top: 1px solid var(--line); margin-top: 24px; padding-top: 16px; }
  .demo-page :global(.demo-block h2) { font-size: clamp(1.45rem, 3vw, 2.1rem); }
  .demo-page :global(.demo-list) { list-style: none; margin: 10px 0; padding: 0; }
  .demo-page :global(.demo-list li) { padding-block: 10px; border-bottom: 1px solid var(--line); }
  .demo-page :global(.demo-preview) { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1.5fr); gap: 18px; margin-block: 12px; }
  .demo-page :global(.demo-preview .cover) { border-radius: 10px; }
  .demo-page :global(.demo-preview p) { margin-top: 6px; overflow-wrap: anywhere; }
  .demo-page :global(.demo-preview h3) { overflow-wrap: anywhere; }
  .demo-page :global(.demo-form) { display: grid; gap: 10px; margin-top: 12px; align-items: start; }
  .demo-page :global(.demo-form label) { display: grid; gap: 3px; }
  .demo-page :global(.demo-form input:not([type='checkbox'])), .demo-page :global(.demo-form textarea), .demo-page :global(.demo-form select) {
    width: 100%; min-height: 48px; border-radius: 8px; background: var(--white); border: 1px solid var(--field-line, #817b75); padding: 8px; box-sizing: border-box;
  }
  .demo-page :global(.demo-form textarea) { font: inherit; color: inherit; resize: vertical; }
  .demo-page :global(.demo-form .button) { justify-self: start; }
  .demo-page :global(.demo-fields) { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 10px; }
  .demo-page :global(.demo-form .demo-consent) { display: flex; gap: 8px; align-items: start; }
  .demo-page :global(.demo-consent input) { margin-top: 5px; }
  .demo-page :global(.demo-actions) { display: flex; flex-wrap: wrap; gap: 8px; }
  .demo-page :global([role='alert']) { margin-top: 12px; color: var(--plum); font-weight: 700; }
  @media (max-width: 520px) {
    .demo-page :global(.demo-preview), .demo-page :global(.demo-fields) { grid-template-columns: minmax(0, 1fr); }
  }
</style>
