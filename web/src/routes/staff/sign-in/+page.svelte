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

  let { data, form }: PageProps = $props();
  const text = $derived(messages(page.data.locale));
</script>

<svelte:head><title>{text.account.editorSignInTitle} · {text.common.brand}</title></svelte:head>

<section class="subpage staff-sign-in" aria-labelledby="staff-title">
  <h1 id="staff-title">{text.account.editorSignInTitle}</h1>
  {#if form?.error || data.failed}
    <p role="alert">{form?.error ?? text.account.signInFailed}</p>
  {/if}
  {#if data.available}
    {#if !data.review}<p>{text.account.editorSignInPurpose}</p>{/if}
    <form method="POST" action="?/signIn">
      <button class="button primary" type="submit">
        {data.review ? text.account.reviewEditorSignIn : text.account.editorSignIn}
      </button>
    </form>
  {:else}
    <p>{text.account.disabled}</p>
  {/if}
</section>

<style>
  .staff-sign-in { display:grid;gap:.9rem; }
  .staff-sign-in p { max-width:55ch; }
</style>
