<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import { messages, facetLabel } from '#lib/i18n/index.ts';
  import { page } from '$app/state';
  import OptionPicker from './OptionPicker.svelte';
  import { type PublicationFields, type PublicationOptions } from '#lib/publication.ts';
  const text = $derived(messages(page.data.locale));
  let { fields, options, requireLink = false, editorialInvitation = false }: {
    fields?: PublicationFields; options: PublicationOptions; requireLink?: boolean; editorialInvitation?: boolean;
  } = $props();
  const copy = $derived(text.publication.verification);
  let nextLinkID = 7;
  let additions = $state<number[]>([]);
  const socialPlatforms = ['instagram', 'tiktok', 'youtube', 'other'] as const;
  const existing = $derived(fields?.socialLinks ?? []);
  const rows = $derived([...existing.map((link, index) => ({ ...link, id: index })),
    ...additions.map((id) => ({ id, platform: 'other', url: '' }))]);
  let removed = $state<number[]>([]);
  const visibleRows = $derived(rows.filter(({ id }) => !removed.includes(id)));
  let platforms = $derived([...new Set([...options.platforms, ...(fields?.platforms ?? [])])]);
</script>

<label>{text.common.displayName}<input name="name" value={fields?.name ?? ''} required maxlength="100" /></label>
<label>{text.publication.fields.shortDescription}<input name="description" value={fields?.description ?? ''} required maxlength="240" /></label>
<label>{text.publication.fields.about}<textarea name="about" rows="4" maxlength="3000">{fields?.about ?? ''}</textarea></label>
<div class="demo-fields">
  <OptionPicker label={text.publication.fields.contentLanguages} name="languages" placeholder={text.common.chooseLanguages}
    options={options.languages} value={fields?.languages ?? []} />
  <div>
  <OptionPicker label={text.common.topics} name="topics" placeholder={text.publication.fields.chooseTopics}
    options={options.topics} value={fields?.topics ?? []} />
  <p class="topics-hint">{text.publication.fields.topicsHint}</p>
  </div>
  {#if requireLink}
    <label>{text.publication.fields.verificationPlatform}
      <select name="platforms" required value={fields?.platforms?.[0] ?? ''}>
        <option value="">{text.publication.fields.choosePlatform}</option>
        {#each platforms as platform (platform)}<option value={platform}>{facetLabel(text, 'platform', platform)}</option>{/each}
      </select>
    </label>
  {:else}
    <OptionPicker label={text.common.platforms} name="platforms" placeholder={text.publication.fields.choosePlatforms}
      options={options.platforms} value={fields?.platforms ?? []} />
  {/if}
</div>
{#if !editorialInvitation}
  <fieldset class="verification-fields">
    <legend>{text.publication.fields.cover}</legend>
    <p id="cover-upload-hint">{text.publication.fields.coverHint}</p>
    <input type="file" name="coverUpload" accept="image/jpeg,image/png" aria-label={text.publication.fields.cover} aria-describedby="cover-upload-hint" />
    {#if fields?.cover.startsWith('data:image/jpeg;base64,')}
      <label class="remove-cover"><input type="checkbox" name="removeCover" /> {text.publication.fields.removeCover}</label>
    {/if}
  </fieldset>
{/if}
{#if requireLink}
  <fieldset class="verification-fields">
    <legend>{copy.title}</legend>
    {#if !editorialInvitation}<p>{copy.description}</p>{/if}
    <label>{text.social.primary}
      <input name="link" type="url" value={fields?.link ?? ''} required maxlength="480" placeholder="https://" aria-describedby="public-link-hint" />
    </label>
    <p id="public-link-hint">{copy.linkHint}</p>
    <div class="extra-links">
      {#each visibleRows as row (row.id)}
        <div class="extra-link">
          <label>{text.common.platforms}
            <select name="socialPlatform" value={row.platform}>
              {#each socialPlatforms as platform}
                <option value={platform}>{text.social[platform]}</option>
              {/each}
            </select>
          </label>
          <label>{text.social.url}
            <input name="socialURL" type="url" value={row.url} required maxlength="480" placeholder="https://" />
          </label>
          <button type="button" class="button" onclick={() => removed = [...removed, row.id]}>{text.social.remove}</button>
        </div>
      {/each}
      {#if visibleRows.length < 7}
        <button type="button" class="button" onclick={() => additions = [...additions, nextLinkID++]}>{text.social.add}</button>
      {/if}
    </div>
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
  .extra-links { display:grid;gap:.75rem;justify-items:start; }
  .extra-link { display:flex;flex-wrap:wrap;gap:.5rem;width:100%;align-items:end; }
  .extra-link label:nth-child(2) { flex:1 1 12rem; }
  .self-labels { min-width: 0; border: 0; margin: 0; padding: 0; }
  .self-labels :global(label) { display: flex; align-items: flex-start; gap: 8px; padding-block: 4px; }
  .verification-fields { min-width: 0; display: grid; gap: 8px; border: 1px solid var(--line); border-radius: 8px; padding: 12px; }
  legend { padding-inline: 5px; font-weight: 700; }
  .verification-fields .remove-cover { display:flex; align-items:center; gap:.5rem; }
  .self-labels input { flex:none; }
  .topics-hint { color:var(--muted); font-size:.9rem; }
  .verification-fields p { color: var(--muted); font-size: .9rem; }
</style>
