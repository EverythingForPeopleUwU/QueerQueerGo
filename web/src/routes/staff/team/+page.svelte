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
  const copy = $derived(text.editor.team);
</script>

<svelte:head><title>{copy.title} · {text.common.brand}</title></svelte:head>

<section class="subpage team" aria-labelledby="team-title">
  <a class="text-link" href="/account/editor">{text.editor.title}</a>
  <h1 id="team-title">{copy.title}</h1>
  <p>{copy.founder}</p>
  {#if form?.error}<p role="alert">{form.error}</p>{/if}
  {#if form?.saved}
    <p role="status">
      {#if form.temporaryPassword}
        {text.staffPassword.share} <code>/staff/sign-in</code><br />
        <code>{form.temporaryPassword}</code> · {form.expires}
      {:else if form.saved === 'invite'}{copy.invited} <code>/staff/sign-in</code>
      {:else}{copy.revoked}{/if}
    </p>
  {/if}

  <form method="POST" action="?/invite" class="invite">
    {#if data.passwordMode}
      <label for="invite-email">{text.staffPassword.email}</label>
      <input id="invite-email" name="email" type="email" required maxlength="254" autocomplete="off" />
    {:else}
    <label for="invite-code">{copy.code}</label>
    <p id="invite-hint">{copy.hint}</p>
    <input id="invite-code" name="code" aria-describedby="invite-hint" required maxlength="36" spellcheck="false" autocomplete="off" />
    {/if}
    <button class="button primary" type="submit">{copy.invite}</button>
  </form>

  <h2>{copy.roster}</h2>
  {#if !data.editors.length}<p>{copy.empty}</p>{/if}
  <ul>
    {#each data.editors as editor (editor.email ?? editor.id)}
      <li>
        <div>
          <code>{editor.email ?? editor.id}</code>
          <p>{editor.status === 'active' ? copy.active : editor.status === 'expired' ? text.staffPassword.expired : copy.pending} {editor.expiry ?? ''}</p>
        </div>
        {#if data.passwordMode}
          <form method="POST" action="?/reset">
            <input type="hidden" name="email" value={editor.email} />
            <button class="button" type="submit">{text.staffPassword.reset}</button>
          </form>
        {/if}
        <form method="POST" action="?/revoke">
          <input type="hidden" name={data.passwordMode ? "email" : "code"} value={editor.email ?? editor.id} />
          <button class="button" type="submit">{editor.status === 'active' ? copy.remove : copy.cancel}</button>
        </form>
      </li>
    {/each}
  </ul>
</section>

<style>
  .team { display:grid;gap:1rem;max-width:800px; }
  .team p { max-width:60ch; }
  .invite { display:grid;gap:.5rem;justify-items:start; }
  .invite input { width:min(100%,28rem);min-height:44px;padding:.5rem;border:1px solid var(--field-line);border-radius:8px;background:var(--white);color:inherit;font:inherit; }
  ul { list-style:none;padding:0;margin:0; }
  li { display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:.75rem;border-top:1px solid var(--line);padding:.75rem 0; }
  code { overflow-wrap:anywhere; }
</style>
