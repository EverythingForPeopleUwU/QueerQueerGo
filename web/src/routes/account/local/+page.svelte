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
  const title = $derived(data.mode === 'register' ? copy.register : data.mode === 'recover' ? copy.recover : copy.signIn);
  const action = $derived(data.mode === 'sign-in' ? 'signIn' : data.mode);
  const next = $derived(data.suggest ? '&next=suggest' : '');
</script>

<svelte:head><title>{title} · {text.common.brand}</title></svelte:head>
<section class="subpage local-account">
  <a class="text-link" href={'/account' + (data.suggest ? '?next=suggest' : '')}>{text.email.methods}</a>
  <h1>{title}</h1>
  {#if form?.error}<p role="alert">{form.error}</p>{/if}
  {#if data.recovered}<p role="status">{copy.recovered}</p>{/if}
  {#if form?.codes}
    <RecoveryCodes codes={form.codes} />
    <a class="button primary" href={data.destination}>{copy.continue}</a>
  {:else if data.signedIn}
    <a class="button primary" href="/account/settings">{copy.settings}</a>
  {:else}
    <form class="account-form" method="POST" action={'?/' + action + '&mode=' + data.mode + next}>
      {#if data.mode === 'register'}<p>{copy.privateName}</p>{/if}
      <label>{copy.username}
        <input name="username" autocomplete="username" autocapitalize="none" spellcheck={false}
          maxlength="32" required />
      </label>
      {#if data.mode === 'register'}<p>{copy.usernameHint}</p>{/if}
      {#if data.mode === 'recover'}
        <label>{copy.code}<input name="code" autocomplete="off" autocapitalize="none" spellcheck={false} maxlength="43" required /></label>
      {/if}
      <label>{data.mode === 'recover' ? copy.newPassword : copy.password}
        <input name="password" type="password" autocomplete={data.mode === 'sign-in' ? 'current-password' : 'new-password'}
          maxlength="256" required />
      </label>
      {#if data.mode !== 'sign-in'}<p>{copy.passwordHint}</p>{/if}
      <div><button class="button primary" type="submit">{title}</button></div>
    </form>
    {#if data.mode === 'sign-in'}
      <a class="text-link" href={'?mode=recover' + next}>{copy.recover}</a>
    {:else}
      <a class="text-link" href={'?mode=sign-in' + next}>{copy.signIn}</a>
    {/if}
  {/if}
  <p><a href="/legal#data">{copy.lossHelp}</a></p>
</section>
<style>
  .local-account { display:grid; gap:.85rem; }
  .local-account > a { justify-self:start; }
  .account-form, label { display: grid; gap: .5rem; }
  .account-form { width:min(100%,32rem); margin-block:.5rem; padding:clamp(1rem,3vw,1.5rem); border:1px solid var(--line); border-radius:12px; }
  .account-form input { min-width: 0; min-height: 44px; padding: 8px 12px; font: inherit; color: var(--ink); background: var(--white); border: 1px solid var(--line); border-radius: 8px; }
</style>
