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
  {#if data.password}
    <form method="POST" action="?/password">
      <label>{text.staffPassword.email}<input name="email" type="email" autocomplete="username" required maxlength="254" /></label>
      <label>{text.staffPassword.password}<input name="password" type="password" autocomplete="current-password" required /></label>
      <button class="button primary" type="submit">{text.account.editorSignIn}</button>
    </form>
    <details open={form && 'activate' in form && form.activate}>
      <summary>{text.staffPassword.activate}</summary>
      <form method="POST" action="?/activate">
        <label>{text.staffPassword.email}<input name="email" type="email" autocomplete="username" required maxlength="254" /></label>
        <label>{text.staffPassword.temporary}<input name="password" type="password" autocomplete="one-time-code" required /></label>
        <label>{text.staffPassword.newPassword}<input name="newPassword" type="password" autocomplete="new-password" aria-describedby="staff-password-hint" required /></label>
        <p id="staff-password-hint">{text.staffPassword.passwordHint}</p>
        <button class="button primary" type="submit">{text.staffPassword.activate}</button>
      </form>
    </details>
  {:else if data.available}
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
  .staff-sign-in form, .staff-sign-in label { display:grid;gap:.5rem; }
  .staff-sign-in form { justify-items:start; margin-block:.5rem; }
  .staff-sign-in input { width:min(26rem,80vw);min-height:44px;padding:.5rem;border:1px solid var(--field-line);border-radius:8px;background:var(--white);color:inherit;font:inherit; }
  .staff-sign-in summary { cursor:pointer; }
  .staff-sign-in p { max-width:55ch; }
</style>
