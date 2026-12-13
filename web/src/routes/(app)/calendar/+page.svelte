<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { api, ApiError, errorText } from '#lib/api.ts';
	import { channelRow, type ChannelStatus } from '#lib/today/roles.ts';
	import { t } from '#lib/i18n.ts';
	import { onNewBooking } from '#lib/shell/shortcuts.svelte.ts';
	import { session } from '#lib/session.svelte.ts';
	import BookingDialog from '#lib/booking/BookingDialog.svelte';
	import CalendarAttention from '#lib/booking/CalendarAttention.svelte';
	import CalendarFilters from '#lib/booking/CalendarFilters.svelte';
	import CalendarGrid from '#lib/booking/CalendarGrid.svelte';
	import { changesRoomType, filterStays, freePerNight, type StayFilter } from '#lib/booking/filter.ts';
	import DayList from '#lib/booking/DayList.svelte';
	import ReservationPanel from '#lib/booking/ReservationPanel.svelte';
	import { addDays, formatDay, rangeDays } from '#lib/booking/dates.ts';
	import type { Span } from '#lib/booking/drag.ts';
	import { formatMoney } from '#lib/booking/money.ts';
	import type { CalendarData, Stay } from '#lib/booking/types.ts';
	import { movedText } from '#lib/booking/moveToast.ts';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import { changedText } from '#lib/housekeeping/changed.ts';
	import Button from '#lib/ui/Button.svelte';
	import Field from '#lib/ui/Field.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import Segmented from '#lib/ui/Segmented.svelte';
	import Select from '#lib/ui/Select.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	const DAYS = 14;
	const today = session.today;

	let start = $state(today);
	let data = $state<CalendarData>({ rooms: [], stays: [] });
	let unread = $state<string[]>([]);
	let message = $state('');
	const TRAY_SHOWN = 5;
	let trayAll = $state(false);
	let loaded = $state(false);
	let denied = $state(false);
	let view = $state('board');
	let channel = $state<ChannelStatus | null>(null);
	let newOpen = $state(false);
	let newFrom = $state(today);
	let newGuest = $state<{ name: string; email?: string; phone?: string } | undefined>(undefined);
	let newTo = $state('');
	let newRoom = $state('');

	const days = $derived(rangeDays(start, DAYS));
	const panelId = $derived(page.url.searchParams.get('reservation'));
	let filter = $state<StayFilter>({});
	const shownStays = $derived(filterStays(data.stays, filter));
	const free = $derived(freePerNight(data.stays, data.rooms, days, data.blocks));
	const unassigned = $derived(data.stays.filter((s) => s.roomId === null && (s.status === 'confirmed' || s.status === 'pending')));
	const trayShown = $derived(trayAll ? unassigned : unassigned.slice(0, TRAY_SHOWN));
	// Dragging needs a mouse: below the desktop width the screen is a list of one day.
	const desktop = window.matchMedia('(min-width: 1024px)');
	let wide = $state(desktop.matches);
	$effect(() => {
		const sync = () => (wide = desktop.matches);
		desktop.addEventListener('change', sync);
		return () => desktop.removeEventListener('change', sync);
	});
	const canBook = $derived(session.effectiveRole === 'front_desk' || session.effectiveRole === 'manager' || session.effectiveRole === 'owner');
	$effect(() => (canBook ? onNewBooking(() => newBooking(today)) : undefined)); // the n key

	async function load() {
		try {
			message = '';
			[data] = await Promise.all([api.get<CalendarData>(`/api/calendar?from=${start}&to=${addDays(start, DAYS)}`)]);
			unread = (await api.get<{ reservationIds: string[] }>('/api/notes/unread').catch(() => ({ reservationIds: [] }))).reservationIds;
			loaded = true;
			if (canBlock) channel = await api.get<ChannelStatus>('/api/channel/status').catch(() => null);
		} catch (e) {
			if (e instanceof ApiError && e.status === 403) denied = true;
			else message = errorText(e);
		}
	}

	$effect(() => {
		start; // reload when the range moves
		load();
	});

	const open = (id: string | null) => goto(id ? `?reservation=${id}` : page.url.pathname);
	// "Book again" on the Guests screen arrives as ?guest=<id>: the booking starts from that guest's details.
	$effect(() => {
		const id = page.url.searchParams.get('guest');
		if (!id) return;
		api.get<{ guest: { name: string; email?: string; phone?: string } }>(`/api/guests/${id}`)
			.then((p) => {
				newGuest = p.guest;
				newBooking(today);
			})
			.catch((e) => (message = errorText(e)))
			.finally(() => goto(page.url.pathname, { replaceState: true }));
	});

	function newBooking(from: string, to = '', room = '') {
		if (!room && !to && newGuest && from !== today) newGuest = undefined;
		newFrom = from;
		newTo = to;
		newRoom = room;
		newOpen = true;
	}

	// A stay dragged to new dates or another room, or moved with the keyboard. The server checks the nights, the rules and the room.
	// A block is a maintenance ticket with dates. Ruling: only a manager or owner opens one, and a stay already in those nights is named, never moved.
	const sendFailed = $derived(channelRow(channel)?.subject ?? '');
	const canBlock = $derived(session.effectiveRole === 'manager' || session.effectiveRole === 'owner');
	let blocking = $state(false);
	let blockForm = $state({ roomId: '', from: '', to: '', reason: '' });
	let blockError = $state('');
	function openBlock() {
		blockForm = { roomId: data.rooms[0]?.id ?? '', from: today, to: addDays(today, 1), reason: '' };
		blockError = '';
		blocking = true;
	}
	async function saveBlock() {
		try {
			const r = await api.post<{ clashes: string[] }>('/api/maintenance-tickets', { roomId: blockForm.roomId, description: blockForm.reason, blocksFrom: blockForm.from, blocksTo: blockForm.to });
			blocking = false;
			toasts.show(t('calendar.blockSaved'));
			const names = data.stays.filter((s) => r.clashes.includes(s.reservationId)).map((s) => s.guestName);
			if (names.length) message = t('calendar.blockClash', { guests: names.join(', ') });
			await load();
		} catch (e) {
			blockError = errorText(e);
		}
	}
	let pending = $state<{ s: Stay; span: Span; roomId: string } | null>(null);
	async function change(s: Stay, span: Span, roomId: string, undoing = false, confirmed = false) {
		if (!undoing && !confirmed && changesRoomType(data.rooms, s, roomId)) {
			pending = { s, span, roomId };
			return;
		}
		message = '';
		try {
			const r = await api.post<{ total: number; previousTotal: number }>(`/api/reservations/${s.reservationId}/reschedule`, { reservationRoomId: s.id, from: span.from, to: span.to, roomId, expected: { from: s.from, to: s.to, roomId: s.roomId ?? '' } });
			const price = r.total === r.previousTotal ? '' : ` Total ${formatMoney(r.total, s.currency)}, was ${formatMoney(r.previousTotal, s.currency)}.`;
			toasts.show(movedText(s.guestName, data.rooms.find((x) => x.id === roomId)?.number ?? '', span, price), undoing ? {} : { undo: { label: t('common.undo'), run: () => change({ ...s, from: span.from, to: span.to, roomId }, { from: s.from, to: s.to }, s.roomId ?? roomId, true) } });
		} catch (e) {
			toasts.show(changedText(e) ?? errorText(e));
		}
		await load();
	}
</script>

<svelte:head><title>{t('calendar.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('calendar.title')} note={t('calendar.note', { from: formatDay(days[0]), to: formatDay(days[DAYS - 1]) })}>
	{#snippet secondary()}
		{#if loaded && !denied && data.rooms.length > 0}
			<Segmented options={[{ id: 'board', label: t('calendar.tabBoard') }, { id: 'groups', label: t('calendar.tabGroups', { count: data.holds?.length ?? 0 }) }]} bind:value={view} />
		{/if}
		{#if wide && view === 'board'}
		<Button variant="quiet" icon="left" iconOnly onclick={() => (start = addDays(start, -7))}>{t('calendar.earlier')}</Button>
		<Button variant="secondary" onclick={() => (start = today)}>{t('calendar.today')}</Button>
		<Button variant="quiet" icon="right" iconOnly onclick={() => (start = addDays(start, 7))}>{t('calendar.later')}</Button>
		{/if}
	{/snippet}
	{#snippet primary()}
		{#if canBlock}<Button variant="secondary" onclick={openBlock}>{t('calendar.block')}</Button>{/if}
		{#if canBook}<Button icon="plus" onclick={() => newBooking(today)}>{t('booking.new')}</Button>{/if}
	{/snippet}
</PageHeader>

{#if denied}
	<EmptyState title={t('calendar.noAccessTitle')} text={t('calendar.noAccess')} />
{:else}
	<LoadState {loaded} {message} what={t('calendar.title')} onretry={load} />
{/if}
{#if sendFailed}<p class="fail" role="status">{t('calendar.pricesFailed', { why: sendFailed })}</p>{/if}

{#if loaded && !denied && data.rooms.length > 0 && view === 'board'}
	<CalendarAttention {data} {today} onopen={open} />
	<CalendarFilters bind:filter rooms={data.rooms} stays={data.stays} shown={shownStays.length} />
{/if}


{#snippet tray()}
{#if unassigned.length}
	<section class="tray" aria-label={t('calendar.unassigned')}>
		<h2>{t('calendar.unassigned')}</h2>
		<p class="muted">{t('calendar.unassignedHint')}</p>
		<ul>
			{#each trayShown as s (s.id)}
				<li><Button variant="secondary" onclick={() => open(s.reservationId)}>{s.guestName}, {t('common.dayRange', { from: formatDay(s.from), to: formatDay(s.to) })}</Button></li>
			{/each}
		</ul>
		{#if unassigned.length > TRAY_SHOWN}<Button variant="quiet" onclick={() => (trayAll = !trayAll)}>{trayAll ? t('calendar.unassignedLess') : t('calendar.unassignedMore', { n: unassigned.length })}</Button>{/if}
	</section>
{/if}
{/snippet}
<!-- Narrow: the day comes first and the tray follows it. Wide: the board comes first, so its place never depends on how many bookings wait for a room. -->



{#if view === 'groups' && loaded && !denied && data.rooms.length > 0}
	<!-- Held group rooms by group, with the date they are let go; the group itself is managed on Guests. -->
	<DataTable
		label={t('calendar.tabGroups', { count: data.holds?.length ?? 0 })}
		rows={data.holds ?? []}
		rowKey={(h) => h.id}
		columns={[
			{ id: 'name', label: t('calendar.groupName'), value: (h) => h.name, priority: 'main' as const },
			{ id: 'dates', label: t('calendar.groupDates'), value: (h) => t('calendar.groupSpan', { from: formatDay(h.from), to: formatDay(h.to) }), priority: 'detail' as const },
			{ id: 'rooms', label: t('calendar.groupRooms'), value: (h) => `${h.rooms}${h.unlinked ? `, ${t('calendar.groupUnlinked', { n: h.unlinked })}` : ''}`, priority: 'detail' as const },
			{ id: 'release', label: t('calendar.groupRelease'), value: (h) => (h.releaseOn ? formatDay(h.releaseOn) : ''), priority: 'status' as const },
			{ id: 'actions', label: t('staff.col.actions'), value: () => '', priority: 'detail' as const, align: 'end' as const, hideLabel: true },
		]}
	>
		{#snippet cell(h, column)}
			{#if column.id === 'actions'}<Button variant="secondary" href={`/guests/groups?open=${h.id}`}>{t('calendar.groupOpen')}</Button>{:else}{column.value(h)}{/if}
		{/snippet}
		{#snippet empty()}<EmptyState title={t('calendar.groupsEmptyTitle')} text={t('calendar.groupsEmpty')}>{#snippet action()}<Button href="/guests/groups">{t('calendar.groupsEmptyAction')}</Button>{/snippet}</EmptyState>{/snippet}
	</DataTable>
{:else if loaded && data.rooms.length === 0}
	<EmptyState title={t('calendar.emptyTitle')} text={t('calendar.empty')}>
		{#snippet action()}<Button href="/rooms">{t('calendar.emptyAction')}</Button>{/snippet}
	</EmptyState>
{:else if !wide}
	<DayList day={start} {today} rooms={data.rooms} stays={shownStays} blocks={data.blocks} {loaded} onpick={(s: Stay) => open(s.reservationId)} onday={(d: string) => (start = d)} />
	<!-- Only once the list has its rows, so the tray does not jump down when they arrive. -->
	{#if loaded}{@render tray()}{/if}
{:else}
	<CalendarGrid {days} {free} blocks={data.blocks} holds={data.holds} stopSells={data.stopSells} rooms={data.rooms} stays={shownStays} {today} {unread} onpick={(s: Stay) => open(s.reservationId)} onday={(d: string) => newBooking(d)} onbook={(room: string, span: Span) => newBooking(span.from, span.to, room)} onchange={change} />
	{#if canBook}<p class="muted">{t('calendar.dragHint')}</p>{/if}
	{#if loaded}{@render tray()}{/if}
{/if}

<SidePanel title={t('calendar.block')} bind:open={blocking} dirty={blockForm.reason.trim() !== ''}>
	<Select label={t('calendar.blockRoom')} options={data.rooms.map((r) => ({ id: r.id, label: r.number }))} bind:value={blockForm.roomId} />
	<Field label={t('calendar.blockFrom')} type="date" bind:value={blockForm.from} />
	<Field label={t('calendar.blockTo')} type="date" bind:value={blockForm.to} />
	<Field label={t('calendar.blockReason')} placeholder={t('calendar.blockReasonHint')} bind:value={blockForm.reason} error={blockError || undefined} />
	{#snippet actions()}
		<Button disabled={!blockForm.reason.trim() || blockForm.to <= blockForm.from} onclick={saveBlock}>{t('calendar.blockSave')}</Button>
	{/snippet}
</SidePanel>

{#if pending}
	{@const p = pending}
	<Dialog title={t('calendar.moveTitle', { guest: p.s.guestName })} open={true} onclose={() => (pending = null)}>
		<p>{t('calendar.moveBody', { from: p.s.roomTypeName, to: data.rooms.find((r) => r.id === p.roomId)?.roomTypeName ?? '' })}</p>
		{#snippet actions()}
			<Button variant="quiet" onclick={() => (pending = null)}>{t('calendar.moveKeep')}</Button>
			<Button onclick={() => { pending = null; change(p.s, p.span, p.roomId, false, true); }}>{t('calendar.moveConfirm')}</Button>
		{/snippet}
	</Dialog>
{/if}

<ReservationPanel id={panelId} onclose={() => open(null)} onchange={load} />
<BookingDialog bind:open={newOpen} from={newFrom} to={newTo} roomId={newRoom} roomTypeId={data.rooms.find((r) => r.id === newRoom)?.roomTypeId ?? ''} roomNumber={data.rooms.find((r) => r.id === newRoom)?.number ?? ''} guest={newGuest} onsaved={(id) => (load(), open(id))} />

<style>
	/* One row, so the board stays on the first screen however many bookings wait for a room. */
	.fail {
		margin: 0;
		padding: var(--space-3) var(--space-4);
		border: var(--border-width) solid var(--color-status-danger-border);
		border-radius: var(--radius-card);
		background: var(--color-status-danger-bg);
		color: var(--color-status-danger-fg);
	}
	.tray {
		padding: var(--space-4);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		background: var(--color-surface);
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: var(--gap-related) var(--space-4);
	}
	h2 {
		margin: 0;
		font: var(--font-heading);
	}
	ul {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		min-inline-size: 0;
		flex-wrap: wrap;
		gap: var(--gap-related);
	}
	/* A long guest name wraps inside its button, so the page never scrolls sideways. */
	.tray li :global(.button) { white-space: normal; }
	@media (width < 640px) {
		.tray ul {
			align-self: stretch;
			flex-direction: column;
			flex-wrap: nowrap;
			gap: 0;
		}
		.tray li + li {
			border-block-start: var(--border-width) solid var(--color-divider);
		}
		.tray li :global(.button) {
			justify-content: flex-start;
			inline-size: 100%;
			padding-inline: 0;
			border: 0;
			text-align: start;
		}
	}
</style>
