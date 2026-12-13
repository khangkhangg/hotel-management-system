<script lang="ts">
	import { api, ApiError } from '#lib/api.ts';
	import { fullMoney } from '#lib/booking/money.ts';
	import Button from '#lib/ui/Button.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import Field from '#lib/ui/Field.svelte';
	import DateSheet from './parts/DateSheet.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import { dayBefore, guestDay, plainDates, type Bill, type Bills } from './monthly.ts';
	import { bankFields } from './stay.ts';

	type Props = { token: string; locale: string; data: Bills; t: (key: string, params?: Record<string, string | number>) => string; onchange: () => void };
	let { token, locale, data, t, onchange }: Props = $props();

	const money = (n: number) => fullMoney(n, data.currency, locale);
	const day = (iso: string) => guestDay(iso, locale);
	// the server writes bill lines in English: known names are translated, and dates read in the guest's way
	const lineName = (text: string) => {
		const key = `guest.extra.name.${text.toLowerCase().replace(/[^a-z0-9]+/g, '_')}`;
		return t(key) === key ? plainDates(text.replace(/(\d{4}-\d{2}-\d{2}) to (?=\d{4}-)/, '$1 - '), locale) : t(key);
	};
	const unpaid = $derived(data.bills.filter((b) => b.status !== 'paid'));
	const next = $derived(unpaid[0]);

	let paying = $state<Bill | null>(null);
	let note = $state('');
	let message = $state('');
	let busy = $state(false);

	type Cost = { moveOut: string; lastNight: string; earliest: string; balance: number; depositHeld: number; depositReturnDays: number };
	let noticing = $state(false);
	let confirming = $state(false);
	let moveOut = $state('');
	let picking = $state(false);
	let cost = $state<Cost | null>(null);

	const why = (e: unknown) => (e instanceof ApiError && t(`bills.error.${e.code}`) !== `bills.error.${e.code}` ? t(`bills.error.${e.code}`) : t('guest.error.generic'));

	async function preview(date: string) {
		message = '';
		cost = null;
		try {
			cost = await api.post<Cost>(`/api/manage/${token}/notice`, { moveOut: date, preview: true });
			moveOut = cost.moveOut;
		} catch (e) {
			message = why(e);
		}
	}

	async function sendNotice() {
		busy = true;
		try {
			await api.post(`/api/manage/${token}/notice`, { moveOut, preview: false });
			confirming = noticing = false;
			onchange();
		} catch (e) {
			confirming = false;
			message = why(e);
		}
		busy = false;
	}

	async function sent(bill: Bill) {
		busy = true;
		message = '';
		try {
			await api.post(`/api/manage/${token}/bills/${bill.id}/sent`, { note });
			paying = null;
			note = '';
			onchange();
		} catch (e) {
			message = why(e);
		}
		busy = false;
	}

	async function copy(value: string) {
		try {
			await navigator.clipboard.writeText(value);
			message = t('guest.copied');
		} catch {
			/* the value is on the screen to copy by hand */
		}
	}
</script>

{#if next}
	<div class="box stack">
		<p><strong>{t('bills.next', { date: day(next.dueOn) })}</strong> <StatusBadge tone={next.status === 'late' ? 'danger' : 'warning'}>{t(`bills.status.${next.status}`)}</StatusBadge></p>
		<p class="amount">{money(next.owed)}</p>
		{#if next.status === 'late'}<p>{t('bills.daysLate', { count: next.daysLate })}</p>{/if}
		{#if next.lateFeeFrom}<p class="muted">{t('bills.lateFee', { fee: money(next.lateFee ?? 0), date: day(next.lateFeeFrom) })}</p>{/if}
		{#if next.sentOn}<p role="status">{t('bills.sentOn', { date: day(next.sentOn) })}</p>{/if}
		{#if unpaid.length > 1}<p class="muted">{t('bills.moreOpen', { count: unpaid.length - 1 })}</p>{/if}
		<div><Button onclick={() => { message = ''; paying = next; }}>{t('bills.pay')}</Button></div>
	</div>
{:else}
	<p>{t('bills.nothing')}</p>
{/if}

<section class="stack" aria-label={t('bills.title')}>
	<h3>{t('bills.title')}</h3>
	{#each data.bills as b, i (b.id)}
		<details class="box" open={i === 0 && b.status !== 'paid'}>
			<summary>{day(b.from)} – {day(b.to)} · {money(b.total)} · {t(`bills.status.${b.status}`)}</summary>
			<ul class="plain">
				{#each b.lines as l, n (n)}<li><span>{lineName(l.description)}</span><span>{money(l.amount)}</span></li>{/each}
			</ul>
			{#if b.metersMissing}<p class="muted">{t('bills.metersMissing')}</p>{/if}
			{#if b.status !== 'paid' && b !== next}<Button variant="secondary" onclick={() => (paying = b)}>{t('bills.payOther', { date: day(b.dueOn) })}</Button>{/if}
		</details>
	{/each}
	{#if data.upcoming}<p class="muted">{t('bills.upcoming', { count: data.upcoming })}</p>{/if}
</section>

<section class="box stack" aria-label={t('bills.deposit')}>
	<h3>{t('bills.deposit')}</h3>
	<p>{t('bills.depositHeld', { amount: money(data.deposit.held) })}</p>
	{#if data.deposit.applied}<p>{t('bills.depositApplied', { amount: money(data.deposit.applied) })}</p>{/if}
	{#if data.deposit.returned}<p>{t('bills.depositReturned', { amount: money(data.deposit.returned) })}</p>{/if}
	<p class="muted">{data.deposit.refundBy ? t('bills.refundBy', { date: day(data.deposit.refundBy) }) : t('bills.depositRule', { count: data.deposit.returnDays })}</p>
</section>

{#if data.room}<p>{t('manage.room')}: {data.room}</p>{/if}
{#if data.notice?.moveOut}
	<p role="status">{t('bills.noticeGiven', { date: day(dayBefore(data.notice.moveOut)) })}</p>
{:else if data.notice}
	<div><Button variant="quiet" onclick={() => { noticing = true; void preview(''); }}>{t('bills.notice')}</Button></div>
{/if}

{#if paying}
	<SidePanel title={t('bills.pay')} open onclose={() => (paying = null)}>
		<p class="amount">{money(paying.owed)}</p>
		<p class="muted">{t('bills.due', { date: day(paying.dueOn) })}</p>
		<ul class="plain">
			{#each bankFields(data.bankDetails) as f, n (n)}
				<li><span>{#if f.label}<span class="muted">{f.label}</span>{' '}{/if}<span>{f.value}</span></span>{#if f.label}<Button variant="quiet" onclick={() => copy(f.value)}>{t('guest.copyField', { field: f.label })}</Button>{/if}</li>
			{/each}
		</ul>
		<p class="muted">{t('guest.done.reference')}</p>
		<p class="amount">{paying.reference}</p>
		<div><Button variant="secondary" onclick={() => copy(paying!.reference)}>{t('bills.copyReference')}</Button></div>
		<p>{t('bills.writeReference')}</p>
		<p class="muted">{t('bills.difference')}</p>
		{#if paying.sentOn}
			<p role="status">{t('bills.sentOn', { date: day(paying.sentOn) })}</p>
		{:else}
			<Field label={t('bills.sentNote')} bind:value={note} />
			<div><Button variant="quiet" disabled={busy} onclick={() => sent(paying!)}>{t('bills.sent')}</Button></div>
		{/if}
		{#if message}<p role="status">{message}</p>{/if}
	</SidePanel>
{/if}

{#if noticing}
	<SidePanel title={t('bills.notice')} open onclose={() => (noticing = false)}>
		<Button type="button" variant="secondary" onclick={() => (picking = true)}>{t('bills.moveOut')}{#if moveOut}: <bdi>{day(moveOut)}</bdi>{/if}</Button>
		<DateSheet bind:open={picking} from={moveOut} {locale} {t} single title={t('bills.moveOut')} onchange={(f) => (moveOut = f)} />
		<div><Button variant="quiet" onclick={() => preview(moveOut)}>{t('bills.showCost')}</Button></div>
		<div role="status" class="stack">
			{#if cost && cost.moveOut === moveOut}
				<p>{t('bills.cost', { date: day(cost.lastNight), amount: money(Math.max(cost.balance, 0)) })}</p>
				<p>{t('bills.costDeposit', { amount: money(cost.depositHeld), count: cost.depositReturnDays })}</p>
			{/if}
			{#if message}<p>{message}</p>{/if}
		</div>
		{#snippet actions()}
			<Button variant="secondary" disabled={!cost || cost.moveOut !== moveOut} onclick={() => (confirming = true)}>{t('bills.sendNotice')}</Button>
		{/snippet}
	</SidePanel>
{/if}

{#if confirming}
	<Dialog title={t('bills.confirmTitle', { date: day(moveOut) })} open onclose={() => (confirming = false)}>
		<p>{t('bills.confirmText')}</p>
		{#snippet actions()}
			<Button variant="secondary" disabled={busy} onclick={sendNotice}>{t('bills.sendNotice')}</Button>
			<Button variant="quiet" onclick={() => (confirming = false)}>{t('bills.keepStay')}</Button>
		{/snippet}
	</Dialog>
{/if}

<style>
	h3,
	p {
		margin: 0;
	}
	h3 {
		font: var(--font-heading);
	}
	.stack {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
	}
	.box {
		padding: var(--space-3);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-md);
	}
	.amount {
		font: var(--font-heading);
		overflow-wrap: anywhere;
	}
	summary {
		min-block-size: var(--control-height);
		cursor: pointer;
	}
	.plain {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.plain li {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		align-items: center;
		gap: var(--gap-related);
		overflow-wrap: anywhere;
	}
	.muted {
		color: var(--color-text-muted);
	}
</style>
