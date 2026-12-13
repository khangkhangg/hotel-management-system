<script lang="ts">
	import { dateFormat } from '#lib/format.ts';
	import { goto } from '$app/navigation';
	import { api, ApiError, errorText } from '#lib/api.ts';
	import { formatDay } from '#lib/booking/dates.ts';
	import { meterText } from '#lib/booking/stayText.ts';
	import { amountExample, currencySymbol, groupedAmount, liveAmount, parseMoney, fullMoney } from '#lib/booking/money.ts';
	import { t } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import { connection } from '#lib/shell/connection.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import Choice from '#lib/ui/Choice.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Field from '#lib/ui/Field.svelte';
	import OverPaid from '#lib/ui/OverPaid.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import SearchBox from '#lib/ui/SearchBox.svelte';
	import Section from '#lib/ui/Section.svelte';
	import Segmented from '#lib/ui/Segmented.svelte';
	import StatTile from '#lib/ui/StatTile.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';

	type Bill = { id: string; reservationId: string; folioId: string; guest: string; room: string; seq: number; from: string; dueOn: string; status: 'draft' | 'open' | 'late' | 'paid'; daysLate: number; total: number; owed: number; metersMissing: boolean; lateFee?: number; waiver?: string; reference: string; guestSentOn?: string; guestSentNote?: string; cancelled?: boolean; lines: { description: string; amount: number }[] };
	type Data = { currency: string; rows: Bill[]; billed: { amount: number; count: number }; late: number; deposits: number | null; canWaive?: boolean };

	let data = $state<Data>({ currency: session.currency, rows: [], billed: { amount: 0, count: 0 }, late: 0, deposits: null });
	let loaded = $state(false);
	let message = $state('');
	let filter = $state('all');
	let search = $state('');
	const manager = $derived(session.effectiveRole === 'owner' || session.effectiveRole === 'manager');

	async function load() {
		try {
			message = '';
			data = await api.get<Data>('/api/statements');
			loaded = true;
		} catch (e) {
			message = errorText(e);
		}
	}
	$effect(() => {
		load();
	});

	const money = (n: number) => fullMoney(n, data.currency);
	const month = (day: string) => dateFormat({ month: 'long', timeZone: 'UTC' }).format(new Date(day));
	const lateCount = $derived(data.rows.filter((b) => b.status === 'late').length);
	const rows = $derived(data.rows.filter((b) => (filter === 'all' || b.status === filter) && `${b.guest} ${b.room} ${b.reference}`.toLocaleLowerCase().includes(search.trim().toLocaleLowerCase())));
	const status = (b: Bill) => (b.status === 'late' ? t(b.daysLate === 1 ? 'statements.lateOne' : 'statements.lateDays', { n: b.daysLate }) : t(`statements.${b.status}`));
	const billName = (b: Bill) => (b.cancelled ? t('statements.cancelledOf', { guest: b.guest }) : t('statements.billOf', { guest: b.guest, month: month(b.from) }));
	const tones = { late: 'danger', open: 'info', draft: 'neutral', paid: 'success' } as const;
	const filters = ['all', 'late', 'open', 'paid', 'draft'].map((id) => ({ id, label: t(`statements.${id}`) }));
	const columns = [
		{ id: 'guest', label: t('arrivals.guest'), value: (b: Bill) => b.guest, priority: 'main' as const },
		{ id: 'room', label: t('statements.room'), value: (b: Bill) => b.room || t('statements.noRoom'), priority: 'detail' as const },
		{ id: 'bill', label: t('statements.bill'), value: (b: Bill) => (b.cancelled ? t('statements.cancelFee') : month(b.from)), priority: 'detail' as const },
		{ id: 'amount', label: t('panel.amount'), value: (b: Bill) => money(b.status === 'paid' ? b.total : b.owed), priority: 'detail' as const, align: 'end' as const },
		{ id: 'due', label: t('statements.due'), value: (b: Bill) => (b.dueOn ? formatDay(b.dueOn).replace(' ', ' ') : ''), priority: 'extra' as const },
		{ id: 'status', label: t('arrivals.status'), value: status, priority: 'status' as const },
		{ id: 'actions', label: t('staff.col.actions'), value: () => '', priority: 'detail' as const, align: 'end' as const, hideLabel: true }
	];

	let taking = $state(false);
	let checking = $state(false);
	let chosen = $state<Bill | null>(null);
	let method = $state('cash');
	let amount = $state('');
	let note = $state('');
	let error = $state('');
	let over = $state<number | null>(null); // the amount a payment went above the bill
	$effect(() => {
		amount;
		over = null;
	});
	let waiving = $state(false);
	let reason = $state('');
	const methods = ['cash', 'card_terminal', 'bank_transfer', 'other'].map((id) => ({ id, label: t(`statements.method.${id}`) }));

	function openTake(b: Bill) {
		chosen = b;
		method = 'cash';
		amount = groupedAmount(b.owed, data.currency);
		note = b.reference;
		error = '';
		taking = true;
	}
	function openCheck(b: Bill) {
		chosen = b;
		error = '';
		checking = true;
	}
	function openWaive(b: Bill) {
		chosen = b;
		reason = '';
		error = '';
		waiving = true;
	}
	const waive = () => send(`/api/billing-periods/${chosen!.id}/late-fee/waiver`, { reason }, t(data.canWaive ? 'billFee.waived' : 'billFee.sent'));
	const waiveTitle = $derived(chosen ? t(data.canWaive ? 'billFee.waiveTitle' : 'billFee.askTitle', { amount: money(chosen.lateFee ?? 0) }) : '');

	let sending = false; // a second press while the first is saving would post the money twice
	async function send(path: string, body: unknown, done: string) {
		over = null;
		if (sending) return;
		sending = true;
		try {
			await api.post(path, body, crypto.randomUUID());
			taking = checking = waiving = false;
			toasts.show(done);
			await load();
		} catch (e) {
			if (e instanceof ApiError && e.code === 'over_balance') over = Number(e.detail.amount) - Number(e.detail.balance);
			else error = errorText(e);
		} finally {
			sending = false;
		}
	}
	const takeCents = $derived(parseMoney(amount, data.currency));
	const badAmount = $derived(t('panel.badAmount', { example: amountExample(data.currency) }));
	function take(accept = false) {
		if (!chosen || takeCents == null) return;
		send(`/api/folios/${chosen.folioId}/payments`, { method, amount: takeCents, note, ...(accept ? { acceptCredit: true } : {}) }, t('panel.paymentTaken'));
	}
	const issue = (b: Bill, withoutReading: boolean) => send(`/api/billing-periods/${b.id}/statement`, withoutReading ? { withoutReading } : {}, t(b.status === 'draft' ? 'statements.issued' : 'statements.updated'));
</script>

<svelte:head><title>{t('statements.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('statements.title')} note={t('statements.note')} />
<LoadState {loaded} {message} what={t('statements.title')} onretry={load} />

{#if loaded}
	<div class="tiles">
		<StatTile label={t('statements.billed', { month: month(session.today) })} value={money(data.billed.amount)} note={t(data.billed.count === 1 ? 'statements.billOne' : 'statements.bills', { n: data.billed.count })} />
		<StatTile label={t('statements.late')} value={money(data.late)} note={lateCount === 1 ? t('statements.lateBillOne') : t('statements.lateBills', { n: lateCount })} />
		{#if data.deposits != null}<StatTile label={t('statements.deposits')} value={money(data.deposits)} note={t('statements.depositsNote')} />{/if}
	</div>
	<div class="filters">
		<Segmented options={filters} bind:value={filter} />
		<SearchBox label={t('statements.search')} bind:value={search} />
	</div>
	<Section title={t('statements.list')}>
		<DataTable flush labelled label={t('statements.list')} {rows} {columns} rowKey={(b) => b.id} onopen={(b) => goto(`/calendar?reservation=${b.reservationId}`)}>
			{#snippet cell(b, column)}
				{#if column.id === 'status'}
					<StatusBadge tone={tones[b.status]}>{status(b)}</StatusBadge>
					{#if b.metersMissing}<StatusBadge tone="warning">{t('statements.missing')}</StatusBadge>{/if}
					{#if b.cancelled}<StatusBadge tone="neutral">{t('statements.cancelled')}</StatusBadge>{/if}
					{#if b.waiver === 'pending'}<StatusBadge tone="neutral">{t('billFee.waitingOwner')}</StatusBadge>{/if}
				{:else if column.id === 'amount' && b.lateFee}
					{column.value(b)} <small>{t('billFee.includes', { amount: money(b.lateFee) })}</small>
				{:else if column.id === 'actions'}
					<span class="row-actions">
						{#if b.lateFee && !b.waiver && (b.status === 'open' || b.status === 'late')}
							<Button variant="quiet" disabled={!connection.online} onclick={() => openWaive(b)}>{t(data.canWaive ? 'billFee.waiveShort' : 'billFee.ask')} <span class="visually-hidden">{t('statements.forGuest', { guest: b.guest })}</span></Button>
						{/if}
						{#if b.status === 'draft' || b.metersMissing}
							<Button variant="secondary" onclick={() => openCheck(b)}>{t('statements.check')} <span class="visually-hidden">{t('statements.forGuest', { guest: b.guest })}</span></Button>
						{/if}
						{#if b.status === 'open' || b.status === 'late'}
							<Button variant="secondary" disabled={!connection.online} onclick={() => openTake(b)}>{t('panel.takePayment')} <span class="visually-hidden">{t('statements.fromGuest', { guest: b.guest })}</span></Button>
						{/if}
					</span>
				{:else}
					{column.value(b)}
				{/if}
			{/snippet}
			{#snippet empty()}<EmptyState title={t('statements.emptyTitle')} text={t('statements.empty')} />{/snippet}
		</DataTable>
	</Section>
{/if}

<SidePanel title={t('panel.takePayment')} bind:open={taking}>
	{#if chosen}
		<form id="bill-pay" class="stack" onsubmit={(e) => (e.preventDefault(), take())}>
			<p class="muted">{billName(chosen)}</p>
			<Choice label={t('panel.method')} options={methods} value={method} onchange={(id) => (method = id)} />
			<Field label={t('panel.amount')} bind:value={amount} inputmode="decimal" unit={currencySymbol(data.currency)} format={(v) => liveAmount(v, data.currency)} error={amount.trim() && takeCents === null ? badAmount : undefined} />
			<Field label={t('panel.note')} bind:value={note} />
			{#if over != null}<OverPaid extra={money(over)} onaccept={() => take(true)} />{/if}
			{#if error}<p class="notice danger" role="alert">{error}</p>{/if}
		</form>
	{/if}
	{#snippet actions()}<Button type="submit" form="bill-pay" disabled={takeCents === null} reason={takeCents === null ? badAmount : undefined}>{t('panel.takePayment')}</Button>{/snippet}
</SidePanel>

<SidePanel title={waiveTitle} bind:open={waiving}>
	<form id="bill-waive" class="stack" onsubmit={(e) => (e.preventDefault(), waive())}>
		<Field label={t('billFee.reason')} bind:value={reason} />
		{#if error}<p class="notice danger" role="alert">{error}</p>{/if}
	</form>
	{#snippet actions()}<Button type="submit" form="bill-waive" disabled={!reason.trim()}>{t(data.canWaive ? 'billFee.waiveShort' : 'billFee.send')}</Button>{/snippet}
</SidePanel>

<Dialog title={chosen ? billName(chosen) : ''} bind:open={checking}>
	{#if chosen && !chosen.cancelled}
		<div class="stack">
			<table class="lines">
				<tbody>
					{#each chosen.lines as line, i (i)}<tr><td>{meterText(line.description)}</td><td class="num">{money(line.amount)}</td></tr>{/each}
				</tbody>
				<tfoot><tr><th scope="row">{t('panel.total')}</th><td class="num">{money(chosen.total)}</td></tr></tfoot>
			</table>
			<p class="muted">{t('statements.dueRef', { due: formatDay(chosen.dueOn), reference: chosen.reference })}</p>
			{#if chosen.guestSentOn}<p class="notice">{t('statements.guestSent', { date: formatDay(chosen.guestSentOn) })} {chosen.guestSentNote}</p>{/if}
			{#if chosen.metersMissing}<p class="notice">{t(manager ? 'statements.missingManager' : 'statements.missingDesk')}</p>{/if}
			{#if error}<p class="notice danger" role="alert">{error}</p>{/if}
		</div>
	{/if}
	{#snippet actions()}
		{#if chosen}
			{#if chosen.metersMissing}
				<Button variant="secondary" onclick={() => send(`/api/reservations/${chosen!.reservationId}/meters/ask`, {}, t('statements.asked'))}>{t('statements.ask')}</Button>
				{#if chosen.status !== 'draft'}<Button onclick={() => issue(chosen!, false)}>{t('statements.addLines')}</Button>
				{:else if manager}<Button onclick={() => issue(chosen!, true)}>{t('statements.issueWithout')}</Button>{/if}
			{:else if chosen.status === 'draft'}
				<Button onclick={() => issue(chosen!, false)}>{t('statements.issue')}</Button>
			{/if}
		{/if}
	{/snippet}
</Dialog>

<style>
	.tiles {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(100%, var(--tile-min-width)), 1fr)); /* one column on a phone: a figure such as 11,000,000 does not fit half a screen */
		gap: var(--gap-group);
	}
	.filters {
		display: flex;
		flex-wrap: wrap;
		gap: var(--gap-related);
	}
	.row-actions {
		display: inline-flex;
		flex-wrap: wrap;
		gap: var(--gap-related);
	}
	.stack {
		display: flex;
		flex-direction: column;
		gap: var(--gap-group);
	}
	.lines {
		inline-size: 100%;
		border-collapse: collapse;
	}
	.num {
		text-align: end;
		font-variant-numeric: tabular-nums;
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
