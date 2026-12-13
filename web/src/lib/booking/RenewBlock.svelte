<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import { connection } from '#lib/shell/connection.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import Field from '#lib/ui/Field.svelte';
	import PanelSection from '#lib/ui/PanelSection.svelte';
	import Select from '#lib/ui/Select.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import { formatDay } from './dates.ts';
	import { amountExample, currencySymbol, fullMoney, liveAmount, parseMoney } from './money.ts';
	import type { BillingPeriod } from './types.ts';

	type Props = { id: string; periods: BillingPeriod[]; currency: string; onchange: () => void };
	let { id, periods, currency, onchange }: Props = $props();

	type Cost = { from: string; monthlyRent: number; total: number; previousTotal: number; balance: number; currency: string };
	// Months already sent keep their rent, so only the ones still upcoming or in draft are offered.
	const months = $derived(periods.filter((m) => m.status === 'upcoming' || m.status === 'draft'));
	let from = $derived(months[0]?.from ?? '');
	const now = $derived(months.find((m) => m.from === from)?.rent);
	let rent = $state('');
	let cost = $state<Cost | null>(null);
	let asking = $state(false);
	let message = $state('');
	// A cost shown for one month and rent must not stay on screen after either changes.
	$effect(() => {
		void [from, rent];
		cost = null;
	});
	const money = (n: number) => fullMoney(n, currency);

	const monthlyRent = $derived(parseMoney(rent, currency));
	const badRent = $derived(t('panel.badAmount', { example: amountExample(currency) }));
	async function send(preview: boolean) {
		message = '';
		if (monthlyRent === null) return;
		try {
			const r = await api.post<Cost>(`/api/reservations/${id}/long-stay/renew`, { from, monthlyRent, preview });
			if (preview) cost = r;
			else {
				asking = false;
				cost = null;
				toasts.show(t('renew.done', { day: formatDay(from) }));
				onchange();
			}
		} catch (e) {
			asking = false;
			cost = null;
			message = errorText(e);
		}
	}
</script>

{#if months.length}
	<PanelSection title={t('renew.title')}>
		{#if message}<p class="notice danger" role="alert">{message}</p>{/if}
		<form onsubmit={(e) => { e.preventDefault(); void send(true); }}>
			<Select label={t('renew.from')} bind:value={from} options={months.map((m) => ({ id: m.from, label: t('renew.month', { seq: m.seq, from: formatDay(m.from) }) }))} />
			{#if now}<p class="muted">{t('renew.now', { amount: money(now) })}</p>{/if}
			<Field label={t('renew.rent')} inputmode="decimal" unit={currencySymbol(currency)} format={(v) => liveAmount(v, currency)} bind:value={rent} error={rent.trim() && monthlyRent === null ? badRent : undefined} />
			{#if !cost}<div><Button type="submit" variant="secondary" disabled={!connection.online || monthlyRent === null}>{t('renew.cost')}</Button></div>{/if}
		</form>
		{#if cost}
			<p>{t('renew.effect', { total: money(cost.total), before: money(cost.previousTotal), owed: money(Math.max(cost.balance, 0)) })}</p>
			<div><Button variant="secondary" disabled={!connection.online} onclick={() => (asking = true)}>{t('renew.give')}</Button></div>
		{/if}
	</PanelSection>

	<Dialog title={cost ? t('renew.confirm', { day: formatDay(from) }) : ''} bind:open={asking}>
		<p>{t('renew.final')}</p>
		{#snippet actions()}
			<Button variant="quiet" onclick={() => (asking = false)}>{t('renew.keep')}</Button>
			<Button onclick={() => send(false)}>{t('renew.give')}</Button>
		{/snippet}
	</Dialog>
{/if}

<style>
	p {
		margin: 0;
	}
	form {
		display: flex;
		flex-direction: column;
		gap: var(--gap-group);
	}
</style>
