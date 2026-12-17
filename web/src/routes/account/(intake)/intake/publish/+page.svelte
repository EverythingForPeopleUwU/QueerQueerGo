<script lang="ts">
  import { page } from '$app/state';
  import { messages, facetList } from '#lib/i18n/index.ts';
  import DraftFields from '#lib/components/publication/DraftFields.svelte';
  import Cover from '#lib/components/Cover.svelte';
  import SocialLinks from '#lib/components/SocialLinks.svelte';
  import type { PageProps } from './$types';
  let { data, form }: PageProps = $props();
  const text = $derived(messages(page.data.locale));
  const copy = $derived(text.editorialConsent);
  const fields = $derived(form?.fields ?? data.item?.fields);
  const query = $derived(data.item ? '&' + new URLSearchParams({ entry: data.item.id }) : '');
  let editing = $state(false);
</script>

<a class="back" href="/account/intake">← {text.intake.queue}</a>
<h1>{copy.title}</h1>
{#if form?.error}<p role="alert">{form.error}</p>{/if}
{#if form?.preview && fields && !editing}
  <section class="intake-form">
    <h2>{copy.review}</h2>
    <Cover cover={fields.cover} />
    <h3>{fields.name}</h3>
    <p>{fields.description}</p>
    <p>{fields.about}</p>
    <p>{facetList(text, 'language', fields.languages)} · {facetList(text, 'topic', fields.topics)}</p>
    <SocialLinks creator={fields} />
    <button class="button" type="button" onclick={() => editing = true}>{copy.edit}</button>
  </section>
  <form class="intake-form" method="POST" action={'?/publish' + query} enctype="multipart/form-data">
    <input type="hidden" name="preview" value={form.preview} />
    <label>{copy.proof}<input name="proof" type="file" accept="image/jpeg,image/png" required aria-describedby="proof-hint" /></label>
    <p id="proof-hint">{copy.proofHint}</p>
    <label><input name="confirmed" type="checkbox" required /> {copy.confirm}</label>
    <button class="button primary" type="submit">{copy.title}</button>
  </form>
{:else}
  <form class="intake-form" method="POST" action={'?/preview' + query} enctype="multipart/form-data">
    <DraftFields options={data.options} {fields} requireLink editorialInvitation />
    <label>{copy.avatar}<input type="file" name="avatar" accept="image/jpeg,image/png" aria-describedby="avatar-hint" /></label>
    <p id="avatar-hint">{copy.avatarHint}</p>
    <button class="button primary" type="submit">{copy.review}</button>
  </form>
{/if}
