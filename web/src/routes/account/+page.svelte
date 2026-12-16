<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import { messages } from '#lib/i18n/index.ts';
  import { page } from '$app/state';
  import type { PageProps } from './$types';
  const text = $derived(messages(page.data.locale));
  let { data, form }: PageProps = $props();
</script>

<svelte:head><title>{text.common.account} · {text.common.brand}</title></svelte:head>
<section class="subpage account-page" aria-labelledby="account-title">
  <header class="account-header">
    <h1 id="account-title">{data.role ? text.common.account : text.account.signIn}</h1>
    {#if data.role}
      <div class="account-actions">
        <a class="text-link" href="/account/settings">{text.local.settings}</a>
        <form method="POST" action="?/signOut"><button class="button" type="submit">{text.account.signOut}</button></form>
      </div>
    {/if}
  </header>
  {#if data.deleted}<p role="status">{text.local.deleted}</p>{/if}
  {#if form?.error}<p role="alert">{form.error}</p>{/if}
  {#if data.signInFailed}<p role="alert">{text.account.signInFailed}</p>{/if}

  {#if data.role === 'editor'}
    <div class="account-grid">
      <section class="account-section" aria-labelledby="account-editor">
        <h2 id="account-editor">{text.editor.title}</h2>
        <p>{text.account.editorDescription}</p>
        <a class="button primary" href="/account/editor">{text.editor.title}</a>
      </section>
      <section class="account-section" aria-labelledby="account-queue">
        <h2 id="account-queue">{text.intake.queue}</h2>
        <p>{text.account.queueDescription}</p>
        <a class="button" href="/account/intake">{text.intake.openQueue}</a>
      </section>
    </div>
  {:else if data.role}
    {#if data.enabled && data.invitationPending}
      <section class="account-section account-invitation" aria-labelledby="account-invitation">
        <div>
          <h2 id="account-invitation">{text.account.invitationTitle}</h2>
          <p>{text.account.invitationDescription}</p>
        </div>
        <a class="button" href="/account/invitation">{text.intake.openInvitation}</a>
      </section>
    {/if}
    <div class="account-grid">
      <section class="account-section" aria-labelledby="account-own-card">
        <h2 id="account-own-card">{text.account.creatorCardTitle}</h2>
        <p>{text.account.creatorCardDescription}</p>
        <a class="button primary" href="/account/author">{text.publication.dashboard.title}</a>
        {#if data.invitationID}
          <details class="invitation-details">
            <summary>{text.intake.invitationID}</summary>
            <p>{text.intake.invitationIDHint}</p>
            <code class="invitation-id">{data.invitationID}</code>
          </details>
        {/if}
      </section>
      {#if data.enabled}
        <section class="account-section" aria-labelledby="account-suggestion">
          <h2 id="account-suggestion">{text.intake.suggest}</h2>
          <p>{text.account.suggestionDescription}</p>
          <a class="button" href="/account/suggest">{text.account.suggestionAction}</a>
        </section>
      {/if}
    </div>
  {:else if data.methods?.local || data.methods?.google || data.methods?.email}
    <div class="account-section sign-in-section">
      <p>{data.suggest ? text.account.suggestSignInPurpose : text.account.signInPurpose}</p>
      <div class="sign-in-methods">
        {#if data.methods.local}
          <a class="button primary" href={'/account/local' + (data.suggest ? '?next=suggest' : '')}>{text.local.signIn}</a>
          <a class="button" href={'/account/local?mode=register' + (data.suggest ? '&next=suggest' : '')}>{text.local.register}</a>
        {/if}
        {#if data.methods.google}
          <form method="POST" action="?/signIn">
            {#if data.suggest}<input type="hidden" name="next" value="suggest" />{/if}
            <button class="google-sign-in" type="submit">
              <img src="/brand/google-g.png" alt="" width="200" height="204" />
              {text.account.signInWithGoogle}
            </button>
          </form>
        {/if}
        {#if data.methods.email}
          <a class:primary={!data.methods.google && !data.methods.local} class="button" href={'/account/email' + (data.suggest ? '?next=suggest' : '')}>{text.email.signInLink}</a>
        {/if}
      </div>
      {#if data.methods.google && data.methods.email}
        <p>{text.account.sameMethod}</p>
      {/if}
    </div>
  {:else}
    <p>{text.account.disabled}</p>
  {/if}

  {#if !data.role && data.enabled && !data.suggest}
    <section class="account-section sign-in-section" aria-labelledby="account-suggestion">
      <h2 id="account-suggestion">{text.intake.suggest}</h2>
      <p>{text.account.suggestionDescription}</p>
      <a class="text-link" href="/account/suggest">{text.account.suggestionAction}</a>
    </section>
  {/if}
</section>

<style>
  @font-face {
    font-family: 'Google Sans';
    font-style: normal;
    font-weight: 500;
    font-display: swap;
    src: url('/fonts/google-sans-500-cyrillic-ext.woff2') format('woff2');
    unicode-range: U+0460-052F, U+1C80-1C8A, U+20B4, U+2DE0-2DFF, U+A640-A69F, U+FE2E-FE2F;
  }
  @font-face {
    font-family: 'Google Sans';
    font-style: normal;
    font-weight: 500;
    font-display: swap;
    src: url('/fonts/google-sans-500-cyrillic.woff2') format('woff2');
    unicode-range: U+0301, U+0400-045F, U+0490-0491, U+04B0-04B1, U+2116;
  }
  @font-face {
    font-family: 'Google Sans';
    font-style: normal;
    font-weight: 500;
    font-display: swap;
    src: url('/fonts/google-sans-500-latin-ext.woff2') format('woff2');
    unicode-range: U+0100-02BA, U+02BD-02C5, U+02C7-02CC, U+02CE-02D7, U+02DD-02FF, U+0304, U+0308, U+0329, U+1D00-1DBF, U+1E00-1E9F, U+1EF2-1EFF, U+2020, U+20A0-20AB, U+20AD-20C4, U+2113, U+2C60-2C7F, U+A720-A7FF;
  }
  @font-face {
    font-family: 'Google Sans';
    font-style: normal;
    font-weight: 500;
    font-display: swap;
    src: url('/fonts/google-sans-500-latin.woff2') format('woff2');
    unicode-range: U+0000-00FF, U+0131, U+0152-0153, U+02BB-02BC, U+02C6, U+02DA, U+02DC, U+0304, U+0308, U+0329, U+2000-206F, U+20AC, U+2122, U+2191, U+2193, U+2212, U+2215, U+FEFF, U+FFFD;
  }
  .account-page { display:grid;gap:clamp(1.25rem,3vw,2.2rem);padding-block:clamp(1.5rem,4vw,2.8rem); }
  .account-header { display:flex;align-items:center;justify-content:space-between;flex-wrap:wrap;gap:.75rem 1.25rem; }
  .account-actions { display:flex;align-items:center;flex-wrap:wrap;gap:.4rem 1.1rem; }
  .account-grid { display:grid;align-items:start;grid-template-columns:repeat(2,minmax(0,1fr));gap:clamp(.85rem,2.5vw,1.5rem); }
  .account-section { min-width:0;display:grid;align-content:start;justify-items:start;gap:.8rem;padding:clamp(1rem,2.7vw,1.8rem);border:1px solid var(--line);border-radius:16px;background:var(--white); }
  .account-section p { max-width:46ch; }
  .account-section .button { margin-top:.2rem; }
  .account-invitation { display:flex;align-items:center;justify-content:space-between;flex-wrap:wrap;gap:.8rem 1.25rem; }
  .account-invitation h2 { margin-bottom:.35rem; }
  .sign-in-section { width:min(100%,700px); }
  .invitation-details { width:100%;border-top:1px solid var(--line);margin-top:.25rem;padding-top:.35rem; }
  .invitation-details summary { min-height:44px;padding-block:.55rem;color:var(--plum); }
  .invitation-details summary:hover { text-decoration:underline;text-underline-offset:.2em; }
  @media(max-width:690px) { .account-grid { grid-template-columns:minmax(0,1fr); } }
  .sign-in-methods { display: flex; align-items: center; flex-wrap: wrap; gap: 12px; }
  .google-sign-in {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 10px;
    min-height: 44px;
    padding: 8px 12px;
    border: 1px solid light-dark(#747775, #8e918f);
    border-radius: 4px;
    background: light-dark(#fff, #131314);
    color: light-dark(#1f1f1f, #e3e3e3);
    font: 500 14px/20px 'Google Sans', sans-serif;
  }
  .google-sign-in img { flex: none; width: 18px; height: auto; }
  .google-sign-in:hover { background: light-dark(#f8f9fa, #1e1f20); }
  .invitation-id { display: block; margin-top: .5rem; overflow-wrap: anywhere; user-select: all; }
  .account-page h2 { font-size: clamp(1.3rem, 3vw, 1.65rem); }
  .account-page p { color: var(--muted); }
</style>
