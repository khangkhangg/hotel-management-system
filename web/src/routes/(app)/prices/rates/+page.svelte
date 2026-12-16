<script lang="ts">
	import { engineText } from '#lib/prices/engineText.ts';
	import { onMount } from 'svelte';
	import { api, ApiError, errorText } from '#lib/api.ts';
	import { addDays, formatDay, rangeDays, weekday, daysBetween } from '#lib/booking/dates.ts';
	import { currencySymbol, groupedAmount, liveAmount, parseMoney } from '#lib/booking/money.ts';
	import { t } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import {
		MAX_NIGHT_PRICE, cellKey, changes, hotelTotals, leftEffect, plainMoney, rectangle, signedMoney,
		type Cell, type Row, type Suggestion
	} from '#lib/prices/grid.ts';
	import ChannelRow from '#lib/prices/ChannelRow.svelte';
	import { changedText } from '#lib/housekeeping/changed.ts';
	import Button from '#lib/ui/Button.svelte';
	import Checkbox from '#lib/ui/Checkbox.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Field from '#lib/ui/Field.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import PanelSection from '#lib/ui/PanelSection.svelte';
	import Section from '#lib/ui/Section.svelte';
	import Segmented from '#lib/ui/Segmented.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';

	const WINDOW = 30; // nights loaded; the grid shows the first 14 (7 on a tablet), the list all 30
	const currency = $derived(session.currency);
	const money = (n: number) => plainMoney(n, currency);
	const heldBadge = (h: string) => (h === 'lowest' ? 'ratesScr.heldLowest' : h === 'min' ? 'ratesScr.belowFloor' : 'ratesScr.aboveCeiling');
	const heldLine = (h: string) => (h === 'lowest' ? 'ratesScr.heldLowest' : h === 'min' ? 'ratesScr.heldFloor' : 'ratesScr.heldCeiling');
	const dayLabel = (d: string) => `${weekday(d)} ${formatDay(d)}`;
	const isWeekend = (d: string) => [5, 6].includes(new Date(`${d}T00:00:00Z`).getUTCDay());

	let rows = $state<Row[]>([]);
	let sugs = $state<Suggestion[]>([]);
	// Nights whose price the owner set by hand: a suggestion for them is not offered again.
	let own = $state(new Set<string>());
	let queued = $state(0);
	const liveSugs = $derived(sugs.filter((s) => s.price !== s.current && !own.has(cellKey(s.ratePlanId, s.date)))); // a night that would not change is not a suggestion
	let from = $state(session.today);
	let loaded = $state(false);
	let message = $state(''); // a refused save, shown in its panel
	let loadError = $state('');
	let busy = $state(false);
	let overrideReason = $state('');
	const canOverride = $derived(session.effectiveRole === 'owner' || session.effectiveRole === 'manager'); // the server holds the same rule
	const reasonBad = $derived(overrideReason.trim() === '' || overrideReason.length > 300);
	let view = $state<'grid' | 'list'>('grid');
	let listType = $state(new URLSearchParams(location.search).get('type') ?? ''); // "Set prices" on a room type arrives with it
	let narrow = $state(false); // tablet: 7 nights
	let phone = $state(false); // phone: list only

	// Selection: a set of "plan|date" keys. A drag or Shift-click selects a block; a plain click opens the night.
	let selected = $state(new Set<string>());
	let anchor = $state<Cell | null>(null);
	let dragging = false;
	let dragMoved = false;

	let setOpen = $state(false);
	let typePrice = $state<Record<string, string>>({});
	let nightOpen = $state(false);
	let night = $state<Cell | null>(null);
	let nightPrice = $state('');
	let nightClosed = $state(false);
	let nightMin = $state('1');
	let setClosed = $state(false);
	let setMin = $state('');

	let gridW = $state(0);
	let scrollEl = $state<HTMLElement>();
	$effect(() => {
		if (!scrollEl) return;
		const measure = () => (gridW = scrollEl!.clientWidth);
		measure();
		addEventListener('resize', measure);
		return () => removeEventListener('resize', measure);
	});
	const shown = $derived(gridW ? Math.max(3, Math.min(14, Math.floor((gridW - 160) / 96))) : narrow ? 7 : 14); // as many nights as fit without the grid scrolling sideways
	const days = $derived(rangeDays(from, shown));
	const listMode = $derived(phone || view === 'list');
	const step = $derived(listMode ? WINDOW : shown);
	const roomTypes = $derived([...new Set(rows.map((r) => r.roomType))]);
	const sugByKey = $derived(new Map(liveSugs.map((s) => [cellKey(s.ratePlanId, s.date), s])));

	async function load() {
		try {
			message = ''; loadError = '';
			const span = daysBetween(session.today, from) + WINDOW;
			const [r, s, q] = await Promise.all([
				api.get<Row[]>(`/api/price-grid?from=${from}&to=${addDays(from, WINDOW)}`),
				api.get<Suggestion[]>(`/api/price-suggestions?days=${Math.min(120, Math.max(1, span))}`).catch(() => [] as Suggestion[]),
				// the same open list as the Suggestions page and the menu badge
				api.get<unknown[]>('/api/suggestions').then((l) => l.length, () => 0)
			]);
			rows = r;
			sugs = s;
			queued = q;
			if (!roomTypes.includes(listType)) listType = roomTypes[0] ?? '';
			typePrice = Object.fromEntries(roomTypes.map((x) => [x, '']));
			loaded = true;
		} catch (e) {
			loadError = errorText(e);
		}
	}

	onMount(() => {
		try { view = localStorage.getItem('rates.view') === 'list' ? 'list' : 'grid'; } catch { /* the choice is only a convenience */ }
		const a = matchMedia('(max-width: 800px)');
		const b = matchMedia('(max-width: 600px)');
		const sync = () => { narrow = a.matches; phone = b.matches; };
		sync();
		a.addEventListener('change', sync);
		b.addEventListener('change', sync);
		return () => { a.removeEventListener('change', sync); b.removeEventListener('change', sync); };
	});
	$effect(() => { from; load(); });

	function setView(v: string) {
		view = v === 'list' ? 'list' : 'grid';
		try { localStorage.setItem('rates.view', view); } catch { /* not remembered */ }
	}
	const move = (n: number) => { selected = new Set(); from = addDays(from, n); };

	function down(e: PointerEvent, row: number, col: number) {
		if (e.button !== 0 || e.shiftKey || e.ctrlKey || e.metaKey || e.pointerType === 'touch') return;
		anchor = { row, col };
		dragging = true;
		dragMoved = false;
	}
	function over(row: number, col: number) {
		if (!dragging || !anchor || (anchor.row === row && anchor.col === col)) return;
		dragMoved = true;
		selected = rectangle(rows, anchor, { row, col });
	}
	function click(e: MouseEvent, row: number, col: number) {
		if (dragMoved) { dragMoved = false; return; }
		if (e.shiftKey && anchor) { selected = rectangle(rows, anchor, { row, col }); return; }
		if (e.ctrlKey || e.metaKey) {
			const k = cellKey(rows[row].ratePlanId, rows[row].days[col].date);
			const next = new Set(selected);
			if (!next.delete(k)) next.add(k);
			selected = next;
			anchor = { row, col };
			return;
		}
		anchor = { row, col };
		selected = new Set();
		openNight(row, col);
	}
	function selectWeekends() {
		selected = new Set(rows.flatMap((r) => r.days.slice(0, shown).filter((d) => isWeekend(d.date)).map((d) => cellKey(r.ratePlanId, d.date))));
	}

	const selDates = $derived([...new Set([...selected].map((k) => k.split('|')[1]))].sort());
	const selRows = $derived(rows.filter((r) => selDates.some((d) => selected.has(cellKey(r.ratePlanId, d)))));
	const selTypes = $derived([...new Set(selRows.map((r) => r.roomType))]);
	const typeCents = $derived(Object.fromEntries(selTypes.map((x) => [x, typePrice[x]?.trim() ? parseMoney(typePrice[x], currency) : null])));
	const badPrice = $derived(selTypes.some((x) => typePrice[x]?.trim() && typeCents[x] === null));
	const tooBigPrice = $derived(selTypes.some((x) => (typeCents[x] ?? 0) > MAX_NIGHT_PRICE));
	const outside = $derived(selRows.map((r) => {
		const c = typeCents[r.roomType];
		if (c === null || c === undefined) return null;
		if (r.ceiling !== null && c > r.ceiling) return { type: r.roomType, kind: 'max', limit: r.ceiling };
		if (r.floor !== null && c < r.floor) return { type: r.roomType, kind: 'min', limit: r.floor };
		return null;
	}).find(Boolean) ?? null);
	const anyPrice = $derived(selTypes.some((x) => typeCents[x] !== null));
	const minOf = (v: string) => (v.trim() === '' ? null : Number(v));
	const validMin = (n: number | null) => n === null || (Number.isInteger(n) && n >= 1 && n <= 30);
	const badMin = $derived(!validMin(minOf(setMin)));
	const badNightMin = $derived(minOf(nightMin) === null || !validMin(minOf(nightMin)));
	const anySet = $derived(anyPrice || setClosed || minOf(setMin) !== null);

	// A longer stretch than the grid shows: both dates, one year at most (the server's limit per save is 400 changes, sent in parts).
	let rangeFrom = $state('');
	let rangeTo = $state('');
	const rangeNights = $derived(rangeFrom && rangeTo ? daysBetween(rangeFrom, rangeTo) + 1 : 0);
	const badRange = $derived((rangeFrom !== '' || rangeTo !== '') && (rangeNights < 1 || rangeNights > 366));
	const badAmount = (text: string) => (/^\s*0+([.,]0*)?\s*$/.test(text) ? t('priceGrid.zeroAmount') : t('priceGrid.badAmount', { example: nDay?.price ? groupedAmount(nDay.price, currency) : groupedAmount(10000, currency) }));
	const tidy = (x: string) => {
		const cents = parseMoney(typePrice[x] ?? '', currency);
		if (cents !== null) typePrice[x] = groupedAmount(cents, currency);
	};

	function openSet() {
		rangeFrom = '';
		rangeTo = '';
		if (selected.size === 0) selected = new Set(rows.flatMap((r) => r.days.slice(0, shown).map((d) => cellKey(r.ratePlanId, d.date))));
		typePrice = Object.fromEntries(roomTypes.map((x) => [x, '']));
		message = '';
		setClosed = false;
		setMin = '';
		setOpen = true;
	}
	const nowPrice = (type: string) => {
		const r = selRows.find((x) => x.roomType === type);
		const p = r?.days.find((d) => selDates.includes(d.date))?.price;
		return p == null ? '' : money(p);
	};
	const limitLines = $derived(selTypes.flatMap((x) => {
		const r = selRows.find((y) => y.roomType === x);
		return [
			...(r && (r.floor !== null || r.ceiling !== null)
				? [t('ratesScr.limitLine', { type: x, floor: r.floor === null ? '-' : money(r.floor), ceiling: r.ceiling === null ? '-' : money(r.ceiling) })]
				: []),
			...(r && r.lowest != null ? [t('ratesScr.lowestLine', { plan: r.ratePlanName, price: money(r.lowest) })] : [])
		];
	}));

	// the night as this screen shows it, so the server can refuse a save over somebody else's
	const seen = (d: Row['days'][number]) => ({ price: d.price, closed: d.closed, minStay: d.minStay });
	async function refused(e: unknown, sent: { ratePlanId: string; price: number }[]) {
		const lost = changedText(e, true);
		// the server names the lowest price as a bare number, so the screen says it with the currency
		const low = e instanceof ApiError && e.code === 'below_lowest' ? sent.map((c) => rows.find((r) => r.ratePlanId === c.ratePlanId)).find((r, i) => r?.lowest != null && sent[i].price < r.lowest)?.lowest : null;
		if (!lost) return void (message = low != null ? t('ratesScr.belowLowest', { price: money(low) }) : errorText(e));
		const typed = typePrice;
		await load();
		typePrice = typed;
		message = lost;
	}

	async function saveSet(event: SubmitEvent) {
		event.preventDefault();
		if (busy || badPrice || tooBigPrice || badMin || badRange || (outside && (!canOverride || reasonBad)) || !anySet) return;
		busy = true;
		message = '';
		let sent: { ratePlanId: string; price: number }[] = [];
		try {
			const min = minOf(setMin);
			// a night keeps its own price unless a new one is typed for its room type
			const cells = rangeNights
				? rows.filter((r) => selTypes.includes(r.roomType)).flatMap((r) => rangeDays(rangeFrom, rangeNights).map((date) => ({ ratePlanId: r.ratePlanId, date, price: 0 })))
				: changes(selected, 0);
			const list = cells.flatMap((c) => {
				const row = rows.find((r) => r.ratePlanId === c.ratePlanId)!;
				const day = row.days.find((d) => d.date === c.date); // a night past the loaded ones has none: nothing to compare with
				const price = typeCents[row.roomType] ?? day?.price ?? null;
				return price === null ? [] : [{ ...c, price, ...(setClosed ? { closed: true } : {}), ...(min !== null ? { minStay: min } : {}), ...(day ? { expected: seen(day) } : {}) }];
			});
			sent = list;
			for (let i = 0; i < list.length; i += 400) await api.put('/api/price-grid', { changes: list.slice(i, i + 400), ...(outside && canOverride ? { override: { reason: overrideReason.trim() } } : {}) });
			own = new Set([...own, ...list.map((c) => cellKey(c.ratePlanId, c.date))]);
			const n = rangeNights || selDates.length;
			toasts.show(t('ratesScr.saved', { nights: t(n === 1 ? 'ratesScr.nights.one' : 'ratesScr.nights.many', { n }) }));
			setOpen = false;
			selected = new Set();
			await load();
		} catch (e) {
			await refused(e, sent);
		} finally {
			busy = false;
		}
	}

	// The night panel
	const nRow = $derived(night ? rows[night.row] : null);
	const nDay = $derived(nRow && night ? nRow.days[night.col] : null);
	const nSug = $derived(nRow && nDay ? sugByKey.get(cellKey(nRow.ratePlanId, nDay.date)) : undefined);
	const nHotel = $derived(nDay ? hotelTotals(rows, nDay.date) : null);
	const nCents = $derived(parseMoney(nightPrice, currency));
	const nEffect = $derived(nDay && nCents !== null ? leftEffect(nDay, nCents) : null);
	const nTooBig = $derived(nCents !== null && nCents > MAX_NIGHT_PRICE);
	const nBad = $derived(nightPrice.trim() !== '' && nCents === null); // 0, or text that is not a price
	const nPast = $derived(!!nDay && nDay.date < session.today);
	const nSame = $derived(!!nDay && nCents === nDay.price && nightClosed === nDay.closed && Number(nightMin) === nDay.minStay);
	const nOutside = $derived(nRow && nCents !== null
		? nRow.ceiling !== null && nCents > nRow.ceiling ? { kind: 'max', limit: nRow.ceiling }
		: nRow.floor !== null && nCents < nRow.floor ? { kind: 'min', limit: nRow.floor } : null
		: null);
	const nStart = $derived(nSug ? groupedAmount(nSug.price, currency) : nDay?.price != null ? groupedAmount(nDay.price, currency) : '');

	function openNight(row: number, col: number) {
		night = { row, col };
		const d = rows[row].days[col];
		const s = sugByKey.get(cellKey(rows[row].ratePlanId, d.date));
		nightClosed = d.closed;
		nightMin = String(d.minStay);
		nightPrice = s ? groupedAmount(s.price, currency) : d.price != null ? groupedAmount(d.price, currency) : '';
		message = '';
		nightOpen = true;
	}
	function review(date: string) {
		const row = rows.findIndex((r) => r.roomType === listType);
		const col = rows[row]?.days.findIndex((d) => d.date === date) ?? -1;
		if (col >= 0) openNight(row, col);
	}

	async function saveNight(event: SubmitEvent) {
		event.preventDefault();
		if (busy || nSame || !nRow || !nDay || nCents === null || nTooBig || nPast || (nOutside && (!canOverride || reasonBad)) || badNightMin) return;
		busy = true;
		message = '';
		try {
			await api.put('/api/price-grid', { changes: [{ ratePlanId: nRow.ratePlanId, date: nDay.date, price: nCents, closed: nightClosed, minStay: Number(nightMin), expected: seen(nDay) }], ...(nOutside && canOverride ? { override: { reason: overrideReason.trim() } } : {}) });
			own = new Set([...own, cellKey(nRow!.ratePlanId, nDay.date)]);
			toasts.show(t('ratesScr.nightSaved', { day: dayLabel(nDay.date) }));
			nightOpen = false;
			await load();
		} catch (e) {
			await refused(e, [{ ratePlanId: nRow?.ratePlanId ?? '', price: nCents ?? 0 }]);
		} finally {
			busy = false;
		}
	}

	// The list view: the next 30 nights of one room type
	type Night = { date: string; price: number | null; sold: number; total: number; sug?: Suggestion };
	const listRow = $derived(rows.find((r) => r.roomType === listType));
	// Phone: 30 nights fold into Monday weeks, the first two open.
	const weeks = $derived.by(() => {
		const out: { start: string; nights: Night[] }[] = [];
		for (const n of nights) {
			const start = addDays(n.date, -((new Date(`${n.date}T00:00:00Z`).getUTCDay() + 6) % 7));
			const last = out[out.length - 1];
			if (last?.start === start) last.nights.push(n);
			else out.push({ start, nights: [n] });
		}
		return out;
	});
	const nights = $derived<Night[]>((listRow?.days ?? []).map((d) => ({ ...d, sug: listRow ? sugByKey.get(cellKey(listRow.ratePlanId, d.date)) : undefined })));
	const suggestedText = (n: Night) => (n.sug ? `${money(n.sug.price)}, ${signedMoney(n.sug.price - n.sug.current, currency)}` : t('ratesScr.noChange'));
	const columns = [
		{ id: 'date', label: t('ratesScr.night'), value: (n: Night) => dayLabel(n.date) + (n.date === session.today ? `, ${t('ratesScr.today').toLowerCase()}` : ''), priority: 'main' as const },
		{ id: 'booked', label: t('ratesScr.booked'), value: (n: Night) => t('ratesScr.bookedOf', { sold: n.sold, total: n.total }), priority: 'detail' as const, align: 'end' as const },
		{ id: 'price', label: t('ratesScr.price'), value: (n: Night) => (n.price === null ? '-' : money(n.price)), priority: 'status' as const, align: 'end' as const },
		{ id: 'suggested', label: t('ratesScr.suggested'), value: suggestedText, priority: 'detail' as const, align: 'end' as const },
		{ id: 'limit', label: t('ratesScr.limit'), value: (n: Night) => n.sug?.held ?? '', priority: 'extra' as const },
		{ id: 'action', label: t('ratesScr.action'), value: (n: Night) => n.date, priority: 'extra' as const, hideLabel: true }
	];
</script>

<svelte:head><title>{t('ratesScr.title')} · {t('app.name')}</title></svelte:head>
<svelte:window onpointerup={() => (dragging = false)} />

{#snippet reviewLink()}
	<!-- The suggestions page lists the morning queue. Until it has run, the button says so and runs it, so the count never differs from the page. -->
	{#if queued}<Button variant="secondary" href="/prices/suggestions">{t(queued === 1 ? 'ratesScr.review.one' : 'ratesScr.review.many', { n: queued })}</Button>
	{:else}<Button variant="secondary" href="/prices/suggestions?check=1">{t(liveSugs.length === 1 ? 'ratesScr.check.one' : 'ratesScr.check.many', { n: liveSugs.length })}</Button>{/if}
{/snippet}

<PageHeader title={t('ratesScr.title')} note={t('ratesScr.note')}>
	{#snippet secondary()}
		{#if !phone && (queued || liveSugs.length)}
			{@render reviewLink()}
		{/if}
	{/snippet}
	{#snippet primary()}
		{#if loaded && !phone}<Button icon="tag" disabled={!rows.length} onclick={openSet}>{t('ratesScr.set')}</Button>{/if}
	{/snippet}
</PageHeader>

<div class="stack">
	{#if !loaded || loadError}<LoadState {loaded} message={loadError} what={t('ratesScr.title')} onretry={load} rows={5} shape="table" />{/if}
	<ChannelRow problemsOnly />

	{#if loaded && !loadError && rows.length === 0}
		<EmptyState title={t('ratesScr.emptyTitle')} text={t('ratesScr.empty')}>
			{#snippet action()}<Button variant="secondary" href="/prices/plans">{t('ratesScr.emptyAction')}</Button>{/snippet}
		</EmptyState>
	{:else if loaded && !loadError}
		<div class="controls">
			{#if !phone}
				<div class="control">
					<span class="label" id="view-label">{t('ratesScr.view')}</span>
					<Segmented options={[{ id: 'grid', label: t('ratesScr.viewGrid') }, { id: 'list', label: t('ratesScr.viewList') }]} value={view} onchange={setView} />
				</div>
			{/if}
			{#if listMode}
				<div class="control">
					<span class="label" id="type-label">{t('ratesScr.roomType')}</span>
					<Segmented options={roomTypes.map((x) => ({ id: x, label: x }))} value={listType} onchange={(id) => (listType = id)} />
				</div>
			{:else}
				<Button variant="secondary" onclick={selectWeekends}>{t('ratesScr.weekends')}</Button>
			{/if}
		</div>

		{#if listMode}
<div class="nights">
			<Section title={t('ratesScr.listTitle', { type: listType, n: nights.length })}>
				{#snippet actions()}
					<Button variant="quiet" icon="left" iconOnly={phone} onclick={() => move(-step)}>{t('ratesScr.earlier')}</Button>
					<Button variant="quiet" icon="right" iconOnly={phone} onclick={() => move(step)}>{t('ratesScr.nextNights')}</Button>
				{/snippet}
				{#if phone}
					{#if queued || liveSugs.length}<div class="reviewbar">{@render reviewLink()}</div>{/if}
					<div>{#each weeks as wk, i (wk.start)}<details class="week" open={i < 2}><summary>{t(wk.nights.length === 1 ? 'ratesScr.weekOne' : 'ratesScr.weekOf', { day: dayLabel(wk.start), n: wk.nights.length })}</summary><ul class="cards">
						{#each wk.nights as n (n.date)}
							<li>
								<button type="button" class="card" onclick={() => review(n.date)}>
									<span class="l"><strong>{dayLabel(n.date)}, {t('ratesScr.bookedOf', { sold: n.sold, total: n.total })}</strong>
										<span class="muted">{n.price === null ? '-' : n.sug ? t('ratesScr.fromTo', { from: money(n.price), to: money(n.sug.price), delta: signedMoney(n.sug.price - n.sug.current, currency) }) : money(n.price)}</span></span>
									{#if n.sug?.held}<StatusBadge tone="warning">{t(heldBadge(n.sug.held))}</StatusBadge>{/if}
								</button>
							</li>
						{/each}
					</ul></details>{/each}</div>
				{:else}
					<DataTable label={t('ratesScr.listLabel')} rows={nights} {columns} rowKey={(n) => n.date} onopen={(n) => review(n.date)}>
						{#snippet cell(n, column)}
							{#if column.id === 'date'}
								<strong>{dayLabel(n.date)}</strong>{#if n.date === session.today}<span class="muted"> {t('ratesScr.today')}</span>{/if}
							{:else if column.id === 'limit'}
								{#if n.sug?.held}<StatusBadge tone="warning">{t(heldBadge(n.sug.held))}</StatusBadge>{/if}
							{:else if column.id === 'action'}
								{#if n.sug}<Button variant="quiet" onclick={() => review(n.date)}>{t('ratesScr.reviewNight')}</Button>{/if}
							{:else}
								<span class:muted={column.id === 'suggested' && !n.sug}>{column.value(n)}</span>
							{/if}
						{/snippet}
					</DataTable>
				{/if}
			</Section>
</div>
		{:else}
			<Section title={t('ratesScr.gridTitle', { from: dayLabel(days[0]), to: dayLabel(days[days.length - 1]), n: days.length })}>
				{#snippet actions()}
					<Button variant="quiet" icon="left" iconOnly={phone} onclick={() => move(-step)}>{t('ratesScr.earlierDays', { n: step })}</Button>
					<Button variant="quiet" icon="right" iconOnly={phone} onclick={() => move(step)}>{t('ratesScr.laterDays', { n: step })}</Button>
				{/snippet}
				{#if selected.size}
					<div class="bar">
						<span role="status">{t(selDates.length === 1 ? 'ratesScr.selectedOne' : 'ratesScr.selected', { n: selDates.length })}</span>
						<Button variant="secondary" onclick={openSet}>{t('ratesScr.set')}</Button>
						<Button variant="quiet" onclick={() => (selected = new Set())}>{t('ratesScr.clear')}</Button>
					</div>
				{/if}
				<div class="scroll" tabindex="-1" bind:this={scrollEl}>
					<table aria-label={t('ratesScr.gridLabel')}>
						<thead>
							<tr>
								<th scope="col" class="corner">{t('ratesScr.roomTypeHead')}</th>
								{#each days as d (d)}
									<th scope="col" class:weekend={isWeekend(d)}>
										<div class="head"><span>{weekday(d)}</span><strong>{formatDay(d)}</strong>{#if d === session.today}<span class="today">{t('ratesScr.today')}</span>{/if}</div>
									</th>
								{/each}
							</tr>
						</thead>
						<tbody>
							{#each rows as row, r (row.ratePlanId)}
								<tr>
									<th scope="row" class="corner"><div class="name"><strong>{row.roomType}</strong><span>{row.ratePlanName !== row.roomType ? `${row.ratePlanName} · ` : ''}{t('ratesScr.rooms', { n: row.days[0]?.total ?? 0 })}</span></div></th>
									{#each row.days.slice(0, shown) as day, c (day.date)}
										{@const s = sugByKey.get(cellKey(row.ratePlanId, day.date))}
										<td class:weekend={isWeekend(day.date)} class:on={selected.has(cellKey(row.ratePlanId, day.date))} class:open={nightOpen && night?.row === r && night?.col === c}>
											<button type="button" class="cell" onpointerdown={(e) => down(e, r, c)} onpointerenter={() => over(r, c)} onclick={(e) => click(e, r, c)}>
												<span class="visually-hidden">{t('priceGrid.cell', { room: row.ratePlanName === row.roomType ? row.roomType : `${row.roomType}, ${row.ratePlanName}`, date: formatDay(day.date), price: day.price === null ? t('priceGrid.noPrice') : money(day.price), sold: day.sold, total: day.total })}{day.closed ? `, ${t('rates.closedLabel')}` : ''}{s ? `, ${t(s.held ? 'ratesScr.suggestionHeld' : 'ratesScr.suggestionNew')}` : ''}</span>
												<span class="p" aria-hidden="true">{day.price === null ? t('priceGrid.noPrice') : money(day.price)}</span>
												<span class="s" aria-hidden="true">{day.closed ? t('priceGrid.closed') : t('ratesScr.bookedOf', { sold: day.sold, total: day.total })}</span>
												{#if s}<span class="n" aria-hidden="true"><i></i>{t(s.held ? 'ratesScr.held' : 'ratesScr.new')}</span>{/if}
											</button>
										</td>
									{/each}
								</tr>
							{/each}
						</tbody>
					</table>
				</div>
				<p class="muted foot">{t('ratesScr.help')}</p>
			</Section>
		{/if}
	{/if}
</div>

{#snippet reasonField()}
	<Field label={t('priceGrid.override.reason')} rows={2} bind:value={overrideReason} />
	<small class="muted">{overrideReason.length}/300</small>
{/snippet}

<SidePanel title={t('ratesScr.setTitle')} bind:open={setOpen} dirty={Object.values(typePrice).some((v) => v.trim() !== '') || setClosed || setMin.trim() !== ''}>
	{#snippet meta()}{t(selDates.length === 1 ? 'ratesScr.selectedOne' : 'ratesScr.selected', { n: selDates.length })}{/snippet}
	<form id="set-form" onsubmit={saveSet}>
		<PanelSection title={t('ratesScr.sectionNights')}>
			{#if selDates.length <= 7}
				<dl class="facts">{#each selDates as d (d)}<dt>{dayLabel(d)}</dt><dd>{t('ratesScr.selectedWord')}</dd>{/each}</dl>
			{:else}
				<p>{t('ratesScr.rangeLine', { n: selDates.length, from: dayLabel(selDates[0]), to: dayLabel(selDates[selDates.length - 1]) })}</p>
			{/if}
			<p class="muted">{t('ratesScr.rangeHint')}</p>
			<Field label={t('ratesScr.rangeFrom')} type="date" bind:value={rangeFrom} />
			<Field label={t('ratesScr.rangeTo')} type="date" bind:value={rangeTo} />
			{#if badRange}<p class="notice danger" role="alert">{t('ratesScr.badRange')}</p>{/if}
		</PanelSection>
		<PanelSection title={t('ratesScr.sectionPrice')}>
			<div class="types">
				{#each selTypes as x (x)}
					<Field label={x} inputmode="decimal" placeholder={t('ratesScr.now', { price: nowPrice(x) })} bind:value={typePrice[x]} unit={currencySymbol(currency)} format={(v) => liveAmount(v, currency)} onblur={() => tidy(x)} />
				{/each}
			</div>
			<p class="muted">{t('ratesScr.keepHint')}</p>
			<Field label={t('ratesScr.minStayKeep')} inputmode="numeric" bind:value={setMin} />
			{#if badMin}<p class="notice danger" role="alert">{t('ratesScr.badMinStay')}</p>{/if}
			<Checkbox label={t('rates.closedLabel')} bind:checked={setClosed} />
			{#if badPrice}<p class="notice danger" role="alert">{badAmount(Object.values(typePrice).find((v) => v?.trim() && parseMoney(v, currency) === null) ?? '')}</p>{/if}
			{#if tooBigPrice}<p class="notice danger" role="alert">{t('ratesScr.priceTooHigh', { max: money(MAX_NIGHT_PRICE) })}</p>{/if}
			{#if outside}
				{#if canOverride && !reasonBad}<p class="muted" role="status">{t('priceGrid.override.note')}</p>{:else}<p class="notice danger" role="alert">{t(outside.kind === 'max' ? 'priceGrid.outside.max' : 'priceGrid.outside.min', { type: outside.type, limit: money(outside.limit) })}</p>{/if}
				{#if canOverride}{@render reasonField()}{/if}
			{/if}
		</PanelSection>
		{#if limitLines.length}
			<PanelSection title={t('ratesScr.sectionLimits')}>
				<p class="muted">{limitLines.join(' ')} {t('ratesScr.limitHint')}</p>
			</PanelSection>
		{/if}
		{#if message}<p class="notice danger" role="alert">{message}</p>{/if}
	</form>
	{#snippet actions()}
		{#if !anySet}<small>{t('ratesScr.needChange')}</small>{/if}
		<Button variant="quiet" onclick={() => (setOpen = false)}>{t('common.cancel')}</Button>
		<Button type="submit" form="set-form" disabled={busy || !anySet || badPrice || tooBigPrice || badMin || (!!outside && (!canOverride || reasonBad))}>{t('ratesScr.saveSet')}</Button>
	{/snippet}
</SidePanel>

<SidePanel title={nRow && nDay ? `${nRow.roomType}, ${dayLabel(nDay.date)}` : ''} bind:open={nightOpen} dirty={nightPrice.trim() !== nStart || nightClosed !== !!nDay?.closed || nightMin !== String(nDay?.minStay)}>
	{#snippet meta()}{#if nDay && nDay.price !== null}{nSug ? t('ratesScr.nowSuggested', { now: money(nDay.price), suggested: money(nSug.price) }) : t('ratesScr.nowOnly', { now: money(nDay.price) })}{/if}{/snippet}
	{#if nRow && nDay && nHotel}
		<form id="night-form" onsubmit={saveNight}>
			<PanelSection title={t('ratesScr.sectionBooked')}>
				<dl class="facts">
					<dt>{nRow.roomType}</dt><dd>{t('ratesScr.bookedLeft', { sold: nDay.sold, total: nDay.total, left: nDay.total - nDay.sold })}</dd>
					<dt>{t('ratesScr.wholeHotel')}</dt><dd>{t('ratesScr.hotelLine', { sold: nHotel.sold, total: nHotel.total, percent: nHotel.percent })}</dd>
				</dl>
			</PanelSection>
			<PanelSection title={t('ratesScr.sectionWhy')}>
				{#if nSug}
					<dl class="facts">
						<dt>{t('ratesScr.basePrice')}</dt><dd>{money(nSug.current)}</dd>
						{#if nSug.competitor !== null}<dt>{t('ratesScr.rivals')}</dt><dd>{money(nSug.competitor)}</dd>{/if}
						<dt><strong>{t('ratesScr.suggestedPrice')}</strong></dt><dd><strong>{money(nSug.price)}</strong></dd>
					</dl>
					<ul class="why">{#each nSug.reasons as reason (reason)}<li>{engineText(reason)}</li>{/each}</ul>
				{:else}
					<p class="muted">{t('ratesScr.noSuggestion')}</p>
				{/if}
			</PanelSection>
			<PanelSection title={t('ratesScr.sectionLimits')}>
				{#if nRow.floor !== null || nRow.ceiling !== null || nRow.lowest != null}
					<dl class="facts">
						{#if nRow.floor !== null}<dt>{t('ratesScr.floor')}</dt><dd>{money(nRow.floor)}</dd>{/if}
						{#if nRow.ceiling !== null}<dt>{t('ratesScr.ceiling')}</dt><dd>{money(nRow.ceiling)}</dd>{/if}
						{#if nRow.lowest != null}<dt>{t('ratesScr.lowest')}</dt><dd>{money(nRow.lowest)}</dd>{/if}
					</dl>
					{#if nSug}<p class="muted">{nSug.held ? t(heldLine(nSug.held)) : t('ratesScr.insideLimits', { price: money(nSug.price) })}</p>{/if}
				{:else}
					<p class="muted">{t('ratesScr.noLimits')}</p>
				{/if}
			</PanelSection>
			<PanelSection title={t('ratesScr.sectionEffect')}>
				<Field label={t('ratesScr.priceThisNight')} inputmode="decimal" unit={currencySymbol(currency)} format={(v) => liveAmount(v, currency)} bind:value={nightPrice} error={nTooBig ? t('ratesScr.priceTooHigh', { max: money(MAX_NIGHT_PRICE) }) : nBad ? badAmount(nightPrice) : undefined} />
				<Field label={t('ratesScr.minStay')} inputmode="numeric" bind:value={nightMin} />
				{#if badNightMin}<p class="notice danger" role="alert">{t('ratesScr.badMinStay')}</p>{/if}
				<Checkbox label={t('rates.closedLabel')} bind:checked={nightClosed} />
				{#if nPast}<p class="notice danger" role="alert">{t('error.past_night')}</p>{/if}
				{#if nOutside}
					{#if canOverride && !reasonBad}<p class="muted" role="status">{t('priceGrid.override.note')}</p>{:else}<p class="notice danger" role="alert">{t(nOutside.kind === 'max' ? 'priceGrid.outside.max' : 'priceGrid.outside.min', { type: nRow.roomType, limit: money(nOutside.limit!) })}</p>{/if}
					{#if canOverride}{@render reasonField()}{/if}
				{:else if nEffect}
					<p class="muted" role="status">{nEffect.left === 0 ? t('ratesScr.effectNone') : t('ratesScr.effectLine', { delta: signedMoney(nEffect.delta, currency), left: nEffect.left })}</p>
				{/if}
				{#if message}<p class="notice danger" role="alert">{message}</p>{/if}
			</PanelSection>
		</form>
	{/if}
	{#snippet actions()}
		<Button variant="quiet" onclick={() => (nightOpen = false)}>{t('common.cancel')}</Button>
		<Button type="submit" form="night-form" disabled={busy || nSame || nCents === null || nTooBig || nPast || (!!nOutside && (!canOverride || reasonBad)) || badNightMin}>{!nSame && nCents !== null && nDay ? t('ratesScr.saveNight', { price: money(nCents), day: dayLabel(nDay.date) }) : t('ratesScr.save')}</Button>
	{/snippet}
</SidePanel>

<style>
	.stack { display: flex; flex-direction: column; gap: var(--gap-section); }
	.controls { display: flex; flex-wrap: wrap; align-items: flex-end; gap: var(--gap-group); }
	.control { display: flex; flex-direction: column; gap: var(--gap-tight); }
	.label { font: var(--font-label); color: var(--color-text-subtle); }
	.muted { margin: 0; color: var(--color-text-muted); font: var(--font-body); }
	.foot { margin-block-start: var(--gap-related); }
	.bar { display: flex; flex-wrap: wrap; align-items: center; gap: var(--gap-related); padding: var(--space-3) var(--space-4); border-radius: var(--radius-md); background: var(--color-status-info-bg); color: var(--color-status-info-fg); font: var(--font-body-strong); }
	.scroll { position: relative; overflow: auto; max-block-size: 70vh; border: var(--border-width) solid var(--color-border); border-radius: var(--radius-md); }
	table { border-collapse: separate; border-spacing: 0; inline-size: 100%; font: var(--font-body); user-select: none; }
	th, td { padding: 0; border-block-end: var(--border-width) solid var(--color-divider); border-inline-end: var(--border-width) solid var(--color-divider); background: var(--color-surface); }
	thead th { position: sticky; inset-block-start: 0; z-index: var(--layer-sticky); background: var(--color-surface-muted); }
	.corner { position: sticky; inset-inline-start: 0; z-index: var(--layer-sticky); min-inline-size: var(--price-name-col); background: var(--color-surface-muted); text-align: start; }
	thead .corner { z-index: var(--layer-corner); padding: var(--space-2) var(--space-3); }
	.weekend { background: var(--color-surface-sunken); }
	.head { display: flex; flex-direction: column; align-items: center; justify-content: center; min-block-size: var(--control-height); padding: var(--space-1) var(--space-2); color: var(--color-text-subtle); font: var(--font-label); }
	.weekend .head strong { font-weight: var(--font-weight-semibold); }
	.head strong { color: var(--color-text); }
	.today { color: var(--color-text-subtle); }
	.name { display: flex; flex-direction: column; padding: var(--space-2) var(--space-3); }
	.name span { color: var(--color-text-subtle); font: var(--font-label); }
	.cell { display: flex; flex-direction: column; align-items: center; justify-content: center; inline-size: 100%; min-inline-size: var(--price-day-col); min-block-size: var(--control-height); padding: var(--space-1) var(--space-2); border: 0; background: transparent; color: var(--color-text); font: inherit; font-variant-numeric: tabular-nums; cursor: pointer; }
	.cell .p { font: var(--font-body-strong); }
	.cell .s { color: var(--color-text-muted); font: var(--font-label); }
	.cell .n { display: inline-flex; align-items: center; gap: var(--space-1); color: var(--color-action); font: var(--font-label); }
	.cell .n i { inline-size: var(--dot-size); block-size: var(--dot-size); border-radius: var(--radius-full); background: var(--color-action); }
	td.on { background: var(--color-action-tint); box-shadow: inset 0 0 0 var(--border-width-strong) var(--color-action); }
	td.open { background: var(--color-action-tint); }
	.cell:focus-visible { outline: var(--border-width-strong) solid var(--color-focus); outline-offset: calc(-1 * var(--border-width-strong)); }
	form { display: flex; flex-direction: column; gap: var(--gap-section); }
	.facts { display: grid; grid-template-columns: 1fr auto; gap: var(--gap-tight) var(--gap-group); margin: 0; font: var(--font-body); }
	.facts dd { margin: 0; text-align: end; font-variant-numeric: tabular-nums; }
	.facts dt { color: var(--color-text-subtle); }
	.why { margin: var(--gap-related) 0 0; padding-inline-start: var(--space-4); color: var(--color-text-muted); font: var(--font-body); }
	.types { display: flex; flex-wrap: wrap; gap: var(--gap-related); }
	.week[open] > ul { margin-block-end: var(--space-3); }
	.nights :global(.section > header) { align-items: center; }
	.week summary { min-block-size: var(--control-height); display: flex; align-items: center; font: var(--font-label); cursor: pointer; }
	/* a folded week must look openable: a chevron that turns down when open */
	.week summary::before { content: ''; inline-size: var(--space-2); block-size: var(--space-2); margin-inline-end: var(--space-3); border-inline-end: var(--border-width-strong) solid currentColor; border-block-end: var(--border-width-strong) solid currentColor; transform: rotate(-45deg); }
	.week summary:dir(rtl)::before { transform: rotate(135deg); }
	.week[open] summary::before { transform: rotate(45deg); }
	.reviewbar { display: flex; flex-direction: column; padding-block-end: var(--space-3); }
	.cards { display: flex; flex-direction: column; margin: 0; padding: 0; list-style: none; border: var(--border-width) solid var(--color-border); border-radius: var(--radius-md); background: var(--color-surface); }
	.cards li + li { border-block-start: var(--border-width) solid var(--color-divider); }
	.card { display: flex; align-items: center; justify-content: space-between; gap: var(--gap-related); inline-size: 100%; min-block-size: var(--control-height); padding: var(--space-3) var(--space-4); border: 0; background: transparent; color: var(--color-text); font: var(--font-body); text-align: start; cursor: pointer; }
	.card .l { display: flex; flex-direction: column; }
</style>
