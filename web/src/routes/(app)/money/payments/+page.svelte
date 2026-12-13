<script lang="ts">
	import { dateFormat, formatTime } from '#lib/format.ts';
	import { api, ApiError, errorText } from '#lib/api.ts';
	import { addDays, daysBetween, formatDay } from '#lib/booking/dates.ts';
	import { amountExample, currencySymbol, formatMoney, fullMoney, groupedAmount, liveAmount, parseMoney, roundMoney } from '#lib/booking/money.ts';
	import type { CalendarData, Stay } from '#lib/booking/types.ts';
	import Choice from '#lib/ui/Choice.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import { goto } from '$app/navigation';
	import { t, status } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import { connection } from '#lib/shell/connection.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import RefundPanel from '#lib/today/RefundPanel.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import Section from '#lib/ui/Section.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import Field from '#lib/ui/Field.svelte';
	import OverPaid from '#lib/ui/OverPaid.svelte';
	import Select from '#lib/ui/Select.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import StatTile from '#lib/ui/StatTile.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';

	type Pay = { id: string; reservationId: string; code: string; guestName: string; method: string; amount: number; refunded: number; status: string; currency: string; createdAt: string; takenBy: string };
	type Waiting = { id: string; reservationId: string; code: string; guestName: string; amount: number; reason: string; mine: boolean; currency: string; method: string };
	type Transfer = { id: string; reservationId: string; amount: number; reference: string; due: string; status: string };
	let transfers = $state<Transfer[]>([]);

	const today = session.today;
	// The day, or the days, being looked at. A cash-up that crosses midnight is two days.
	let from = $state(today);
	let to = $state(today);
	const isToday = $derived(from === today && to === today);
	const range = $derived(from === to ? formatDay(from) : `${t('common.dayRange', { from: formatDay(from), to: formatDay(to) })}`);
	let data = $state<{ payments: Pay[]; pendingRefunds: Waiting[]; totals: Record<string, number> }>({ payments: [], pendingRefunds: [], totals: {} });
	let loaded = $state(false);
	let yesterday = $state<number | null>(null);
	// What guests here today still owe: the front desk's cash-up question, and a way to the people who owe it.
	let owed = $state<{ amount: number; guests: number; currency: string } | null>(null);
	let message = $state('');
	let dueStays = $state<Stay[]>([]);
	let monthly = $state(0); // owed on monthly bills, which Statements chases
	let taking = $state(false);
	let takeStay = $state('');
	let takeMethod = $state('cash');
	let shown = $state(12);
	let takeAmount = $state('');
	let takeNote = $state('');
	let takeError = $state('');
	const takeFor = $derived(dueStays.find((x) => x.id === takeStay));

	function openTake() {
		takeStay = dueStays[0].id;
		takeMethod = 'cash';
		takeNote = takeError = '';
		taking = true;
	}
	// The amount starts as what the chosen stay still owes.
	$effect(() => {
		if (takeFor) takeAmount = groupedAmount(takeFor.balance ?? 0, takeFor.currency);
	});

	let over = $state<number | null>(null); // the amount a payment went above the bill
	$effect(() => {
		takeAmount;
		over = null;
	});
	let paying = false; // a second press while the first is saving would record the money twice
	async function takePayment(acceptCredit = false) {
		const cents = takeFor && parseMoney(takeAmount, takeFor.currency);
		if (!takeFor || cents == null) return void (takeError = t('panel.badAmount', { example: amountExample(takeFor?.currency ?? session.currency) }));
		if (paying) return;
		paying = true;
		try {
			const folio = await api.get<{ folioId: string }>(`/api/reservations/${takeFor.reservationId}/folio`);
			await api.post(`/api/folios/${folio.folioId}/payments`, { method: takeMethod, amount: cents, note: takeNote, ...(acceptCredit ? { acceptCredit: true } : {}) }, crypto.randomUUID());
			taking = false;
			toasts.show(t('panel.paymentTaken'));
			await load();
		} catch (e) {
			if (e instanceof ApiError && e.code === 'over_balance') over = Number(e.detail.amount) - Number(e.detail.balance);
			else takeError = errorText(e);
		} finally {
			paying = false;
		}
	}
	// A bank transfer the hotel is waiting for. It starts as the balance, due tomorrow, and a payment whose note holds the reference settles it.
	let expecting = $state(false);
	let expectStay = $state('');
	let expectAmount = $state('');
	let expectRef = $state('');
	let expectDue = $state('');
	let expectError = $state('');
	const expectFor = $derived(dueStays.find((x) => x.id === expectStay));
	const expectCents = $derived(expectFor ? parseMoney(expectAmount, expectFor.currency) : null);
	const expectWhy = $derived(expectCents === null ? t('panel.badAmount', { example: amountExample(expectFor?.currency ?? session.currency) }) : !expectRef.trim() ? t('payments.expectWhy') : !expectDue ? t('payments.expectWhyDue') : '');

	function openExpect() {
		expectStay = dueStays[0].id;
		expectRef = expectError = '';
		expectDue = addDays(today, 1);
		expecting = true;
	}

	$effect(() => {
		if (expectFor) expectAmount = groupedAmount(expectFor.balance ?? 0, expectFor.currency);
	});

	async function addTransfer() {
		if (!expectFor || expectCents === null || expectWhy) return;
		try {
			await api.post(`/api/reservations/${expectFor.reservationId}/expected-transfer`, { amount: expectCents, reference: expectRef.trim(), due: expectDue });
			expecting = false;
			toasts.show(t('payments.expectSaved'));
			await load();
		} catch (e) {
			expectError = errorText(e);
		}
	}

	const methodWords: Record<string, string> = Object.fromEntries(['cash', 'card_terminal', 'bank_transfer', 'other'].map((m) => [m, t(`statements.method.${m}`)]));
	const methodChoices = Object.entries(methodWords).map(([id, label]) => ({ id, label }));
	const currency = $derived(data.payments[0]?.currency ?? session.currency);
	const count = $derived(t(data.payments.length === 1 ? 'payments.countOne' : 'payments.count', { n: data.payments.length }));
	const total = $derived(Object.values(data.totals).reduce((a, b) => a + b, 0));
	const canApprove = $derived(session.effectiveRole === 'owner' || session.effectiveRole === 'manager');

	async function load() {
		try {
			message = '';
			const first = from;
			const last = to;
			if (last < first) return;
			const days = daysBetween(first, last) + 1;
			data = await api.get(`/api/payments?from=${first}&to=${addDays(last, 1)}`);
			// The headline number says what it is compared with.
			const before = await api.get<typeof data>(`/api/payments?from=${addDays(first, -days)}&to=${first}`);
			yesterday = Object.values(before.totals).reduce((a, b) => a + b, 0);
			const cal = await api.get<CalendarData>(`/api/calendar?from=${addDays(today, -1)}&to=${addDays(today, 1)}`);
			const due = cal.stays.filter((x) => (x.balance ?? 0) > 0);
			dueStays = due;
			transfers = await api.get<Transfer[]>('/api/expected-transfers').catch(() => []);
			const bills = session.longStay ? (await api.get<{ rows: { reservationId: string; status: string; owed: number }[] }>('/api/statements')).rows : [];
			monthly = bills.filter((b) => b.status !== 'draft').reduce((a, b) => a + b.owed, 0);
			const billed = new Set(bills.map((b) => b.reservationId));
			const here = due.filter((x) => !billed.has(x.reservationId));
			owed = { amount: here.reduce((a, x) => a + (x.balance ?? 0), 0), guests: here.length, currency: due[0]?.currency ?? currency };
			loaded = true; // after every figure is in, so the tiles do not change under the reader; a failed load shows the error with Try again instead
		} catch (e) {
			message = errorText(e);
		}
	}
	$effect(() => {
		load();
	});

	let opened = $state<Waiting | null>(null);
	async function decide(r: Waiting, action: 'approve' | 'reject' | 'withdraw', reason = '') {
		message = '';
		try {
			await api.post(`/api/refunds/${r.id}/${action}`, ...(action === 'reject' ? [{ reason }] : []));
			if (action !== 'withdraw') toasts.show(t(action === 'approve' ? 'today.refundApproved' : 'today.refundRejected'));
			opened = null;
			await load();
		} catch (e) {
			message = errorText(e);
		}
	}
	const word = status;
	const refundColumns = [
		{ id: 'guest', label: t('arrivals.guest'), value: (r: Waiting) => `${r.guestName} (${r.code})`, priority: 'main' as const },
		{ id: 'amount', label: t('panel.amount'), value: (r: Waiting) => formatMoney(r.amount, r.currency), priority: 'status' as const, align: 'end' as const },
		{ id: 'reason', label: t('payments.reason'), value: (r: Waiting) => r.reason, priority: 'detail' as const },
		{ id: 'method', label: t('payments.wayBack'), value: (r: Waiting) => methodWords[r.method] ?? '', priority: 'detail' as const },
		{ id: 'actions', label: t('staff.col.actions'), value: () => '', priority: 'detail' as const, align: 'end' as const, hideLabel: true }
	];
	const transferColumns = [
		{ id: 'reference', label: t('payments.reference'), value: (x: Transfer) => x.reference, priority: 'main' as const },
		{ id: 'amount', label: t('panel.amount'), value: (x: Transfer) => formatMoney(x.amount, currency), priority: 'status' as const, align: 'end' as const },
		{ id: 'due', label: t('payments.due'), value: (x: Transfer) => formatDay(x.due), priority: 'detail' as const },
		{ id: 'status', label: t('arrivals.status'), value: (x: Transfer) => t(`payments.transfer.${x.status}`), priority: 'status' as const }
	];
	const paymentColumns = [
		{ id: 'guest', label: t('arrivals.guest'), value: (p: Pay) => p.guestName, priority: 'main' as const },
		{ id: 'amount', label: t('panel.amount'), value: (p: Pay) => formatMoney(p.amount, p.currency), priority: 'status' as const, align: 'end' as const },
		{ id: 'method', label: t('panel.method'), value: (p: Pay) => `${methodWords[p.method] ?? p.method} · ${p.code}${p.refunded ? ` · ${t('payments.refundedPart', { amount: formatMoney(p.refunded, p.currency) })}` : ''}`, priority: 'detail' as const },
		{ id: 'by', label: t('payments.takenBy'), value: (p: Pay) => p.takenBy, priority: 'extra' as const },
		{ id: 'time', label: t('payments.time'), value: (p: Pay) => time(p.createdAt), priority: 'extra' as const },
		{ id: 'status', label: t('arrivals.status'), value: (p: Pay) => word(p.status), priority: 'extra' as const }
	];
	const time = (iso: string) => isToday ? formatTime(new Date(iso), session.timeZone) : dateFormat({ dateStyle: 'short', timeStyle: 'short', timeZone: session.timeZone || undefined }).format(new Date(iso));
</script>

<svelte:head><title>{t('payments.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('payments.title')} note={t(canApprove ? 'payments.note' : 'payments.noteDesk')}>
	{#snippet primary()}{#if dueStays.length}<Button variant="secondary" disabled={!connection.online} onclick={openExpect}>{t('payments.expect')}</Button><Button disabled={!connection.online} onclick={openTake}>{t('panel.takePayment')}</Button>{/if}{/snippet}
</PageHeader>
{#if !connection.online}<p class="muted">{t('payments.offline')}</p>{/if}

<SidePanel title={t('panel.takePayment')} bind:open={taking}>
	<form id="take-form" class="take" onsubmit={(e) => (e.preventDefault(), takePayment())}>
		<Select label={t('payments.stay')} options={dueStays.map((x) => ({ id: x.id, label: `${x.guestName} (${x.code})` }))} bind:value={takeStay} />
		<Choice label={t('panel.method')} options={methodChoices} value={takeMethod} onchange={(id) => (takeMethod = id)} />
		<Field label={t('panel.amount')} bind:value={takeAmount} inputmode="decimal" unit={currencySymbol(takeFor?.currency ?? session.currency)} format={(v) => liveAmount(v, takeFor?.currency ?? session.currency)} error={takeAmount.trim() && parseMoney(takeAmount, takeFor?.currency ?? session.currency) === null ? t('panel.badAmount', { example: amountExample(takeFor?.currency ?? session.currency) }) : undefined} />
		<Field label={t('panel.note')} bind:value={takeNote} maxlength={500} />
		{#if over != null}<OverPaid extra={fullMoney(over, takeFor?.currency ?? session.currency)} onaccept={() => takePayment(true)} />{/if}
		{#if takeError}<p class="notice danger" role="alert">{takeError}</p>{/if}
	</form>
	{#snippet actions()}<Button type="submit" form="take-form" disabled={parseMoney(takeAmount, takeFor?.currency ?? session.currency) === null}>{t('panel.takePayment')}</Button>{/snippet}
</SidePanel>

<SidePanel title={t('payments.expectTitle')} bind:open={expecting} dirty={expectRef !== ''}>
	<form id="expect-form" class="take" onsubmit={(e) => (e.preventDefault(), addTransfer())}>
		<Select label={t('payments.stay')} options={dueStays.map((x) => ({ id: x.id, label: `${x.guestName} (${x.code})` }))} bind:value={expectStay} />
		<Field label={t('panel.amount')} bind:value={expectAmount} inputmode="decimal" unit={currencySymbol(expectFor?.currency ?? session.currency)} format={(v) => liveAmount(v, expectFor?.currency ?? session.currency)} />
		<Field label={t('payments.reference')} bind:value={expectRef} />
		<Field label={t('payments.due')} type="date" bind:value={expectDue} />
		{#if expectFor && expectCents !== null && expectRef.trim()}<p class="muted">{t('payments.expectEffect', { reference: expectRef.trim(), amount: fullMoney(expectCents, expectFor.currency), guest: expectFor.guestName, due: expectDue ? formatDay(expectDue) : '' })}</p>{/if}
		{#if expectError}<p class="notice danger" role="alert">{expectError}</p>{/if}
	</form>
	{#snippet actions()}{#if expectWhy}<p class="muted">{expectWhy}</p>{/if}<Button type="submit" form="expect-form" disabled={!!expectWhy}>{t('payments.expectAdd')}</Button>{/snippet}
</SidePanel>


<div class="range">
	<Field label={t('payments.from')} type="date" bind:value={from} />
	<Field label={t('payments.to')} type="date" bind:value={to} />
</div>

<!-- Refunds are the decision for the people who decide them, so they come first. For the desk they are only news. -->
{#snippet refunds()}
	<Section title={t('payments.waiting')}>
		<DataTable flush label={t('payments.waiting')} rows={data.pendingRefunds} columns={refundColumns} rowKey={(r) => r.id} onopen={canApprove ? (r) => { message = ''; opened = r; } : undefined}>
			{#snippet cell(r, column)}
				{#if column.id === 'actions'}
					{#if canApprove || r.mine}
						<span class="row-actions">
							{#if canApprove}
								<Button disabled={!connection.online} onclick={() => { message = ''; opened = r; }}>{t('payments.approveAmount', { amount: formatMoney(r.amount, r.currency) })}</Button>
								<Button variant="secondary" disabled={!connection.online} onclick={() => { message = ''; opened = r; }}>{t('payments.reject')}</Button>
							{/if}
							{#if r.mine}<Button variant="secondary" disabled={!connection.online} onclick={() => decide(r, 'withdraw')}>{t('payments.withdraw')}</Button>{/if}
						</span>
					{/if}
				{:else}
					{column.value(r)}
				{/if}
			{/snippet}
			{#snippet empty()}<p class="muted">{t('payments.noRefunds')}</p>{/snippet}
		</DataTable>
	</Section>
{/snippet}
{#if loaded && canApprove}{@render refunds()}{/if}
{#if opened}
	<RefundPanel refund={opened} {message} onclose={() => (opened = null)} ondecide={(action, reason) => decide(opened!, action, reason)} />
{/if}
<LoadState {loaded} {message} what={t('payments.title')} onretry={load} />

{#if loaded}<div class="sums"><div class="tiles">
		{#if owed && isToday}<div class="due"><StatTile label={t('payments.toCollect')} value={roundMoney(owed.amount, owed.currency)} note={t(owed.guests === 1 ? 'payments.owedOne' : 'payments.owedMany', { n: owed.guests })} />
			<div class="links">{#if isToday && owed && owed.guests}<a href="/today">{t('payments.seeWhoOwes')}</a>{/if}{#if isToday && monthly && owed}<a href="/money/statements">{t('payments.monthly', { amount: formatMoney(monthly, owed.currency) })}</a>{/if}</div></div>{/if}
	<StatTile label={isToday ? t('payments.takenToday') : t('payments.takenRange', { range })} value={roundMoney(total, currency)} note={yesterday === null ? count : `${count} · ${t(isToday ? 'payments.vsYesterday' : 'payments.vsBefore', { amount: formatMoney(yesterday, currency) })}`} /></div>
<div class="tiles">{#each Object.entries(data.totals) as [method, amount] (method)}
		<StatTile label={methodWords[method] ?? method} value={roundMoney(amount, currency)} note={isToday ? t('payments.today') : range} />
	{/each}
</div>
</div>{/if}

{#if loaded}
	{#if !canApprove && data.pendingRefunds.length}{@render refunds()}{/if}

	{#if loaded && transfers.length}
		<Section title={t('payments.transfers')} note={t('payments.transfersNote')}>
			<DataTable flush label={t('payments.transfers')} rows={transfers} columns={transferColumns} rowKey={(x) => x.id}>
				{#snippet cell(x, column)}{column.value(x)}{/snippet}
				{#snippet empty()}{''}{/snippet}
			</DataTable>
		</Section>
	{/if}

	<Section title={isToday ? t('payments.list') : t('payments.listRange', { range })}>
		<DataTable flush label={isToday ? t('payments.list') : t('payments.listRange', { range })} rows={data.payments.slice(0, shown)} columns={paymentColumns} rowKey={(p) => p.id} onopen={(p) => goto(`/calendar?reservation=${p.reservationId}`)}>
			{#snippet cell(p, column)}
				{#if column.id === 'status'}
					<StatusBadge tone={p.status === 'paid' ? 'success' : 'neutral'}>{column.value(p)}</StatusBadge>
				{:else}
					{column.value(p)}
				{/if}
			{/snippet}
			{#snippet empty()}
				<EmptyState title={t('payments.emptyTitle')} text={isToday ? t('payments.empty') : t('payments.emptyRange')}>
					{#snippet action()}<Button href="/calendar" variant="secondary">{t('payments.emptyAction')}</Button>{/snippet}
				</EmptyState>
			{/snippet}
		</DataTable>
		{#if data.payments.length > shown}<div><Button variant="secondary" onclick={() => (shown += 25)}>{t('payouts.more')}</Button></div>{/if}
	</Section>
{/if}

<style>
	.tiles {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(100%, var(--tile-min-width)), 1fr));
		gap: var(--gap-group);
	}
	.range {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, var(--field-min)));
		gap: var(--gap-related);
	}
	.sums {
		display: flex;
		flex-direction: column;
		gap: var(--gap-group);
	}
	.due {
		display: flex;
		flex-direction: column;
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		background: var(--color-surface);
	}
	.due > :global(.tile) {
		border: 0;
		background: transparent;
	}
	.due > .links {
		padding-inline: var(--pad-card);
		padding-block-end: var(--space-2);
	}
	@media (width < 640px) {
		.range {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
	}
	.row-actions {
		display: inline-flex;
		gap: var(--gap-related);
	}
	.links {
		display: flex;
		flex-wrap: wrap;
		gap: var(--gap-related) var(--gap-group);
	}
	.links:empty {
		display: none;
	}
	.links a {
		display: inline-flex;
		align-items: center;
		min-block-size: var(--control-height);
		color: var(--color-action-ink);
	}
	.take {
		display: flex;
		flex-direction: column;
		gap: var(--gap-group);
	}

	.muted {
		margin: 0;
		color: var(--color-text-muted);
	}
	/* two tiles to a row on a tablet: an odd last tile takes the whole row, never sits alone */
	@media (640px <= width < 1024px) {
		.tiles > :global(:last-child:nth-child(odd)) {
			grid-column: 1 / -1;
		}
	}
</style>
