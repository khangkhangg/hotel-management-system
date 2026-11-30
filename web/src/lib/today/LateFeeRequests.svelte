<script lang="ts">
	import { onMount } from 'svelte';
	import { api, errorText } from '#lib/api.ts';
	import { formatMoney } from '#lib/booking/money.ts';
	import { t } from '#lib/i18n.ts';
	import Button from '#lib/ui/Button.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import Section from '#lib/ui/Section.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';

	type Row = { id: string; guest: string; room: string; amount: number; reason: string; askedBy: string; currency: string };

	// The late fee waivers that wait, for the one who may decide them.
	let { onchange }: { onchange?: () => void } = $props();
	let rows = $state<Row[]>([]);
	let message = $state('');

	async function load() {
		try {
			const data = await api.get<{ rows: Row[]; canDecide: boolean }>('/api/late-fee-waivers');
			rows = data.canDecide ? data.rows : [];
		} catch {
			rows = []; // the Statements screen shows the error; here the block stays out of the way
		}
	}

	async function decide(r: Row, action: 'approve' | 'reject') {
		message = '';
		try {
			await api.post(`/api/late-fee-waivers/${r.id}/${action}`);
			toasts.show(t(action === 'approve' ? 'billFee.waived' : 'billFee.kept'));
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
		{ id: 'guest', label: t('arrivals.guest'), value: (r: Row) => (r.room ? `${r.guest} (${r.room})` : r.guest), priority: 'main' as const },
		{ id: 'amount', label: t('panel.amount'), value: (r: Row) => formatMoney(r.amount, r.currency), priority: 'status' as const, align: 'end' as const },
		{ id: 'reason', label: t('payments.reason'), value: (r: Row) => t('billFee.askedBy', { name: r.askedBy, reason: r.reason }), priority: 'detail' as const },
		{ id: 'actions', label: t('staff.col.actions'), value: () => '', priority: 'detail' as const, align: 'end' as const, hideLabel: true }
	];
</script>

{#if rows.length}
	<Section title={`${t('billFee.waiting')} (${rows.length})`}>
		{#if message}<p class="notice danger" role="alert">{message}</p>{/if}
		<DataTable flush label={t('billFee.waiting')} {rows} {columns} rowKey={(r) => r.id}>
			{#snippet cell(r, column)}
				{#if column.id === 'actions'}
					<span class="row-actions">
						<Button variant="secondary" onclick={() => decide(r, 'approve')}>{t('billFee.waive', { amount: formatMoney(r.amount, r.currency) })}<span class="visually-hidden"> {r.guest}</span></Button>
						<Button variant="quiet" onclick={() => decide(r, 'reject')}>{t('billFee.keep')}<span class="visually-hidden"> {r.guest}</span></Button>
					</span>
				{:else}
					{column.value(r)}
				{/if}
			{/snippet}
		</DataTable>
	</Section>
{/if}

<style>
	.row-actions {
		display: inline-flex;
		flex-wrap: wrap;
		gap: var(--gap-related);
	}
</style>
