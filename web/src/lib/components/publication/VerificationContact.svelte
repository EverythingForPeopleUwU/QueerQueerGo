<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import { messages } from '#lib/i18n/index.ts';
  import { page } from '$app/state';
  import type { PublicationFields } from '#lib/publication.ts';
  const text = $derived(messages(page.data.locale));
  let { fields }: { fields: PublicationFields } = $props();
  const copy = $derived(text.publication.verification);
</script>

<div class="contact">
  <h3>{copy.title}</h3>
  <p>{fields.verificationChannel === 'public_contact' ? copy.publicContact : copy.platform}</p>
  {#if fields.verificationNote}<p>{fields.verificationNote}</p>{/if}
</div>

<style>
  .contact { padding: 12px; background: var(--white); border: 1px solid var(--line); border-radius: 8px; overflow-wrap: anywhere; }
  .contact p { margin-top: 4px; white-space: pre-wrap; }
</style>
