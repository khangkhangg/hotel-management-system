<script lang="ts">
	import { onMount } from 'svelte';
	import { api, errorText } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import Button from '#lib/ui/Button.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import Field from '#lib/ui/Field.svelte';
	import { formatDay } from './dates.ts';
	import { formatMoney } from './money.ts';

	type Cost = { early: boolean; rentTo: string; total: number; previousTotal: number; balance: number; currency: string };
	type Props = { id: string; cost: Cost; manager: boolean; onclose: () => void; ondone: () => void };
	let { id, cost, manager, onclose, ondone }: Props = $props();

	let sooner = $state<Cost | null>(null);
	let reason = $state('');
	let message = $state('');
	const money = (n: number) => formatMoney(n, cost.currency);
	const path = () => `/api/reservations/${id}/check-out`;
	const words = (c: Cost) => ({ day: formatDay(c.rentTo), total: money(c.total), before: money(c.previousTotal), owed: money(Math.max(c.balance, 0)) });

	onMount(async () => {
		// Any reason shows what ending the rent today would cost; a preview records nothing.
		if (manager) sooner = await api.post<Cost>(path(), { preview: true, reason: 'preview' }).catch(() => null);
	});

	async function confirm(why: string) {
		message = '';
		try {
			await api.post(path(), why ? { confirm: true, reason: why } : { confirm: true });
			ondone();
		} catch (e) {
			message = errorText(e);
		}
	}
</script>

<Dialog title={t('earlyOut.title')} open={true} {onclose}>
	{#if message}<p class="notice danger" role="alert">{message}</p>{/if}
	<p>{t('earlyOut.runs', words(cost))}</p>
	{#if sooner}
		<p>{t('earlyOut.sooner', words(sooner))}</p>
		<Field label={t('earlyOut.reason')} bind:value={reason} maxlength={500} />
	{/if}
	{#snippet actions()}
		<Button onclick={() => confirm('')}>{t('panel.checkOut')}</Button>
		{#if sooner}<Button variant="secondary" disabled={!reason.trim()} onclick={() => confirm(reason.trim())}>{t('earlyOut.endToday')}</Button>{/if}
		<Button variant="quiet" onclick={onclose}>{t('lateFee.keep')}</Button>
	{/snippet}
</Dialog>
