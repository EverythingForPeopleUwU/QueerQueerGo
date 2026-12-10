<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->
<script lang="ts">
  import type { Creator } from '#lib/catalog.ts';

  let { cover }: { cover: Creator['cover'] } = $props();
</script>

<span class="cover" data-cover={cover} aria-hidden="true"></span>
