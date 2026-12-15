<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import { messages } from '#lib/i18n/index.ts';
  import { page } from '$app/state';
  const text = $derived(messages(page.data.locale));
  let { url }: { url: string } = $props();
  let copied = $state(false);

  async function copy() {
    try {
      await navigator.clipboard.writeText(url);
      copied = true;
    } catch {
      document.getElementById('invitation-url')?.focus();
    }
  }
</script>

<section class="intake-result" aria-label={text.intake.invitationLink}>
  <h2>{text.intake.linkCreated}</h2>
  <p>{text.intake.deliveryHint}</p>
  <div class="intake-form">
    <label>{text.intake.link}<input id="invitation-url" readonly value={url} onfocus={(event) => event.currentTarget.select()} /></label>
  </div>
  <div class="intake-actions">
    <button class="button" type="button" onclick={copy}>{text.intake.copyLink}</button>
    <span role="status">{copied ? text.intake.copied : ''}</span>
  </div>
</section>
