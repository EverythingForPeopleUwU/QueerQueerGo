<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->
<script lang="ts">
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
    {#if fields.platforms.length}<p>Площадки · {fields.platforms.join(' · ')}</p>{/if}
  </div>
</div>
