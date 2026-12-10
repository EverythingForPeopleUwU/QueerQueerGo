<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->
<script lang="ts">
  import '../app.css';
  import type { LayoutProps } from './$types';

  let { children }: LayoutProps = $props();
</script>

<a class="skip" href="#main">К содержимому</a>
<header class="wrap site-header">
  <a class="brand" href="/"><span aria-hidden="true"></span>QueerQueerGo</a>
</header>
<main class="wrap" id="main">
  {@render children()}
</main>
<footer class="wrap site-footer">
  <p>QueerQueerGo · Каталог на вымышленных данных</p>
</footer>
