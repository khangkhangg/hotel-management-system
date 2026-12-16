<script lang="ts">
	import { openCleans } from '#lib/housekeeping.ts';
	import { dateFormat } from '#lib/format.ts';
	import { api, errorText } from '#lib/api.ts';
	import { formatWhen } from '#lib/format.ts';
	import { describeEntry, type Entry } from '#lib/activity.ts';
	import { buildToday, departsToday, type Waiting } from '#lib/today/today.ts';
	import AttentionPanel from '#lib/alerts/AttentionPanel.svelte';
	import LateFeeRequests from '#lib/today/LateFeeRequests.svelte';
	import { addDays, rangeDays } from '#lib/booking/dates.ts';
	import { roundMoney } from '#lib/booking/money.ts';
	import { averageOccupancy, nightlyOccupancy } from '#lib/booking/occupancy.ts';
	import { monthToDate } from '#lib/booking/span.ts';
	import type { CalendarData, Stay } from '#lib/booking/types.ts';
	import { t } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import LoadState from '#lib/ui/LoadState.svelte';
	import OccupancyBars from '#lib/ui/OccupancyBars.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Section from '#lib/ui/Section.svelte';
	import SkeletonRows from '#lib/ui/SkeletonRows.svelte';
	import StatTile from '#lib/ui/StatTile.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';

	const today = session.today;
	const isOwner = $derived(session.effectiveRole === 'owner');
	let data = $state<CalendarData | null>(null);
	let message = $state('');

	// Who this screen is for: the owner reads decisions, the month and the weeks ahead. The manager reads how today is going.
	// See docs/personas.md, section 3.
	$effect(() => {
		const from = isOwner ? addDays(today, -14) : addDays(today, -1);
		const to = isOwner ? addDays(today, 14) : addDays(today, 1);
		api.get<CalendarData>(`/api/calendar?from=${from}&to=${to}`)
			.then((d) => (data = d))
			.catch((e) => (message = errorText(e)));
	});

	// The same count Today shows as "Needs you now", so the two screens never disagree.
	let waiting = $state<Waiting[]>([]);
	$effect(() => {
		api.get<Waiting[]>('/api/messages').then((w) => (waiting = w), () => {});
	});
	const deskNeeds = $derived(data ? buildToday(data, waiting, today, new Date()).needs.length : 0);
	let recent = $state<Entry[] | null>(null);
	$effect(() => {
		if (!isOwner) return;
		api.get<{ items: Entry[] }>('/api/activity?limit=25')
			// What staff changed. The system's own bookkeeping is not news to the owner.
			.then((r) => (recent = r.items.filter((e) => !e.actor.role.startsWith('system:')).slice(0, 5)))
			.catch(() => (recent = []));
	});

	// Owners and managers answer for the money, so the screen says how this month compares with the last one.
	type Pay = { totals: Record<string, number>; pendingRefunds: unknown[]; payments: { currency: string }[] };
	const span = monthToDate(today);
	const sum = (p: Pay) => Object.values(p.totals).reduce((a, b) => a + b, 0);
	let money = $state<{ now: Pay; before: Pay } | null>(null);
	let moneyFailed = $state(false);
	$effect(() => {
		if (session.effectiveRole !== 'owner' && session.effectiveRole !== 'manager') return;
		Promise.all([api.get<Pay>(`/api/payments?from=${span.from}&to=${span.to}`), api.get<Pay>(`/api/payments?from=${span.prevFrom}&to=${span.prevTo}`)])
			.then(([now, before]) => (money = { now, before }))
			.catch(() => (moneyFailed = true));
	});
	const moneyRole = $derived(session.effectiveRole === 'owner' || session.effectiveRole === 'manager');
	const currency = $derived(money?.now.payments[0]?.currency ?? money?.before.payments[0]?.currency ?? session.currency);
	const change = $derived.by(() => {
		if (!money) return '';
		const a = sum(money.now),
			b = sum(money.before);
		if (b === 0) return t('overview.noLastMonth');
		const pct = Math.round(((a - b) * 100) / b);
		return t('overview.vsLastMonth', { amount: roundMoney(b, currency), pct: `${pct > 0 ? '+' : ''}${pct}%` });
	});

	const stays = $derived(data?.stays ?? []);
	const arriving = $derived(stays.filter((s) => s.from === today && (s.status === 'confirmed' || s.status === 'pending')));
	const leaving = $derived(stays.filter((s) => s.to === today && s.status === 'checked_in'));
	const leftToday = $derived(stays.filter((s) => s.status === 'checked_out' && departsToday(s, today)).length); // Today counts these as leaving too
	const inHouse = $derived(stays.filter((s) => s.status === 'checked_in' && s.from <= today && s.to > today).length);
	const dirty = $derived(data?.rooms.filter((r) => r.status === 'dirty').length ?? 0);
	// The cleans still to do, counted the way Housekeeping counts them. A role that cannot read the tasks falls back to the dirty rooms.
	let cleans = $state<number | null>(null);
	$effect(() => {
		api.get<{ status: string }[]>(`/api/housekeeping/tasks?date=${today}`).then((r) => (cleans = openCleans(r)), () => {});
	});
	const rooms = $derived(data?.rooms.length ?? 0);
	// The calendar's definition: rooms held tonight, checked in or booked, over rooms. It stops at 100 and says overbooked.
	const tonight = $derived(nightlyOccupancy(stays, rooms, [today])[0]);
	const occupancy = $derived(tonight?.percent ?? 0);

	// The owner's view of pace: the last 14 nights as they were, the next 14 as they are booked.
	const past = $derived(data ? nightlyOccupancy(stays, rooms, rangeDays(addDays(today, -14), 14)) : []);
	const ahead = $derived(data ? nightlyOccupancy(stays, rooms, rangeDays(today, 14)) : []);
	const roomNights = (nights: { booked: number; total: number }[]) => t('overview.roomNights', { booked: nights.reduce((a, n) => a + n.booked, 0), total: nights.reduce((a, n) => a + n.total, 0) });

	// The date reads as a person would say it, in the hotel's own day.
	const heading = $derived(dateFormat({ weekday: 'long', day: 'numeric', month: 'long', timeZone: 'UTC' }).format(new Date(`${today}T00:00:00Z`)));

	const stateText = (s: Stay) => (s.status === 'pending' ? t('overview.waiting') : s.status === 'checked_in' ? t('overview.checkedIn') : t('overview.confirmed'));
	const tone = (s: Stay) => (s.status === 'pending' ? 'warning' : s.status === 'checked_in' ? 'success' : 'neutral');
</script>

<svelte:head><title>{t('overview.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('overview.title')} note={heading} />
<LoadState loaded={!!data} {message} rows={0} what={t('overview.title')} onretry={() => location.reload()} />

{#if isOwner}
	<LateFeeRequests />
	<AttentionPanel elsewhere={deskNeeds} audience="decisions" title={t('overview.decisionTitle')} />

	<Section title={t('overview.monthTitle')}>
		<div class="tiles in-card">
			{#if !moneyFailed}
				<StatTile loading={!money} label={t('overview.takenMonth')} value={money ? roundMoney(sum(money.now), currency) : ''} note={change} />
				<StatTile loading={!money} label={t('overview.refundsWaiting')} value={money ? String(money.now.pendingRefunds.length) : ''} note={money && money.now.pendingRefunds.length ? t('overview.decide') : t('overview.none')} />
			{/if}
			<StatTile loading={!data} label={t('overview.pastOccupancy')} value={`${averageOccupancy(past)}%`} note={roomNights(past)} />
			<StatTile loading={!data} label={t('overview.aheadOccupancy')} value={`${averageOccupancy(ahead)}%`} note={roomNights(ahead)} />
		</div>
	</Section>

	<Section title={t('overview.nextNights')}>
		{#if !data}
			<SkeletonRows rows={2} />
		{:else}
			<OccupancyBars nights={ahead} label={t('overview.nextNights')} />
			<p class="muted">{t('overview.nextNote')}</p>
		{/if}
	</Section>

	<Section title={t('overview.recent')}>
		{#if recent === null}
			<SkeletonRows rows={3} />
		{:else if recent.length === 0}
			<p class="muted">{t('overview.noRecent')}</p>
		{:else}
			<ul class="rows changes">
				{#each recent as entry (entry.id)}
					<li><span><strong>{entry.actor.name || t('activity.system')}</strong> {describeEntry(entry)}</span><span class="muted">{formatWhen(entry.at)}</span></li>
				{/each}
			</ul>
			<a class="more" href="/setup/activity">{t('overview.seeAll')}</a>
		{/if}
	</Section>
{:else}
	<AttentionPanel elsewhere={deskNeeds} />

	{#if moneyRole && !moneyFailed}
		<div class="tiles">
			<StatTile loading={!money} label={t('overview.takenMonth')} value={money ? roundMoney(sum(money.now), currency) : ''} note={change} />
			<StatTile loading={!money} label={t('overview.refundsWaiting')} value={money ? String(money.now.pendingRefunds.length) : ''} note={money && money.now.pendingRefunds.length ? t('overview.decide') : t('overview.none')} />
		</div>
	{/if}

	<div class="tiles">
		<StatTile loading={!data} label={t('overview.inHouse')} value={String(inHouse)} note={t('overview.tonight')} />
		<StatTile loading={!data} label={t('overview.occupancy')} value={`${occupancy}%`} note={t((tonight?.booked ?? 0) > rooms ? 'overview.occupancyOver' : 'overview.occupancyNote', { count: tonight?.booked ?? 0, n: rooms })} />
		<StatTile loading={!data} label={t(cleans === null ? 'overview.dirty' : 'overview.toClean')} value={String(cleans ?? dirty)} note={cleans === null ? t('overview.ofRooms', { n: rooms }) : t('overview.toCleanNote')} />
	</div>

	<div class="today">
		{#each [{ key: 'arriving', title: t('overview.arrivingToday'), list: arriving, none: t('overview.noArrivals') }, { key: 'leaving', title: t('overview.leavingToday'), list: leaving, none: leftToday ? t('today.leavingAllGone', { total: leftToday }) : t('overview.noLeaving') }] as block (block.key)}
			<Section title={block.title}>
				{#if !data}
					<SkeletonRows rows={2} />
				{:else if block.list.length === 0}
					<p class="muted">{block.none}</p>
				{:else}
					<ul class="rows">
						{#each block.list as s (s.id)}
							<li>
								<a href="/calendar">
									<span class="who"><strong>{s.guestName}</strong><span class="muted">{s.roomTypeName} · {s.roomId ? (data.rooms.find((r) => r.id === s.roomId)?.number ?? '') : t('overview.noRoom')}</span></span>
									<StatusBadge tone={tone(s)}>{stateText(s)}</StatusBadge>
								</a>
							</li>
						{/each}
					</ul>
				{/if}
			</Section>
		{/each}
	</div>
{/if}

<style>
	.tiles {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(var(--field-min), 1fr));
		gap: var(--gap-related);
	}
	@media (width < 640px) {
		.tiles {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
		.tiles > :global(:last-child:nth-child(odd)) {
			grid-column: 1 / -1;
		}
	}
	/* tiles inside a card drop their own frame */
	.tiles.in-card {
		row-gap: var(--gap-group);
	}
	.in-card > :global(.tile) {
		padding: 0;
		border: 0;
		background: transparent;
	}
	.today {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(var(--card-min), 100%), 1fr));
		gap: var(--gap-group);
		align-items: start;
	}
	.rows {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
	}
	.rows a {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--gap-related);
		padding: var(--space-2) var(--space-3);
		border-radius: var(--radius-md);
		color: var(--color-text);
		text-decoration: none;
	}
	li:not(:has(a)) {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		gap: var(--gap-related);
		font: var(--font-body);
	}
	.changes {
		gap: var(--space-3);
	}
	@media (width < 640px) {
		.changes li:not(:has(a)) {
			flex-direction: column;
			row-gap: 0;
		}
	}
	.who {
		display: flex;
		flex-direction: column;
		min-inline-size: 0;
	}
	.more {
		color: var(--color-action-ink);
		font: var(--font-control);
	}
	@media (hover: hover) {
		.rows a:hover {
			background: var(--color-button-quiet-bg-hover);
		}
	}
	.rows a:focus-visible {
		outline: var(--border-width-strong) solid var(--color-focus);
		outline-offset: var(--border-width-strong);
	}
	.muted {
		margin: 0;
		color: var(--color-text-muted);
	}
</style>
