<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import text from '#lib/i18n/ru.json';
  import DraftFields from '#lib/components/publication/DraftFields.svelte';
  import InvitationLink from '#lib/components/publication/InvitationLink.svelte';
  import { intakeOrigins, intakeStates } from '#lib/intake.ts';
  import type { PageProps } from './$types';
  let { data, form }: PageProps = $props();
</script>

<svelte:head><title>Рекомендации и приглашения · QueerQueerGo</title></svelte:head>
<div><a class="back" href="/account/editor">← Заявки на публикацию</a></div>
<h1>Рекомендации и приглашения</h1>
{#if form?.invitation}<InvitationLink url={form.invitation.url} />{/if}
{#if data.isNew && data.options && !form?.invitation}
  <h2>Пригласить от редакции</h2>
  {#if form?.error}<p role="alert">{form.error}</p>{/if}
  <form class="intake-form" method="POST" action="?/invite&new">
    <DraftFields options={data.options} fields={form?.values} requireLink editorialInvitation />
    <label>{text.intake.recipient}<input name="recipient" required maxlength="36" value={form?.recipient ?? ''} autocomplete="off" /></label>
    <p class="intake-muted">{text.intake.recipientHint}</p>
    <div class="intake-actions"><button class="button primary" type="submit">Создать ссылку приглашения</button><a href="/account/intake">Отмена</a></div>
  </form>
{:else}
  <div class="intake-actions"><a class="button" href="/account/intake?new">Пригласить от редакции</a></div>
{/if}
{#if !data.items.length}<p>На этой странице записей пока нет.</p>{/if}
{#each data.items as item (item.id)}
  <article class="intake-row">
    <h2><a href={'/account/intake/' + item.id}>{item.fields.name}</a></h2>
    <p class="intake-muted">{intakeOrigins[item.origin]} · {intakeStates[item.state]}</p>
  </article>
{/each}
{#if data.page > 1 || data.items.length === 30}
  <nav class="intake-actions" aria-label="Страницы очереди">
    {#if data.page > 1}<a href={'?page=' + (data.page - 1)}>Предыдущая страница</a>{/if}
    {#if data.items.length === 30}<a href={'?page=' + (data.page + 1)}>Следующая страница</a>{/if}
  </nav>
{/if}
