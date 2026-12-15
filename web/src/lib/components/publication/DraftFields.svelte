<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import text from '#lib/i18n/ru.json';
  import OptionPicker from './OptionPicker.svelte';
  import { covers, type PublicationFields, type PublicationOptions } from '#lib/publication.ts';
  let { fields, options, requireLink = false, editorialInvitation = false }: {
    fields?: PublicationFields; options: PublicationOptions; requireLink?: boolean; editorialInvitation?: boolean;
  } = $props();
  const copy = text.publication.verification;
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
  <label>{requireLink ? 'Обложка' : 'Демообложка'}
    <select name="cover" value={fields?.cover || 'culture'}>
      {#each Object.entries(covers) as [value, label]}<option {value}>{label}</option>{/each}
    </select>
  </label>
</div>
{#if requireLink}
  <fieldset class="verification-fields">
    <legend>{copy.title}</legend>
    {#if !editorialInvitation}<p>{copy.description}</p>{/if}
    <label>{copy.publicLink}
      <input name="link" type="url" value={fields?.link ?? ''} required maxlength="480" placeholder="https://" aria-describedby="public-link-hint" />
    </label>
    <p id="public-link-hint">{copy.linkHint}</p>
    {#if !editorialInvitation}
      <label>{copy.channel}
        <select name="verificationChannel" value={fields?.verificationChannel ?? 'platform'}>
          <option value="platform">{copy.platform}</option>
          <option value="public_contact">{copy.publicContact}</option>
        </select>
      </label>
      <label>{copy.note}
        <textarea name="verificationNote" rows="2" maxlength="300" aria-describedby="verification-note-hint">{fields?.verificationNote ?? ''}</textarea>
      </label>
      <p id="verification-note-hint">{copy.noteHint}</p>
    {/if}
  </fieldset>
  {#if !editorialInvitation}
    <fieldset class="self-labels">
      <legend>{text.publication.selfLabels.title}</legend>
      <p>{text.publication.selfLabels.description}</p>
      {#each Object.entries(text.publication.selfLabels.options) as [key, label] (key)}
        <label><input type="checkbox" name="selfLabels" value={key} checked={fields?.selfLabels?.some((choice) => choice === key)} /> {label}</label>
      {/each}
    </fieldset>
  {/if}
{/if}

<style>
  .self-labels { min-width: 0; border: 0; margin: 0; padding: 0; }
  .self-labels :global(label) { display: flex; align-items: baseline; gap: 8px; padding-block: 4px; }
  .verification-fields { min-width: 0; display: grid; gap: 8px; border: 1px solid var(--line); border-radius: 8px; padding: 12px; }
  legend { padding-inline: 5px; font-weight: 700; }
  .verification-fields p { color: var(--muted); font-size: .9rem; }
</style>
