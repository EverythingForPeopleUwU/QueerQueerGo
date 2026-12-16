<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import { facetList, messages, formatMessage } from '#lib/i18n/index.ts';
  import { page } from '$app/state';
  import type { PublicationFields } from '#lib/publication.ts';
  import Cover from '#lib/components/Cover.svelte';
  const text = $derived(messages(page.data.locale));
  let { fields }: { fields: PublicationFields } = $props();
</script>

<div class="demo-preview">
  <Cover cover={fields.cover} />
  <div>
    <h3>{fields.name}</h3>
    <p>{fields.description}</p>
    {#if fields.about}<p>{fields.about}</p>{/if}
    <p class="card-meta"><span>{facetList(text, 'language', fields.languages)}</span><span>{facetList(text, 'topic', fields.topics)}</span></p>
    {#if fields.link}<p><a class="text-link" href={fields.link} rel="noreferrer">{text.common.openPlatform}</a></p>{/if}
    {#if fields.selfLabels?.length}<p>{fields.selfLabels.map((label) => text.publication.selfLabels.options[label]).join(' · ')}</p>{/if}
    {#if fields.platforms.length}<p>{formatMessage(text.publication.previewPlatforms, { platforms: facetList(text, 'platform', fields.platforms) })}</p>{/if}
  </div>
</div>
