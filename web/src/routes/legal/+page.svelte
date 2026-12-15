<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import { page } from '$app/state';
  import { messages } from '#lib/i18n/index.ts';
  import type { PageProps } from './$types';
  const text = $derived(messages(page.data.locale));

  let { data }: PageProps = $props();
  const copy = $derived(text.legal);
</script>

<svelte:head><title>{copy.title} · {text.common.brand}</title></svelte:head>
<section class="subpage">
  <h1>{copy.title}</h1>
  <section aria-labelledby="principles">
    <h2 id="principles">{copy.principlesTitle}</h2>
    <p>{copy.purpose}</p>
    <p>{copy.minimization}</p>
    <p>{copy.restrictedContent}</p>
    <p>{copy.consent}</p>
  </section>
  <section aria-labelledby="data">
    <h2 id="data">{copy.dataTitle}</h2>
    <p>{copy.accountData}</p>
    <p>{copy.profileData}</p>
    <p>{copy.withdraw}</p>
    {#if data.editorialEmail}<p><a href={'mailto:' + data.editorialEmail}>{copy.contact}</a></p>{/if}
    <p><a href={data.bugTracker}>{copy.bugs}</a></p>
    <p>{copy.bugsHint}</p>
  </section>
  <section aria-labelledby="license">
    <h2 id="license">{copy.licenseTitle}</h2>
    <p>{copy.creator}</p>
    <p lang="en">{text.footer.attribution}</p>
    <p>{copy.licenseSummary}</p>
    <ul>
      <li><a class="text-link" href="/legal/license" data-sveltekit-reload>{copy.license}</a></li>
      <li><a class="text-link" href="/legal/terms" data-sveltekit-reload>{copy.terms}</a></li>
      <li><a class="text-link" href={data.source.url}>{data.source.corresponding ? text.footer.source : text.footer.repository}</a></li>
      <li><a class="text-link" href={data.credits}>{copy.credits}</a></li>
    </ul>
  </section>
</section>
