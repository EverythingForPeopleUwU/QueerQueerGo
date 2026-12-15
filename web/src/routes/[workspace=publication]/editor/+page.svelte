<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import text from '#lib/i18n/ru.json';
  import { page } from '$app/state';
  import VerificationContact from '#lib/components/publication/VerificationContact.svelte';
  import DraftPreview from '#lib/components/publication/DraftPreview.svelte';
  import type { PageProps } from './$types';
  let { data, form }: PageProps = $props();
</script>

<svelte:head><title>Заявки на публикацию · QueerQueerGo</title></svelte:head>
<h1>Заявки на публикацию</h1>
{#if page.params.workspace === 'account'}
  <p><a href="/account/intake">Рекомендации и приглашения</a></p>
{/if}
{#if form?.error}<p role="alert">{form.error}</p>{/if}
{#if !data.profiles.length}<p>Заявок на проверке пока нет.</p>{/if}
{#each data.profiles as profile (profile.slug)}
  <section class="demo-block" aria-labelledby={'review-' + profile.slug}>
    <h2 id={'review-' + profile.slug}>{profile.revision.fields.name}</h2>
    {#if page.params.workspace === 'account' && profile.origin}<p>{text.publication.origin[profile.origin]}</p>{/if}
    <p>Версия {profile.revision.number} · согласие подтверждено</p>
    <DraftPreview fields={profile.revision.fields} />
    {#if page.params.workspace === 'account'}<VerificationContact fields={profile.revision.fields} />{/if}
    <form class="demo-form" method="POST" action="?/decide">
      <input type="hidden" name="slug" value={profile.slug} />
      <input type="hidden" name="version" value={profile.revision.number} />
      <label>Причина для правки или отклонения<textarea name="reason" rows="2" maxlength="500">{form?.slug === profile.slug ? form?.reason : ''}</textarea></label>
      {#if page.params.workspace === 'account'}
        <label class="demo-consent"><input type="checkbox" name="verified" /> Редакция подтвердила связь с площадкой для этой версии</label>
      {/if}
      <div class="demo-actions">
        <button class="button primary" type="submit" name="decision" value="approved">Одобрить и опубликовать</button>
        <button class="button" type="submit" name="decision" value="changes_requested">Вернуть на правку</button>
        <button class="button" type="submit" name="decision" value="rejected">Отклонить</button>
      </div>
    </form>
  </section>
{/each}
