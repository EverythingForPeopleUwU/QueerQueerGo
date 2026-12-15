<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import { needsEmailWarning } from '#lib/email-domains.ts';
  import { messages } from '#lib/i18n/index.ts';
  import { page } from '$app/state';
  import type { PageProps } from './$types';
  const text = $derived(messages(page.data.locale));
  let { data, form }: PageProps = $props();
  let typedAddress = $state<string | undefined>();
  const address = $derived(typedAddress ?? form?.address ?? '');
  const providerWarning = $derived(needsEmailWarning(address) || (typedAddress === undefined && form?.emailWarning));
  let next = $derived(data.suggest ? '&next=suggest' : '');
</script>

<svelte:head><title>{text.email.signIn} · {text.common.brand}</title></svelte:head>
<section class="subpage email-page">
  <div><a class="back" href={'/account' + (data.suggest ? '?next=suggest' : '')}>← {text.email.methods}</a></div>
  <h1>{data.pending ? text.email.enterCode : text.email.signIn}</h1>
  {#if data.pending}
    <p id="email-instructions">{text.email.instructions}</p>
  {:else}
    <p>{text.email.sendHint}</p>
  {/if}
  {#if form?.error}<p role="alert">{form.error}</p>{/if}
  {#if data.pending}
    <form method="POST" action={'?/verify' + next}>
      <label>{text.email.code}
        <input type="text" name="code" inputmode="numeric" autocomplete="one-time-code" maxlength="6"
          pattern={'[0-9]{6}'} aria-describedby="email-instructions" required />
      </label>
      <div><button class="button primary" type="submit">{text.account.signIn}</button></div>
    </form>
    <div class="actions">
      <form method="POST" action={'?/resend' + next}><button class="button" type="submit">{text.email.resend}</button></form>
      <form method="POST" action={'?/change' + next}><button class="button" type="submit">{text.email.change}</button></form>
    </div>
  {:else}
    <form method="POST" action={'?/send' + next}>
      <label>{text.email.address}
        <input type="email" name="email" autocomplete="email" maxlength="254" value={address}
          oninput={(event) => { typedAddress = event.currentTarget.value; }}
          aria-describedby={providerWarning ? 'email-link-risk provider-risk' : 'email-link-risk'} required />
      </label>
      <p id="email-link-risk">{text.local.emailRisk}</p>
      {#if providerWarning}
        <p id="provider-risk" role="status">{text.local.providerRisk}</p>
        <label class="confirm"><input type="checkbox" name="confirmProvider" value="yes" required /> {text.local.confirmEmail}</label>
      {/if}
      <div class="actions">
        <a class="button" href={'/account/local' + (data.suggest ? '?next=suggest' : '')}>{text.local.withoutEmail}</a>
        <button class="button primary" type="submit">{text.email.send}</button>
      </div>
    </form>
  {/if}
</section>

<style>
  .email-page { max-width: 560px; display: grid; gap: 14px; }
  .email-page p { color: var(--muted); }
  form, label { display: grid; gap: 8px; }
  input:not([type=checkbox]) {
    width: min(100%, 400px); min-height: 44px; padding: 8px 12px; font: inherit; color: var(--ink);
    background: var(--white); border: 1px solid var(--line); border-radius: 8px;
  }
  .confirm { display: flex; align-items: baseline; }
  .actions { display: flex; gap: 10px 14px; flex-wrap: wrap; }
</style>
