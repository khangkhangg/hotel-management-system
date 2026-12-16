<script lang="ts">
	import { onMount } from 'svelte';
	import { api, errorText } from '#lib/api.ts';
	import { addDays } from '#lib/booking/dates.ts';
	import { formatMoney } from '#lib/booking/money.ts';
	import { t } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import Section from '#lib/ui/Section.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import RefundPanel from './RefundPanel.svelte';

	type Waiting = { id: string; code: string; guestName: string; amount: number; reason: string; currency: string; askedBy?: string };

	// The refunds that wait for a decision, decided in one click where the manager or owner already is.
	let { onchange, loaded = $bindable(false), count = $bindable(0), failed = $bindable(false), refresh = 0 }: { refresh?: number; onchange?: () => void; loaded?: boolean; count?: number; failed?: boolean } = $props();
	let loadError = $state('');
	let opened = $state<Waiting | null>(null);
	let waiting = $state<Waiting[]>([]);
	let message = $state('');

	async function load() {
		try {
			waiting = (await api.get<{ pendingRefunds: Waiting[] }>(`/api/payments?from=${session.today}&to=${addDays(session.today, 1)}`)).pendingRefunds;
			loadError = '';
		} catch (e) {
			loadError = errorText(e); // rows from the last good load stay on screen
		}
		failed = loadError !== '';
		count = waiting.length;
		loaded = true;
	}

	async function decide(r: Waiting, action: 'approve' | 'reject', reason = '') {
		message = '';
		try {
			await api.post(`/api/refunds/${r.id}/${action}`, ...(action === 'reject' ? [{ reason }] : []));
			toasts.show(t(action === 'approve' ? 'today.refundApproved' : 'today.refundRejected'));
			opened = null;
			await load();
			onchange?.();
		} catch (e) {
			message = errorText(e);
		}
	}

	$effect(() => { if (refresh) void load(); }); // the screen bumps this after a booking changes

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

{#if loadError}
	<LoadState loaded={false} message={loadError} what={t('payments.waiting')} onretry={load} />
{/if}

{#if waiting.length}
	<Section title={`${t('payments.waiting')} (${waiting.length})`}>
		{#if message && !opened}<p class="notice danger" role="alert">{message}</p>{/if}
		<div class="refunds"><DataTable flush label={t('payments.waiting')} rows={waiting} {columns} rowKey={(r) => r.id} onopen={(r) => { message = ''; opened = r; }}>
			{#snippet cell(r, column)}
				{#if column.id === 'actions'}
					<span class="row-actions">
						<Button onclick={() => { message = ''; opened = r; }}>{t('payments.approveAmount', { amount: formatMoney(r.amount, r.currency) })}<span class="visually-hidden"> {r.guestName}</span></Button>
						<Button variant="secondary" onclick={() => { message = ''; opened = r; }}>{t('payments.reject')}<span class="visually-hidden"> {r.guestName}</span></Button>
					</span>
				{:else}
					{column.value(r)}
				{/if}
			{/snippet}
		</DataTable></div>
	</Section>
{/if}

{#if opened}
	<RefundPanel refund={opened} {message} onclose={() => (opened = null)} ondecide={(action, reason) => decide(opened!, action, reason)} />
{/if}

<style>
	/* Phone: name with the amount at its end, the reason under them, two equal buttons. */
	@media (width < 640px) {
		.refunds :global(tbody tr) { grid-template-columns: 1fr auto; padding-inline: 0; }
		.refunds :global(td) { padding-inline: 0; }
		.refunds :global(tr:has(td[data-action]) td[data-priority='main']) { grid-column: 1; grid-row: 1; }
		.refunds :global(tr:has(td[data-action]) td[data-priority='status']) { grid-column: 2; grid-row: 1; justify-self: end; font: var(--font-body-strong); }
		.refunds :global(tr:has(td[data-action]) td[data-action][data-priority]) { grid-column: 1 / -1; grid-row: auto; }
		.row-actions { display: grid; grid-template-columns: 1fr 1fr; }
	}
</style>
