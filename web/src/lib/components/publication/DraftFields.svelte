<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import OptionPicker from './OptionPicker.svelte';
  import { covers, type PublicationFields, type PublicationOptions } from '#lib/publication.ts';
  let { fields, options, requireLink = false }: {
    fields?: PublicationFields; options: PublicationOptions; requireLink?: boolean;
  } = $props();
  let platforms = $derived([...new Set([...options.platforms, ...(fields?.platforms ?? [])])]);
</script>

<label>Имя или псевдоним<input name="name" value={fields?.name ?? ''} required maxlength="100" /></label>
<label>Краткое описание<input name="description" value={fields?.description ?? ''} required maxlength="240" /></label>
<label>О себе<textarea name="about" rows="4" maxlength="3000">{fields?.about ?? ''}</textarea></label>
<div class="demo-fields">
  <OptionPicker label="Языки контента" name="languages" placeholder="Выбери языки"
    options={options.languages} value={fields?.languages ?? []} />
  <OptionPicker label="Темы" name="topics" placeholder="Выбери темы"
    options={options.topics} value={fields?.topics ?? []} />
  {#if requireLink}
    <label>Площадка для проверки
      <select name="platforms" required value={fields?.platforms?.[0] ?? ''}>
        <option value="">Выбери площадку</option>
        {#each platforms as platform (platform)}<option value={platform}>{platform}</option>{/each}
      </select>
    </label>
  {:else}
    <OptionPicker label="Площадки" name="platforms" placeholder="Выбери площадки"
      options={options.platforms} value={fields?.platforms ?? []} />
  {/if}
  {#if requireLink}
    <label>Публичная ссылка на аккаунт<input name="link" type="url" value={fields?.link ?? ''} required maxlength="480" placeholder="https://" /></label>
  {/if}
  <label>{requireLink ? 'Обложка' : 'Демообложка'}
    <select name="cover" value={fields?.cover || 'culture'}>
      {#each Object.entries(covers) as [value, label]}<option {value}>{label}</option>{/each}
    </select>
  </label>
</div>
