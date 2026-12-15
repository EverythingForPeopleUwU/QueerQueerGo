<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import { messages } from '#lib/i18n/index.ts';
  import { page } from '$app/state';
  const text = $derived(messages(page.data.locale));
</script>

<svelte:head><title>{text.common.brand} · {text.catalog.title}</title></svelte:head>
<section class="empty" aria-labelledby="error-title">
  <h1 id="error-title">{page.error?.message ?? text.errors.generic}</h1>
  <a class="text-link" href="/creauthorix">{text.common.backToCatalog}</a>
</section>
