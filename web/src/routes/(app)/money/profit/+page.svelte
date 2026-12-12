<script lang="ts">
	import { numberFormat } from '#lib/format.ts';
	import { api, ApiError, errorText } from '#lib/api.ts';
	import { formatDay } from '#lib/booking/dates.ts';
	import { currencySymbol, formatMoney, groupedAmount, liveAmount, parseMoney, plainAmount } from '#lib/booking/money.ts';
	import { dateFormat } from '#lib/format.ts';
	import { t } from '#lib/i18n.ts';
	import { barShare, changeOf, periodRange, sameDaysLastYear, type Kind } from '#lib/profit/profit.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Field from '#lib/ui/Field.svelte';
	import FormGrid from '#lib/ui/FormGrid.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import PanelSection from '#lib/ui/PanelSection.svelte';
	import Section from '#lib/ui/Section.svelte';
	import Segmented from '#lib/ui/Segmented.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import StatTile from '#lib/ui/StatTile.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';

	type Staff = { userId: string; name: string; minutes: number; rate: number; amount: number };
	type Fixed = { name: string; monthly: number; amount: number; days: number };
	type Figures = {
		revenue: number; commission: number; discounts: number; kept: number; staff: number; roomCosts: number; extrasCost: number;
		gross: number; fixed: number; profit: number; hasStaff: boolean; occupiedNights: number; availableNights: number;
		staffRows?: Staff[]; fixedRows?: Fixed[];
	};
	type Report = { from: string; to: string; estimate: boolean; missing: string[]; targetBp: number; current: Figures; last: Figures | null; costPerRoomSold: number; profitPerRoomHave: number };
	type Setup = {
		staffTargetBp: number; extrasCostBp: number;
		roomCosts: { roomTypeId: string; name: string; cost: number }[];
		payRates: { userId: string; name: string; rate: number }[];
		fixedCosts: { name: string; monthly: number }[];
	};
	type Month = { month: string; revenue: number; profit: number; estimate: boolean; hasStaff: boolean };
	type Row = { id: string; label: string; amount: number; last?: number; bold?: boolean; negative?: boolean; noData?: boolean };

	const currency = $derived(session.currency);
	const money = (n: number) => formatMoney(n, currency);
	const kinds: Kind[] = ['day', 'week', 'month', 'quarter', 'year'];
	const percent = numberFormat({ style: 'percent', maximumFractionDigits: 1 });
	const signed = (n: number) => (n > 0 ? '+' : n < 0 ? '-' : '') + money(Math.abs(n));

	let kind = $state<Kind>('month');
	let report = $state<Report | null>(null);
	let setup = $state<Setup | null>(null);
	let months = $state<Month[]>([]);
	let message = $state('');
	let noAccess = $state(false);
	let panel = $state(false);
	let opened = $state<Row | null>(null);
	let busy = $state(false);

	const range = $derived(periodRange(kind, session.today));
	const lastRange = $derived(sameDaysLastYear(range));
	// the API names each missing input in English
	const missingText = (m: string) => {
		const [, kind, name] = /^(Room cost|Pay rate) for (.+)$/.exec(m) ?? [];
		if (kind) return t(kind === 'Room cost' ? 'profit.missingRoom' : 'profit.missingRate', { name });
		return t(m === 'Staff hours' ? 'profit.missingHours' : 'profit.missingFixed');
	};
	const lastYearLabel = $derived(lastRange.to.slice(0, 4));

	async function load() {
		message = '';
		try {
			const q = `from=${range.from}&to=${range.to}`;
			[report, setup, months] = await Promise.all([
				api.get<Report>(`/api/profit/report?${q}`),
				api.get<Setup>('/api/profit/setup'),
				api.get<Month[]>('/api/profit/forecast?months=6')
			]);
		} catch (e) {
			noAccess = e instanceof ApiError && e.status === 403;
			message = errorText(e);
		}
	}

	$effect(() => {
		void range.from;
		void load();
	});

	const empty = $derived(!!setup && !setup.fixedCosts.length && !setup.payRates.some((p) => p.rate > 0));
	const cur = $derived(report?.current);
	const last = $derived(report?.last ?? undefined);
	const staffBp = $derived(cur && cur.revenue > 0 ? Math.round((cur.staff * 10000) / cur.revenue) : 0);
	const share = (n: number) => (cur && cur.revenue > 0 ? percent.format(n / cur.revenue) : '–');
	const changeText = (now: number, before: number | undefined) => {
		const c = changeOf(now, before);
		return c ? signed(c.diff) + (c.pct === null ? '' : ` (${c.pct > 0 ? '+' : ''}${percent.format(c.pct)})`) : '';
	};
	const lacking = $derived(months.filter((m) => !m.hasStaff).length);
	const noData = $derived(!last?.hasStaff);

	const rows = $derived<Row[]>(
		cur
			? [
					{ id: 'revenue', label: t('profit.row.revenue'), amount: cur.revenue, last: last?.revenue },
					{ id: 'commission', label: t('profit.row.commission'), amount: cur.commission, last: last?.commission, negative: true },
					{ id: 'discounts', label: t('profit.row.discounts'), amount: cur.discounts, last: last?.discounts, negative: true },
					{ id: 'kept', label: t('profit.row.kept'), amount: cur.kept, last: last?.kept, bold: true },
					{ id: 'staff', label: t('profit.row.staff'), amount: cur.staff, last: last?.staff, negative: true, noData: !!last && noData },
					{ id: 'roomCosts', label: t('profit.row.rooms', { n: cur.occupiedNights }), amount: cur.roomCosts, last: last?.roomCosts, negative: true },
					{ id: 'extrasCost', label: t('profit.row.extras'), amount: cur.extrasCost, last: last?.extrasCost, negative: true },
					{ id: 'gross', label: t('profit.row.gross'), amount: cur.gross, last: last?.gross, bold: true, noData: !!last && noData },
					{ id: 'fixed', label: t('profit.row.fixed'), amount: cur.fixed, last: last?.fixed, negative: true },
					{ id: 'profit', label: t('profit.row.profit'), amount: cur.profit, last: last?.profit, bold: true, noData: !!last && noData }
				]
			: []
	);
	const shown = (r: Row) => (r.negative && r.amount > 0 ? money(-r.amount) : money(r.amount));

	const columns = [
		{ id: 'line', label: t('profit.col.line'), value: (r: Row) => r.label, priority: 'main' as const },
		{ id: 'amount', label: t('profit.col.amount'), value: shown, priority: 'status' as const, align: 'end' as const },
		{ id: 'share', label: t('profit.col.share'), value: (r: Row) => share(r.amount), priority: 'extra' as const, align: 'end' as const },
		{ id: 'last', label: t('profit.col.last'), value: (r: Row) => (r.noData ? t('profit.noData') : r.last === undefined ? t('profit.noData') : r.negative && r.last > 0 ? money(-r.last) : money(r.last)), priority: 'extra' as const, align: 'end' as const },
		{ id: 'change', label: t('profit.col.change'), value: (r: Row) => (r.noData ? '' : changeText(r.amount, r.last)), priority: 'extra' as const, align: 'end' as const }
	];

	const forecastColumns = [
		{ id: 'month', label: t('profit.col.month'), value: (m: Month) => dateFormat({ month: 'long', year: 'numeric', timeZone: 'UTC' }).format(new Date(`${m.month}-01`)), priority: 'main' as const },
		{ id: 'revenue', label: t('profit.row.revenue'), value: (m: Month) => money(m.revenue), priority: 'status' as const, align: 'end' as const },
		{ id: 'profit', label: t('profit.row.profit'), value: (m: Month) => (m.hasStaff ? money(m.profit) : '-'), priority: 'detail' as const, align: 'end' as const }
	];

	// the setup form: text as people type it
	const toBp = (s: string) => {
		const m = /^(\d{1,3})(?:[.,](\d{1,2}))?$/.exec(s.trim());
		const bp = m ? Number(m[1]) * 100 + Number((m[2] ?? '0').padEnd(2, '0')) : NaN;
		return bp <= 10000 ? bp : null;
	};
	const bpText = (bp: number) => String(bp / 100);
	const amount = (n: number) => (n > 0 ? groupedAmount(n, currency) : '');
	let target = $state('');
	let extrasPct = $state('');
	let roomText = $state<string[]>([]);
	let rateText = $state<string[]>([]);
	let fixedRows = $state<{ name: string; monthly: string }[]>([]);
	let errors = $state<Record<string, string>>({});

	function openPanel() {
		if (!setup) return;
		target = setup.staffTargetBp ? bpText(setup.staffTargetBp) : '';
		extrasPct = setup.extrasCostBp ? bpText(setup.extrasCostBp) : '';
		roomText = setup.roomCosts.map((c) => amount(c.cost));
		rateText = setup.payRates.map((p) => amount(p.rate));
		fixedRows = setup.fixedCosts.map((f) => ({ name: f.name, monthly: amount(f.monthly) }));
		errors = {};
		panel = true;
	}

	async function save(event: SubmitEvent) {
		event.preventDefault();
		if (!setup) return;
		const e: Record<string, string> = {};
		const tb = target.trim() ? toBp(target) : 0;
		const eb = extrasPct.trim() ? toBp(extrasPct) : 0;
		if (tb === null) e.target = t('profit.badPercent');
		if (eb === null) e.extras = t('profit.badPercent');
		const cost = (s: string) => (s.trim() ? parseMoney(s, currency) : 0);
		roomText.forEach((s, i) => cost(s) === null && (e[`room${i}`] = t('profit.badAmount')));
		rateText.forEach((s, i) => cost(s) === null && (e[`rate${i}`] = t('profit.badAmount')));
		fixedRows.forEach((f, i) => {
			if (!f.name.trim()) e[`fname${i}`] = t('profit.needName');
			if (cost(f.monthly) === null) e[`fmonthly${i}`] = t('profit.badAmount');
		});
		errors = e;
		if (Object.keys(e).length) return;
		busy = true;
		try {
			setup = await api.put<Setup>('/api/profit/setup', {
				staffTargetBp: tb,
				extrasCostBp: eb,
				roomCosts: setup.roomCosts.map((c, i) => ({ roomTypeId: c.roomTypeId, cost: cost(roomText[i]) })),
				payRates: setup.payRates.map((p, i) => ({ userId: p.userId, rate: cost(rateText[i]) })),
				fixedCosts: fixedRows.map((f) => ({ name: f.name.trim(), monthly: cost(f.monthly) }))
			});
			panel = false;
			toasts.show(t('profit.saved'));
			await load();
		} catch (err) {
			message = errorText(err);
		} finally {
			busy = false;
		}
	}

	function exportCsv() {
		const lines = [['line', 'amount', 'share'], ...rows.map((r) => [r.label, plainAmount(r.negative ? -r.amount : r.amount, currency), share(r.amount)])];
		const link = document.createElement('a');
		link.href = URL.createObjectURL(new Blob([lines.map((l) => l.map((c) => `"${c.replaceAll('"', '""')}"`).join(',')).join('\n')], { type: 'text/csv;charset=utf-8' }));
		link.download = `profit-${range.from}-to-${range.to}.csv`;
		link.click();
		URL.revokeObjectURL(link.href);
	}

	const hours = (m: number) => `${(m / 60).toFixed(1)} h`;
</script>

<svelte:head><title>{t('profit.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('profit.title')} note={t('profit.note', { currency })}>
	{#snippet secondary()}
		{#if report && !empty}<Button variant="secondary" onclick={exportCsv}>{t('profit.export')}</Button>{/if}
	{/snippet}
	{#snippet primary()}
		{#if setup && !empty}<Button variant="secondary" onclick={openPanel}>{t('profit.editCosts')}</Button>{/if}
	{/snippet}
</PageHeader>

{#if noAccess}
	<EmptyState title={t('profit.noAccessTitle')} text={t('profit.noAccess')} />
{:else}
	<LoadState loaded={!!report && !!setup} {message} what={t('profit.title')} onretry={load} />
	{#if report && setup && cur}
		<div class="stack">
			<div class="period">
				<Segmented options={kinds.map((k) => ({ id: k, label: t(`profit.kind.${k}`) }))} value={kind} onchange={(id) => (kind = id as Kind)} />
				<p class="hint">
					{t('profit.vs', { from: formatDay(range.from), to: formatDay(range.to), last: lastYearLabel })}
					{#if kind === 'day' || kind === 'week'}{t('profit.spreadByDays')}{/if}
				</p>
			</div>

			{#if empty}
				<EmptyState title={t('profit.emptyTitle')} text={t('profit.empty')}>
					{#snippet action()}<Button onclick={openPanel}>{t('profit.addCosts')}</Button>{/snippet}
				</EmptyState>
			{:else}
				{#if report.missing.length}
					<p class="notice" role="status">
						<StatusBadge tone="warning">{t('profit.estimate')}</StatusBadge>
						{t('profit.missing', { list: report.missing.map(missingText).join(', ') })}
					</p>
				{/if}
				<div class="tiles" data-three="true">
					<StatTile
						label={t('profit.tile.profit')}
						value={money(cur.profit)}
						note={(last?.hasStaff ? t('profit.vsLast', { change: changeText(cur.profit, last.profit), last: money(last.profit) }) + ' · ' : last ? t('profit.noLastHours') + ' · ' : '') + t('profit.ofRevenue', { pct: share(cur.profit) })}
						tone={cur.profit >= 0 ? 'up' : 'down'}
					/>
					<StatTile label={t('profit.tile.perSold')} value={money(report.costPerRoomSold)} note={t('profit.tile.perSoldNote')} />
					<StatTile label={t('profit.tile.perHave')} value={money(report.profitPerRoomHave)} note={t('profit.tile.perHaveNote')} />
				</div>

				<Section title={t('profit.staffTitle')}>
					{#if cur.hasStaff && cur.revenue > 0}
						<div class="bar" role="img" aria-label={t('profit.staffText', { amount: money(cur.staff), pct: share(cur.staff) })}>
							<span class="fill" style="inline-size: {barShare(staffBp, 4000) * 100}%"></span>
							{#if report.targetBp > 0}
								<span class="tick" style="inset-inline-start: {barShare(report.targetBp, 4000) * 100}%"></span>
							{/if}
						</div>
						<div class="scale" aria-hidden="true">
							<span>0</span>
							{#if report.targetBp > 0}<span class="target" style="inset-inline-start: {barShare(report.targetBp, 4000) * 100}%">{t('profit.target', { pct: percent.format(report.targetBp / 10000) })}</span>{/if}
							<span class="end">40%</span>
						</div>
						<p>{t('profit.staffText', { amount: money(cur.staff), pct: share(cur.staff) })}</p>
					{:else}
						<p class="hint">{t('profit.noStaff')}</p>
					{/if}
					<details class="info"><summary>{t('profit.staffInfoLabel')}</summary><p class="hint">{t('profit.staffInfo')}</p></details>
				</Section>

				<Section title={t('profit.statement')}>
					<DataTable label={t('profit.statement')} {rows} {columns} rowKey={(r) => r.id} onopen={(r) => (opened = r)} marked={opened?.id ?? ''}>
						{#snippet cell(r, column)}
							{#if r.bold}<strong>{column.value(r)}</strong>{:else}{column.value(r)}{/if}
						{/snippet}
					</DataTable>
				</Section>

				<Section title={t('profit.trend')} note={t('profit.trendNote')}>
					<DataTable label={t('profit.trend')} rows={months} columns={forecastColumns} rowKey={(m) => m.month}>
						{#snippet cell(m, column)}{column.value(m)}{#if column.id === 'month' && m.estimate}{' '}<StatusBadge tone="warning">{t('profit.estimate')}</StatusBadge>{/if}{/snippet}
					</DataTable>
						{#if lacking}<p class="hint">{t(lacking === 1 ? 'profit.needsStaffOne' : 'profit.needsStaffMany', { n: lacking })}</p>{/if}
				</Section>
			{/if}
		</div>
	{/if}
{/if}

{#if opened && cur}
	<SidePanel title={opened.label} open={true} onclose={() => (opened = null)}>
		<p class="hint">{t(`profit.source.${opened.id}`)}</p>
		{#if opened.id === 'staff'}
			{#if cur.staffRows?.length}
				<PanelSection title={t('profit.parts')}>
					<dl class="parts">
						{#each cur.staffRows as s (s.userId)}
							<dt>{s.name}</dt>
							<dd>{hours(s.minutes)} × {s.rate ? money(s.rate) : t('profit.noRate')} = {money(s.amount)}</dd>
						{/each}
					</dl>
				</PanelSection>
			{/if}
		{:else if opened.id === 'fixed'}
			{#if cur.fixedRows?.length}
				<PanelSection title={t('profit.parts')}>
					<dl class="parts">
						{#each cur.fixedRows as f (f.name)}
							<dt>{f.name}</dt>
							<dd>{t('profit.fixedPart', { days: f.days, monthly: money(f.monthly), amount: money(f.amount) })}</dd>
						{/each}
					</dl>
				</PanelSection>
			{/if}
		{/if}
		{#snippet actions()}
			{#if opened?.id === 'staff' || opened?.id === 'fixed' || opened?.id === 'roomCosts'}<Button variant="secondary" onclick={() => { opened = null; openPanel(); }}>{t('profit.editCosts')}</Button>{/if}
		{/snippet}
	</SidePanel>
{/if}

<SidePanel title={t('profit.setupTitle')} bind:open={panel}>
	<!-- the text arrays are filled by openPanel, so the form exists only while the panel is open -->
	<form id="profit-form" onsubmit={save}>
		{#if panel}
		<PanelSection title={t('profit.sectionStaff')}>
			<Field label={t('profit.targetField')} inputmode="decimal" unit="%" bind:value={target} error={errors.target} />
			{@const people = setup?.payRates ?? []}
			<details open={people.length <= 4 || rateText.some(Boolean)}>
				<summary>{t('profit.rateSummary', { n: people.length })}</summary>
			{#each people as p, i (p.userId)}
				<Field label={t('profit.rateFor', { name: p.name })} inputmode="decimal" unit={currencySymbol(currency)} format={(v) => liveAmount(v, currency)} bind:value={rateText[i]} error={errors[`rate${i}`]} />
			{/each}
			</details>
			<p class="hint">{t('profit.rateHint')}</p>
		</PanelSection>
		<PanelSection title={t('profit.sectionRooms')}>
			{#each setup?.roomCosts ?? [] as c, i (c.roomTypeId)}
				<Field label={t('profit.costFor', { name: c.name })} inputmode="decimal" unit={currencySymbol(currency)} format={(v) => liveAmount(v, currency)} bind:value={roomText[i]} error={errors[`room${i}`]} />
			{/each}
			<Field label={t('profit.extrasField')} inputmode="decimal" unit="%" bind:value={extrasPct} error={errors.extras} />
		</PanelSection>
		<PanelSection title={t('profit.sectionFixed')}>
			{#each fixedRows as f, i (i)}
				<FormGrid>
					<Field label={t('profit.fixedName')} bind:value={f.name} error={errors[`fname${i}`]} />
					<Field label={t('profit.fixedMonthly')} inputmode="decimal" unit={currencySymbol(currency)} format={(v) => liveAmount(v, currency)} bind:value={f.monthly} error={errors[`fmonthly${i}`]} />
				</FormGrid>
				<div><Button variant="quiet" onclick={() => fixedRows.splice(i, 1)}>{t('profit.fixedRemoveShort')}<span class="visually-hidden"> {f.name || String(i + 1)}</span></Button></div>
			{/each}
			<div><Button variant="secondary" onclick={() => fixedRows.push({ name: '', monthly: '' })}>{t('profit.fixedAdd')}</Button></div>
		</PanelSection>
		{/if}
	</form>
	{#snippet actions()}
		<Button type="submit" form="profit-form" disabled={busy}>{t('profit.save')}</Button>
	{/snippet}
</SidePanel>

<style>
	.stack, #profit-form {
		display: flex;
		flex-direction: column;
		gap: var(--gap-section);
	}
	.period {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--gap-related);
	}
	.hint, .notice {
		margin: 0;
		color: var(--color-text-muted);
		font: var(--font-caption);
	}
	.notice {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--gap-related);
	}
	.tiles {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(100%, var(--tile-min-width)), 1fr));
		gap: var(--gap-group);
	}
	.bar {
		position: relative;
		block-size: var(--space-3);
		border-radius: var(--radius-control);
		background: var(--color-surface-muted);
	}
	.fill {
		position: absolute;
		inset-block: 0;
		inset-inline-start: 0;
		border-radius: var(--radius-control);
		background: var(--color-text);
	}
	.tick {
		position: absolute;
		inset-block: calc(-1 * var(--space-1));
		inline-size: var(--border-width-strong);
		background: var(--color-text);
	}
	/* The scale sits above the tick in right to left too, because it uses logical offsets. */
	.scale {
		position: relative;
		display: flex;
		justify-content: space-between;
		color: var(--color-text-muted);
		font: var(--font-label);
		min-block-size: var(--space-4);
	}
	.target {
		position: absolute;
		transform: translateX(-50%);
		white-space: nowrap;
	}
	:global([dir='rtl']) .target {
		transform: translateX(50%);
	}
	.info summary {
		cursor: pointer;
		color: var(--color-text-muted);
		font: var(--font-caption);
	}
	.parts {
		display: grid;
		grid-template-columns: 1fr auto;
		gap: var(--gap-tight);
		margin: 0;
	}
	.parts dd {
		margin: 0;
		text-align: end;
		font-variant-numeric: tabular-nums;
	}
	p {
		margin: 0;
	}
	/* two tiles to a row on a tablet: an odd last tile takes the whole row, never sits alone */
	@media (640px <= width < 1024px) {
		.tiles > :global(:last-child:nth-child(odd)) {
			grid-column: 1 / -1;
		}
	}
</style>
