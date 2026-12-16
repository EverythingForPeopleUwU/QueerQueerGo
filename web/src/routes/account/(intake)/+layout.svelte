<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  let { children } = $props();
</script>

<section class="subpage intake-page">
  {@render children()}
</section>

<style>
  .intake-page { max-width: 720px; display: grid; gap: 14px; }
  .intake-page :global(.intake-muted) { color: var(--muted); }
  .intake-page :global(.intake-form) { display: grid; gap: 14px; align-items: start; }
  .intake-page :global(.intake-form label) { display: grid; gap: 4px; min-width: 0; }
  .intake-page :global(.intake-form input:not([type='checkbox'])), .intake-page :global(.intake-form textarea),
  .intake-page :global(.intake-form select) {
    width: 100%; min-width: 0; min-height: 44px; padding: 8px 12px; border: 1px solid var(--line);
    border-radius: 8px; background: var(--white); color: var(--ink); font: inherit;
  }
  .intake-page :global(.intake-form textarea) { resize: vertical; }
  .intake-page :global(.intake-actions) { display: flex; flex-wrap: wrap; align-items: center; gap: 12px 16px; }
  .intake-page :global(.intake-row) { padding: 12px 0; border-top: 1px solid var(--line); overflow-wrap: anywhere; }
  .intake-page :global(.intake-result) { display: grid; gap: 8px; padding: 14px 0; border-top: 1px solid var(--line); }
  .intake-page :global(.demo-fields) { display: grid; gap: 14px; grid-template-columns: repeat(2, minmax(0, 1fr)); }
  @media (max-width: 560px) { .intake-page :global(.demo-fields) { grid-template-columns: minmax(0, 1fr); } }
</style>
