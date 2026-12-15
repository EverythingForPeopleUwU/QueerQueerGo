<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import { page } from '$app/state';
</script>

<svelte:head><title>QueerQueerGo · Каталог</title></svelte:head>
<section class="empty" aria-labelledby="error-title">
  <h1 id="error-title">{page.error?.message ?? 'Не удалось открыть страницу.'}</h1>
  <a class="text-link" href="/creauthorix">К каталогу</a>
</section>
