<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import { page } from '$app/state';
  import { facetLabel, messages } from '#lib/i18n/index.ts';
  const text = $derived(messages(page.data.locale));

  let { label, name, placeholder, options, value = [] }: {
    label: string;
    name: 'languages' | 'topics' | 'platforms';
    placeholder: string;
    options: string[];
    value?: string[];
  } = $props();

  const kind = $derived(({ languages: 'language', topics: 'topic', platforms: 'platform' } as const)[name]);
  let updated = $state<string[] | null>(null);
  let selected = $derived(updated ?? value);
  let choices = $derived([...new Set([...options, ...value])]);
</script>

<fieldset>
  <legend>{label}</legend>
  <details>
    <summary>{selected.length ? new Intl.ListFormat(page.data.locale).format(selected.map((option) => facetLabel(text, kind, option))) : placeholder}</summary>
    <div class="choices">
      {#each choices as option (option)}
        <label class="choice">
          <input type="checkbox" {name} value={option} checked={selected.includes(option)}
            onchange={(event) => {
              updated = event.currentTarget.checked ? [...selected, option] : selected.filter((item) => item !== option);
            }} />
          {facetLabel(text, kind, option)}
        </label>
      {/each}
    </div>
  </details>
</fieldset>

<style>
  fieldset { min-width: 0; margin: 0; padding: 0; border: 0; }
  legend { padding: 0; margin-bottom: 3px; }
  details { background: var(--white); border: 1px solid var(--field-line, #817b75); border-radius: 8px; }
  summary { min-height: 46px; padding: 10px 11px; cursor: pointer; overflow-wrap: anywhere; }
  .choices { max-height: 14rem; overflow-y: auto; padding: 0 8px 6px; }
  .choices label.choice { display: flex; align-items: center; gap: 9px; padding-inline: 4px; min-height: 44px; }
  .choice input { flex:none; }
  .choices label.choice:hover { background: var(--blush); border-radius: 5px; }
  summary:focus-visible, input:focus-visible { outline: 2px solid var(--plum); outline-offset: 2px; }
</style>
