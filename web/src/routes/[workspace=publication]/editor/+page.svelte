<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import { messages, formatMessage } from '#lib/i18n/index.ts';
  import { page } from '$app/state';
  import VerificationContact from '#lib/components/publication/VerificationContact.svelte';
  import DraftPreview from '#lib/components/publication/DraftPreview.svelte';
  import type { PageProps } from './$types';
  const text = $derived(messages(page.data.locale));
  let { data, form }: PageProps = $props();
</script>

<svelte:head><title>{text.editor.title} · {text.common.brand}</title></svelte:head>
<h1>{text.editor.title}</h1>
{#if page.params.workspace === 'account'}
  <div class="demo-actions">
    <a class="button primary" href="/account/intake/publish">{text.editorialConsent.title}</a>
    <a class="button" href="/account/intake">{text.intake.queue}</a>
    {#if data.founder}<a class="button" href="/staff/team">{text.editor.team.title}</a>{/if}
    <form method="POST" action="/account?/signOut">
      <button class="button" type="submit">{text.account.signOut}</button>
    </form>
  </div>
{/if}
{#if form?.error}<p role="alert">{form.error}</p>{/if}
{#if !data.profiles.length}<p>{text.editor.empty}</p>{/if}
{#each data.profiles as profile (profile.slug)}
  <section class="demo-block" aria-labelledby={'review-' + profile.slug}>
    <h2 id={'review-' + profile.slug}>{profile.revision.fields.name}</h2>
    {#if page.params.workspace === 'account' && profile.origin}<p>{text.publication.origin[profile.origin]}</p>{/if}
    <p>{formatMessage(text.editor.revisionConsent, { revision: profile.revision.number })}</p>
    <div class="review-content">
    <DraftPreview fields={profile.revision.fields} />
    {#if page.params.workspace === 'account'}<VerificationContact fields={profile.revision.fields} />{/if}
    </div>
    <form class="demo-form review-decision" method="POST" action="?/decide">
      <input type="hidden" name="slug" value={profile.slug} />
      <input type="hidden" name="version" value={profile.revision.number} />
      <label>{text.editor.reason}<textarea name="reason" rows="2" maxlength="500">{form?.slug === profile.slug ? form?.reason : ''}</textarea></label>
      {#if page.params.workspace === 'account'}
        <label class="demo-consent"><input type="checkbox" name="verified" /> {text.editor.verified}</label>
      {/if}
      <div class="demo-actions">
        <button class="button primary" type="submit" name="decision" value="approved">{text.editor.publish}</button>
        <button class="button" type="submit" name="decision" value="changes_requested">{text.editor.requestChanges}</button>
        <button class="button" type="submit" name="decision" value="rejected">{text.editor.reject}</button>
      </div>
    </form>
  </section>
{/each}


<style>
  .demo-block { padding:clamp(1rem,3vw,1.5rem); border:1px solid var(--line); border-radius:12px; }
  .review-content { margin-block:1rem; min-width:0; }
  .review-decision { padding-top:1rem; border-top:1px solid var(--line); }
</style>
