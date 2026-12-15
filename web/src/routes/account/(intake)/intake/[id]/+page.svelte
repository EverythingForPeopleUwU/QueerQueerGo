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
  let active = $derived(data.item.state === 'suggested' || data.item.state === 'invited');
</script>

<svelte:head><title>Запись очереди · QueerQueerGo</title></svelte:head>
<div><a class="back" href="/account/intake">← Рекомендации и приглашения</a></div>
<h1>{data.item.fields.name}</h1>
<p class="intake-muted">{intakeOrigins[data.item.origin]} · {intakeStates[data.item.state]}</p>
{#if data.item.state === 'invited' && data.item.expiresAt}
  <p class="intake-muted">Ссылка действует до <time datetime={data.item.expiresAt}>{data.item.expiresAt.slice(0, 10)} UTC</time>.</p>
{/if}
<p>{data.item.fields.description} · {data.item.fields.languages?.join(', ') || text.intake.noLanguagesKnown}</p>
<a class="intake-row" href={data.item.fields.link} rel="noreferrer">{data.item.fields.link}</a>
{#if form?.error}<p role="alert">{form.error}</p>{/if}
{#if form?.invitation}
  <InvitationLink url={form.invitation.url} />
{:else if active && data.options}
  <h2>{data.item.state === 'invited' ? 'Заменить ссылку приглашения' : 'Подготовить приглашение'}</h2>
  {#if data.item.state === 'invited'}<p>После замены прежняя ссылка перестанет действовать.</p>{/if}
  <form class="intake-form" method="POST" action="?/invite">
    <DraftFields options={data.options} fields={form?.values ?? data.item.fields} requireLink editorialInvitation />
    <label>{text.intake.recipient}<input name="recipient" required maxlength="36" value={form?.recipient ?? ''} autocomplete="off" /></label>
    <p class="intake-muted">{text.intake.recipientHint}</p>
    <div class="intake-actions"><button class="button primary" type="submit">{data.item.state === 'invited' ? 'Заменить ссылку' : 'Создать ссылку приглашения'}</button></div>
  </form>
{/if}
{#if active}
  <form method="POST" action="?/close"><button class="button" type="submit">Закрыть запись</button></form>
{:else if data.item.state === 'claimed'}
  <p>Карточка станет доступна редакции после подтверждения версии авторикс.</p>
  <div><a href="/account/editor">Открыть заявки на публикацию</a></div>
{/if}
