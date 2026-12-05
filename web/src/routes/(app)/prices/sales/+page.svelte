<script lang="ts">
	import { numberFormat } from '#lib/format.ts';
	import { api, errorText } from '#lib/api.ts';
	import { addDays, formatDay } from '#lib/booking/dates.ts';
	import { formatMoney } from '#lib/booking/money.ts';
	import type { Line as ChartLine } from '#lib/chart.ts';
	import { changePts, millions, pct, periodLabel, rangeFor, signed, stepFor, type CompareId, type PeriodId, type Report, type Source } from '#lib/sources.ts';
	import LineChart from '#lib/ui/LineChart.svelte';
	import Segmented from '#lib/ui/Segmented.svelte';
	import type { RatePlan, RoomType } from '#lib/booking/types.ts';
	import { t } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import Choice from '#lib/ui/Choice.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Field from '#lib/ui/Field.svelte';
	import FormGrid from '#lib/ui/FormGrid.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import PanelSection from '#lib/ui/PanelSection.svelte';
	import Section from '#lib/ui/Section.svelte';
	import Select from '#lib/ui/Select.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';

	type Quote = { base: number; guest: number; commission: number; kept: number };
	type Channel = {
		id: string;
		name: string;
		kind: string;
		priceRuleKind: string;
		priceRuleValue: number;
		commissionBp: number;
		allotmentPerNight: number | null;
		active: boolean;
		validFrom: string;
		validTo: string;
		quote?: Quote;
	};
	type Rate = { date: string; price: number };
	type Line = { id: string; name: string; rule: string; quote: Quote };

	const kinds = ['direct', 'booking_site', 'tour_agency', 'corporate', 'other'];
	const currency = $derived(session.currency);
	const percent = numberFormat({ style: 'percent', maximumFractionDigits: 2 });

	let types = $state<RoomType[]>([]);
	let plans = $state<RatePlan[]>([]);
	let plan = $state('');
	let night = $state(session.today);
	let base = $state(0);
	let channels = $state<Channel[]>([]);
	let loaded = $state(false);
	let message = $state('');
	let busy = $state(false);
	let panel = $state(false);
	let removing = $state<Channel | null>(null);
	let marked = $state('');
	let period = $state<PeriodId>('month');
	let compare = $state<CompareId>('previous');
	let report = $state<Report | null>(null);
	let link = $state<{ state: string; message: string; fix: string } | null>(null);
	let detail = $state<Channel | null>(null);

	let name = $state('');
	let kind = $state('booking_site');
	let ruleKind = $state('percent');
	let value = $state('0');
	let commission = $state('0');
	let allotment = $state('');
	let validFrom = $state('');
	let validTo = $state('');
	let errors = $state<Record<string, string>>({});
	let preview = $state<Quote | null>(null);

	// "12" or "12,5" as basis points; null when it is not a percent from 0 to 100.
	const toBp = (s: string) => {
		const m = /^(\d{1,3})(?:[.,](\d{1,2}))?$/.exec(s.trim());
		const bp = m ? Number(m[1]) * 100 + Number((m[2] ?? '').padEnd(2, '0')) : NaN;
		return bp <= 10000 ? bp : null;
	};
	const planName = (p: RatePlan) => `${types.find((x) => x.id === p.roomTypeId)?.name ?? ''} · ${p.name}`;
	const ruleText = (c: Channel) => (c.priceRuleKind === 'net' ? t('sales.rule.net') : c.priceRuleValue ? t('sales.rule.percent', { pct: percent.format(c.priceRuleValue / 10000) }) : t('sales.ownRule'));
	const money = (n: number) => formatMoney(n, currency);
	const vsSite = (q: Quote) => (q.guest === q.base ? t('sales.vsSame') : t('sales.vsAbove', { pct: percent.format((q.guest - q.base) / q.base) }));
	const dirty = $derived(name.trim() !== '' || allotment !== '' || validFrom !== '' || validTo !== '' || value !== '0' || commission !== '0');

	async function loadChannels() {
		try {
			channels = await api.get<Channel[]>(`/api/sales-channels${base > 0 ? `?base=${base}` : ''}`);
			loaded = true;
			message = '';
		} catch (e) {
			message = errorText(e);
		}
	}

	// Sales by source for the chosen period, and whether the booking sites receive prices; neither blocks the ladder.
	$effect(() => {
		const r = rangeFor(period, session.today);
		api.get<Report>(`/api/sources?from=${r.from}&to=${r.to}&by=${stepFor(r.from, r.to)}&compare=${compare}`).then((x) => (report = x)).catch(() => (report = null));
	});
	$effect(() => {
		api.get<{ state: string; message: string; fix: string }>('/api/channels/status').then((x) => (link = x)).catch(() => (link = null));
	});

	$effect(() => {
		Promise.all([api.get<RoomType[]>('/api/room-types'), api.get<RatePlan[]>('/api/rate-plans')])
			.then(([a, b]) => {
				types = a;
				plans = b;
				plan = b[0]?.id ?? '';
			})
			.catch((e) => (message = errorText(e)));
	});

	// The own website price of the chosen night is what every channel is worked out from.
	$effect(() => {
		const p = plan;
		const d = night;
		if (!p || !d) return;
		api
			.get<Rate[]>(`/api/rates?ratePlanId=${p}&from=${d}&to=${addDays(d, 1)}`)
			.then((rates) => (base = rates.find((r) => r.date === d)?.price ?? 0))
			.catch((e) => (message = errorText(e)));
	});

	$effect(() => {
		loadChannels();
	});

	// The effect of the rule being typed, worked out by the server so the page and the saved price never differ.
	$effect(() => {
		const b = base;
		const k = ruleKind;
		const v = k === 'net' ? 0 : toBp(value);
		const c = toBp(commission);
		preview = null;
		if (!panel || b <= 0 || v === null || c === null) return;
		const timer = setTimeout(() => {
			api
				.get<Quote>(`/api/sales-channels/quote?base=${b}&kind=${k}&value=${v}&commissionBp=${c}`)
				.then((q) => (preview = q))
				.catch(() => {});
		}, 250);
		return () => clearTimeout(timer);
	});

	function reset() {
		name = allotment = validFrom = validTo = '';
		value = commission = '0';
		kind = 'booking_site';
		ruleKind = 'percent';
		errors = {};
	}

	async function run(f: () => Promise<void>, done: string) {
		message = '';
		busy = true;
		try {
			await f();
			await loadChannels();
			toasts.show(done);
		} catch (e) {
			message = errorText(e);
		} finally {
			busy = false;
		}
	}

	const add = async (event: SubmitEvent) => {
		event.preventDefault();
		const v = ruleKind === 'net' ? 0 : toBp(value);
		const c = toBp(commission);
		errors = {
			...(name.trim() ? {} : { name: t('sales.needName') }),
			...(v === null ? { value: t('sales.badPercent') } : {}),
			...(c === null ? { commission: t('sales.badPercent') } : {})
		};
		if (Object.keys(errors).length) return;
		const n = name.trim();
		await run(async () => {
			const saved = await api.post<Channel>('/api/sales-channels', {
				name: n,
				kind,
				priceRuleKind: ruleKind,
				priceRuleValue: v,
				commissionBp: c,
				allotmentPerNight: allotment === '' ? null : Number(allotment),
				active: true,
				validFrom,
				validTo
			});
			marked = saved.id;
			panel = false;
			reset();
		}, t('sales.saved'));
	};

	const toggle = (c: Channel) =>
		run(async () => {
			await api.put(`/api/sales-channels/${c.id}`, { ...c, active: !c.active, quote: undefined });
		}, t(c.active ? 'sales.switchedOff' : 'sales.switchedOn', { name: c.name }));
	const remove = (c: Channel) =>
		run(async () => {
			await api.delete(`/api/sales-channels/${c.id}`);
			removing = null;
		}, t('sales.removed', { name: c.name }));

	const lines = $derived<Line[]>(
		base > 0
			? [
					{ id: 'direct', name: t('sales.ownSite'), rule: t('sales.ownRule'), quote: { base, guest: base, commission: 0, kept: base } },
					...channels.filter((c) => c.active && c.quote).map((c) => ({ id: c.id, name: c.name, rule: ruleText(c), quote: c.quote! }))
				]
			: []
	);
	const ladderColumns = [
		{ id: 'name', label: t('sales.col.seller'), value: (l: Line) => l.name, priority: 'main' as const },
		{ id: 'rule', label: t('sales.col.rule'), value: (l: Line) => l.rule, priority: 'detail' as const },
		{ id: 'guest', label: t('sales.col.guest'), value: (l: Line) => money(l.quote.guest), priority: 'status' as const, align: 'end' as const },
		{ id: 'commission', label: t('sales.col.commission'), value: (l: Line) => money(l.quote.commission), priority: 'detail' as const, align: 'end' as const },
		{ id: 'kept', label: t('sales.col.kept'), value: (l: Line) => money(l.quote.kept), priority: 'detail' as const, align: 'end' as const },
		{ id: 'vs', label: t('sales.col.vsSite'), value: (l: Line) => vsSite(l.quote), priority: 'extra' as const, align: 'end' as const }
	];
	const when = (c: Channel) => [c.validFrom && `${c.validFrom} →`, c.validTo].filter(Boolean).join(' ') || t('sales.noDates');
	const slug = (n: string) => n.toLowerCase().replace(/[^a-z0-9]+/g, '_').replace(/^_|_$/g, '');
	const sold = (c: Channel) => report?.sources.find((x) => x.key === slug(c.name));
	// Paused is a switch the hotel turned; not updating is a booking site whose last price push failed.
	const linkOf = (c: Channel) => (!c.active ? 'paused' : c.kind === 'booking_site' && link?.state === 'error' ? 'failing' : 'ok');
	const listed = $derived([...channels].sort((a, b) => Number(linkOf(b) === 'failing') - Number(linkOf(a) === 'failing')));
	const failing = $derived(listed.filter((c) => linkOf(c) === 'failing'));
	const tone = (c: Channel) => ({ ok: 'success', failing: 'danger', paused: 'neutral' })[linkOf(c)] as 'success' | 'danger' | 'neutral';
	const periods: PeriodId[] = ['week', 'month', 'quarter'];
	const compares: CompareId[] = ['off', 'previous', 'last_year'];
	const trendLines = $derived<ChartLine[]>((report?.sources ?? []).map((x, i) => ({ id: x.key, label: x.label, values: x.series.map((p) => Math.round(p.revenue / 1_000_000)), tone: i === 0 ? 'main' : 'quiet' })));
	const rise = (x: Source) => {
		if ((report?.periods.length ?? 0) < 2) return t('sales.noTrend');
		const a = x.series[0]?.revenue ?? 0, b = x.series[x.series.length - 1]?.revenue ?? 0;
		return a ? `${signed(Math.round(((b - a) / a) * 100))}%` : '';
	};
	const trendColumns = $derived([
		{ id: 'source', label: t('sales.col.seller'), value: (x: Source) => x.label, priority: 'main' as const },
		...(report?.periods ?? []).map((k, i) => ({ id: `p${i}`, label: k.length === 10 ? t('sales.weekOf', { day: periodLabel(k) }) : periodLabel(k), value: (x: Source) => millions(x.series[i].revenue), priority: 'detail' as const, align: 'end' as const })),
		{ id: 'rise', label: t('sales.col.change'), value: rise, priority: 'status' as const, align: 'end' as const }
	]);
	const columns = [
		{ id: 'name', label: t('sales.col.seller'), value: (c: Channel) => c.name, priority: 'main' as const },
		{ id: 'kind', label: t('sales.col.kind'), value: (c: Channel) => t(`sales.kind.${c.kind}`), priority: 'detail' as const },
		{ id: 'rule', label: t('sales.col.rule'), value: ruleText, priority: 'detail' as const },
		{ id: 'commission', label: t('sales.col.commission'), value: (c: Channel) => percent.format(c.commissionBp / 10000), priority: 'detail' as const, align: 'end' as const },
		{ id: 'revenue', label: t('sales.col.revenue'), value: (c: Channel) => (sold(c) ? millions(sold(c)!.revenue) : t('sales.noSalesYet')), priority: 'status' as const, align: 'end' as const },
		{ id: 'share', label: t('sales.col.share'), value: (c: Channel) => (sold(c) ? pct(sold(c)!.share) : t('sales.noSalesYet')), priority: 'detail' as const, align: 'end' as const },
		{ id: 'nights', label: t('sales.col.nights'), value: (c: Channel) => String(sold(c)?.nights ?? 0), priority: 'extra' as const, align: 'end' as const },
		{ id: 'allotment', label: t('sales.col.allotment'), value: (c: Channel) => c.allotmentPerNight === null ? t('sales.noLimit') : String(c.allotmentPerNight), priority: 'extra' as const, align: 'end' as const },
		{ id: 'valid', label: t('sales.col.valid'), value: when, priority: 'extra' as const },
		{ id: 'status', label: t('sales.col.status'), value: (c: Channel) => t(`sales.status.${linkOf(c)}`), priority: 'status' as const },
		{ id: 'actions', label: t('sales.col.actions'), value: () => '', priority: 'detail' as const, align: 'end' as const, hideLabel: true }
	];
</script>

<svelte:head><title>{t('sales.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('sales.title')} note={t('sales.note')}>
	{#snippet primary()}<Button icon="plus" onclick={() => (panel = true)}>{t('sales.add')}</Button>{/snippet}
</PageHeader>

<LoadState {loaded} {message} what={t('sales.title')} onretry={loadChannels} />

{#if loaded}
	{#if failing.length}<p class="strip" role="status">{t('sales.failing', { n: failing.length, names: failing.map((c) => c.name).join(', ') })} <Button variant="quiet" href="/setup/channels">{t('sales.checkLink')}</Button></p>{/if}
		<Section title={t('sales.ladderTitle')} note={t('sales.ladderNote')}>
		<FormGrid>
			<Select label={t('sales.plan')} options={plans.map((p) => ({ id: p.id, label: planName(p) }))} bind:value={plan} />
			<Field label={t('sales.night')} type="date" bind:value={night} />
		</FormGrid>
		{#if lines.length}
			<DataTable label={t('sales.ladder')} rows={lines} columns={ladderColumns} rowKey={(l) => l.id}>
				{#snippet cell(l, column)}
					{#if column.id === 'commission' || column.id === 'kept'}<span class="phone-label">{column.label} </span>{/if}
					{column.value(l)}
				{/snippet}
			</DataTable>
		{:else}
			<EmptyState title={t('sales.noPriceTitle')} text={t('sales.noPrice')} />
		{/if}
	</Section>

	<Section title={t('sales.periodTitle')} note={t('sales.periodNote')}>
			<div class="controls">
				<div role="group" aria-label={t('sales.period')} class="control"><span class="label" aria-hidden="true">{t('sales.period')}</span><Segmented options={periods.map((p) => ({ id: p, label: t(`sources.p.${p}`) }))} value={period} onchange={(id) => (period = id as PeriodId)} /></div>
				<div role="group" aria-label={t('sales.compare')} class="control"><span class="label" aria-hidden="true">{t('sales.compare')}</span><Segmented options={compares.map((c) => ({ id: c, label: t(`sources.c.${c}`) }))} value={compare} onchange={(id) => (compare = id as CompareId)} /></div>
			</div>
		</Section>
		<Section title={t('sales.listTitle')}>
		<DataTable label={t('sales.listTitle')} rows={listed} {columns} rowKey={(c) => c.id} {marked} onopen={(c) => (detail = c)}>
			{#snippet cell(c, column)}
				{#if column.id === 'status'}
					<StatusBadge tone={tone(c)}>{column.value(c)}</StatusBadge>
				{:else if column.id === 'actions'}
					<Button variant="secondary" disabled={busy} onclick={() => toggle(c)}>{c.active ? t('sales.switchOff') : t('sales.switchOn')}<span class="visually-hidden"> {c.name}</span></Button>
					<Button variant="quiet" disabled={busy} onclick={() => (removing = c)}>{t('sales.remove')}<span class="visually-hidden"> {c.name}</span></Button>
				{:else}
					{#if column.id === 'commission' || column.id === 'share'}<span class="phone-label">{column.label} </span>{/if}
					{column.value(c)}
				{/if}
			{/snippet}
			{#snippet empty()}<EmptyState title={t('sales.emptyTitle')} text={t('sales.none')} />{/snippet}
		</DataTable>
	</Section>
	{#if report && report.sources.length}
		<Section title={t('sales.trendTitle')} note={t('sales.trendNote')}>
			<DataTable labelled label={t('sales.trendTitle')} rows={report.sources} columns={trendColumns} rowKey={(x) => x.key} />
			{#if report.periods.length > 1}<LineChart label={t('sales.trendTitle')} lines={trendLines} xLabels={report.periods.map(periodLabel)} format={(v) => `${v}m`} />{/if}
		</Section>
	{/if}
{/if}

{#if removing}
	{@const target = removing}
	<Dialog title={t('sales.removeTitle', { name: target.name })} open={true} onclose={() => (removing = null)}>
		<p>{t('sales.removeBody')}</p>
		{#snippet actions()}
			<Button variant="secondary" disabled={busy} onclick={() => remove(target)}>{t('sales.removeConfirm')}</Button>
			<Button onclick={() => (removing = null)}>{t('sales.keep')}</Button>
		{/snippet}
	</Dialog>
{/if}

<SidePanel title={detail?.name ?? ''} open={detail !== null} onclose={() => (detail = null)}>
	{#if detail}
		{@const c = detail}
		<PanelSection title={t(`sales.status.${linkOf(c)}`)}>
			{#if linkOf(c) === 'failing'}
				<p>{link?.message}</p>
				<p class="hint">{t(`sales.fix.${link?.fix || 'retry'}`)}</p>
			{:else if linkOf(c) === 'paused'}
				<p>{t('sales.pausedBody')}</p>
			{:else}
				<p>{t('sales.okBody')}</p>
			{/if}
		</PanelSection>
		<PanelSection title={t('sales.col.rule')}>
			<p>{ruleText(c)}, {t('sales.col.commission').toLowerCase()} {percent.format(c.commissionBp / 10000)}</p>
			{#if sold(c)}<p class="hint">{t('sales.soldLine', { revenue: millions(sold(c)!.revenue), share: pct(sold(c)!.share), nights: sold(c)!.nights })}</p>{/if}
		</PanelSection>
	{/if}
</SidePanel>

<SidePanel title={t('sales.add')} bind:open={panel} {dirty} onclose={reset}>
	<form id="sales-form" onsubmit={add}>
		<PanelSection title={t('sales.sectionWho')}>
			<Field label={t('sales.name')} bind:value={name} error={errors.name} />
			<Choice label={t('sales.kind')} options={kinds.map((k) => ({ id: k, label: t(`sales.kind.${k}`) }))} value={kind} onchange={(id) => (kind = id)} />
		</PanelSection>
		<PanelSection title={t('sales.sectionPrice')}>
			<Choice label={t('sales.ruleKind')} options={['percent', 'net'].map((k) => ({ id: k, label: t(`sales.ruleKind.${k}`) }))} value={ruleKind} onchange={(id) => (ruleKind = id)} />
			<FormGrid>
				{#if ruleKind === 'percent'}
					<Field label={t('sales.value')} inputmode="decimal" unit="%" bind:value error={errors.value} />
				{/if}
				<Field label={t('sales.commission')} inputmode="decimal" unit="%" bind:value={commission} error={errors.commission} />
			</FormGrid>
			{#if ruleKind === 'net'}<p class="hint">{t('sales.netHelp')}</p>{/if}
		</PanelSection>
		<PanelSection title={t('sales.effectTitle')}>
			{#if base <= 0}
				<p class="hint">{t('sales.effectNoPrice')}</p>
			{:else if preview}
				<p class="hint">{t('sales.effectBase', { date: formatDay(night), price: money(base) })}</p>
				<dl class="preview">
					<dt>{t('sales.col.guest')}</dt><dd>{money(preview.guest)}</dd>
					<dt>{t('sales.col.commission')}</dt><dd>{money(preview.commission)}</dd>
					<dt>{t('sales.col.kept')}</dt><dd>{money(preview.kept)}</dd>
				</dl>
			{:else}
				<p class="hint">{t('sales.effectHint')}</p>
			{/if}
		</PanelSection>
		<PanelSection title={t('sales.sectionLimit')}>
			<FormGrid>
				<Field label={t('sales.allotment')} inputmode="numeric" bind:value={allotment} />
			</FormGrid>
			<FormGrid>
				<Field label={t('sales.validFrom')} type="date" bind:value={validFrom} />
				<Field label={t('sales.validTo')} type="date" bind:value={validTo} />
			</FormGrid>
		</PanelSection>
	</form>
	{#snippet actions()}
		<Button type="submit" form="sales-form" disabled={busy}>{t('sales.save')}</Button>
	{/snippet}
</SidePanel>

<style>
	.control { display: flex; flex-direction: column; gap: var(--gap-tight); }
	.label { font: var(--font-label); color: var(--color-text-subtle); }
	#sales-form {
		display: flex;
		flex-direction: column;
		gap: var(--gap-section);
	}
	/* Below 640px a row stacks without its column headings, so the figure names itself. */
	.phone-label {
		display: none;
	}
	@media (width < 640px) {
		.phone-label {
			display: inline;
			color: var(--color-text-muted);
		}
	}
	.controls {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-4);
	}

	.strip {
		margin: 0;
		padding: var(--space-2) var(--space-3);
		border-radius: var(--radius-control);
		background: var(--color-status-info-bg);
		color: var(--color-status-info-fg);
	}

	.hint {
		margin: 0;
		color: var(--color-text-muted);
		font: var(--font-caption);
	}
	.preview {
		display: grid;
		grid-template-columns: 1fr auto;
		gap: var(--gap-tight) var(--gap-related);
		margin: 0;
	}
	.preview dd {
		margin: 0;
		text-align: end;
		font-variant-numeric: tabular-nums;
	}
</style>
