<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import { covers, type PublicationFields } from '#lib/publication.ts';
  let { fields, requireLink = false }: { fields?: PublicationFields; requireLink?: boolean } = $props();
</script>

<label>Имя или псевдоним<input name="name" value={fields?.name ?? ''} required maxlength="100" /></label>
<label>Краткое описание<input name="description" value={fields?.description ?? ''} required maxlength="240" /></label>
<label>О себе<textarea name="about" rows="4" maxlength="3000">{fields?.about ?? ''}</textarea></label>
<div class="demo-fields">
  <label>Языки через запятую<input name="languages" value={fields?.languages.join(', ') ?? ''} required maxlength="740" /></label>
  <label>Темы через запятую<input name="topics" value={fields?.topics?.join(', ') ?? ''} required maxlength="740" /></label>
  <label>{requireLink ? 'Площадка для проверки' : 'Площадки через запятую'}
    <input name="platforms" value={fields?.platforms?.join(', ') ?? ''} required={requireLink} maxlength={requireLink ? 60 : 740} />
  </label>
  {#if requireLink}
    <label>Публичная ссылка на аккаунт<input name="link" type="url" value={fields?.link ?? ''} required maxlength="480" placeholder="https://" /></label>
  {/if}
  <label>{requireLink ? 'Обложка' : 'Демообложка'}
    <select name="cover" value={fields?.cover || 'culture'}>
      {#each Object.entries(covers) as [value, label]}<option {value}>{label}</option>{/each}
    </select>
  </label>
</div>
