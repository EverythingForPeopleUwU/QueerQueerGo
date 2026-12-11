// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

import roster from '../../../../CONTRIBUTORS.json';

interface Credit {
  name: string;
  contribution?: string;
  github?: string;
}

interface CommitCount {
  login: string;
  contributions: number;
}

interface PullRequest {
  user: { login: string } | null;
  merged_at: string | null;
}

interface Counts {
  commits: number;
  opened: number;
  merged: number;
}

interface Snapshot {
  counts: Map<string, Counts>;
  updatedAt: string;
}

const credits: Credit[] = roster;
const api = 'https://api.github.com/repos/EverythingForPeopleUwU/QueerQueerGo';
const refreshInterval = 60 * 60 * 1000;
const retryInterval = 5 * 60 * 1000;
let snapshot: Snapshot | undefined;
let refreshAfter = 0;
let pending: Promise<void> | undefined;

async function githubPages<T>(endpoint: string, signal: AbortSignal): Promise<T[]> {
  const url = new URL(api + '/' + endpoint);
  url.searchParams.set('per_page', '100');
  const items: T[] = [];
  for (let page = 1; ; page++) {
    url.searchParams.set('page', String(page));
    const response = await fetch(url, {
      headers: { Accept: 'application/vnd.github+json', 'X-GitHub-Api-Version': '2022-11-28' },
      signal
    });
    if (!response.ok) throw new Error('GitHub returned ' + response.status);
    if (response.status === 204) return items;
    const batch: T[] = await response.json();
    if (!Array.isArray(batch)) throw new Error('Expected a list from GitHub');
    items.push(...batch);
    if (!response.headers.get('link')?.includes('rel="next"')) return items;
  }
}

async function refresh(): Promise<void> {
  const signal = AbortSignal.timeout(5000);
  try {
    const [contributors, pulls] = await Promise.all([
      githubPages<CommitCount>('contributors', signal),
      githubPages<PullRequest>('pulls?state=all', signal)
    ]);
    const counts = new Map<string, Counts>();
    for (const { github } of credits) {
      if (github) counts.set(github.toLowerCase(), { commits: 0, opened: 0, merged: 0 });
    }
    for (const contributor of contributors) {
      const match = counts.get(contributor.login.toLowerCase());
      if (match) match.commits = contributor.contributions;
    }
    for (const pull of pulls) {
      const match = pull.user && counts.get(pull.user.login.toLowerCase());
      if (match) {
        match.opened++;
        if (pull.merged_at) match.merged++;
      }
    }
    snapshot = { counts, updatedAt: new Date().toISOString() };
    refreshAfter = Date.now() + refreshInterval;
  } catch {
    refreshAfter = Date.now() + retryInterval;
  }
}

export async function contributorCredits() {
  const hasGitHub = credits.some(({ github }) => github);
  if (hasGitHub && Date.now() >= refreshAfter) {
    pending ??= refresh().finally(() => { pending = undefined; });
    if (!snapshot) await pending;
  }
  return {
    contributors: credits.map((credit) => ({
      ...credit,
      counts: credit.github ? snapshot?.counts.get(credit.github.toLowerCase()) ?? null : null
    })),
    updatedAt: snapshot?.updatedAt ?? null
  };
}
