<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  let { label, name, placeholder, options, value = [] }: {
    label: string;
    name: string;
    placeholder: string;
    options: string[];
    value?: string[];
  } = $props();

  let updated = $state<string[] | null>(null);
  let selected = $derived(updated ?? value);
  let choices = $derived([...new Set([...options, ...value])]);
</script>

<fieldset>
  <legend>{label}</legend>
  <details>
    <summary>{selected.length ? selected.join(', ') : placeholder}</summary>
    <div class="choices">
      {#each choices as option (option)}
        <label class="choice">
          <input type="checkbox" {name} value={option} checked={selected.includes(option)}
            onchange={(event) => {
              updated = event.currentTarget.checked ? [...selected, option] : selected.filter((item) => item !== option);
            }} />
          {option}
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
  .choices label.choice:hover { background: var(--blush); border-radius: 5px; }
  summary:focus-visible, input:focus-visible { outline: 2px solid var(--plum); outline-offset: 2px; }
</style>
