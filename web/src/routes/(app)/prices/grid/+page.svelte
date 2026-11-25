<script lang="ts">
	import { page } from '$app/state';
	import { api, errorText } from '#lib/api.ts';
	import { addDays, formatDay, rangeDays, weekday } from '#lib/booking/dates.ts';
	import { parseMoney } from '#lib/booking/money.ts';
	import { t } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import ChannelRow from '#lib/prices/ChannelRow.svelte';
	import {
		cellKey, changes, effect as effectOf, effectLine, groupRuns, plainMoney, rectangle, signedMoney, suggestionEffect,
		type Cell, type Row, type Suggestion
	} from '#lib/prices/grid.ts';
	import Button from '#lib/ui/Button.svelte';
	import Checkbox from '#lib/ui/Checkbox.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Field from '#lib/ui/Field.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import PanelSection from '#lib/ui/PanelSection.svelte';
	import Section from '#lib/ui/Section.svelte';
	import Segmented from '#lib/ui/Segmented.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';

	const DAYS = 14;
	const currency = $derived(session.currency);

	let view = $state(page.url.searchParams.get('view') === 'suggestions' ? 'suggestions' : 'grid');
	let from = $state(session.today);
	let rows = $state<Row[]>([]);
	let suggestions = $state<Suggestion[]>([]);
	let loaded = $state(false);
	let message = $state('');
	let busy = $state(false);

	// The selection is a set of "plan|date" keys; the anchor is where a drag or a shift-click starts.
	let selected = $state(new Set<string>());
	let anchor = $state<Cell | null>(null);
	let base = new Set<string>();
	let dragging = false;
	let open = $state(false);
	let price = $state('');

	const days = $derived(rangeDays(from, DAYS));
	const cents = $derived(parseMoney(price, currency));
	const fx = $derived(effectOf(rows, selected, cents));
	const line = $derived(effectLine(fx, cents, currency, t));
	const saveLabel = $derived(t(selected.size === 1 ? 'priceGrid.save.one' : 'priceGrid.save.many', { n: selected.size }));
	const isWeekend = (d: string) => [5, 6].includes(new Date(`${d}T00:00:00Z`).getUTCDay());

	async function load() {
		try {
			const [g, s] = await Promise.all([
				api.get<Row[]>(`/api/price-grid?from=${from}&to=${addDays(from, DAYS)}`),
				api.get<Suggestion[]>('/api/price-suggestions?days=30')
			]);
			rows = g;
			suggestions = s;
			checked = Object.fromEntries(groupRuns(s).map((x) => [x.key, true])); // every line starts checked
		} catch (e) {
			message = errorText(e);
		} finally {
			loaded = true;
		}
	}
	$effect(() => {
		from;
		load();
	});

	function move(n: number) {
		selected = new Set();
		from = addDays(from, n);
	}

	function down(e: PointerEvent, row: number, col: number) {
		if (e.button !== 0) return;
		const here = { row, col };
		// One room type at a time, so one price never lands on rooms that sell at very different prices.
		if (anchor && anchor.row !== row) selected = new Set();
		if (e.shiftKey && anchor && anchor.row === row) {
			selected = new Set([...selected, ...rectangle(rows, anchor, here)]);
			return;
		}
		if (e.pointerType === 'touch') {
			toggle(row, col);
			return;
		}
		anchor = here;
		dragging = true;
		base = e.ctrlKey || e.metaKey ? new Set(selected) : new Set();
		selected = new Set([...base, ...rectangle(rows, here, here)]);
	}
	function over(row: number, col: number) {
		if (dragging && anchor) selected = new Set([...base, ...rectangle(rows, anchor, { row: anchor.row, col })]);
	}
	function toggle(row: number, col: number) {
		const k = cellKey(rows[row].ratePlanId, rows[row].days[col].date);
		const next = new Set(anchor && anchor.row !== row ? [] : selected);
		if (!next.delete(k)) next.add(k);
		selected = next;
		anchor = { row, col };
	}
	const selectRow = (row: number) => {
		anchor = { row, col: 0 };
		selected = rectangle(rows, anchor, { row, col: DAYS - 1 });
	};
	// Fri and Sat of the room type last touched, or the first one.
	const weekendRow = $derived(anchor?.row ?? 0);
	function selectWeekends() {
		const r = rows[weekendRow];
		anchor = { row: weekendRow, col: 0 };
		selected = new Set(r.days.filter((d) => isWeekend(d.date)).map((d) => cellKey(r.ratePlanId, d.date)));
	}

	function openPanel() {
		price = '';
		message = '';
		open = true;
	}

	async function save(event: SubmitEvent) {
		event.preventDefault();
		if (!cents || fx.outside) return;
		busy = true;
		message = '';
		try {
			await api.put('/api/price-grid', { changes: changes(selected, cents) });
			toasts.show(t('priceGrid.saved', { nights: t(fx.nights === 1 ? 'priceGrid.nights.one' : 'priceGrid.nights.many', { n: fx.nights }) }));
			open = false;
			selected = new Set();
			await load();
		} catch (e) {
			message = errorText(e);
		} finally {
			busy = false;
		}
	}

	// Suggestions: one line per run of nights, all checked to start with.
	let checked = $state<Record<string, boolean>>({});
	const groups = $derived(groupRuns(suggestions));
	const picked = $derived(groups.filter((g) => checked[g.key]));
	const pickedNights = $derived(picked.flatMap((g) => g.nights));
	const limitRows = $derived(
		[...new Map(rows.map((r) => [r.roomTypeId, r])).values()].map((r) => ({
			type: r.roomType,
			none: r.floor === null && r.ceiling === null,
			floor: r.floor === null ? t('suggest.noLimit') : plainMoney(r.floor, currency),
			ceiling: r.ceiling === null ? t('suggest.noLimit') : plainMoney(r.ceiling, currency)
		}))
	);

	async function apply() {
		busy = true;
		message = '';
		try {
			await api.post('/api/price-suggestions/apply', { changes: pickedNights.map((s) => ({ ratePlanId: s.ratePlanId, date: s.date, price: s.price })) });
			toasts.show(t('suggest.applied', { nights: t(pickedNights.length === 1 ? 'priceGrid.nights.one' : 'priceGrid.nights.many', { n: pickedNights.length }) }));
			await load();
		} catch (e) {
			message = errorText(e);
		} finally {
			busy = false;
		}
	}

	const columns = [
		{ id: 'nights', label: t('suggest.colNights'), value: (g: ReturnType<typeof groupRuns>[number]) => g.roomType, priority: 'main' as const },
		{ id: 'price', label: t('suggest.colPrice'), value: (g: ReturnType<typeof groupRuns>[number]) => t('suggest.change', { now: plainMoney(g.current, currency), next: plainMoney(g.price, currency) }), priority: 'status' as const, align: 'end' as const },
		{ id: 'why', label: t('suggest.colWhy'), value: (g: ReturnType<typeof groupRuns>[number]) => g.reasons.join(' '), priority: 'detail' as const }
	];
</script>

<svelte:head><title>{t('priceGrid.title')} · {t('app.name')}</title></svelte:head>
<svelte:window onpointerup={() => (dragging = false)} />

<PageHeader title={t('priceGrid.title')} note={t('priceGrid.note')}>
	{#snippet primary()}
		{#if view === 'grid'}
			<Button icon="tag" disabled={selected.size === 0} onclick={openPanel}>{t('priceGrid.edit')}</Button>
		{:else}
			<Button icon="check" disabled={busy || picked.length === 0} onclick={apply}>{t('suggest.apply', { n: picked.length })}</Button>
		{/if}
	{/snippet}
</PageHeader>

<div class="stack">
	{#if message && !open}<p class="notice danger" role="alert">{message}</p>{/if}
	<ChannelRow problemsOnly />

	<Segmented
		options={[
			{ id: 'grid', label: t('priceGrid.viewGrid') },
			{ id: 'suggestions', label: t('priceGrid.viewSuggestions', { n: groups.length }) }
		]}
		bind:value={view}
	/>

	{#if loaded && rows.length === 0}
		<EmptyState title={t('priceGrid.title')} text={t('priceGrid.empty')}>
			{#snippet action()}<Button variant="secondary" href="/prices/plans">{t('priceGrid.emptyAction')}</Button>{/snippet}
		</EmptyState>
	{:else if view === 'grid'}
		<Section title={t('priceGrid.gridLabel')} note={t('priceGrid.help')}>
			{#snippet actions()}
				<Button variant="quiet" icon="left" onclick={() => move(-DAYS)}>{t('priceGrid.earlier')}</Button>
				<Button variant="quiet" onclick={() => (from = session.today)}>{t('priceGrid.today')}</Button>
				<Button variant="quiet" icon="right" onclick={() => move(DAYS)}>{t('priceGrid.later')}</Button>
			{/snippet}
			<div class="bar">
				<span role="status">{selected.size === 0 ? t('priceGrid.nothingSelected') : selected.size === 1 ? t('priceGrid.selectedOne') : t('priceGrid.selected', { n: selected.size })}</span>
				<Button variant="secondary" onclick={selectWeekends}>{t('priceGrid.weekends', { room: rows[weekendRow]?.roomType ?? '' })}</Button>
				<Button variant="quiet" disabled={selected.size === 0} onclick={() => (selected = new Set())}>{t('priceGrid.clear')}</Button>
			</div>
			<div class="scroll" tabindex="-1">
				<table aria-label={t('priceGrid.gridLabel')}>
					<thead>
						<tr>
							<th scope="col" class="corner"></th>
							{#each days as d (d)}
								<th scope="col" class:weekend={isWeekend(d)}>
									<div class="head"><span>{weekday(d)}</span><strong>{formatDay(d)}</strong></div>
								</th>
							{/each}
						</tr>
					</thead>
					<tbody>
						{#each rows as row, r (row.ratePlanId)}
							<tr>
								<th scope="row" class="corner">
									<button type="button" class="head name" aria-label={t('priceGrid.rowSelect', { name: `${row.roomType}, ${row.ratePlanName}` })} onclick={() => selectRow(r)}>
										<strong>{row.roomType}</strong><span>{row.ratePlanName}</span>
									</button>
								</th>
								{#each row.days as day, c (day.date)}
									{@const on = selected.has(cellKey(row.ratePlanId, day.date))}
									<td class:weekend={isWeekend(day.date)}>
										<button
											type="button"
											class="cell"
											class:on
											aria-pressed={on}
											aria-label={t('priceGrid.cell', { room: row.roomType, date: formatDay(day.date), price: day.price === null ? t('priceGrid.noPrice') : plainMoney(day.price, currency), sold: day.sold, total: day.total })}
											onpointerdown={(e) => down(e, r, c)}
											onpointerenter={() => over(r, c)}
											onclick={(e) => e.detail === 0 && toggle(r, c)}
										>
											<span class="p">{day.price === null ? t('priceGrid.noPrice') : plainMoney(day.price, currency)}</span>
											<span class="s">{day.closed ? t('priceGrid.closed') : `${day.sold}/${day.total}`}</span>
										</button>
									</td>
								{/each}
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
		</Section>
	{:else}
		<Section title={t('suggest.title')} note={t('suggest.guard')}>
			<ul class="limits">
				{#each limitRows as l (l.type)}
					<li>{l.none ? t('suggest.noLimits', { type: l.type }) : t('suggest.limits', { type: l.type, floor: l.floor, ceiling: l.ceiling })}</li>
				{/each}
			</ul>
			{#if groups.length === 0}
				<p class="muted">{t('suggest.none')}</p>
			{:else}
				<p class="effect" role="status">
					{picked.length === 0
						? t('suggest.effectNone')
						: t('suggest.effect', { checked: picked.length, total: groups.length, delta: suggestionEffect(pickedNights) === 0 ? t('priceGrid.effect.zero') : signedMoney(suggestionEffect(pickedNights), currency) })}
				</p>
				<div class="bar">
					<Button variant="quiet" onclick={() => (checked = Object.fromEntries(groups.map((g) => [g.key, true])))}>{t('suggest.checkAll')}</Button>
					<Button variant="quiet" onclick={() => (checked = {})}>{t('suggest.checkNone')}</Button>
				</div>
				<DataTable flush label={t('suggest.title')} rows={groups} {columns} rowKey={(g) => g.key}>
					{#snippet cell(g, column)}
						{#if column.id === 'nights'}
							<Checkbox
								label={g.nights.length === 1
									? t('suggest.rangeOne', { from: formatDay(g.from), roomType: g.roomType })
									: t('suggest.range', { from: formatDay(g.from), to: formatDay(g.to), roomType: g.roomType, count: g.nights.length })}
								bind:checked={checked[g.key]}
							/>
						{:else if column.id === 'why'}
							<ul class="reasons">
								{#each g.reasons as r (r)}<li>{r}</li>{/each}
							</ul>
							{#if g.held}
								<StatusBadge tone="warning">
									{t(g.held === 'max' ? 'suggest.heldMax' : 'suggest.heldMin', { limit: plainMoney(g.held === 'max' ? (g.nights[0].ceiling ?? g.price) : (g.nights[0].floor ?? g.price), currency) })}
								</StatusBadge>
							{/if}
						{:else}
							<strong>{column.value(g)}</strong>
						{/if}
					{/snippet}
				</DataTable>
			{/if}
		</Section>
	{/if}
</div>

<SidePanel title={t('priceGrid.panelTitle')} bind:open dirty={price.trim() !== ''}>
	<form id="grid-form" onsubmit={save}>
		<p class="effect first" role="status">{line}</p>
		<PanelSection title={t('priceGrid.sectionPrice')}>
			<Field label={t('priceGrid.price')} inputmode="decimal" bind:value={price} />
			<p class="muted">{t('priceGrid.priceHint')}</p>
			{#if fx.outside}
				<p class="notice danger" role="alert">
					{t(fx.outside.kind === 'max' ? 'priceGrid.outside.max' : 'priceGrid.outside.min', { type: fx.outside.type, limit: plainMoney(fx.outside.limit, currency) })}
				</p>
			{/if}
			{#if message}<p class="notice danger" role="alert">{message}</p>{/if}
		</PanelSection>
	</form>
	{#snippet actions()}
		{#if !cents}<small>{t('priceGrid.needPrice')}</small>{/if}
		<Button variant="quiet" onclick={() => (open = false)}>{t('common.cancel')}</Button>
		<Button type="submit" form="grid-form" disabled={busy || !cents || !!fx.outside}>{saveLabel}</Button>
	{/snippet}
</SidePanel>

<style>
	.stack {
		display: flex;
		flex-direction: column;
		gap: var(--gap-section);
	}
	p {
		margin: 0;
	}
	.muted,
	.limits {
		color: var(--color-text-muted);
	}
	.limits {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-wrap: wrap;
		gap: var(--gap-group);
		font: var(--font-label);
	}
	.effect {
		font: var(--font-body-strong);
	}
	.effect.first {
		padding: var(--space-3) var(--space-4);
		border-radius: var(--radius-md);
		background: var(--color-status-info-bg);
		color: var(--color-status-info-fg);
	}
	.bar {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--gap-related);
	}
	.bar [role='status'] {
		margin-inline-end: auto;
		font: var(--font-body-strong);
	}
	form {
		display: flex;
		flex-direction: column;
		gap: var(--gap-section);
	}
	.reasons {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
	}
	.scroll {
		overflow: auto;
		max-block-size: 70vh;
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-md);
	}
	table {
		border-collapse: separate;
		border-spacing: 0;
		inline-size: 100%;
		font: var(--font-body);
		user-select: none;
	}
	th,
	td {
		padding: 0;
		border-block-end: var(--border-width) solid var(--color-divider);
		border-inline-end: var(--border-width) solid var(--color-divider);
		background: var(--color-surface);
	}
	thead th {
		position: sticky;
		inset-block-start: 0;
		z-index: var(--layer-sticky);
		background: var(--color-surface-muted);
	}
	.corner {
		position: sticky;
		inset-inline-start: 0;
		z-index: var(--layer-sticky);
		min-inline-size: var(--price-name-col);
		background: var(--color-surface-muted);
		text-align: start;
	}
	thead .corner {
		z-index: var(--layer-corner);
	}
	.weekend {
		background: var(--color-surface-sunken);
	}
	.head {
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 0;
		inline-size: 100%;
		min-block-size: var(--control-height);
		padding: var(--space-1) var(--space-2);
		border: 0;
		background: transparent;
		color: inherit;
		font: var(--font-label);
		cursor: pointer;
	}
	.head.name {
		align-items: flex-start;
		min-inline-size: var(--price-name-col);
	}
	.head span {
		color: var(--color-text-subtle);
	}
	.cell {
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		inline-size: 100%;
		min-inline-size: var(--price-day-col);
		min-block-size: var(--control-height);
		padding: var(--space-1) var(--space-2);
		border: 0;
		background: transparent;
		color: var(--color-text);
		font: inherit;
		font-variant-numeric: tabular-nums;
		cursor: pointer;
	}
	.cell .s {
		font: var(--font-label);
		color: var(--color-text-muted);
	}
	.cell.on {
		background: var(--color-action-tint);
		box-shadow: inset 0 0 0 var(--border-width-strong) var(--color-action);
	}
	.head:focus-visible,
	.cell:focus-visible {
		outline: var(--border-width-strong) solid var(--color-focus);
		outline-offset: calc(-1 * var(--border-width-strong));
	}
</style>
