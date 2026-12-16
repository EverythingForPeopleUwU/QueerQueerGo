<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import { messages } from '#lib/i18n/index.ts';
  import { page } from '$app/state';
  import OptionPicker from '#lib/components/publication/OptionPicker.svelte';
  import type { PageProps } from './$types';
  const text = $derived(messages(page.data.locale));
  let { data, form }: PageProps = $props();
</script>

<svelte:head><title>{text.intake.suggest} · {text.common.brand}</title></svelte:head>
<h1>{data.sent ? text.intake.suggestionSent : text.intake.suggest}</h1>
{#if data.sent}
  <p>{text.intake.suggestionFollowup}</p>
  <div class="intake-actions"><a class="button" href="/creauthorix">{text.common.returnToCatalog}</a><a href="/account/suggest">{text.intake.suggestAgain}</a></div>
{:else}
  <p class="intake-muted">{text.intake.suggestConsent}</p>
  {#if !data.role}
    <div class="intake-actions"><a class="button primary" href="/account?next=suggest">{text.intake.signInToSuggest}</a></div>
  {:else if data.role === 'editor'}
    <div class="intake-actions"><a class="button" href="/account/intake">{text.intake.openQueue}</a></div>
  {:else if data.options}
    {#if form?.error}<p role="alert">{form.error}</p>{/if}
    <form class="intake-form" method="POST" action="?/suggest">
      <label>{text.intake.publicProfile}<input name="link" type="url" maxlength="480" required placeholder="https://" value={form?.values.link ?? ''} /></label>
      <label>{text.common.displayName}<input name="name" maxlength="100" required value={form?.values.name ?? ''} /></label>
      <label>{text.intake.activity}<textarea name="description" rows="3" maxlength="240" required>{form?.values.description ?? ''}</textarea></label>
      <OptionPicker label={text.intake.optionalLanguages} name="languages" placeholder={text.common.chooseLanguages}
        options={data.options.languages} value={form?.values.languages} />
      <div class="intake-actions"><button class="button primary" type="submit">{text.intake.sendSuggestion}</button></div>
    </form>
  {/if}
{/if}
