<script lang="ts">
	import { onMount } from 'svelte';
	import { api, errorText } from '#lib/api.ts';
	import { addDays } from '#lib/booking/dates.ts';
	import { formatMoney } from '#lib/booking/money.ts';
	import { t } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import Section from '#lib/ui/Section.svelte';

	type Waiting = { id: string; code: string; guestName: string; amount: number; reason: string; currency: string };

	// The refunds that wait for a decision, decided in one click where the manager or owner already is.
	let { onchange, loaded = $bindable(false) }: { onchange?: () => void; loaded?: boolean } = $props();
	let waiting = $state<Waiting[]>([]);
	let message = $state('');

	async function load() {
		try {
			waiting = (await api.get<{ pendingRefunds: Waiting[] }>(`/api/payments?from=${session.today}&to=${addDays(session.today, 1)}`)).pendingRefunds;
		} catch {
			waiting = []; // the Payments screen shows the error; here the block stays out of the way
		}
		loaded = true;
	}

	async function decide(r: Waiting, action: 'approve' | 'reject') {
		message = '';
		try {
			await api.post(`/api/refunds/${r.id}/${action}`);
			await load();
			onchange?.();
		} catch (e) {
			message = errorText(e);
		}
	}

	onMount(() => {
		load();
		const timer = setInterval(load, 20_000);
		return () => clearInterval(timer);
	});

	const columns = [
		{ id: 'guest', label: t('arrivals.guest'), value: (r: Waiting) => `${r.guestName} (${r.code})`, priority: 'main' as const },
		{ id: 'amount', label: t('panel.amount'), value: (r: Waiting) => formatMoney(r.amount, r.currency), priority: 'status' as const, align: 'end' as const },
		{ id: 'reason', label: t('payments.reason'), value: (r: Waiting) => r.reason, priority: 'detail' as const },
		{ id: 'actions', label: t('staff.col.actions'), value: () => '', priority: 'detail' as const, align: 'end' as const, hideLabel: true }
	];
</script>

{#if waiting.length}
	<Section title={`${t('payments.waiting')} (${waiting.length})`}>
		{#if message}<p class="notice danger" role="alert">{message}</p>{/if}
		<DataTable flush label={t('payments.waiting')} rows={waiting} {columns} rowKey={(r) => r.id}>
			{#snippet cell(r, column)}
				{#if column.id === 'actions'}
					<span class="row-actions">
						<Button onclick={() => decide(r, 'approve')}>{t('payments.approve')}<span class="visually-hidden"> {r.guestName}</span></Button>
						<Button variant="secondary" onclick={() => decide(r, 'reject')}>{t('payments.reject')}<span class="visually-hidden"> {r.guestName}</span></Button>
					</span>
				{:else}
					{column.value(r)}
				{/if}
			{/snippet}
		</DataTable>
	</Section>
{/if}
