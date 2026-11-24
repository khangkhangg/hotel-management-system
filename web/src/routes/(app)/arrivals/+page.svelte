<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { api, errorText } from '#lib/api.ts';
	import { addDays, formatDay, weekday } from '#lib/booking/dates.ts';
	import { formatMoney } from '#lib/booking/money.ts';
	import BookingDialog from '#lib/booking/BookingDialog.svelte';
	import GuestMessages from '#lib/booking/GuestMessages.svelte';
	import ReservationPanel from '#lib/booking/ReservationPanel.svelte';
	import type { CalendarData, Stay } from '#lib/booking/types.ts';
	import { t } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import AttentionPanel from '#lib/alerts/AttentionPanel.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';

	const today = session.today;
	let data = $state<CalendarData>({ rooms: [], stays: [] });
	let loaded = $state(false);
	let message = $state('');
	let newOpen = $state(false);

	// What the front desk works through today: who comes, who goes, who is in the house. See docs/personas.md.
	const arrivals = $derived(data.stays.filter((s) => s.from === today && (s.status === 'confirmed' || s.status === 'pending')));
	const departures = $derived(data.stays.filter((s) => s.to === today && s.status === 'checked_in'));
	const inHouse = $derived(data.stays.filter((s) => s.status === 'checked_in' && s.from <= today && s.to > today));
	const statusWord = (v: string) => {
		const w = v.replace('_', ' ');
		return w.charAt(0).toLocaleUpperCase('en') + w.slice(1);
	};
	const room = (s: Stay) => data.rooms.find((r) => r.id === s.roomId);
	const balanceText = (s: Stay) => (s.balance == null ? '' : s.balance > 0 ? t('arrivals.due', { amount: formatMoney(s.balance, s.currency) }) : t('arrivals.paid'));
	const owes = (s: Stay) => (s.balance ?? 0) > 0;

	const columns = [
		{ id: 'guest', label: t('arrivals.guest'), value: (s: Stay) => s.guestName, priority: 'main' as const },
		{ id: 'room', label: t('arrivals.room'), value: (s: Stay) => room(s)?.number ?? '', priority: 'detail' as const },
		{ id: 'status', label: t('arrivals.status'), value: (s: Stay) => statusWord(s.status), priority: 'status' as const },
		{ id: 'balance', label: t('arrivals.balance'), value: balanceText, priority: 'detail' as const, align: 'end' as const },
		{ id: 'actions', label: t('staff.col.actions'), value: () => '', priority: 'detail' as const, align: 'end' as const, hideLabel: true }
	];

	async function load() {
		try {
			data = await api.get<CalendarData>(`/api/calendar?from=${addDays(today, -1)}&to=${addDays(today, 1)}`);
			loaded = true;
		} catch (e) {
			message = errorText(e);
		}
	}
	$effect(() => {
		load();
	});

	async function act(s: Stay, action: 'check-in' | 'check-out') {
		message = '';
		try {
			await api.post(`/api/reservations/${s.reservationId}/${action}`);
			await load();
		} catch (e) {
			message = errorText(e);
		}
	}

	const panelId = $derived(page.url.searchParams.get('reservation'));
	const panelTab = $derived(page.url.searchParams.get('tab') === 'money' ? 'money' : 'booking');
	const open = (id: string | null, tab?: 'money') => goto(id ? `?reservation=${id}${tab ? `&tab=${tab}` : ''}` : page.url.pathname);
	const canBook = $derived(['front_desk', 'manager', 'owner'].includes(session.effectiveRole ?? ''));
</script>

<svelte:head><title>{t('arrivals.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('arrivals.title')} note={t('arrivals.note', { arrivals: arrivals.length, departures: departures.length, inHouse: inHouse.length })}>
	{#snippet primary()}{#if canBook}<Button icon="plus" onclick={() => (newOpen = true)}>{t('booking.new')}</Button>{/if}{/snippet}
</PageHeader>
{#if message}<p class="notice danger" role="alert">{message}</p>{/if}

{#each [{ key: 'arrivals', rows: arrivals }, { key: 'departures', rows: departures }, { key: 'inHouse', rows: inHouse }] as group (group.key)}
	<!-- Arrivals always show, so the desk sees the day has none. The other two are in the header count when empty. -->
	{#if group.key === 'arrivals' || group.rows.length}
	<section class="stack-tight" aria-label={t(`arrivals.${group.key}`)}>
		<h2>{t(`arrivals.${group.key}`)}</h2>
		<DataTable label={t(`arrivals.${group.key}`)} rows={group.rows} {columns} rowKey={(s) => s.id} onopen={(s) => open(s.reservationId)}>
			{#snippet cell(s, column)}
				{#if column.id === 'room'}
					{#if room(s)}
						{room(s)?.number}
						{#if group.key === 'arrivals' && room(s)?.status !== 'clean' && room(s)?.status !== 'inspect'}<StatusBadge tone="warning">{t('arrivals.notReady', { state: statusWord(room(s)?.status ?? '').toLowerCase() })}</StatusBadge>{/if}
					{:else}
						<StatusBadge tone="warning">{t('arrivals.noRoom')}</StatusBadge>
					{/if}
				{:else if column.id === 'status'}
					{#if group.key === 'inHouse'}
						<span class="muted">{t('arrivals.leaves', { date: `${weekday(s.to)} ${formatDay(s.to)}` })}</span>
					{:else}
						<StatusBadge tone={s.status === 'checked_in' ? 'success' : 'info'}>{statusWord(s.status)}</StatusBadge>
					{/if}
				{:else if column.id === 'balance'}
					<span class:owed={owes(s)}>{balanceText(s)}</span>
				{:else if column.id === 'actions'}
					<span class="row-actions">
						{#if group.key === 'arrivals'}
							{#if !s.roomId}
								<Button onclick={() => open(s.reservationId)}>{t('panel.assign')}</Button>
							{:else}
								<Button onclick={() => act(s, 'check-in')}>{t('panel.checkIn')}</Button>
								{#if owes(s)}<Button variant="secondary" onclick={() => open(s.reservationId, 'money')}>{t('panel.takePayment')}</Button>{/if}
							{/if}
						{:else if group.key === 'departures'}
							{#if owes(s)}
								<Button onclick={() => open(s.reservationId, 'money')}>{t('arrivals.settle')}</Button>
								<Button variant="secondary" onclick={() => act(s, 'check-out')}>{t('panel.checkOut')}</Button>
							{:else}
								<Button onclick={() => act(s, 'check-out')}>{t('panel.checkOut')}</Button>
							{/if}
						{:else if owes(s)}
							<Button variant="secondary" onclick={() => open(s.reservationId, 'money')}>{t('panel.takePayment')}</Button>
						{/if}
					</span>
				{:else}
					{column.value(s)}
				{/if}
			{/snippet}
			{#snippet empty()}
				{#if loaded}<p class="muted">{t(`arrivals.no.${group.key}`)}</p>{/if}
			{/snippet}
		</DataTable>
	</section>
	{/if}
{/each}

<GuestMessages />

<!-- The people come first; the alerts below are about the same guests. -->
<AttentionPanel onchange={load} exclude={['unassigned_arrival', 'unpaid_arrival', 'unpaid_departure', 'room_not_ready']} />

<ReservationPanel id={panelId} startTab={panelTab} onclose={() => open(null)} onchange={load} />
<BookingDialog bind:open={newOpen} from={today} onsaved={(id) => (load(), open(id))} />

<style>
	h2 {
		margin: 0;
		font: var(--font-heading);
	}
	.row-actions {
		display: inline-flex;
		flex-wrap: wrap;
		justify-content: flex-end;
		gap: var(--gap-related);
	}
	.muted {
		margin: 0;
		color: var(--color-text-muted);
	}
	.owed {
		color: var(--color-status-warning-fg);
		font: var(--font-body-strong);
	}
</style>
