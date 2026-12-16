<script lang="ts">
	import { dateFormat } from '#lib/format.ts';
	import { goto } from '$app/navigation';
	import { api, errorText } from '#lib/api.ts';
	import { foldQuietNights, type Night } from '#lib/money/nights.ts';
	import { addDays, daysBetween, formatDay, localDates } from '#lib/booking/dates.ts';
	import { roundMoney } from '#lib/booking/money.ts';
	import { t } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import {
		holidayName, num, pctChange, pct1, signedPct, stepFor, tracked,
		type Change, type Compare, type Numbers, type Outlook, type Period, type Summary, type Trend
	} from '#lib/reports/reports.ts';
	import TrendChart from '#lib/reports/TrendChart.svelte';
	import FoodLog from '#lib/meals/FoodLog.svelte';
	import Button from '#lib/ui/Button.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Field from '#lib/ui/Field.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import PanelSection from '#lib/ui/PanelSection.svelte';
	import QuickRanges from '#lib/ui/QuickRanges.svelte';
	import Section from '#lib/ui/Section.svelte';
	import Segmented from '#lib/ui/Segmented.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import StatTile from '#lib/ui/StatTile.svelte';

	let view = $state('rooms');
	const seesFood = $derived(session.role === 'owner' || session.role === 'manager');
	let period = $state<Period>('month');
	let compare = $state<Compare>('last_year');
	let metric = $state<'revenue' | 'occupancy' | 'adr'>('revenue');
	let summary = $state<Summary | null>(null);
	let trend = $state<Trend | null>(null);
	let outlook = $state<Outlook | null>(null);
	let message = $state('');
	let loaded = $state(false);
	let picked = $state('');
	let panel = $state<'revenue' | 'occupancy' | 'adr' | 'revpar' | null>(null);

	async function load() {
		message = '';
		const s = stepFor(period);
		try {
			[summary, trend, outlook] = await Promise.all([
				api.get<Summary>(`/api/reports/summary?period=${period}&compare=${compare}`),
				api.get<Trend>(`/api/reports/trend?step=${s.step}&period=${s.period}`),
				api.get<Outlook>('/api/forecast')
			]);
		} catch (e) {
			message = errorText(e);
		}
		loaded = true;
		picked = '';
	}
	$effect(() => {
		void period;
		void compare;
		void load();
	});

	const cur = $derived(summary?.currency ?? session.currency);
	// Full amounts, grouped, so a tile never shows "246m" for a price the guest knows as 1,150,000.
	const money = (v: number) => roundMoney(v, cur);
	const signed = (v: number) => `${v > 0 ? '+' : ''}${money(v)}`;
	const fmt = $derived({ revenue: money, adr: money, occupancy: (v: number) => `${num(v)}%` }[metric]);
	const empty = $derived(loaded && !message && summary && trend && summary.now.revenue === 0 && trend.points.every((p) => p.revenue === 0));
	const days = $derived(summary ? daysBetween(summary.from, summary.to) + 1 : 0);

	const periodLine = $derived.by(() => {
		if (!summary) return '';
		const own = { from: formatDay(summary.from), to: formatDay(summary.to) };
		if (!summary.compareFrom || !summary.compareTo) return t('forecast.periodLine', own);
		const year = summary.compareTo.slice(0, 4);
		return t('forecast.againstLine', { ...own, cfrom: formatDay(summary.compareFrom), cto: `${formatDay(summary.compareTo)} ${year}` });
	});

	// ---- the three answers
	const aheadText = $derived.by(() => {
		const s = summary;
		if (!s?.before) return t('forecast.aheadNone');
		const pct = pctChange(s.now.revenue, s.before.revenue);
		const args = { now: money(s.now.revenue), before: money(s.before.revenue), days, pct: Math.abs(pct ?? 0) };
		const one = days === 1 ? 'One' : '';
		const head = pct === null || pct === 0 ? t(`forecast.aheadFlat${one}`, args) : pct > 0 ? t(`forecast.aheadUp${one}`, args) : t(`forecast.aheadDown${one}`, args);
		const price = pctChange(s.now.adr, s.before.adr);
		const pts = Math.round(s.now.occupancy - s.before.occupancy);
		const parts = [
			price ? t(price > 0 ? 'forecast.priceUp' : 'forecast.priceDown', { pct: Math.abs(price) }) : '',
			pts ? t(pts > 0 ? 'forecast.fuller' : 'forecast.emptier', { pts: Math.abs(pts) }) : ''
		].filter(Boolean);
		return parts.length ? `${head} ${parts.join(` ${t('forecast.and')} `)}.` : head;
	});
	const monthName = (iso: string) => dateFormat({ month: 'long', timeZone: 'UTC' }).format(new Date(`${iso}T00:00:00Z`));
	const trackText = $derived.by(() => {
		const o = outlook;
		if (!o?.enough || !o.months.length) return t('forecast.noForecast');
		const rows = o.months.map((m) => ({ ...m, name: monthName(m.month) }));
		const { ahead, behind } = tracked(rows.map((m) => ({ month: m.name, pace: m.pace })));
		const known = rows.filter((m) => m.pace !== 0 || m.booked > 0);
		const lead = behind.length === 0 ? t('forecast.trackYes') : ahead.length === 0 ? t('forecast.trackNo') : t('forecast.trackExcept', { months: behind.join(', ') });
		const lines = known.slice(0, 2).map((m) => t(Math.round(m.pace) === 0 ? 'forecast.monthLevel' : m.pace > 0 ? 'forecast.monthAhead' : 'forecast.monthBehind', { month: m.name, booked: Math.round(m.bookedPct), pace: Math.abs(Math.round(m.pace)) }));
		return [lead, ...lines].join(' ');
	});
	const changes = $derived<Change[]>(outlook?.changes ?? []);
	const total = $derived(changes.reduce((a, c) => a + c.effect, 0));
	const top = $derived(changes[0]);
	const doText: Record<string, string> = { price: t('forecast.doprice'), promo: t('forecast.dopromo'), extra: t('forecast.doextra'), reply: t('forecast.doreply') };

	// ---- tiles
	function note(key: 'revenue' | 'adr' | 'revpar') {
		const b = summary?.before;
		if (!b || !summary) return t('forecast.noteNone');
		const diff = summary.now[key] - b[key];
		return t('forecast.noteMoney', { diff: signed(diff), pct: signedPct(pctChange(summary.now[key], b[key]) ?? 0), before: money(b[key]) });
	}
	const tone = (now: number, before?: number): 'up' | 'down' | 'plain' => (before === undefined || now === before ? 'plain' : now > before ? 'up' : 'down');
	const ptsNote = $derived.by(() => {
		const b = summary?.before;
		if (!b || !summary) return t('forecast.noteNone');
		const d = Math.round((summary.now.occupancy - b.occupancy) * 10) / 10;
		return t('forecast.notePts', { diff: `${d > 0 ? '+' : ''}${num(d)}`, before: num(b.occupancy) });
	});

	// ---- chart
	const pointLabel = (from: string) => {
		const step = trend?.step;
		if (step === 'month') return dateFormat({ month: 'short', timeZone: 'UTC' }).format(new Date(`${from}T00:00:00Z`));
		return step === 'day' ? String(Number(from.slice(8))) : formatDay(from);
	};
	const value = (n: Numbers) => (metric === 'revenue' ? n.revenue : metric === 'occupancy' ? n.occupancy : n.adr);
	const fullDays = (p: { from: string; days: number }) => (trend?.step === 'month' ? new Date(Date.UTC(Number(p.from.slice(0, 4)), Number(p.from.slice(5, 7)), 0)).getUTCDate() : trend?.step === 'week' ? 7 : 1);
	const chartPoints = $derived((trend?.points ?? []).map((p) => ({ label: pointLabel(p.from), value: value(p), partial: p.days < fullDays(p) })));
	const showForecast = $derived(trend?.step === 'month' && metric === 'revenue' && outlook?.enough && (outlook?.months.length ?? 0) > 0);
	const forecastSum = $derived((outlook?.months ?? []).reduce((a, m) => a + m.forecast, 0));
	const holidayFor = (month: string) => outlook?.holidays.find((h) => h.from.slice(0, 7) <= month.slice(0, 7) && h.to.slice(0, 7) >= month.slice(0, 7));
	const chartForecast = $derived(
		showForecast
			? (outlook?.months ?? []).map((m) => {
					const h = holidayFor(m.month);
					return {
						label: pointLabel(m.month),
						value: m.forecast,
						low: m.low,
						high: m.high,
						all: total > 0 && forecastSum > 0 ? m.forecast + Math.round((total * m.forecast) / forecastSum) : undefined,
						note: h ? t('forecast.holidayMarker', { name: holidayName(h.name, t), from: String(Number(h.from.slice(8))), to: formatDay(h.to) }) : undefined
					};
				})
			: []
	);
	const lastYear = $derived(trend?.step === 'day' && trend.lastYear ? trend.lastYear.map((p) => value(p)) : []);
	const pickText = $derived.by(() => {
		if (!picked || !trend) return '';
		const i = Number(picked.slice(1));
		if (picked[0] === 'f') {
			const f = chartForecast[i];
			return f ? t('forecast.pickForecast', { label: f.label, value: fmt(f.value), low: fmt(f.low), high: fmt(f.high) }) : '';
		}
		const p = chartPoints[i];
		const raw = trend.points[i];
		if (!p || !raw) return '';
		if (p.partial && metric === 'revenue' && trend.expected) return t('forecast.pickPart', { label: p.label, value: fmt(p.value), to: formatDay(addDays(raw.from, raw.days - 1)), expected: fmt(trend.expected) });
		return t('forecast.pickLine', { label: p.label, value: fmt(p.value) });
	});

	// ---- tables
	const whereLabel = (kind: string) => t(`forecast.where${kind}`);
	const nextRows = $derived(outlook?.months ?? []);
	const range = (m: { low: number; high: number }) => `${money(m.low)} ${t('forecast.to')} ${money(m.high)}`;
	const holidayNote = $derived.by(() => {
		const h = outlook?.holidays.find((x) => nextRows.some((m) => x.from.slice(0, 7) <= m.month.slice(0, 7) && x.to.slice(0, 7) >= m.month.slice(0, 7)));
		return h ? t('forecast.holiday', { name: holidayName(h.name, t), year: h.from.slice(0, 4), date: `${dateFormat({ weekday: 'short', timeZone: 'UTC' }).format(new Date(`${h.from}T00:00:00Z`))} ${formatDay(h.from)}` }) : '';
	});

	// ---- exports (the old record downloads stay)
	type WeekPeriod = { from: string; to: string; occupancy: number; adr: number; revpar: number };
	type Weekly = { currency: string; thisWeek: WeekPeriod; lastWeek: WeekPeriod; nights: Night[]; pickup: number; pickupBefore: number };
	let weekly = $state<Weekly | null>(null);
	let weeklyMessage = $state('');

	async function loadWeekly() {
		weeklyMessage = '';
		try {
			weekly = await api.get<Weekly>('/api/reports/weekly');
		} catch (e) {
			weeklyMessage = errorText(e);
		}
	}
	$effect(() => {
		if (canExport) void loadWeekly(); // the weekly figures are for owner and manager, so a revenue person is not asked
	});
	const nightColumns = [
		{ id: 'date', label: t('reports.night'), value: (n: Night) => (n.to ? t('reports.nightRange', { from: formatDay(n.date), to: formatDay(n.to) }) : formatDay(n.date)), priority: 'main' as const },
		{ id: 'booked', label: t('reports.booked'), value: (n: Night) => String(n.booked), priority: 'status' as const, align: 'end' as const },
		{ id: 'pickup', label: t('reports.pickedUp'), value: (n: Night) => String(n.pickup), align: 'end' as const },
		{ id: 'before', label: t('reports.pickedUpBefore'), value: (n: Night) => String(n.pickupBefore), align: 'end' as const }
	];

	let from = $state(addDays(session.today, -30));
	let to = $state(session.today);
	let exportMessage = $state('');
	let done = $state('');
	let busy = $state(false);
	async function save(url: string, name: string) {
		exportMessage = '';
		done = '';
		busy = true;
		try {
			const csv = await api.get<string>(url);
			const link = document.createElement('a');
			link.href = URL.createObjectURL(new Blob([csv], { type: 'text/csv;charset=utf-8' }));
			link.download = name;
			link.click();
			URL.revokeObjectURL(link.href);
			done = t('reports.downloaded');
		} catch (e) {
			exportMessage = errorText(e);
		} finally {
			busy = false;
		}
	}
	function download(event: SubmitEvent) {
		event.preventDefault();
		void save(`/api/reports/reservations.csv?from=${from}&to=${to}`, `reservations-${from}-to-${to}.csv`);
	}
	const canExport = $derived(session.role !== 'revenue');
	function toExports() {
		document.getElementById('exports')?.scrollIntoView({ behavior: 'smooth' });
	}
	const periods: { id: Period; label: string }[] = (['day', 'week', 'month', 'quarter', 'year'] as const).map((id) => ({ id, label: t(`forecast.${id}`) }));
	const compares: { id: Compare; label: string }[] = [
		{ id: 'none', label: t('forecast.cmpNone') },
		{ id: 'previous', label: t('forecast.cmpPrevious') },
		{ id: 'last_year', label: t('forecast.cmpLastYear') }
	];
	const metrics = (['revenue', 'occupancy', 'adr'] as const).map((id) => ({ id, label: t(`forecast.m${id === 'adr' ? 'Adr' : id === 'revenue' ? 'Revenue' : 'Occupancy'}`) }));
	const nextColumns = $derived([
		{ id: 'month', label: t('forecast.colMonth'), value: (m: (typeof nextRows)[number]) => monthName(m.month), priority: 'main' as const },
		{ id: 'forecast', label: t('forecast.colForecast'), value: (m: (typeof nextRows)[number]) => money(m.forecast), align: 'end' as const, priority: 'status' as const },
		{ id: 'range', label: t('forecast.colRange'), value: (m: (typeof nextRows)[number]) => range(m), align: 'end' as const },
		{ id: 'last', label: t('forecast.colLastYear'), value: (m: (typeof nextRows)[number]) => (m.lastYear ? money(m.lastYear) : '-'), align: 'end' as const, priority: 'detail' as const },
		{ id: 'booked', label: t('forecast.colBooked'), value: (m: (typeof nextRows)[number]) => `${Math.round(m.bookedPct)}%`, align: 'end' as const, priority: 'extra' as const },
		{ id: 'pace', label: t('forecast.colPace'), value: (m: (typeof nextRows)[number]) => (m.pace ? signedPct(Math.round(m.pace)) : '-'), align: 'end' as const, priority: 'extra' as const },
		{ id: 'occ', label: t('forecast.colOccupancy'), value: (m: (typeof nextRows)[number]) => (m.occupancy ? `${Math.round(m.occupancy)}%` : '-'), align: 'end' as const, priority: 'extra' as const }
	]);
	const changeColumns = $derived([
		{ id: 'title', label: t('forecast.colChange'), value: (c: Change) => localDates(c.title), priority: 'main' as const },
		{ id: 'effect', label: t('forecast.colEffect'), value: (c: Change) => signed(c.effect), align: 'end' as const },
		{ id: 'where', label: t('forecast.colWhere'), value: (c: Change) => whereLabel(c.kind), priority: 'detail' as const },
		{ id: 'open', label: t('forecast.open'), hideLabel: true, value: () => '', align: 'end' as const }
	]);
	const parts = $derived(summary ? [{ label: t('forecast.rooms'), v: summary.now.rooms }, { label: t('forecast.extras'), v: summary.now.extras }] : []);
</script>

<svelte:head><title>{t('reports.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('reports.title')} note={view === 'food' ? t('reports.foodNote') : t('forecast.note', { currency: cur })}>
	{#snippet secondary()}{#if canExport && view === 'rooms'}<Button variant="secondary" onclick={toExports}>{t('forecast.export')}</Button>{/if}{/snippet}
</PageHeader>

{#if seesFood}
	<div class="control"><Segmented options={[{ id: 'rooms', label: t('reports.view.rooms') }, { id: 'food', label: t('reports.view.food') }]} bind:value={view} /></div>
{/if}
{#if view === 'food'}
	<FoodLog />
{:else}

<section class="stack" aria-label={t('reports.title')}>
	<div class="controls">
		<div class="control">
			<span class="label">{t('forecast.period')}</span>
			<Segmented options={periods} bind:value={period} />
		</div>
		<div class="control">
			<span class="label">{t('forecast.compareWith')}</span>
			<Segmented options={compares} bind:value={compare} />
		</div>
	</div>
	{#if periodLine}<p class="line">{periodLine}</p>{/if}

	<LoadState loaded={loaded && !message} {message} what={t('forecast.what')} onretry={load} rows={4} />

	{#if empty}
		<EmptyState title={t('reports.title')} text={t('forecast.empty')} />
	{:else if summary && trend && outlook}
		<div class="answers" role="group" aria-label={t('forecast.qAhead')}>
			<div class="answer"><h2>{t('forecast.qAhead')}</h2><p>{aheadText}</p></div>
			<div class="answer"><h2>{t('forecast.qTrack')}</h2><p>{trackText}</p></div>
			<div class="answer">
				<h2>{t('forecast.qDo')}</h2>
				{#if top}
					<p>{doText[top.kind] ?? t('forecast.review')}. {t('forecast.doDetail', { n: changes.length, total: signed(total), title: localDates(top.title), effect: signed(top.effect) })}</p>
					<Button variant="secondary" onclick={() => goto(top.href)}>{t('forecast.review')}</Button>
				{:else}
					<p>{t('forecast.doNothing')}</p>
				{/if}
			</div>
		</div>

		<div class="tiles" data-four="true">
			<button class="tilebutton" type="button" onclick={() => (panel = 'revenue')}>
				<StatTile label={t('forecast.tileRevenue')} value={money(summary.now.revenue)} note={note('revenue')} tone={tone(summary.now.revenue, summary.before?.revenue)} />
			</button>
			<button class="tilebutton" type="button" onclick={() => (panel = 'occupancy')}>
				<StatTile title={t('reports.occupancyDef')} label={t('reports.occupancy')} value={`${num(summary.now.occupancy)}%`} note={ptsNote} tone={tone(summary.now.occupancy, summary.before?.occupancy)} />
			</button>
			<button class="tilebutton" type="button" onclick={() => (panel = 'adr')}>
				<StatTile label={t('forecast.tileAdr')} value={money(summary.now.adr)} note={note('adr')} tone={tone(summary.now.adr, summary.before?.adr)} />
			</button>
			<button class="tilebutton" type="button" onclick={() => (panel = 'revpar')}>
				<StatTile label={t('forecast.tileRevpar')} value={money(summary.now.revpar)} note={note('revpar')} tone={tone(summary.now.revpar, summary.before?.revpar)} />
			</button>
		</div>

		<Section title={t('forecast.trend')} note={trend.step === 'week' ? t('forecast.trendNoteWeek') : t('forecast.trendNote')}>
			{#snippet actions()}<div class="control wide"><Segmented options={metrics} bind:value={metric} /></div>{/snippet}
			<TrendChart points={chartPoints} forecast={chartForecast} expected={metric === 'revenue' && trend.step === 'month' ? trend.expected : undefined} {lastYear} format={fmt} label={t('forecast.trend')} {picked} onpick={(k) => (picked = k)} />
			<p class="pick" aria-live="polite">{pickText}</p>
			{#if showForecast && outlook.accuracy.of > 0}<p class="muted">{t('forecast.accuracy', { within: outlook.accuracy.within, of: outlook.accuracy.of })}</p>{/if}
			{#if trend.step === 'month' && !outlook.enough}<p class="muted">{t('forecast.noForecast')}</p>{/if}
		</Section>

		{#if changes.length}
		<Section title={t('forecast.changeTitle', { n: changes.length })} note={changes.length ? t('forecast.changeNote', { total: signed(total), n: changes.length }) : t('forecast.changeNone')}>
			{#if changes.length}
				<DataTable flush label={t('forecast.changeTitle', { n: changes.length })} rows={changes} columns={changeColumns} rowKey={(c) => c.kind + c.title} onopen={(c) => goto(c.href)}>
					{#snippet cell(c, column)}
						{#if column.id === 'open'}<Button variant="secondary" onclick={() => goto(c.href)}>{t('forecast.open')}</Button>{:else}{column.value(c)}{/if}
					{/snippet}
				</DataTable>
			{/if}
		</Section>
		{/if}

		<Section fold title={t('forecast.nextTitle')} note={holidayNote}>
			{#if outlook.enough}
				<DataTable flush labelled label={t('forecast.nextTitle')} rows={nextRows} columns={nextColumns} rowKey={(m) => m.month} />
			{:else}
				<p class="muted">{t('forecast.noForecast')}</p>
			{/if}
		</Section>
	{/if}

	{#if canExport}<section class="stack" aria-label={t('reports.weekly')}>
		<LoadState loaded={!!weekly} message={weeklyMessage} what={t('reports.weeklyWhat')} onretry={loadWeekly} />
		{#if weekly}
			{@const w = weekly}
			{@const wmoney = (n: number) => money(n)}
			<Section fold title={t('reports.weekly')} note={t('reports.weeklyNote', { from: formatDay(w.thisWeek.from), to: formatDay(addDays(w.thisWeek.to, -1)) })}>
				<div class="tiles" data-four="true">
					<StatTile title={t('reports.occupancyDef')} label={t('reports.occupancy')} value={pct1(w.thisWeek.occupancy)} note={t('reports.lastWeek', { value: pct1(w.lastWeek.occupancy) })} />
					<StatTile label={t('reports.adr')} value={wmoney(w.thisWeek.adr)} note={t('reports.lastWeek', { value: wmoney(w.lastWeek.adr) })} />
					<StatTile label={t('reports.revpar')} value={wmoney(w.thisWeek.revpar)} note={t('reports.lastWeek', { value: wmoney(w.lastWeek.revpar) })} />
					<StatTile label={t('reports.pickup')} value={String(w.pickup)} note={t('reports.lastWeek', { value: String(w.pickupBefore) })} />
				</div>
				<DataTable flush labelled label={t('reports.nights')} rows={foldQuietNights(w.nights)} columns={nightColumns} rowKey={(n) => n.date} />
				{#if canExport}<div><Button variant="secondary" disabled={busy} onclick={() => save('/api/reports/weekly.csv', `weekly-numbers-${w.thisWeek.to}.csv`)}>{t('reports.downloadWeekly')}</Button></div>{/if}
			</Section>
		{/if}
	</section>{/if}

	{#if canExport}
		<div id="exports" class="stack">
			<Section fold title={t('reports.reservations')} note={t('reports.reservationsNote')}>
				{#if exportMessage}<p class="notice danger" role="alert">{exportMessage}</p>{/if}
				{#if done}<p class="notice success" role="status">{done}</p>{/if}
				<form class="stack" onsubmit={download}>
					<div><QuickRanges onpick={(f, t2) => ((from = f), (to = t2))} /></div>
					<div class="dates">
						<Field label={t('reports.from')} type="date" bind:value={from} />
						<Field label={t('reports.to')} type="date" bind:value={to} />
					</div>
					<div><Button type="submit" disabled={busy || !from || !to || to < from}>{t('reports.download')}</Button></div>
				</form>
			</Section>
		</div>
	{/if}
</section>

{/if}

<SidePanel title={panel ? t(`forecast.${panel === 'revenue' ? 'tileRevenue' : panel === 'adr' ? 'tileAdr' : panel === 'revpar' ? 'tileRevpar' : 'mOccupancy'}`) : ''} open={panel !== null} onclose={() => (panel = null)}>
	{#if panel && summary}
		<PanelSection title={panel === 'revenue' ? t('forecast.panelParts', { value: money(summary.now.revenue) }) : money(summary.now[panel === 'revpar' ? 'revpar' : panel === 'adr' ? 'adr' : 'revenue'])}>
			<p class="muted">{t(`forecast.explain${panel === 'revenue' ? 'Revenue' : panel === 'adr' ? 'Adr' : panel === 'revpar' ? 'Revpar' : 'Occupancy'}`)}</p>
			{#if panel === 'revenue'}
				<dl class="parts">
					{#each parts as p (p.label)}
						<dt>{p.label}</dt>
						<dd>{money(p.v)} ({summary.now.revenue ? Math.round((p.v * 100) / summary.now.revenue) : 0}%)</dd>
					{/each}
					<dt>{t('forecast.total')}</dt>
					<dd>{money(summary.now.revenue)}</dd>
				</dl>
			{/if}
			{#if summary.before}<p>{t('forecast.panelBefore', { value: panel === 'occupancy' ? `${num(summary.before.occupancy)}%` : money(summary.before[panel === 'revenue' ? 'revenue' : panel]) })}</p>{/if}
		</PanelSection>
	{/if}
</SidePanel>

<style>
	/* The choices run as wide as the page, so every track has the same width. */
	.control :global(.segmented) {
		display: grid;
		inline-size: 100%;
		max-inline-size: none;
	}

	.dates {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, var(--field-min)));
		gap: var(--gap-related);
	}
	.controls {
		display: flex;
		flex-wrap: wrap;
		gap: var(--gap-group);
	}
	.control.wide {
		inline-size: 100%;
	}
	.control {
		flex-grow: 1;
		display: flex;
		flex-direction: column;
		gap: var(--gap-tight);
		min-inline-size: 0;
	}
	.label,
	.muted,
	.line {
		font: var(--font-label);
		color: var(--color-text-muted);
		margin: 0;
	}
	.pick {
		margin: 0;
		min-block-size: var(--space-6);
		font: var(--font-body);
	}
	.answers {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(var(--hovercard-width), 100%), 1fr));
		gap: var(--gap-group);
		padding: var(--pad-card);
		border: var(--border-width) solid var(--color-status-info-border);
		border-radius: var(--radius-card);
		background: var(--color-status-info-bg);
		color: var(--color-status-info-fg);
	}
	.answer {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: var(--gap-tight);
	}
	.answer h2 {
		margin: 0;
		font: var(--font-body-strong);
	}
	.answer p {
		margin: 0;
		font: var(--font-body);
	}
	.tiles {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(var(--field-min), 1fr));
		gap: var(--gap-group);
	}
	.tilebutton {
		display: block;
		padding: 0;
		border: 0;
		background: transparent;
		text-align: start;
		font: inherit;
		color: inherit;
		cursor: pointer;
		border-radius: var(--radius-card);
	}
	.tilebutton:focus-visible {
		outline: var(--border-width-strong) solid var(--color-focus);
		outline-offset: var(--space-1);
	}
	/* four tiles split two and two when the row cannot hold all four, never three and one */
	.tiles[data-four='true'] {
		grid-template-columns: repeat(4, minmax(0, 1fr));
	}
	@media (width < 1024px) {
		.tiles[data-four='true'] {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
	}
	@media (width < 640px) {
		.tiles[data-four='true'] {
			grid-template-columns: minmax(0, 1fr);
		}
	}
	.parts {
		display: grid;
		grid-template-columns: 1fr auto;
		gap: var(--gap-related);
		margin: 0;
	}
	.parts dd {
		margin: 0;
		text-align: end;
		font-variant-numeric: tabular-nums;
	}
</style>
