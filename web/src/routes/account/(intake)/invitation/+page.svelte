<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import text from '#lib/i18n/ru.json';
  import { onMount } from 'svelte';
  import DraftPreview from '#lib/components/publication/DraftPreview.svelte';
  import type { PageProps } from './$types';
  let { data, form }: PageProps = $props();
  let opener: HTMLFormElement;
  let codeInput: HTMLInputElement;

  onMount(() => {
    const code = window.location.hash.slice(1);
    if (/^[A-Za-z0-9_-]{43}$/.test(code)) {
      codeInput.value = code;
      opener.requestSubmit();
    }
  });
</script>

<svelte:head><title>Приглашение в каталог · QueerQueerGo</title></svelte:head>
<h1>Приглашение в каталог</h1>
{#if form?.error}<p role="alert">{form.error}</p>{/if}
<form method="POST" action="?/open" hidden bind:this={opener}>
  <input type="hidden" name="code" bind:this={codeInput} />
</form>
{#if data.declined}
  <p>Приглашение отклонено.</p>
  <div><a class="button" href="/creauthorix">Вернуться в каталог</a></div>
{:else if !data.pending}
  <p class="intake-muted">Если ссылка уже открыта, а приглашение не загрузилось, введи код из конца ссылки.</p>
  <form class="intake-form" method="POST" action="?/open">
    <label>Код приглашения<input name="code" required maxlength="43" autocomplete="off" /></label>
    <div><button class="button primary" type="submit">Открыть приглашение</button></div>
  </form>
{:else if !data.role}
  <p>Войди, чтобы посмотреть приглашение и решить, хочешь ли ты принять его.</p>
  <div><a class="button primary" href="/account">Войти в аккаунт</a></div>
{:else if data.role === 'editor'}
  <p>Приглашение можно открыть из обычного аккаунта.</p>
  <div><a class="button" href="/account">Вернуться в кабинет</a></div>
{:else if data.error}
  <p role="alert">{data.error}</p>
  <p>{text.intake.accessHint}</p>
{:else if data.item}
  {#if data.item.profileSlug}
    <p>Приглашение принято. Твой черновик в кабинете.</p>
    <div><a class="button primary" href={'/account/author/' + data.item.profileSlug}>Открыть черновик</a></div>
  {:else}
    <p>После принятия ты сможешь изменить черновик и решить, отправлять ли его на публикацию.</p>
    <DraftPreview fields={data.item.fields} />
    <form class="intake-actions" method="POST" action="?/respond">
      <button class="button primary" type="submit" name="decision" value="accept">Принять и открыть черновик</button>
      <button class="button" type="submit" name="decision" value="decline">Отклонить приглашение</button>
    </form>
  {/if}
{/if}
