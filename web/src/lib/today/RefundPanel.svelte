<script lang="ts">
	import { formatMoney } from '#lib/booking/money.ts';
	import { t } from '#lib/i18n.ts';
	import { connection } from '#lib/shell/connection.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import Field from '#lib/ui/Field.svelte';

	type Refund = { code: string; guestName: string; amount: number; currency: string; reason: string; method?: string; askedBy?: string };
	let { refund, message = '', onclose, ondecide }: { refund: Refund; message?: string; onclose: () => void; ondecide: (action: 'approve' | 'reject', reason?: string) => Promise<void> } = $props();
	let busy = $state(false);
	let reason = $state('');
	async function decide(action: 'approve' | 'reject') {
		busy = true;
		await ondecide(action, reason.trim());
		busy = false;
	}
</script>

<SidePanel title={t('today.refundTitle', { guest: refund.guestName })} open {onclose}>
	{#if message}<p class="notice danger" role="alert">{message}</p>{/if}
	<dl>
		<dt>{t('panel.amount')}</dt><dd>{formatMoney(refund.amount, refund.currency)}</dd>
		{#if refund.askedBy}<dt>{t('payments.askedBy')}</dt><dd>{refund.askedBy}</dd>{/if}
		<dt>{t('payments.reason')}</dt><dd>{refund.reason}</dd>
		<dt>{t('payments.booking')}</dt><dd>{refund.code}</dd>
		{#if refund.method}<dt>{t('payments.wayBack')}</dt><dd>{t(`statements.method.${refund.method}`)}</dd>{/if}
	</dl>
	<Field label={t('payments.rejectReason')} bind:value={reason} maxlength={500} />
	{#if !reason.trim()}<p class="muted">{t('payments.rejectNeedsReason')}</p>{/if}
	{#snippet actions()}
		<Button variant="secondary" disabled={busy || !connection.online || !reason.trim()} onclick={() => decide('reject')}>{t('payments.reject')}</Button>
		<Button disabled={busy || !connection.online} onclick={() => decide('approve')}>{t('payments.approveAmount', { amount: formatMoney(refund.amount, refund.currency) })}</Button>
	{/snippet}
</SidePanel>

<style>
	dl { display: grid; grid-template-columns: auto 1fr; gap: var(--space-2); margin: 0; }
	dd { margin: 0; }
</style>
