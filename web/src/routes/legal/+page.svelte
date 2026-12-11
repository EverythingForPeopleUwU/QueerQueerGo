<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import type { PageProps } from './$types';
  let { data }: PageProps = $props();
</script>

<svelte:head><title>Legal notices · QueerQueerGo</title></svelte:head>
<section class="subpage" lang="en">
  <h1>Legal notices</h1>
  <p>{'Made by Arina with love <3'}</p>
  <p>QueerQueerGo is licensed under the GNU Affero General Public License, version 3 or any later version.</p>
  <ul>
    <li><a class="text-link" href="/legal/license" data-sveltekit-reload>GNU AGPL-3.0 license text</a></li>
    <li><a class="text-link" href="/legal/terms" data-sveltekit-reload>Additional attribution terms under Section 7(b)</a></li>
    <li><a class="text-link" href={data.source.url}>{data.source.corresponding ? 'Corresponding Source' : 'Project repository'}</a></li>
    <li lang="ru"><a class="text-link" href="/contributors">Авторикс</a></li>
  </ul>
</section>
