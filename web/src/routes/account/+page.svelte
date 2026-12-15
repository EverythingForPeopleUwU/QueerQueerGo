<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import text from '#lib/i18n/ru.json';
  import type { PageProps } from './$types';
  let { data, form }: PageProps = $props();
</script>

<svelte:head><title>Кабинет · QueerQueerGo</title></svelte:head>
<section class="subpage account-page">
  <h1>{data.role ? 'Кабинет' : 'Войти'}</h1>
  {#if form?.error}<p role="alert">{form.error}</p>{/if}
  {#if data.signInFailed}<p role="alert">Вход не завершён. Попробуй снова.</p>{/if}
  {#if data.role === 'editor'}
    <a class="button primary" href="/account/editor">Заявки на публикацию</a>
    <a href="/account/intake">Рекомендации и приглашения</a>
  {:else if data.role}
    <h2>{text.publication.dashboard.creator}</h2>
    <p>{text.publication.dashboard.creatorHint}</p>
    <a class="button primary" href="/account/author">{text.publication.dashboard.title}</a>
    {#if data.invitationID}
      <details>
        <summary>{text.intake.invitationID}</summary>
        <p>{text.intake.invitationIDHint}</p>
        <code class="invitation-id">{data.invitationID}</code>
      </details>
    {/if}
  {:else if data.methods?.google || data.methods?.email}
    <div class="sign-in-methods">
      {#if data.methods.google}
        <form method="POST" action="?/signIn">
          {#if data.suggest}<input type="hidden" name="next" value="suggest" />{/if}
          <button class="button primary" type="submit">Войти через Google</button>
        </form>
      {/if}
      {#if data.methods.email}
        <a class:primary={!data.methods.google} class="button" href={'/account/email' + (data.suggest ? '?next=suggest' : '')}>Войти по почте</a>
      {/if}
    </div>
    {#if data.methods.google && data.methods.email}
      <p>Если у тебя уже есть аккаунт, используй тот же способ входа, что и при регистрации.</p>
    {/if}
    <h2>{text.publication.dashboard.creator}</h2>
    <p>{text.publication.dashboard.guestHint}</p>
  {:else}
    <p>Вход пока не подключён.</p>
  {/if}
  {#if data.enabled && data.role !== 'editor'}
    <a href="/account/suggest">Предложить авторикс</a>
    {#if data.role && data.invitationPending}<a href="/account/invitation">Открыть приглашение</a>{/if}
  {/if}
  {#if data.role}
    <form method="POST" action="?/signOut"><button class="button" type="submit">Выйти</button></form>
  {/if}
</section>

<style>
  .account-page { max-width: 560px; display: grid; justify-items: start; gap: 14px; }
  .sign-in-methods { display: flex; align-items: center; flex-wrap: wrap; gap: 12px; }
  .invitation-id { display: block; margin-top: .5rem; overflow-wrap: anywhere; user-select: all; }
  .account-page h2 { font-size: clamp(1.3rem, 3vw, 1.65rem); }
  .account-page p { color: var(--muted); }
</style>
