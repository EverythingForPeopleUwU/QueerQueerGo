<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import { page } from '$app/state';
  import { messages } from '#lib/i18n/index.ts';
  import RecoveryCodes from '#lib/components/RecoveryCodes.svelte';
  import type { PageProps } from './$types';

  let { data, form }: PageProps = $props();
  const text = $derived(messages(page.data.locale));
  const copy = $derived(text.local);
</script>

<svelte:head><title>{copy.settings} · {text.common.brand}</title></svelte:head>
<section class="subpage settings">
  <a class="text-link" href="/account">{text.common.backToAccount}</a>
  <h1>{copy.settings}</h1>
  {#if form?.error}<p role="alert">{form.error}</p>{/if}
  {#if form?.passwordChanged}<p role="status">{copy.passwordChanged}</p>{/if}
  {#if form?.codes}<RecoveryCodes codes={form.codes} />{/if}
  {#if !data.editor && data.local}
    <section aria-labelledby="private-login">
      <h2 id="private-login">{copy.username}</h2>
      <p>{copy.privateName}</p>
      {#if data.username}
        <p><strong>{data.username}</strong></p>
        <form method="POST" action="?/changePassword">
          <h3>{copy.changePassword}</h3>
          <label>{copy.currentPassword}<input name="password" type="password" autocomplete="current-password" maxlength="256" required /></label>
          <label>{copy.newPassword}<input name="newPassword" type="password" autocomplete="new-password" maxlength="256" required /></label>
          <p>{copy.passwordHint}</p>
          <div><button class="button" type="submit">{copy.changePassword}</button></div>
        </form>
        <form method="POST" action="?/renew">
          <label>{copy.password}
            <input name="password" type="password" autocomplete="current-password" maxlength="256" required />
          </label>
          <p>{copy.replaceHint}</p>
          <div><button class="button" type="submit">{copy.replace}</button></div>
        </form>
      {:else}
        <form method="POST" action="?/attach">
          <label>{copy.username}
            <input name="username" autocomplete="username" autocapitalize="none" spellcheck={false} maxlength="32" required />
          </label>
          <p>{copy.usernameHint}</p>
          <label>{copy.newPassword}
            <input name="password" type="password" autocomplete="new-password" maxlength="256" required />
          </label>
          <p>{copy.passwordHint}</p>
          <div><button class="button" type="submit">{copy.attach}</button></div>
        </form>
      {/if}
    </section>
  {/if}
  <form method="POST" action="?/endAll">
    <div><button class="button" type="submit">{copy.endAll}</button></div>
  </form>
  {#if !data.editor}
    <section class="danger" aria-labelledby="delete-account">
      <h2 id="delete-account">{copy.delete}</h2>
      <p>{copy.deleteHint}</p>
      <details>
        <summary>{copy.delete}</summary>
      <form method="POST" action="?/remove">
        <label class="confirmation">
          <input name="confirm" type="checkbox" value="yes" required /> {copy.confirmDelete}
        </label>
        <div><button class="button destructive" type="submit">{copy.delete}</button></div>
      </form>
      </details>
    </section>
  {/if}
  <p><a href="/legal#data">{copy.lossHelp}</a></p>
</section>
<style>
  .settings { display:grid; gap:1.25rem; }
  .settings > section { padding:clamp(1rem,3vw,1.5rem); border:1px solid var(--line); border-radius:12px; }
  .settings > a { justify-self:start; }
  .danger { --danger:light-dark(#9c252c,#ffadb2); }
  .danger h2,.danger summary { color:var(--danger); }
  .danger summary { cursor:pointer; min-height:44px; padding-block:.6rem; }
  .destructive { color:var(--danger); border-color:var(--danger); }
  .confirmation input { flex:none; }
  form, label { display: grid; gap: .5rem; }
  form { max-width: 28rem; margin-block: 1rem; }
  input:not([type=checkbox]) { min-width: 0; min-height: 44px; padding: 8px 12px; font: inherit; color: var(--ink); background: var(--white); border: 1px solid var(--line); border-radius: 8px; }
  .confirmation { display: flex; align-items: flex-start; }
</style>
