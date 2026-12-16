<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import { messages } from '#lib/i18n/index.ts';
  import { page } from '$app/state';
  import DraftFields from '#lib/components/publication/DraftFields.svelte';
  import type { PageProps } from './$types';
  const text = $derived(messages(page.data.locale));
  const copy = $derived(text.publication.dashboard);
  let { data, form }: PageProps = $props();
</script>

<svelte:head><title>{copy.title} · {text.common.brand}</title></svelte:head>
<h1>{copy.title}</h1>
{#if data.profiles.length}
  <ul class="profile-requests">
    {#each data.profiles as profile (profile.slug)}
      <li>
        <a class="request-row" href={'/' + page.params.workspace + '/author/' + encodeURIComponent(profile.slug)}>
          <span>
            <strong>{profile.revision.fields.name}</strong>
            <span class="request-status">
              {text.publication.revision[profile.revision.state]}
              {#if profile.visibility !== 'unpublished'} · {text.publication.visibility[profile.visibility]}{/if}
            </span>
          </span>
          <span class="request-link">{copy.actions[profile.revision.state]}</span>
        </a>
      </li>
    {/each}
  </ul>
  <a class="text-link" href="#draft-heading">{copy.startCard}</a>
{:else}
  <p>{copy.noRequests}</p>
{/if}
<section class="demo-block" aria-labelledby="draft-heading">
  <h2 id="draft-heading">{copy.newCard}</h2>
  {#if form?.error}<p role="alert">{form.error}</p>{/if}
  <form class="demo-form" method="POST" enctype="multipart/form-data" action="?/create">
    <label>{text.publication.slug} <input name="slug" value={form?.values?.slug ?? ''} required maxlength="64" pattern="[a-z0-9]+([_\-][a-z0-9]+)*" placeholder={text.publication.slugPlaceholder} /></label>
    {#if data.publicationOptions}<DraftFields options={data.publicationOptions} requireLink={page.params.workspace === 'account'} fields={form?.values?.fields} />{/if}
    <button class="button primary" type="submit">{text.publication.createDraft}</button>
  </form>
</section>

<style>
  .profile-requests { list-style: none; padding: 0; margin: 14px 0; display: grid; gap: 10px; }
  .request-row {
    display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 6px 18px;
    padding: 14px 16px; border: 1px solid var(--line); border-radius: 10px;
    background: var(--white); text-decoration: none; overflow-wrap: anywhere;
  }
  .request-row strong { display: block; color: var(--ink); font-size: 1.15rem; }
  .request-status { color: var(--muted); }
  .request-link { color: var(--plum); text-decoration: underline; text-underline-offset: 3px; }
  .request-row:hover { border-color: var(--plum); }
</style>
