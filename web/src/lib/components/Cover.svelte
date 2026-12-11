<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import type { Creator } from '#lib/catalog.ts';

  let { cover }: { cover: Creator['cover'] } = $props();
</script>

<span class="cover" data-cover={cover} aria-hidden="true"></span>
