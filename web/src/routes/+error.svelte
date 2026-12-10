<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->
<script lang="ts">
  import { page } from '$app/state';
</script>

<svelte:head><title>QueerQueerGo · Каталог</title></svelte:head>
<section class="empty" aria-labelledby="error-title">
  <h1 id="error-title">{page.error?.message ?? 'Не удалось открыть страницу.'}</h1>
  <a class="text-link" href="/">К каталогу</a>
</section>
