<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import text from '#lib/i18n/ru.json';
  import type { PublicationFields } from '#lib/publication.ts';
  import Cover from '#lib/components/Cover.svelte';
  let { fields }: { fields: PublicationFields } = $props();
</script>

<div class="demo-preview">
  <Cover cover={fields.cover} />
  <div>
    <h3>{fields.name}</h3>
    <p>{fields.description}</p>
    {#if fields.about}<p>{fields.about}</p>{/if}
    <p class="card-meta"><span>{fields.languages.join(' · ')}</span><span>{fields.topics.join(' · ')}</span></p>
    {#if fields.link}<p><a class="text-link" href={fields.link} rel="noreferrer">Открыть аккаунт на площадке</a></p>{/if}
    {#if fields.selfLabels?.length}<p>{fields.selfLabels.map((label) => text.publication.selfLabels.options[label]).join(' · ')}</p>{/if}
    {#if fields.platforms.length}<p>Площадки · {fields.platforms.join(' · ')}</p>{/if}
  </div>
</div>
