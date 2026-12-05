<script lang="ts">
	import { untrack } from 'svelte';
	import { api, errorText } from '#lib/api.ts';
	import { t, status } from '#lib/i18n.ts';
	import { formatMoney } from '#lib/booking/money.ts';
	import { formatDay } from '#lib/booking/dates.ts';
	import { session } from '#lib/session.svelte.ts';
	import { PAGE, bookingsPath, statusChips, type StatusChip } from '#lib/booking/bookingList.ts';
	import ReservationPanel from '#lib/booking/ReservationPanel.svelte';
	import Button from '#lib/ui/Button.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Field from '#lib/ui/Field.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import SearchBox from '#lib/ui/SearchBox.svelte';
	import Segmented from '#lib/ui/Segmented.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';

	type Row = { id: string; code: string; status: string; guestName: string; from: string; to: string; rooms: number; total: number; currency: string };

	let rows = $state<Row[]>([]);
	let total = $state(0);
	let loaded = $state(false);
	let message = $state('');
	let q = $state('');
	let chip = $state<StatusChip>('all');
	let from = $state('');
	let to = $state('');
	let open = $state<string | null>(null);
	let asked = 0;

	const filtered = $derived(q !== '' || chip !== 'all' || from !== '' || to !== '');

	// A newer question wins, so a slow answer never replaces the list the person is looking at.
	async function load(more = false) {
		const turn = ++asked;
		message = '';
		try {
			const page = await api.list<Row>(bookingsPath({ q, status: chip, from, to, offset: more ? rows.length : 0 }));
			if (turn !== asked) return;
			rows = more ? [...rows, ...page.items] : page.items;
			total = page.total;
			loaded = true;
		} catch (e) {
			if (turn === asked) message = errorText(e);
		}
	}

	function clear() {
		q = '';
		chip = 'all';
		from = '';
		to = '';
		load();
	}

	// Runs once on arrival and again whenever a date changes; search and chips call load themselves.
	$effect(() => {
		from;
		to;
		untrack(() => load());
	});

	const tone = { confirmed: 'success', pending: 'warning', checked_in: 'info', checked_out: 'neutral', cancelled: 'danger', no_show: 'danger' } as const;
	const columns = $derived([
		{ id: 'code', label: t('bookings.col.code'), value: (r: Row) => r.code, priority: 'main' as const },
		{ id: 'guest', label: t('bookings.col.guest'), value: (r: Row) => r.guestName, priority: 'detail' as const },
		{ id: 'stay', label: t('bookings.col.stay'), value: (r: Row) => `${formatDay(r.from)} - ${formatDay(r.to)}`, priority: 'detail' as const },
		{ id: 'status', label: t('bookings.col.status'), value: (r: Row) => status(r.status), priority: 'status' as const },
		{ id: 'rooms', label: t('bookings.col.rooms'), value: (r: Row) => String(r.rooms), priority: 'extra' as const, align: 'end' as const },
		{ id: 'total', label: t('bookings.col.total'), value: (r: Row) => formatMoney(r.total, r.currency), priority: 'extra' as const, align: 'end' as const }
	]);
</script>

<svelte:head><title>{t('bookings.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('bookings.title')} note={t('bookings.note')} />
<SearchBox label={t('bookings.search')} bind:value={q} onsearch={() => load()} />
<Segmented
	options={statusChips.map((id) => ({ id, label: id === 'all' ? t('bookings.status.all') : status(id) }))}
	bind:value={chip}
	onchange={() => load()}
/>
<div class="dates">
	<Field label={t('bookings.from')} type="date" bind:value={from} />
	<Field label={t('bookings.to')} type="date" bind:value={to} />
</div>
<LoadState {loaded} {message} what={t('bookings.title')} onretry={() => load()} />

{#if loaded}
	<DataTable label={t('bookings.title')} {rows} {columns} rowKey={(r) => r.id} onopen={(r) => (open = r.id)}>
		{#snippet cell(r, c)}
			{#if c.id === 'status'}<StatusBadge tone={tone[r.status as keyof typeof tone] ?? 'neutral'}>{c.value(r)}</StatusBadge>{#if (r.status === 'confirmed' || r.status === 'pending') && r.from < session.today} <StatusBadge tone="warning">{t('bookings.arrivalPassed')}</StatusBadge>{/if}{:else}{c.value(r)}{/if}
		{/snippet}
		{#snippet empty()}
			{#if filtered}
				<EmptyState title={t('bookings.noMatchTitle')} text={q ? t('bookings.noMatchFor', { q }) : t('bookings.noMatch')}>
					{#snippet action()}<Button variant="secondary" onclick={clear}>{t('bookings.clear')}</Button>{/snippet}
				</EmptyState>
			{:else}
				<EmptyState title={t('bookings.emptyTitle')} text={t('bookings.emptyText')}>
					{#snippet action()}<Button href="/bookings/new">{t('booking.new')}</Button>{/snippet}
				</EmptyState>
			{/if}
		{/snippet}
	</DataTable>
	{#if rows.length > 0}
		<p class="count muted" role="status">{t('bookings.count', { shown: rows.length, total })}</p>
		{#if rows.length < total}<p><Button variant="secondary" onclick={() => load(true)}>{t('bookings.more', { n: Math.min(PAGE, total - rows.length) })}</Button></p>{/if}
	{/if}
{/if}

<ReservationPanel id={open} onclose={() => (open = null)} onchange={() => load()} />

<style>
	.dates {
		display: flex;
		flex-wrap: wrap;
		align-items: end;
		gap: var(--gap-related);
	}
	.count {
		margin: 0;
		color: var(--color-text-muted);
	}
</style>
