<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  let { theme }: { theme: 'system' | 'dark' | 'light' } = $props();
</script>

<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
  {#if theme === 'system'}
    <path data-theme-diagonal d="M4 20 20 4"/><path d="M6.8 13a3.7 3.7 0 1 1 5.3-5.1M3 9h1.2m4.5-6v1.2M4.7 4.8l.9.9M13.6 4.6l-.8.8M4.7 13.9l.8-.8m6.6 7a5.4 5.4 0 0 0 7.5-7.4 4.7 4.7 0 0 1-5.4 4.6"/>
  {:else if theme === 'dark'}
    <path d="M20.5 14a8.5 8.5 0 1 1-10.8-10.5 7 7 0 0 0 10.8 10.5Z"/>
  {:else}
    <circle cx="12" cy="12" r="4"/><path d="M12 2v2m0 16v2M2 12h2m16 0h2M5 5l1.4 1.4m11.2 11.2L19 19m0-14-1.4 1.4M6.4 17.6 5 19"/>
  {/if}
</svg>
