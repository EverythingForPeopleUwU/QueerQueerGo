<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import { page } from '$app/state';
  import DraftFields from '#lib/components/publication/DraftFields.svelte';
  import { revisionLabels, visibilityLabels } from '#lib/publication.ts';
  import type { PageProps } from './$types';
  let { data, form }: PageProps = $props();
</script>

<svelte:head><title>Карточки автор_ки · QueerQueerGo</title></svelte:head>
<h1>Карточки автор_ки</h1>
{#if data.profiles.length}
  <ul class="demo-list">
    {#each data.profiles as profile (profile.slug)}
      <li>
        <a href={'/' + page.params.workspace + '/author/' + encodeURIComponent(profile.slug)}>{profile.revision.fields.name}</a>
        <p class="card-meta">{revisionLabels[profile.revision.state]} · {visibilityLabels[profile.visibility]}</p>
      </li>
    {/each}
  </ul>
{/if}
<section class="demo-block" aria-labelledby="draft-heading">
  <h2 id="draft-heading">Новая карточка</h2>
  {#if form?.error}<p role="alert">{form.error}</p>{/if}
  <form class="demo-form" method="POST" action="?/create">
    <label>Адрес профиля <input name="slug" value={form?.values?.slug ?? ''} required maxlength="64" pattern="[a-z0-9]+(-[a-z0-9]+)*" placeholder="demo-creator" /></label>
    <DraftFields requireLink={page.params.workspace === 'account'} fields={form?.values?.fields} />
    <button class="button primary" type="submit">Создать черновик</button>
  </form>
</section>
