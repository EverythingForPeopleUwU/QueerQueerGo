<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  const date = new Intl.DateTimeFormat('ru-RU', { dateStyle: 'long', timeZone: 'UTC' });
</script>

<svelte:head><title>Авторикс · QueerQueerGo</title></svelte:head>
<section class="subpage">
  <h1>Авторикс</h1>
  <ul class="credits" aria-label="Участниксы проекта">
    {#each data.contributors as contributor}
      <li class="credit">
        <h2>{contributor.name}</h2>
        {#if contributor.contribution}<p>{contributor.contribution}</p>{/if}
        {#if contributor.github}
          <a class="text-link" href={'https://github.com/' + encodeURIComponent(contributor.github)}>
            @{contributor.github}
          </a>
        {/if}
        {#if contributor.counts}
          <dl class="counts">
            <div><dt>Коммиты</dt><dd>{contributor.counts.commits}</dd></div>
            <div><dt>Создано PR</dt><dd>{contributor.counts.opened}</dd></div>
            <div><dt>Принято PR</dt><dd>{contributor.counts.merged}</dd></div>
          </dl>
        {/if}
      </li>
    {/each}
  </ul>
  {#if data.updatedAt}
    <p class="stats-note">
      Данные GitHub от <time datetime={data.updatedAt}>{date.format(new Date(data.updatedAt))}</time>.
      Коммиты учитываются по основной ветке.
    </p>
  {:else if data.contributors.some(({ github }) => github)}
    <p class="stats-note">Статистика GitHub сейчас недоступна.</p>
  {/if}
</section>

<style>
  .credits {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 290px), 1fr));
    gap: 16px;
    max-width: 860px;
    margin: 24px 0 16px;
    padding: 0;
    list-style: none;
  }

  .credit {
    min-width: 0;
    padding: 20px;
    border: 1px solid var(--line);
    border-radius: 12px;
    background: var(--white);
    overflow-wrap: anywhere;
  }

  .credit p { margin-top: 8px; }

  .counts {
    display: flex;
    flex-wrap: wrap;
    gap: 12px 24px;
    margin: 8px 0 0;
    padding-top: 12px;
    border-top: 1px solid var(--line);
  }

  .counts dt, .stats-note { color: var(--muted); font-size: .9rem; }
  .counts dd { margin: 0; color: var(--plum); font-size: 1.3rem; font-weight: 800; }
</style>
