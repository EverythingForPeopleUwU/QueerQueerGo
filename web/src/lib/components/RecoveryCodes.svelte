<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import { page } from '$app/state';
  import { messages } from '#lib/i18n/index.ts';

  let { codes }: { codes: string[] } = $props();
  const copy = $derived(messages(page.data.locale).local);
</script>

<section aria-labelledby="recovery-codes">
  <h2 id="recovery-codes">{copy.codesTitle}</h2>
  <p>{copy.codesHint}</p>
  <ul>
    {#each codes as code (code)}<li><code>{code}</code></li>{/each}
  </ul>
</section>

<style>
  code { overflow-wrap: anywhere; user-select: all; }
</style>
