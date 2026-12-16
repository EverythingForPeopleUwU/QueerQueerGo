<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  let { project }: { project: 'catalog' | 'relocation' | 'encyclopedia' } = $props();
</script>

<svg class="project-art" viewBox="0 0 312 190" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true" focusable="false">
  {#if project === 'relocation'}
    <path d="M13 176a147 147 0 0 1 289 0M50 103q35 23 53-1t46-5q25 15 14-12t23-37M218 77q-24 22-8 36t48 9q15 8 6 27M30 147q23-14 33 3t24 8m67-41q3 22 17 26t14 28" opacity=".58"/>
    <path d="M78 167q16-18 46-16 48-1 112-58" stroke-dasharray="4 6"/>
    <circle cx="78" cy="167" r="4" fill="currentColor"/>
    <path d="M236 94s-11-13-11-20a11 11 0 1 1 22 0c0 7-11 20-11 20Z"/>
  {:else if project === 'catalog'}
    <path d="M18 153c62 4 64-62 110-64 45-2 46 44 85 44 26 0 42-18 69-28" stroke-dasharray="3 6" opacity=".6"/>
    <path d="M53 80c-17-4-24-23-12-35 12-12 54-13 69-2 19 14 6 38-16 40H74l-15 13 2-14Zm6-18h2m15 0h2m15 0h2M153 62h66q9 0 9 9v40q0 9-9 9h-66q-9 0-9-9V71q0-9 9-9Zm25 13v34l24-17Z"/>
  {:else}
    <path d="M34 144c39-10 74 1 120 23 46-22 81-33 120-23V71c-38-10-83 1-120 27-37-26-82-37-120-27Zm120-46v69M44 119c32-5 66 5 89 18m43 0c23-13 57-23 89-18M47 99c28-4 62 6 86 19m43 0c24-13 58-23 86-19"/>
  {/if}
</svg>
