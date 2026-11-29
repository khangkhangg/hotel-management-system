<script lang="ts">
	import { onMount } from 'svelte';
	import { api, errorText } from '#lib/api.ts';
	import { addDays, rangeDays } from '#lib/booking/dates.ts';
	import { nightlyOccupancy } from '#lib/booking/occupancy.ts';
	import type { CalendarData } from '#lib/booking/types.ts';
	import { t } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import type { Now } from '#lib/team/team.ts';
	import LoadState from '#lib/ui/LoadState.svelte';
	import NeedsYou from './NeedsYou.svelte';
	import NightBars from './NightBars.svelte';
	import { channelRow, ownerView, type ChannelStatus } from './roles.ts';
	import WorkingToday from './WorkingToday.svelte';

	// The owner decides and is informed (docs/personas.md): decisions first, the desk as one line, the next 14 nights, who works.
	let { today }: { today: string } = $props();

	let now = $state<Now | null>(null);
	let channel = $state<ChannelStatus | null>(null);
	let calendar = $state<CalendarData>({ rooms: [], stays: [] });
	let loaded = $state(false);
	let message = $state('');

	async function load() {
		try {
			[now, calendar] = await Promise.all([api.get<Now>('/api/team/now'), api.get<CalendarData>(`/api/calendar?from=${today}&to=${addDays(today, 14)}`)]);
			channel = await api.get<ChannelStatus>('/api/channel/status').catch(() => null);
			loaded = true;
			message = '';
		} catch (e) {
			message = errorText(e);
		}
	}
	onMount(() => {
		void session.activeProperty;
		load();
	});

	const view = $derived(ownerView(now?.groups.flatMap((g) => g.items) ?? []));
	const nights = $derived(nightlyOccupancy(calendar.stays, calendar.rooms.length, rangeDays(today, 14)));
	const tonight = $derived(nights[0]);
	const arrivals = $derived(calendar.stays.filter((s) => s.from === today && (s.status === 'confirmed' || s.status === 'pending')).length);
</script>

{#if !loaded}
	<div data-block="loading"><LoadState {loaded} {message} what={t('today.title')} onretry={load} /></div>
{:else if now}
	<NeedsYou items={channelRow(channel) ? [...view.needs, channelRow(channel)!] : view.needs} />
	{#if view.desk.waiting > 0}
		<p class="line">{t('today.deskLine', { waiting: view.desk.waiting, late: view.desk.pastTarget })} <a href="/team">{t('today.openTeam')}</a></p>
	{/if}
	<ul class="tiles" aria-label={t('today.tilesLabel')}>
		<li><span class="muted">{t('today.tonight')}</span><strong>{t('today.nightCount', { booked: tonight?.booked ?? 0, total: tonight?.total ?? 0 })}</strong></li>
		<li><span class="muted">{t('today.arrivalsTile')}</span><strong>{arrivals}</strong></li>
	</ul>
	<NightBars {nights} title={t('today.next14')} />
	<WorkingToday {now} />
{/if}

<style>
	.line { margin: 0; }
	.muted { color: var(--color-text-muted); font: var(--font-caption); }
	.tiles { list-style: none; margin: 0; padding: 0; display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--gap-related, var(--space-3)); }
	.tiles li { display: flex; flex-direction: column; gap: var(--space-1); padding: var(--space-4); border: var(--border-width) solid var(--color-border); border-radius: var(--radius-card); background: var(--color-surface); }
	.tiles strong { font: var(--font-title); }
</style>
