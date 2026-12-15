<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import text from '#lib/i18n/ru.json';
  import OptionPicker from '#lib/components/publication/OptionPicker.svelte';
  import type { PageProps } from './$types';
  let { data, form }: PageProps = $props();
</script>

<svelte:head><title>Предложить авторикс · QueerQueerGo</title></svelte:head>
<h1>{data.sent ? 'Предложение отправлено' : 'Предложить авторикс'}</h1>
{#if data.sent}
  <p>Редакция изучит предложение и при необходимости свяжется с авторикс.</p>
  <div class="intake-actions"><a class="button" href="/creauthorix">Вернуться в каталог</a><a href="/account/suggest">Отправить ещё одно предложение</a></div>
{:else}
  <p class="intake-muted">Предложение увидит редакция. Карточка появится в каталоге после согласия авторикс.</p>
  {#if !data.role}
    <div class="intake-actions"><a class="button primary" href="/account?next=suggest">Войти и предложить</a></div>
  {:else if data.role === 'editor'}
    <div class="intake-actions"><a class="button" href="/account/intake">Открыть редакционную очередь</a></div>
  {:else if data.options}
    {#if form?.error}<p role="alert">{form.error}</p>{/if}
    <form class="intake-form" method="POST" action="?/suggest">
      <label>Публичная ссылка на профиль<input name="link" type="url" maxlength="480" required placeholder="https://" value={form?.values.link ?? ''} /></label>
      <label>Имя или псевдоним<input name="name" maxlength="100" required value={form?.values.name ?? ''} /></label>
      <label>Чем занимается<textarea name="description" rows="3" maxlength="240" required>{form?.values.description ?? ''}</textarea></label>
      <OptionPicker label={text.intake.optionalLanguages} name="languages" placeholder="Выбери языки"
        options={data.options.languages} value={form?.values.languages} />
      <div class="intake-actions"><button class="button primary" type="submit">Отправить редакции</button></div>
    </form>
  {/if}
{/if}
