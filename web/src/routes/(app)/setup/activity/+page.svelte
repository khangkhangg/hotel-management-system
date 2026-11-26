<script lang="ts">
	import { onMount } from 'svelte';
	import { api, errorText } from '#lib/api.ts';
	import { actionOptions, describeChange, describeEntry, type Entry } from '#lib/activity.ts';
	import { formatDay } from '#lib/booking/dates.ts';
	import { formatWhen } from '#lib/format.ts';
	import { t } from '#lib/i18n.ts';
	import { roleLabels, type Role } from '#lib/nav.ts';
	import Button from '#lib/ui/Button.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import FilterChips from '#lib/ui/FilterChips.svelte';
	import SearchBox from '#lib/ui/SearchBox.svelte';
	import FormGrid from '#lib/ui/FormGrid.svelte';
	import Select from '#lib/ui/Select.svelte';

	type Page = { items: Entry[]; nextCursor: string | null };

	let entries = $state<Entry[]>([]);
	let cursor = $state<string | null>(null);
	let action = $state('');
	let person = $state('');
	let search = $state('');
	let staff = $state<{ id: string; label: string }[]>([]);
	let loaded = $state(false);
	let message = $state('');

	// Entries are grouped by the day they happened, so a long log can be scanned.
	const groups = $derived.by(() => {
		const byDay = new Map<string, Entry[]>();
		for (const e of entries) byDay.set(e.at.slice(0, 10), [...(byDay.get(e.at.slice(0, 10)) ?? []), e]);
		return [...byDay].map(([day, items]) => ({ day, label: formatDay(day), items }));
	});

	const chips = $derived([
		...(person ? [{ id: 'person', label: t('activity.chip.person', { name: staff.find((x) => x.id === person)?.label ?? '' }) }] : []),
		...(action ? [{ id: 'action', label: t('activity.chip.action', { name: actionOptions.find((o) => o.id === action)?.label ?? '' }) }] : [])
	]);

	const filtered = $derived(!!(action || person || search));
	const clearFilters = () => { person = action = search = ''; load(false); };

	async function load(more: boolean) {
		message = '';
		const params = new URLSearchParams({ limit: '25' });
		if (action) params.set('action', action);
		if (person) params.set('user', person);
		if (search.trim()) params.set('q', search.trim());
		if (more && cursor) params.set('cursor', cursor);
		try {
			const page = await api.get<Page>(`/api/activity?${params}`);
			entries = more ? [...entries, ...page.items] : page.items;
			cursor = page.nextCursor;
			loaded = true;
		} catch (e) {
			message = errorText(e);
		}
	}

	onMount(() => {
		load(false);
		api.get<{ id: string; name: string }[]>('/api/staff')
			.then((rows) => (staff = [{ id: '', label: t('activity.everyone') }, ...rows.map((r) => ({ id: r.id, label: r.name }))]))
			.catch(() => {});
	});

	const who = (e: Entry) => {
		if (e.actor.role.startsWith('system:')) return '';
		const role = roleLabels[e.actor.role as Role] ?? e.actor.role;
		return e.viewAs ? `${role}, viewing as ${roleLabels[e.viewAs as Role] ?? e.viewAs}` : role;
	};
</script>

<svelte:head><title>{t('activity.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('activity.title')} note={t('activity.note')} />

<FormGrid>
	<SearchBox label={t('activity.search')} bind:value={search} onsearch={() => load(false)} />
	{#if staff.length > 1}<Select label={t('activity.person')} options={staff} bind:value={person} onchange={() => load(false)} />{/if}
	<Select label={t('activity.filter')} options={actionOptions} bind:value={action} onchange={() => load(false)} />
</FormGrid>
{#if loaded}<p class="count">{t('activity.count', { n: entries.length })}{cursor ? ` ${t('activity.moreBelow')}` : ''}</p>{/if}
<FilterChips {chips} onremove={(id) => { if (id === 'person') person = ''; else action = ''; load(false); }} onclear={() => { person = action = ''; load(false); }} />

<LoadState {loaded} {message} what={t('activity.title')} onretry={() => load(false)} />

{#if loaded && entries.length === 0}
	<EmptyState title={t(filtered ? 'activity.noMatchTitle' : 'activity.emptyTitle')} text={t(filtered ? 'activity.noMatch' : 'activity.empty')}>
		{#snippet action()}
			{#if filtered}<Button variant="secondary" onclick={clearFilters}>{t('filters.clearAll')}</Button>
			{:else}<Button variant="secondary" href="/setup/staff">{t('activity.emptyAction')}</Button>{/if}
		{/snippet}
	</EmptyState>
{:else}
	{#each groups as group (group.day)}
		<h2 class="day">{group.label} <span class="n">({group.items.length})</span></h2>
		<ol class="list">
		{#each group.items as entry (entry.id)}
			<li>
				<p class="line">
					<span class="actor">{entry.actor.name || t('activity.system')}</span>
					{describeEntry(entry)}
				</p>
				<p class="meta">
					<span>{who(entry)}</span>
					<time datetime={entry.at}>{formatWhen(entry.at)}</time>
					{#if entry.ip}<span>{entry.ip}</span>{/if}
				</p>
				{#if describeChange(entry)}<p class="change">{describeChange(entry)}</p>{/if}
				{#if entry.reason}<p class="change">{entry.reason}</p>{/if}
			</li>
		{/each}
		</ol>
	{/each}
	{#if cursor}<div><Button variant="secondary" onclick={() => load(true)}>{t('activity.more')}</Button></div>{/if}
{/if}

<style>
	.list {
		list-style: none;
		margin: 0;
		padding: 0;
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-lg);
		background: var(--color-surface);
	}
	li {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
		padding: var(--space-3) var(--space-4);
		border-block-end: var(--border-width) solid var(--color-divider);
	}
	li:last-child {
		border-block-end: 0;
	}
	p {
		margin: 0;
	}
	.line {
		font: var(--font-body);
		color: var(--color-text);
	}
	.day {
		margin: 0;
		font: var(--font-heading);
	}
	.n {
		color: var(--color-text-muted);
		font: var(--font-caption);
	}
	.count {
		margin: 0;
		color: var(--color-text-muted);
		font: var(--font-caption);
	}
	.actor {
		font: var(--font-control);
	}
	.meta {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1) var(--gap-group);
		font: var(--font-caption);
		color: var(--color-text-muted);
	}
	.change {
		font: var(--font-caption);
		color: var(--color-text-subtle);
	}
</style>
