<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import type { PageProps } from './$types';
  let { data, form }: PageProps = $props();
  let next = $derived(data.suggest ? '&next=suggest' : '');
</script>

<svelte:head><title>Вход по почте · QueerQueerGo</title></svelte:head>
<section class="subpage email-page">
  <div><a class="back" href={'/account' + (data.suggest ? '?next=suggest' : '')}>← Способы входа</a></div>
  <h1>{data.pending ? 'Введи код из письма' : 'Вход по почте'}</h1>
  {#if data.pending}
    <p id="email-instructions">Код действует 10 минут. Если письма нет, проверь папку «Спам» или запроси новый код.</p>
  {:else}
    <p>Пришлём одноразовый код на указанный адрес.</p>
  {/if}
  {#if form?.error}<p role="alert">{form.error}</p>{/if}
  {#if data.pending}
    <form method="POST" action={'?/verify' + next}>
      <label>Одноразовый код
        <input type="text" name="code" inputmode="numeric" autocomplete="one-time-code" maxlength="6"
          pattern={'[0-9]{6}'} aria-describedby="email-instructions" required />
      </label>
      <div><button class="button primary" type="submit">Войти</button></div>
    </form>
    <div class="actions">
      <form method="POST" action={'?/resend' + next}><button class="button" type="submit">Запросить новый код</button></form>
      <form method="POST" action={'?/change' + next}><button class="button" type="submit">Изменить адрес</button></form>
    </div>
  {:else}
    <form method="POST" action={'?/send' + next}>
      <label>Электронная почта<input type="email" name="email" autocomplete="email" maxlength="254" required /></label>
      <div><button class="button primary" type="submit">Получить код</button></div>
    </form>
  {/if}
</section>

<style>
  .email-page { max-width: 560px; display: grid; gap: 14px; }
  .email-page p { color: var(--muted); }
  form, label { display: grid; gap: 8px; }
  input {
    width: min(100%, 400px); min-height: 44px; padding: 8px 12px; font: inherit; color: var(--ink);
    background: var(--white); border: 1px solid var(--line); border-radius: 8px;
  }
  .actions { display: flex; gap: 10px 14px; flex-wrap: wrap; }
</style>
