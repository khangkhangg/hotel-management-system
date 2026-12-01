<script lang="ts">
	// The late fee of one month on the stay: ask to have it waived, or take that request back.
	import { api, errorText } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import { connection } from '#lib/shell/connection.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import Field from '#lib/ui/Field.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import { formatMoney } from './money.ts';
	import type { BillingPeriod } from './types.ts';

	type Month = Pick<BillingPeriod, 'id' | 'status' | 'owed' | 'lateFee' | 'waiverId' | 'waiverMine'>;
	type Props = { month: Month; currency: string; canWaive: boolean; onchange: () => void };
	let { month, currency, canWaive, onchange }: Props = $props();

	let asking = $state(false);
	let reason = $state('');
	let message = $state('');
	const amount = $derived(formatMoney(month.lateFee ?? 0, currency));

	async function send(path: string, body: unknown, done: string) {
		message = '';
		try {
			if (body === undefined) await api.post(path);
			else await api.post(path, body);
			asking = false;
			toasts.show(done);
			onchange();
		} catch (e) {
			message = errorText(e);
		}
	}
</script>

{#if month.status === 'open' && month.owed > 0 && month.lateFee}
	<div class="late">
		<small>{t('billFee.includes', { amount })}</small>
		{#if month.waiverId}
			<StatusBadge tone="neutral">{t('billFee.waitingOwner')}</StatusBadge>
			{#if month.waiverMine}
				<Button
					variant="quiet"
					disabled={!connection.online}
					onclick={() => send(`/api/late-fee-waivers/${month.waiverId}/withdraw`, undefined, t('billFee.withdrawn'))}>{t('billFee.withdraw')}</Button
				>
			{/if}
		{:else}
			<Button variant="quiet" disabled={!connection.online} onclick={() => ((reason = ''), (message = ''), (asking = true))}
				>{t(canWaive ? 'billFee.waiveShort' : 'billFee.ask')}</Button
			>
		{/if}
	</div>
	{#if message && !asking}<p class="notice danger" role="alert">{message}</p>{/if}
{/if}{#if asking}
	<Dialog title={t(canWaive ? 'billFee.waiveTitle' : 'billFee.askTitle', { amount })} open={true} onclose={() => (asking = false)}>
		<form
			id="late-waive-{month.id}"
			onsubmit={(e) => (e.preventDefault(), send(`/api/billing-periods/${month.id}/late-fee/waiver`, { reason }, t(canWaive ? 'billFee.waived' : 'billFee.sent')))}
		>
			<Field label={t('billFee.reason')} bind:value={reason} />
			{#if message}<p class="notice danger" role="alert">{message}</p>{/if}
		</form>
		{#snippet actions()}<Button type="submit" form="late-waive-{month.id}" disabled={!reason.trim()}>{t(canWaive ? 'billFee.waiveShort' : 'billFee.send')}</Button>{/snippet}
	</Dialog>
{/if}

<style>
	.late {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--gap-related);
	}
	small {
		color: var(--color-text-muted);
	}
</style>
