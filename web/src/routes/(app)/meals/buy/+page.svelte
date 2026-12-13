<script lang="ts">
	import RecordPurchase from '#lib/meals/RecordPurchase.svelte';
	import { api, errorText } from '#lib/api.ts';
	import { formatDay } from '#lib/booking/dates.ts';
	import { formatMoney, liveQuantity, parseQuantity } from '#lib/booking/money.ts';
	import { when } from '#lib/meals/approvals.ts';
	import { t } from '#lib/i18n.ts';
	import { allowed } from '#lib/nav.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Field from '#lib/ui/Field.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Section from '#lib/ui/Section.svelte';
	import Segmented from '#lib/ui/Segmented.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';

	type Use = { date: string; slot: string; dish: string; portions: number; quantity: number };
	type Line = { key: string; name: string; food: boolean; grade: string; qualityNote: string; unit: string; packSize: number; need: number; onShelf: number; buy: number; unitCost?: number; cost?: number; uses: Use[] };
	type List = { from: string; to: string; untilMarketDay: boolean; costShown: boolean; total?: number; missingCost: number; portions: number; covered: number; needsRecipe: string[]; names: string[]; lines: Line[]; needsApproval?: 'owner' | 'manager'; approval?: Approval; orders?: Ended[] };
	type Held = { key: string; now: number; wait: number; nowCost?: number; waitCost?: number };
	type Approval = { status: 'pending' | 'approved' | 'rejected'; approver: 'owner' | 'manager'; decideBy: string; reason: string; buyNow?: number; wait?: number; lines: Held[] };
	type Ended = { name: string; portions: number; date: string; room: string; status: 'rejected' | 'lapsed' };

	let list = $state<List | null>(null);
	let message = $state('');
	let range = $state('next');
	let from = $state('');
	let to = $state('');
	let dates = $state<{ from: string; to: string } | null>(null);
	let opened = $state<Line | null>(null);
	let open = $state(false);
	let recording = $state(false);
	// shortcut: shelf amounts last while the page is open, store them when cooks want them back after a reload
	const shelf: Record<string, number> = {};
	let asked = 0;

	async function load() {
		const turn = ++asked;
		message = '';
		const query = new URLSearchParams(dates ?? {});
		for (const [key, n] of Object.entries(shelf)) query.append('shelf', `${key}:${n}`);
		try {
			const got = await api.get<List>(`/api/meals/buy?${query}`);
			if (turn === asked) list = got;
		} catch (e) {
			if (turn === asked) message = errorText(e);
		}
	}
	$effect(() => {
		load();
	});

	function pickRange(id: string) {
		if (id === 'dates') {
			from = list?.from ?? session.today;
			to = list?.to ?? session.today;
		} else {
			dates = null;
			load();
		}
	}
	function showDates() {
		dates = { from, to };
		load();
	}
	function onShelf(line: Line, text: string) {
		// the box takes the small unit shown beside the amounts (g, ml, pieces); amounts are thousandths of the big unit
		const n = Math.round((parseQuantity(text) ?? 0) * (line.unit === 'each' ? 1000 : 1));
		if (n > 0) shelf[line.key] = n;
		else delete shelf[line.key];
		load();
	}

	// while a sent list waits or is rejected, it is shown as what may be bought now and what is held
	const parts = $derived.by(() => {
		const a = list?.approval;
		if (!list || !a || a.status === 'approved') return null;
		const of = (key: string) => a.lines.find((h) => h.key === key);
		const now = list.lines.flatMap((l) => (of(l.key)?.now ? [{ ...l, buy: of(l.key)!.now, cost: of(l.key)!.nowCost }] : []));
		const held = list.lines.flatMap((l) => (of(l.key)?.wait ? [{ ...l, buy: of(l.key)!.wait, cost: of(l.key)!.waitCost }] : []));
		return [
			{ title: a.buyNow === undefined ? t('meals.buy.nowGroup') : t('meals.buy.nowGroupSum', { total: money(a.buyNow) }), lines: now, edit: false },
			{ title: a.wait === undefined ? t('meals.buy.heldGroup') : t('meals.buy.heldGroupSum', { total: money(a.wait) }), lines: held, edit: a.status === 'rejected' },
			{ title: t('meals.buy.otherGroup'), lines: list.lines.filter((l) => !of(l.key)), edit: true }
		].filter((p) => p.lines.length);
	});
	const waits = $derived(Object.fromEntries(list?.approval?.status === 'approved' ? [] : (list?.approval?.lines ?? []).filter((h) => h.wait > 0).map((h) => [h.key, h.now])));
	let sending = $state(false);

	async function send() {
		sending = true;
		try {
			await api.post('/api/meals/approvals/buy-list', { from: list!.from, to: list!.to, shelf: { ...shelf } });
			await load();
		} catch (e) {
			toasts.show(errorText(e));
		} finally {
			sending = false;
		}
	}

	const money = (n: number) => formatMoney(n, session.currency);
	// amounts are thousandths of the unit, so less than 1 kg reads in grams
	function amount(n: number, unit: string) {
		if (unit === 'each') return String(n / 1000);
		return `${n} ${t(`meals.amount.${unit}`)}`; // one small unit everywhere, the same as the shelf box
	}
	const grade = (l: Line) => (!l.food ? t('meals.buy.notFood') : l.grade ? t('meals.buy.grade', { grade: l.grade }) : '');
	const columns = $derived([
		{ id: 'name', label: t('meals.buy.item'), priority: 'main' as const, value: (l: Line) => l.name },
		{ id: 'grade', label: t('meals.buy.gradeColumn'), value: grade },
		{ id: 'need', label: t('meals.buy.need'), priority: 'detail' as const, align: 'end' as const, value: (l: Line) => amount(l.need, l.unit) },
		{ id: 'shelf', label: t('meals.buy.shelf'), value: () => '' },
		{ id: 'buy', label: t('meals.buy.buy'), priority: 'status' as const, align: 'end' as const, value: (l: Line) => amount(l.buy, l.unit) },
		...(list?.costShown ? [{ id: 'cost', label: t('meals.buy.cost'), align: 'end' as const, value: (l: Line) => (l.cost === undefined ? t('meals.buy.noPrice') : money(l.cost)) }] : [])
	]);
	const title = $derived(list ? t('meals.buy.shareTitle', { from: formatDay(list.from), to: formatDay(list.to) }) : '');

	// what goes to the market carries no cost
	async function share() {
		const rows = list!.lines.filter((l) => l.buy > 0).map((l) => `${l.name}${l.food && l.grade ? `, ${t('meals.buy.shareGrade', { grade: l.grade })}` : ''}: ${amount(l.buy, l.unit)}`);
		const text = [title, ...rows].join('\n');
		try {
			if (navigator.share) await navigator.share({ title, text });
			else {
				await navigator.clipboard.writeText(text);
				toasts.show(t('meals.buy.copied'));
			}
		} catch (e) {
			if ((e as Error).name !== 'AbortError') toasts.show(t('meals.buy.shareFailed'));
		}
	}
	const canOrders = $derived(!!session.effectiveRole && allowed(session.effectiveRole, '/meals/orders'));
</script>

<svelte:head><title>{t('meals.buy.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('meals.buy.title')}>
	{#snippet primary()}
		{#if list?.lines.some((l) => l.buy > 0)}<Button onclick={() => (recording = true)}>{t('meals.record.title')}</Button>{/if}
	{/snippet}
	{#snippet secondary()}
		{#if list?.lines.length}
			<Button variant="secondary" onclick={() => window.print()}>{t('meals.kitchen.print')}</Button>
			<Button variant="secondary" onclick={share}>{t('meals.buy.share')}</Button>
		{/if}
	{/snippet}
</PageHeader>

<div class="range">
	<Segmented
		options={[{ id: 'next', label: t(list && !list.untilMarketDay && !dates ? 'meals.buy.nextWeek' : 'meals.buy.untilMarket') }, { id: 'dates', label: t('meals.buy.pickDates') }]}
		bind:value={range}
		onchange={pickRange}
	/>
	{#if range === 'dates'}
		<Field type="date" label={t('meals.times.from')} bind:value={from} />
		<Field type="date" label={t('meals.times.to')} bind:value={to} />
		<Button variant="secondary" onclick={showDates}>{t('meals.kitchen.show')}</Button>
	{/if}
</div>

<LoadState loaded={!!list} {message} what={t('meals.buy.what')} onretry={load} />

{#if list}
	<div class="summary">
		<p>{t('meals.buy.covers', { from: formatDay(list.from), to: formatDay(list.to), covered: list.covered, portions: list.portions })}</p>
		{#if list.total !== undefined && list.lines.length}<p class="total">{t('meals.buy.total', { total: money(list.total) })}</p>{/if}
		{#if list.lines.length}<p class="muted">{t('meals.buy.packNote')}</p>{/if}
		{#if list.costShown && list.missingCost}<p>{t('meals.buy.missingCost', { n: list.missingCost })}</p>{/if}
	</div>
	{#if list.approval}
		<p class="notice" class:warning={list.approval.status !== 'approved'} role="status">
			{#if list.approval.status === 'pending'}{t(`meals.buy.waiting.${list.approval.approver}`, { when: when(list.approval.decideBy) })}
			{:else if list.approval.status === 'rejected'}{t('meals.buy.rejected', { reason: list.approval.reason })}
			{:else}{t('meals.buy.approved')}{/if}
		</p>
	{/if}
	{#if list.needsApproval && list.approval?.status !== 'pending' && list.lines.some((l) => l.buy > 0)}
		<div class="ask">
			<p>{t(`meals.buy.needs.${list.needsApproval}`)}</p>
			<Button disabled={sending} onclick={send}>{t(list.approval?.status === 'rejected' ? 'meals.buy.sendAgain' : 'meals.buy.send')}</Button>
		</div>
	{/if}
	{#each list.orders ?? [] as o (o.date + o.room + o.name)}
		<p class="notice warning">{t(`meals.buy.ended.${o.status}`, { portions: o.portions, name: o.name, date: formatDay(o.date), room: o.room || t('meals.buy.noRoom') })}</p>
	{/each}
	{#if list.needsRecipe.length}
		<p class="notice warning" role="status">
			<span>{t('meals.buy.needsRecipe', { dishes: list.needsRecipe.join(', ') })}</span>
			<a href="/meals/dishes">{t('meals.buy.openDishes')}</a>
		</p>
	{/if}
	{#snippet table(label: string, rows: Line[], shown = columns)}
		<DataTable flush
			{label}
			{rows}
			columns={shown}
			rowKey={(l) => l.key}
			onopen={(l) => {
				opened = l;
				open = true;
			}}
		>
			{#snippet cell(l, column)}
				{#if column.id === 'shelf'}
					<label class="shelf">
						<span>{t('meals.buy.shelfShort', { unit: t(`meals.amount.${l.unit}`) })}</span>
						<input
							inputmode="decimal"
							placeholder="0"
							aria-label={t('meals.buy.shelfFor', { name: l.name, unit: t(`meals.amount.${l.unit}`) })}
							value={shelf[l.key] ? liveQuantity(String(l.unit === 'each' ? shelf[l.key] / 1000 : shelf[l.key])) : ''}
							oninput={(e) => (e.currentTarget.value = liveQuantity(e.currentTarget.value))}
							onchange={(e) => onShelf(l, e.currentTarget.value)}
						/>
					</label>
				{:else if column.id === 'need'}<span><span class="lbl">{t('meals.buy.need')}: </span>{column.value(l)}</span>{:else}{column.value(l)}{/if}
			{/snippet}
			{#snippet empty()}<EmptyState title={t('meals.buy.empty')} text={t('meals.buy.emptyText')}>{#snippet action()}{#if canOrders}<Button variant="secondary" href="/meals/orders">{t('meals.orders.title')}</Button>{/if}{/snippet}</EmptyState>{/snippet}
		</DataTable>
	{/snippet}
	<div class="list">
		{#if parts}
			<!-- a sent list keeps its shelf stock. Only the held part of a rejected one is changed and sent again -->
			{#each parts as part (part.title)}
				<Section title={part.title}>{@render table(part.title, part.lines, part.edit ? columns : columns.filter((c) => c.id !== 'shelf'))}</Section>
			{/each}
		{:else}
			{@render table(t('meals.buy.title'), list.lines)}
		{/if}
	</div>
{/if}

<SidePanel title={opened?.name ?? ''} bind:open>
	{#if open && opened}
		<p>{grade(opened)}</p>
		{#if opened.unitCost !== undefined}
			<p>{t('meals.buy.price', { cost: money(opened.unitCost), unit: t(`meals.unit.${opened.unit}`), pack: amount(opened.packSize, opened.unit) })}</p>
		{/if}
		{#if opened.qualityNote}<h3>{t('meals.buy.quality')}</h3><p>{opened.qualityNote}</p>{/if}
		{#if opened.uses.length}
			<h3>{t('meals.buy.usedIn')}</h3>
			<ul>
				{#each opened.uses as u (u.date + u.slot + u.dish)}
					<li>{t('meals.buy.use', { dish: u.dish, date: formatDay(u.date), slot: t(`meals.slot.${u.slot}`).toLocaleLowerCase('en'), portions: u.portions, each: amount(u.quantity, opened.unit) })}</li>
				{/each}
			</ul>
		{/if}
		<p>{t('meals.buy.needTotal', { need: amount(opened.need, opened.unit), buy: amount(opened.buy, opened.unit) })}</p>
	{/if}
</SidePanel>

{#if list}
	<RecordPurchase
		lines={list.lines}
		names={list.names}
		{waits}
		costShown={list.costShown}
		bind:open={recording}
		onsaved={() => {
			toasts.show(t('meals.record.saved'));
			load();
		}}
	/>
{/if}

<style>
	.range {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-end;
		gap: var(--gap-group);
	}
	p,
	h3,
	ul {
		margin: 0;
	}
	h3 {
		font: var(--font-title);
	}
	ul {
		padding: 0;
		list-style: none;
	}
	/* the name opens the line, so it is a full touch target */
	.list :global(.open) {
		min-block-size: var(--control-height);
	}
	.muted {
		color: var(--color-text-muted);
	}
	.total {
		font: var(--font-title);
	}
	.ask {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--gap-group);
	}
	.notice a {
		display: inline-flex;
		align-items: center;
		min-block-size: var(--control-height);
	}
	.shelf {
		display: inline-flex;
		align-items: center;
		gap: var(--gap-related);
	}
	/* the column header names the field on a wide screen */
	.lbl {
		display: none;
	}
	@media (width < 640px) {
		.lbl {
			display: inline;
		}
	}
	.shelf span {
		color: var(--color-text-muted);
	}
	@media (width >= 640px) {
		.shelf span {
			display: none;
		}
	}
	input {
		box-sizing: border-box;
		inline-size: 8ch;
		block-size: var(--control-height);
		padding-inline: var(--space-3);
		border: var(--border-width) solid var(--color-border-input);
		border-radius: var(--radius-control);
		background: var(--color-surface);
		color: var(--color-text);
		font: var(--font-input);
	}
	input:focus-visible {
		outline: var(--border-width-strong) solid var(--color-focus);
	}
	@media print {
		:global(.sidebar, .topbar, .bottom, .tabbar, .toaster, .banner, .page-header .actions),
		.range {
			display: none !important;
		}
	}
</style>
