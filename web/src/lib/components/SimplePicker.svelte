<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import { onMount, tick } from 'svelte';

  let { id, name, label, value, options, onchange }: {
    id: string;
    name: string;
    label: string;
    value: string;
    options: { value: string; label: string; lang?: string }[];
    onchange?: (form: HTMLFormElement) => void;
  } = $props();

  let enhanced = $state(false);
  let open = $state(false);
  let chosen = $state<string>();
  let active = $state(0);
  let root: HTMLDivElement;
  let trigger = $state<HTMLButtonElement>();
  let list = $state<HTMLDivElement>();
  const current = $derived(chosen ?? value);
  const displayed = $derived(options.find((option) => option.value === current)?.label ?? '');

  onMount(() => { enhanced = true; });

  async function move(index: number) {
    active = Math.min(options.length - 1, Math.max(index, 0));
    await tick();
    const option = list?.children[active];
    if (!open || !list || !option) return;
    const top = option.getBoundingClientRect().top - list.getBoundingClientRect().top;
    if (top < 0) list.scrollTop += top;
    else if (top + option.clientHeight > list.clientHeight) list.scrollTop += top + option.clientHeight - list.clientHeight;
  }

  async function show() {
    open = true;
    await move(options.findIndex((option) => option.value === current));
    if (open) list?.focus({ preventScroll: true });
  }

  function close() {
    open = false;
    trigger?.focus({ preventScroll: true });
  }

  async function select(index: number) {
    const option = options[index];
    if (!option) return;
    chosen = option.value;
    close();
    await tick();
    if (trigger?.form) onchange?.(trigger.form);
  }

  function handleKey(event: KeyboardEvent) {
    const key = event.key;
    if (key === 'Escape') { event.preventDefault(); event.stopPropagation(); close(); }
    else if (key === 'Enter' || key === ' ') { event.preventDefault(); void select(active); }
    else if (key === 'ArrowDown' || key === 'ArrowUp' || key === 'Home' || key === 'End') {
      event.preventDefault();
      void move(key === 'Home' ? 0 : key === 'End' ? options.length - 1 : active + (key === 'ArrowDown' ? 1 : -1));
    } else if (key.length === 1 && !event.ctrlKey && !event.metaKey && !event.altKey) {
      const offset = [...options.slice(active + 1), ...options.slice(0, active + 1)]
        .findIndex((option) => option.label.toLocaleLowerCase().startsWith(key.toLocaleLowerCase()));
      if (offset >= 0) void move((active + 1 + offset) % options.length);
    }
  }
</script>

<svelte:window onpointerdown={(event) => { if (open && !event.composedPath().includes(root)) open = false; }} />

<div class="simple-picker" bind:this={root} onfocusout={(event) => {
  if (!(event.relatedTarget instanceof Node) || !root.contains(event.relatedTarget)) open = false;
}}>
  {#if enhanced}
    <input type="hidden" {name} value={current} />
    <button type="button" class="picker-trigger" bind:this={trigger} aria-label={label + ': ' + displayed}
      aria-haspopup="listbox" aria-expanded={open} aria-controls={open ? id + '-options' : undefined}
      onclick={() => open ? close() : void show()}
      onkeydown={(event) => { if (event.key === 'ArrowDown' || event.key === 'ArrowUp') { event.preventDefault(); void show(); } }}>
      <span>{displayed}</span>
      <svg viewBox="0 0 16 16" aria-hidden="true"><path d="m4 6 4 4 4-4"/></svg>
    </button>
    {#if open}
      <div class="picker-options" id={id + '-options'} bind:this={list} role="listbox" aria-label={label} tabindex="0"
        aria-activedescendant={id + '-' + active} onkeydown={handleKey}>
        {#each options as option, index (option.value)}
          <button tabindex="-1" type="button" role="option" id={id + '-' + index}
            aria-selected={option.value === current} class:active={index === active} lang={option.lang}
            onclick={() => void select(index)}>
            <span aria-hidden="true">{option.value === current ? '✓' : ''}</span>{option.label}
          </button>
        {/each}
      </div>
    {/if}
  {:else}
    <select {id} {name} aria-label={label} {value}>
      {#each options as option (option.value)}
        <option value={option.value} lang={option.lang}>{option.label}</option>
      {/each}
    </select>
  {/if}
</div>
