<script lang="ts">
	import { onMount } from 'svelte';
	import { api, errorText } from '#lib/api.ts';
	import { actionOptions, describeChange, describeEntry, type Entry } from '#lib/activity.ts';
	import { formatDay } from '#lib/booking/dates.ts';
	import { formatWhen, hotelDay } from '#lib/format.ts';
	import { t } from '#lib/i18n.ts';
	import { roleLabels, type Role } from '#lib/nav.ts';
	import Button from '#lib/ui/Button.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import FilterChips from '#lib/ui/FilterChips.svelte';
	import SearchBox from '#lib/ui/SearchBox.svelte';
	import FormGrid from '#lib/ui/FormGrid.svelte';
	import PanelSection from '#lib/ui/PanelSection.svelte';
	import Select from '#lib/ui/Select.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';

	type Page = { items: Entry[]; nextCursor: string | null };

	let entries = $state<Entry[]>([]);
	let cursor = $state<string | null>(null);
	let action = $state('');
	let person = $state('');
	let search = $state('');
	let staff = $state<{ id: string; label: string }[]>([]);
	let loaded = $state(false);
	let open = $state(false);
	let picked = $state<Entry | null>(null);
	let message = $state('');

	// Entries are grouped by the day they happened, so a long log can be scanned.
	const groups = $derived.by(() => {
		const byDay = new Map<string, Entry[]>();
		for (const e of entries) byDay.set(hotelDay(e.at), [...(byDay.get(hotelDay(e.at)) ?? []), e]);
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
		return e.viewAs ? t('activity.viewingAs', { role, as: roleLabels[e.viewAs as Role] ?? e.viewAs }) : role;
	};
</script>

<svelte:head><title>{t('activity.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('activity.title')} note={t('activity.note')} />

<div class="filters"><FormGrid>
	<SearchBox label={t('activity.search')} bind:value={search} onsearch={() => load(false)} />
	{#if staff.length > 1}<Select label={t('activity.person')} options={staff} bind:value={person} onchange={() => load(false)} />{/if}
	<Select label={t('activity.filter')} options={actionOptions} bind:value={action} onchange={() => load(false)} />
</FormGrid></div>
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
					<button type="button" class="row" onclick={() => ((picked = entry), (open = true))}>
				<p class="line">
					<span class="actor">{entry.actor.name || t('activity.system')}</span>
					{describeEntry(entry)}
				</p>
				<p class="meta">
					{#if who(entry)}<span>{who(entry)}</span>{/if}
					<time datetime={entry.at}>{formatWhen(entry.at)}</time>
					{#if entry.ip}<span>{entry.ip}</span>{/if}
				</p>
				{#if describeChange(entry)}<p class="change">{describeChange(entry)}</p>{/if}
				{#if entry.reason}<p class="change">{entry.reason}</p>{/if}
								</button>
				</li>
		{/each}
		</ol>
	{/each}
	{#if cursor}<div><Button variant="secondary" onclick={() => load(true)}>{t('activity.more')}</Button></div>{/if}
{/if}

<SidePanel title={t('activity.panel.title')} bind:open>
	{#if picked}
		<PanelSection title={describeEntry(picked)}>
			{#if describeChange(picked)}<p>{describeChange(picked)}</p>{/if}
			{#if picked.reason}<p><strong>{t('activity.panel.reason')}</strong> {picked.reason}</p>{/if}
		</PanelSection>
		<PanelSection title={t('activity.panel.who')}>
			<dl class="facts">
				<dt>{t('activity.panel.person')}</dt><dd>{picked.actor.name || t('activity.system')}</dd>
				<dt>{t('activity.panel.when')}</dt><dd>{formatWhen(picked.at)}</dd>
				{#if picked.device}<dt>{t('activity.panel.device')}</dt><dd>{picked.device}</dd>{/if}
				{#if picked.place}<dt>{t('activity.panel.place')}</dt><dd>{picked.place}</dd>{/if}
				{#if picked.ip}<dt>{t('activity.panel.ip')}</dt><dd>{picked.ip}</dd>{/if}
				{#if picked.traceId}<dt>{t('activity.panel.trace')}</dt><dd>{picked.traceId}</dd>{/if}
			</dl>
		</PanelSection>
	{/if}
</SidePanel>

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
	.row {
		all: unset;
		box-sizing: border-box;
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
		inline-size: 100%;
		min-block-size: var(--control-height);
		cursor: pointer;
	}
	.row:focus-visible {
		outline: var(--border-width-strong) solid var(--color-focus);
		outline-offset: var(--border-width-strong);
	}
	.facts {
		display: grid;
		grid-template-columns: max-content 1fr;
		gap: var(--space-1) var(--space-3);
		margin: 0;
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
	@media (width < 640px) {
		.filters :global(.grid) {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
		.filters :global(.grid > :first-child) {
			grid-column: 1 / -1;
		}
	}
</style>
