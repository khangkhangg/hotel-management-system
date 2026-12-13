<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import { connection } from '#lib/shell/connection.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import Choice from '#lib/ui/Choice.svelte';
	import Field from '#lib/ui/Field.svelte';
	import PanelSection from '#lib/ui/PanelSection.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import { amountExample, currencySymbol, formatMoney, groupedAmount, liveAmount, parseMoney } from './money.ts';
	import type { Deposit } from './types.ts';

	type Props = { id: string; deposit: Deposit; balance: number; currency: string; status: string; onchange: () => void };
	let { id, deposit, balance, currency, status, onchange }: Props = $props();

	const methods = $derived(['cash', 'card_terminal', 'bank_transfer', 'other'].map((id) => ({ id, label: t(`statements.method.${id}`) })));
	const money = (n: number) => formatMoney(n, currency);
	const role = $derived(session.effectiveRole ?? '');
	const desk = $derived(['owner', 'manager', 'front_desk'].includes(role));
	const ended = $derived(['checked_out', 'cancelled', 'no_show'].includes(status));
	const toTake = $derived(Math.max(deposit.due - deposit.held - deposit.applied - deposit.returned, 0));
	// A waiting return already holds its share.
	const credit = $derived(deposit.back ?? 0);
	const free = $derived(deposit.held - deposit.waiting + credit);
	const toApply = $derived(Math.max(Math.min(free, balance), 0));

	let method = $state('cash');
	// The usual amounts start filled in, and follow the figures after each change.
	let take = $derived(toTake ? groupedAmount(toTake, currency) : '');
	let apply = $derived(toApply ? groupedAmount(toApply, currency) : '');
	let why = $state('');
	const uses = $derived(deposit.uses ?? []);
	let picked = $state('bill');
	const use = $derived(uses.includes(picked) ? picked : uses[0]);
	const useLabels: Record<string, string> = { bill: t('deposit.useBill'), damage: t('deposit.useDamage') };
	let back = $derived(free > 0 ? groupedAmount(free, currency) : '');
	let reason = $state(t('deposit.returnReason'));
	let message = $state('');

	async function send(path: string, text: string, body: (amount: number) => object, done: string) {
		message = '';
		const amount = parseMoney(text, currency);
		if (amount === null) return void (message = t('panel.badAmount', { example: amountExample(currency) }));
		try {
			const r = await api.post<{ status?: string }>(`/api/reservations/${id}/deposit${path}`, body(amount));
			toasts.show(r?.status === 'pending' ? t('panel.refundWaits') : done);
			why = '';
			onchange();
		} catch (e) {
			message = errorText(e);
		}
	}
</script>

<PanelSection title={t('deposit.title')}>
	{#if message}<p class="notice danger" role="alert">{message}</p>{/if}
	{#if deposit.held}<p class="due-line">{t('deposit.held', { amount: money(deposit.held) })}</p>{/if}
	{#if toTake && !ended}<p class="due-line">{t('deposit.due', { amount: money(toTake) })}</p>{/if}
	{#if deposit.applied}<p>{t('deposit.applied', { amount: money(deposit.applied) })}</p>{/if}
	{#if deposit.returned}<p>{t('deposit.returned', { amount: money(deposit.returned) })}</p>{/if}
	{#if credit}<p>{t('deposit.credit', { amount: money(credit) })}</p>{/if}
	{#if deposit.waiting}<p>{t('deposit.waiting', { amount: money(deposit.waiting) })}</p>{/if}

	{#if desk && toTake && !ended}
		<form onsubmit={(e) => { e.preventDefault(); void send('', take, (amount) => ({ method, amount, note: '' }), t('deposit.taken')); }}>
			<Choice label={t('panel.method')} options={methods} value={method} onchange={(m) => (method = m)} />
			<Field label={t('panel.amount')} inputmode="decimal" unit={currencySymbol(currency)} format={(v) => liveAmount(v, currency)} bind:value={take} />
			<div><Button type="submit" variant="secondary" disabled={!connection.online || !take.trim()}>{t('deposit.take')}</Button></div>
		</form>
	{/if}

	{#if uses.length && toApply}
		<details>
			<summary>{t('deposit.apply')}</summary>
			<form onsubmit={(e) => { e.preventDefault(); void send('/apply', apply, (amount) => ({ amount, use, reason: why.trim() }), t('deposit.appliedDone')); }}>
				<Field label={t('panel.amount')} inputmode="decimal" unit={currencySymbol(currency)} format={(v) => liveAmount(v, currency)} bind:value={apply} />
				{#if uses.length > 1}<Choice label={t('deposit.use')} options={uses.map((id) => ({ id, label: useLabels[id] }))} value={use} onchange={(u) => (picked = u)} />{/if}
				<Field label={t('deposit.why')} bind:value={why} />
				<div><Button type="submit" variant="secondary" disabled={!connection.online || !apply.trim() || !why.trim()}>{t('deposit.applyButton')}</Button></div>
			</form>
		</details>
	{/if}

	{#if free > 0 && !ended}
		<p class="muted">{t('deposit.later')}</p>
	{:else if free > 0 && desk}
		<details>
			<summary>{t('deposit.return')}</summary>
			<form onsubmit={(e) => { e.preventDefault(); void send('/refund', back, (amount) => ({ amount, reason: reason.trim() }), t('panel.refunded')); }}>
				<Field label={t('panel.amount')} inputmode="decimal" unit={currencySymbol(currency)} format={(v) => liveAmount(v, currency)} bind:value={back} />
				<Field label={t('panel.refundReason')} bind:value={reason} />
				<div><Button type="submit" variant="secondary" disabled={!connection.online || !back.trim() || !reason.trim()}>{t('deposit.refundButton', { amount: money(parseMoney(back, currency) ?? 0) })}</Button></div>
			</form>
		</details>
	{/if}
</PanelSection>

<style>
	p {
		margin: 0;
	}
	form {
		display: flex;
		flex-direction: column;
		gap: var(--gap-group);
	}
	summary {
		min-block-size: var(--control-height);
		align-content: center;
		cursor: pointer;
		font: var(--font-control);
	}
	details form {
		padding-block-start: var(--space-2);
	}
	.due-line {
		font: var(--font-body-strong);
	}
	.muted {
		color: var(--color-text-muted);
	}
</style>
