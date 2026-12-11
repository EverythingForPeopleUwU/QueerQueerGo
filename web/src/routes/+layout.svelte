<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import '../app.css';
  import { page } from '$app/state';
  import { collectionPath } from '#lib/catalog.ts';
  import type { LayoutProps } from './$types';

  let { children, data }: LayoutProps = $props();
</script>

<a class="skip" href="#main">К содержимому</a>
<header class="site-header">
  <div class="wrap header-inner">
    <a class="brand" href="/"><span class="mark" aria-hidden="true"></span>QueerQueerGo</a>
    <nav class="main-nav" aria-label="Разделы">
      <a href="/" aria-current={page.url.pathname === '/' ? 'page' : undefined}>Каталог</a>
      <a href={collectionPath} aria-current={page.url.pathname === collectionPath ? 'page' : undefined}>Подборки</a>
    </nav>
  </div>
</header>
<main class="wrap" id="main">
  {@render children()}
</main>
<footer class="wrap site-footer">
  <p lang="en">{'Made by Arina with love <3'}</p>
  <nav class="footer-links" aria-label="Лицензия и исходный код">
    <a href={data.source.url}>{data.source.corresponding ? 'Исходный код этой версии' : 'Репозиторий проекта'}</a>
    <a href="/contributors" aria-current={page.url.pathname === '/contributors' ? 'page' : undefined}>Авторикс</a>
    <a href="/legal">Лицензия и авторство</a>
  </nav>
</footer>
