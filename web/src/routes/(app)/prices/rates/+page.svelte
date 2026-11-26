<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { page } from '$app/state';
	import { addDays, formatDay, rangeDays, weekday, daysBetween } from '#lib/booking/dates.ts';
	import { formatMoney, parseMoney } from '#lib/booking/money.ts';
	import { foldRuns } from '#lib/booking/runs.ts';
	import { averageOccupancy, occupancyFor } from '#lib/booking/occupancy.ts';
	import type { CalendarData, RatePlan, RoomType } from '#lib/booking/types.ts';
	import { weekend } from '#lib/booking/span.ts';
	import { t } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import Checkbox from '#lib/ui/Checkbox.svelte';
	import Choice from '#lib/ui/Choice.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import FormGrid from '#lib/ui/FormGrid.svelte';
	import PanelSection from '#lib/ui/PanelSection.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import Field from '#lib/ui/Field.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Select from '#lib/ui/Select.svelte';

	type Rate = { date: string; price: number; minNights: number; closed: boolean; closedToArrival: boolean; closedToDeparture: boolean; suspicious: boolean };

	const today = session.today;
	const DAYS = 30;
	let types = $state<RoomType[]>([]);
	let plans = $state<RatePlan[]>([]);
	let plan = $state('');
	let rates = $state<Rate[]>([]);
	let message = $state('');
	let loaded = $state(false);
	let open = $state(false);
	let from = $state(today);
	let to = $state(addDays(today, 7));
	let price = $state('');
	let minNights = $state('1');
	let closed = $state(false);
	let closedToArrival = $state(false);
	let closedToDeparture = $state(false);
	const currency = $derived(session.currency);

	const days = rangeDays(today, DAYS);

	// Revenue sets a price knowing how full those nights are, and whether suggestions are waiting. See docs/personas.md.
	let calendar = $state<CalendarData | null>(null);
	let suggestionCount = $state(0);
	$effect(() => {
		api.get<CalendarData>(`/api/calendar?from=${today}&to=${addDays(today, DAYS)}`)
			.then((c) => (calendar = c))
			.catch(() => (calendar = null));
		api.get<unknown[]>('/api/price-suggestions?days=30')
			.then((l) => (suggestionCount = l.length))
			.catch(() => (suggestionCount = 0));
	});
	const planType = $derived(plans.find((p) => p.id === plan)?.roomTypeId ?? '');
	const booked = $derived(calendar && planType ? occupancyFor(calendar.stays, calendar.rooms, planType, days) : []);
	const bookedFor = (from: string, n: number) => {
		const span = rangeDays(from, n);
		return `${averageOccupancy(booked.filter((x) => span.includes(x.date)))}%`;
	};
	const rulesText = (r: Rate) => [r.minNights > 1 ? t('rates.minNights', { n: r.minNights }) : '', r.closed ? t('rates.closed') : '', r.closedToArrival ? t('rates.cta') : '', r.closedToDeparture ? t('rates.ctd') : '', r.suspicious ? t('rates.check') : ''].filter(Boolean).join(' ');
	type Run = { from: string; to: string; n: number; value: Rate | null };
	const columns = [
		{ id: 'dates', label: t('rates.date'), value: (r: Run) => (r.n === 1 ? `${weekday(r.from)} ${formatDay(r.from)}` : t('rates.range', { from: `${weekday(r.from)} ${formatDay(r.from)}`, to: `${weekday(r.to)} ${formatDay(r.to)}`, n: r.n })), priority: 'main' as const },
		{ id: 'price', label: t('rates.price'), value: (r: Run) => (r.value ? formatMoney(r.value.price, currency) : '–'), priority: 'status' as const, align: 'end' as const },
		{ id: 'booked', label: t('rates.booked'), value: (r: Run) => bookedFor(r.from, r.n), priority: 'detail' as const, align: 'end' as const },
		{ id: 'rules', label: t('rates.rules'), value: (r: Run) => (r.value ? rulesText(r.value) : ''), priority: 'extra' as const }
	];

	// The effect of the change is said before it is saved: how many nights, at what price, and what the first night costs now.
	const effectLine = $derived.by(() => {
		const cents = parseMoney(price, currency);
		const n = daysBetween(from, to);
		if (!cents || n < 1) return '';
		const now = byDate[from]?.price;
		const key = n === 1 ? 'rates.effect.one' : 'rates.effect';
		return t(now ? `${key}Now` : key, { n, price: formatMoney(cents, currency), now: formatMoney(now ?? 0, currency) });
	});
	const byDate = $derived(Object.fromEntries(rates.map((r) => [r.date, r])));
	const rulesOf = (r: Rate) => [r.minNights, r.closed, r.closedToArrival, r.closedToDeparture, r.suspicious].join();
	// A row ends where the price, the rules or how full the night is changes, so "Booked" is true for every date in the row.
	const pct = $derived(Object.fromEntries(booked.map((x) => [x.date, x.percent])));
	const runs = $derived(foldRuns(days, (d) => ({ r: byDate[d] ?? null, p: pct[d] ?? 0 }), (a, b) => a.p === b.p && (a.r && b.r ? a.r.price === b.r.price && rulesOf(a.r) === rulesOf(b.r) : a.r === b.r)).map((x) => ({ ...x, value: x.value.r })));

	function loadPlans() {
		message = '';
		Promise.all([api.get<RoomType[]>('/api/room-types'), api.get<RatePlan[]>('/api/rate-plans')])
			.then(([a, b]) => {
				types = a;
				plans = b;
				plan = plan || (b.some((x) => x.id === page.url.searchParams.get('plan')) ? (page.url.searchParams.get('plan') ?? '') : b[0]?.id) || '';
				loaded = true;
			})
			.catch((e) => (message = errorText(e)));
	}
	$effect(loadPlans);
	$effect(() => {
		if (plan) load();
	});

	// A weekend is the Friday and Saturday nights, so the person does not work the dates out.
	function pickWeekend(which: 'this' | 'next') {
		({ from, to } = weekend(session.today, which));
	}

	async function load() {
		try {
			rates = await api.get<Rate[]>(`/api/rates?ratePlanId=${plan}&from=${today}&to=${addDays(today, DAYS)}`);
		} catch (e) {
			message = errorText(e);
		}
	}

	async function save(event: SubmitEvent) {
		event.preventDefault();
		message = '';
		const cents = parseMoney(price, currency);
		if (cents === null) {
			message = t('panel.badAmount');
			return;
		}
		try {
			const r = await api.put<{ suspicious: string[] }>('/api/rates', {
				ratePlanId: plan,
				from,
				to,
				price: cents,
				minNights: +minNights || 1,
				closed,
				closedToArrival,
				closedToDeparture
			});
			open = false;
			toasts.show(r.suspicious.length ? t('rates.suspicious', { dates: r.suspicious.map(formatDay).join(', ') }) : t('rates.saved'));
			await load();
		} catch (e) {
			message = errorText(e);
		}
	}
	const planLabel = (p: RatePlan) => `${types.find((x) => x.id === p.roomTypeId)?.name ?? ''}, ${p.name}`;
</script>

<svelte:head><title>{t('rates.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('rates.title')} note={t('rates.note')}>
	{#snippet primary()}<Button icon="tag" disabled={!plan} onclick={() => (open = true)}>{t('rates.set')}</Button>{/snippet}
</PageHeader>

<LoadState {loaded} {message} what={t('rates.title')} onretry={loadPlans} />

{#if loaded && plans.length === 0}
	<EmptyState title={t('rates.noPlansTitle')} text={t('rates.noPlans')}>
		{#snippet action()}<Button href="/prices/plans">{t('rates.noPlansAction')}</Button>{/snippet}
	</EmptyState>
{:else if loaded}
	<Choice label={t('booking.ratePlan')} options={plans.map((p) => ({ id: p.id, label: planLabel(p) }))} value={plan} onchange={(id) => (plan = id)} />
	{#if suggestionCount}
		<p class="muted">{t(suggestionCount === 1 ? 'rates.suggestionsWaiting.one' : 'rates.suggestionsWaiting', { n: suggestionCount })} <a href="/prices/suggestions">{t('rates.seeSuggestions')}</a></p>
	{/if}
	<DataTable label={t('rates.title')} rows={runs} {columns} rowKey={(r) => r.from}>
		{#snippet cell(run, column)}
			{#if column.id === 'dates'}
				<strong>{column.value(run)}</strong>
			{:else if column.id === 'rules'}
				{#if run.value}
					<span class="muted">{rulesText(run.value)}</span>
				{:else}
					<span class="muted">{t('rates.none')}</span>
				{/if}
			{:else}
				{column.value(run)}
			{/if}
		{/snippet}
	</DataTable>
{/if}

<SidePanel title={t('rates.set')} bind:open dirty={price.trim() !== ''}>
	<form id="rate-form" onsubmit={save}>
		<PanelSection title={t('rates.sectionNights')}>
			<div class="quick">
				<Button variant="secondary" onclick={() => pickWeekend('this')}>{t('rates.thisWeekend')}</Button>
				<Button variant="secondary" onclick={() => pickWeekend('next')}>{t('rates.nextWeekend')}</Button>
			</div>
			<FormGrid>
				<Field label={t('rates.from')} type="date" bind:value={from} />
				<Field label={t('rates.to')} type="date" bind:value={to} />
			</FormGrid>
		</PanelSection>
		<PanelSection title={t('rates.sectionPrice')}>
			<FormGrid>
				<Field label={t('rates.pricePerNight')} inputmode="decimal" bind:value={price} />
			</FormGrid>
			{#if effectLine}<p class="hint" role="status">{effectLine}</p>{/if}
		</PanelSection>
		<PanelSection title={t('rates.sectionRules')}>
			<FormGrid>
				<Field label={t('rates.minimum')} inputmode="numeric" bind:value={minNights} />
			</FormGrid>
			<Checkbox label={t('rates.closedLabel')} bind:checked={closed} />
			<Checkbox label={t('rates.ctaLabel')} bind:checked={closedToArrival} />
			<Checkbox label={t('rates.ctdLabel')} bind:checked={closedToDeparture} />
		</PanelSection>
	</form>
	{#snippet actions()}
		{#if price.trim() === ''}<small>{t('rates.needPrice')}</small>{/if}
		<Button variant="quiet" onclick={() => (open = false)}>{t('common.cancel')}</Button>
		<Button type="submit" form="rate-form" disabled={price.trim() === ''}>{t('rates.save')}</Button>
	{/snippet}
</SidePanel>

<style>
	.quick {
		display: flex;
		flex-wrap: wrap;
		gap: var(--gap-related);
	}
	#rate-form {
		display: flex;
		flex-direction: column;
		gap: var(--gap-section);
	}
	.muted a {
		color: var(--color-action-ink);
	}
	.hint {
		margin: 0;
		color: var(--color-text-muted);
		font: var(--font-body);
	}
</style>
