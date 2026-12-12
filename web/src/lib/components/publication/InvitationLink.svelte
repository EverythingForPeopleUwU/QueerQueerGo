<!--
SPDX-License-Identifier: AGPL-3.0-or-later
Copyright (c) 2026 Arina, for original material owned by Arina.
Made by Arina with love <3
Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.
-->

<script lang="ts">
  let { url }: { url: string } = $props();
  let copied = $state(false);

  async function copy() {
    try {
      await navigator.clipboard.writeText(url);
      copied = true;
    } catch {
      document.getElementById('invitation-url')?.focus();
    }
  }
</script>

<section class="intake-result" aria-label="Ссылка приглашения">
  <h2>Ссылка приглашения создана</h2>
  <p>Передай её авторикс через личные сообщения или через контакт, опубликованный в профиле. Ссылка действует 7 дней.</p>
  <div class="intake-form">
    <label>Ссылка<input id="invitation-url" readonly value={url} onfocus={(event) => event.currentTarget.select()} /></label>
  </div>
  <div class="intake-actions">
    <button class="button" type="button" onclick={copy}>Копировать ссылку</button>
    <span role="status">{copied ? 'Скопировано' : ''}</span>
  </div>
</section>
