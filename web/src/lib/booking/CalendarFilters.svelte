<script lang="ts">
	import { has, t } from '#lib/i18n.ts';
	import Button from '#lib/ui/Button.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import Choice from '#lib/ui/Choice.svelte';
	import Select from '#lib/ui/Select.svelte';
	import SearchBox from '#lib/ui/SearchBox.svelte';
	import { channelName } from '#lib/risk/risk.ts';
	import type { StayFilter } from './filter.ts';
	import type { Room, Stay } from './types.ts';

	// Narrow the board to some stays. The board keeps every room; only the bars change.
	let { filter = $bindable({}), rooms, stays, shown }: { filter: StayFilter; rooms: Room[]; stays: Stay[]; shown: number } = $props();

	const all = $derived({ id: '', label: t('calendar.filter.all') });
	const types = $derived([all, ...Array.from(new Map(rooms.map((r) => [r.roomTypeId, r.roomTypeName])), ([id, label]) => ({ id, label }))]);
	// a booking from our own page is stored as website; other sites keep their brand name
	const sourceLabel = (id: string) => {
		const key = `panel.from.${id === 'website' ? 'booking_page' : id}`;
		return has(key) ? t(key) : channelName(id);
	};
	const sources = $derived([{ id: '', label: t('calendar.filter.allSources') }, ...[...new Set(stays.map((s) => s.source))].sort().map((id) => ({ id, label: sourceLabel(id) }))]);
	const statuses = $derived(['', 'confirmed', 'checked_in', 'pending'].map((id) => ({ id, label: id ? t(`calendar.status.${id}`) : t('calendar.filter.all') })));
	// Under 640px the filters live in a sheet behind one button (design-system section 2).
	let phone = $state(false);
	let sheet = $state(false);
	$effect(() => {
		const m = window.matchMedia('(max-width: 639px)');
		const sync = () => (phone = m.matches);
		sync();
		m.addEventListener('change', sync);
		return () => m.removeEventListener('change', sync);
	});
	const active = $derived(Object.values(filter).some(Boolean));
</script>

{#snippet controls()}
	<div class="filters" role="group" aria-label={t('calendar.filter.label')}>
		<SearchBox landmark={t('calendar.filter.stays')} label={t('calendar.filter.search')} value={filter.search ?? ""} onsearch={(v) => (filter = { ...filter, search: v })} />
		<Choice label={t('calendar.filter.roomType')} options={types} value={filter.roomTypeId ?? ''} onchange={(id) => (filter = { ...filter, roomTypeId: id })} />
		<Choice label={t('calendar.filter.source')} options={sources} value={filter.source ?? ''} onchange={(id) => (filter = { ...filter, source: id })} />
		<Select label={t('calendar.filter.status')} options={statuses} value={filter.status ?? ''} onchange={(id) => (filter = { ...filter, status: id })} />
	</div>
{/snippet}

{#if phone}
	<Button variant="secondary" onclick={() => (sheet = true)}>{t('calendar.filters')}</Button>
	<SidePanel title={t('calendar.filters')} bind:open={sheet}>{@render controls()}{#if active}<p class="match" role="status">{t('calendar.filter.match', { shown, total: stays.length })}</p>{/if}</SidePanel>
{:else}
	{@render controls()}
{/if}
{#if active}<p class="match" role="status">{t('calendar.filter.match', { shown, total: stays.length })}</p>{/if}

<style>
	.filters { display: flex; flex-wrap: wrap; align-items: end; gap: var(--gap-related, var(--space-3)); }
	.filters > :global(*) { min-inline-size: 0; }
	@media (640px <= width < 1024px) { .filters { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); } .filters > :global(:first-child) { grid-column: 1 / -1; } }
	@media (width < 640px) { .filters { flex-direction: column; align-items: stretch; } }
	.match { margin: 0; color: var(--color-text-muted); }
</style>
