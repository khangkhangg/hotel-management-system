<script lang="ts">
	import { page } from '$app/state';
	import { api, errorText } from '#lib/api.ts';
	import { addDays, formatDay } from '#lib/booking/dates.ts';
	import type { Reservation, Room } from '#lib/booking/types.ts';
	import { t, status } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import DatePick from '#lib/ui/DatePick.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import { changedText } from '#lib/housekeeping/changed.ts';
	import Field from '#lib/ui/Field.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import ClampText from '#lib/ui/ClampText.svelte';
	import FileButton from '#lib/ui/FileButton.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import SearchBox from '#lib/ui/SearchBox.svelte';
	import Select from '#lib/ui/Select.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import { formatWhen } from '#lib/format.ts';
	import { formatWait } from '#lib/today/today.ts';
	import TicketPhoto from '#lib/housekeeping/TicketPhoto.svelte';

	type Ticket = { id: string; roomId: string; roomNumber: string; floor: number; description: string; status: string; blocksFrom: string | null; blocksTo: string | null; resolution: string; hasPhoto: boolean; askedBy: string; stoppedBy: string; escalated: boolean; waitingMin: number; createdAt: string };

	let tickets = $state<Ticket[]>([]);
	let rooms = $state<Room[]>([]);
	let types = $state<{ id: string; name: string }[]>([]);
	let loaded = $state(false);
	let asked = false;
	let message = $state('');
	let problemError = $state('');
	let stopping = $state<Ticket | null>(null);
	let shown = $state<Ticket | null>(null);
	let open = $state(false);
	let room = $state('');
	let roomFind = $state('');
	const roomOptions = $derived(
		rooms
			.filter((r) => !roomFind.trim() || r.number.toLowerCase().includes(roomFind.trim().toLowerCase()))
			.map((r) => ({ id: r.id, label: `${r.number} (${types.find((x) => x.id === r.roomTypeId)?.name ?? ''})` }))
	);
	// the select must never show a room that is not the chosen one
	$effect(() => {
		if (roomOptions.length && !roomOptions.some((o) => o.id === room)) room = roomOptions[0].id;
	});
	let description = $state('');
	let blocksFrom = $state('');
	let blocksTo = $state('');
	let photo = $state<File | null>(null);
	const maxPhoto = 2 * 1024 * 1024;
	let closing = $state<Ticket | null>(null);
	let closeOpen = $state(false);
	let resolution = $state('');
	let closeNotice = $state('');
	let clashes = $state<Reservation[]>([]);
	let clashRoom = $state('');
	let clashOpen = $state(false);
	// Only people who can open a booking get the names; housekeeping gets the count.
	const canMove = $derived(session.effectiveRole === 'owner' || session.effectiveRole === 'manager');

	const canStop = $derived(session.effectiveRole !== 'revenue');
	const tonight = (x: Ticket) => x.blocksFrom === session.today && x.blocksTo === addDays(session.today, 1);
	async function stop(ticket: Ticket) {
		try {
			const left = await api.post<{ roomType: string; before: number; after: number }>(`/api/maintenance-tickets/${ticket.id}/stop-tonight`, {});
			toasts.show(t('issues.stopped', { room: ticket.roomNumber, type: left.roomType, before: left.before, after: left.after }));
			await load();
		} catch (e) {
			message = errorText(e);
		}
	}
	// Nobody took it in for 30 minutes, so it comes to the owner.
	const waiting = $derived(session.effectiveRole === 'owner' ? tickets.filter((x) => x.escalated) : []);
	async function takeIn(ticket: Ticket) {
		try {
			await api.patch(`/api/maintenance-tickets/${ticket.id}`, { status: 'in_progress', expected: ticket.status });
			await load();
		} catch (e) {
			message = errorText(e);
		}
	}
	const canWrite = $derived(session.effectiveRole === 'owner' || session.effectiveRole === 'manager' || session.effectiveRole === 'housekeeping');
	const canReport = $derived(canWrite || session.effectiveRole === 'front_desk'); // front desk reports problems but does not start or close them

	const outOfOrder = (x: Ticket) => rooms.find((r) => r.id === x.roomId)?.status === 'out_of_order';
	// the ticket's own dates first; a room taken out of order on Rooms has none, so say that instead
	const outOfSale = (x: Ticket) => (tonight(x) ? (x.stoppedBy ? t('issues.stoppedBy', { name: x.stoppedBy }) : t('issues.stoppedTonight')) : x.blocksFrom && x.blocksTo ? t('issues.blockedRange', { from: formatDay(x.blocksFrom), to: formatDay(x.blocksTo) }) : x.status !== 'done' && outOfOrder(x) ? t('status.out_of_order') : '');
	const columns = [
		{ id: 'room', label: t('rooms.number'), value: (x: Ticket) => x.roomNumber, priority: 'main' as const },
		{ id: 'problem', label: t('issues.problem'), value: (x: Ticket) => `${x.description}${x.resolution ? ` — ${x.resolution}` : ''}`, priority: 'detail' as const },
		{ id: 'photo', label: t('issues.photo'), value: (x: Ticket) => (x.hasPhoto ? 'yes' : ''), priority: 'detail' as const },
		{ id: 'status', label: t('arrivals.status'), value: (x: Ticket) => word(x.status), priority: 'status' as const },
		{ id: 'blocks', label: t('issues.blocks'), value: outOfSale, priority: 'detail' as const },
		{ id: 'actions', label: t('staff.col.actions'), value: () => '', priority: 'detail' as const, align: 'end' as const }
	];
	const word = status;

	async function load() {
		try {
			message = '';
			[tickets, rooms, types] = await Promise.all([api.get<Ticket[]>('/api/maintenance-tickets'), api.get<Room[]>('/api/rooms'), api.get<{ id: string; name: string }[]>('/api/room-types')]);
			room = room || rooms[0]?.id || '';
			// Coming from a room card, the form opens with that room chosen.
			const wanted = page.url.searchParams.get('room');
			if (wanted && canReport && !asked && rooms.some((r) => r.id === wanted)) {
				room = wanted;
				open = true;
				asked = true;
			}
			loaded = true;
		} catch (e) {
			message = errorText(e);
		}
	}
	$effect(() => {
		load();
	});

	async function create(event: SubmitEvent) {
		event.preventDefault();
		message = '';
		problemError = description.trim() === '' ? t('issues.problemNeeded') : '';
		if (problemError) return;
		if (photo && photo.size > maxPhoto) return void (message = t('issues.photoBig'));
		try {
			const r = await api.post<{ id: string; clashes: string[] }>('/api/maintenance-tickets', {
				roomId: room,
				description,
				...(blocksFrom && blocksTo ? { blocksFrom, blocksTo } : {})
			});
			if (r.clashes.length && canMove) {
				clashes = await Promise.all(r.clashes.map((id) => api.get<Reservation>(`/api/reservations/${id}`)));
				clashRoom = rooms.find((x) => x.id === room)?.number ?? '';
				clashOpen = true;
			} else toasts.show(r.clashes.length ? t('issues.clash', { n: r.clashes.length }) : t('issues.opened'));
			if (photo) await api.post(`/api/maintenance-tickets/${r.id}/photo`, photo).catch((e) => toasts.show(t('issues.photoLost', { reason: errorText(e) })));
			open = false;
			description = blocksFrom = blocksTo = '';
			photo = null;
			await load();
		} catch (e) {
			message = errorText(e);
		}
	}

	async function close(event: SubmitEvent) {
		event.preventDefault();
		message = '';
		try {
			await api.patch(`/api/maintenance-tickets/${closing!.id}`, { status: 'done', resolution, expected: closing!.status });
			closeOpen = false;
			resolution = '';
			await load();
		} catch (e) {
			const lost = changedText(e, resolution.trim() !== '');
			if (!lost) return void (message = errorText(e));
			closeNotice = lost; // the panel stays open with what was typed
			const id = closing!.id;
			await load();
			closing = tickets.find((x) => x.id === id) ?? closing;
		}
	}
</script>

<svelte:head><title>{t('issues.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('issues.title')} note={session.effectiveRole === 'housekeeping' ? t('issues.mineNote') : t('issues.note')}>
	{#snippet primary()}{#if canReport && tickets.length}<Button icon="plus" disabled={rooms.length === 0} onclick={() => (open = true)}>{t('issues.new')}</Button>{/if}{/snippet}
</PageHeader>
<LoadState {loaded} {message} what={t('issues.title')} onretry={load} />

{#if loaded}
	{#if waiting.length}
		<section class="waiting" aria-labelledby="waiting-title">
			<h2 id="waiting-title">{t('issues.waitingTitle')}</h2>
			<ul>
				{#each waiting as x (x.id)}
					<li>
						<span><strong>{x.roomNumber}</strong> {x.description}<br /><span class="muted">{t('issues.waitingBody', { who: x.askedBy, wait: formatWait(x.waitingMin) })}</span></span>
						<Button variant="secondary" onclick={() => takeIn(x)}>{t('issues.takeIn')}<span class="visually-hidden"> {x.roomNumber}</span></Button>
					</li>
				{/each}
			</ul>
		</section>
	{/if}
	<div class="stack-tight">
		{#if waiting.length}<h2 class="all">{t('issues.allTitle')}</h2>{/if}
		<DataTable label={t('issues.title')} rows={tickets} {columns} rowKey={(x) => x.id} onopen={(x) => (shown = x)}>
			{#snippet cell(ticket, column)}
				{#if column.id === 'status'}
					<span class="badges"><StatusBadge tone={ticket.status === 'done' ? 'success' : 'warning'}>{column.value(ticket)}</StatusBadge>
					{#if ticket.escalated}<StatusBadge tone="danger">{t('issues.escalated')}</StatusBadge>{/if}</span>
				{:else if column.id === 'problem'}
					<ClampText text={column.value(ticket)} />
				{:else if column.id === 'photo'}
					{#if ticket.hasPhoto}<TicketPhoto id={ticket.id} label={t('issues.photoOf', { room: ticket.roomNumber })} />{:else}<span class="no-value">—</span>{/if}
				{:else if column.id === 'room'}
					<strong>{ticket.roomNumber}</strong>
				{:else if column.id === 'actions'}
				{@render acts(ticket, false)}
				{:else}
					{#if column.value(ticket)}<span class:short={column.value(ticket) === t('status.out_of_order')}>{column.value(ticket)}</span>{:else}<span class="no-value">—</span>{/if}
				{/if}
			{/snippet}
			{#snippet empty()}
			<EmptyState title={t('issues.emptyTitle')} text={t(canReport ? 'issues.empty' : 'issues.emptyReadOnly')}>
				{#snippet action()}{#if canReport}<Button disabled={rooms.length === 0} onclick={() => (open = true)}>{t('issues.new')}</Button>{/if}{/snippet}
			</EmptyState>
		{/snippet}
		</DataTable>
	</div>
{/if}

<!-- in the panel the next step is the one filled button; in a row none is -->
{#snippet acts(ticket: Ticket, inPanel: boolean)}
	{@const stoppable = canStop && ticket.status !== 'done' && !ticket.blocksFrom && !outOfOrder(ticket)}
	{@const startable = canWrite && ticket.status === 'open'}
	{@const closable = canWrite && ticket.status !== 'done'}
	{#if stoppable || startable || closable}
		<span class="row-actions">
			{#if stoppable}<Button variant="secondary" onclick={() => ((shown = null), (stopping = ticket))}>{t('issues.stopTonight')}</Button>{/if}
			{#if startable}<Button variant={inPanel ? 'primary' : 'secondary'} onclick={() => ((shown = null), takeIn(ticket))}>{t('issues.start')}<span class="visually-hidden"> {ticket.roomNumber}</span></Button>{/if}
			{#if closable}<Button variant={inPanel && !startable ? 'primary' : 'secondary'} onclick={() => ((shown = null), (closing = ticket), (closeNotice = ''), (closeOpen = true))}>{t('issues.close')}</Button>{/if}
		</span>
	{/if}
{/snippet}

<SidePanel title={shown ? t('issues.detailTitle', { room: shown.roomNumber }) : ''} open={!!shown} onclose={() => (shown = null)}>
	{#if shown}
		<p>{shown.description}</p>
		<p><StatusBadge tone={shown.status === 'done' ? 'success' : 'warning'}>{word(shown.status)}</StatusBadge>{#if shown.escalated} <StatusBadge tone="danger">{t('issues.escalated')}</StatusBadge>{/if}</p>
		<p class="muted">{shown.askedBy ? `${t('issues.reportedBy', { name: shown.askedBy })}, ${formatWhen(shown.createdAt, session.timeZone || undefined)}` : t('issues.reportedOn', { when: formatWhen(shown.createdAt, session.timeZone || undefined) })}</p>
		
		{#if outOfSale(shown)}<p>{outOfSale(shown)}</p>{/if}
		{#if shown.resolution}<p>{shown.resolution}</p>{/if}
		{#if shown.hasPhoto}<TicketPhoto id={shown.id} label={t('issues.photoOf', { room: shown.roomNumber })} />{/if}
	{/if}
	{#snippet actions()}{#if shown}{@render acts(shown, true)}{/if}{/snippet}
</SidePanel>

{#if stopping}
	{@const room = stopping.roomNumber}
	<Dialog title={t('issues.stopTitle', { room })} open={true} onclose={() => (stopping = null)}>
		<p>{t('issues.stopBody', { room })}</p>
		{#snippet actions()}
			<Button variant="quiet" onclick={() => (stopping = null)}>{t('common.cancel')}</Button>
			<Button onclick={async () => { const x = stopping!; stopping = null; await stop(x); }}>{t('issues.stopTonight')}</Button>
		{/snippet}
	</Dialog>
{/if}

<SidePanel title={t('issues.new')} bind:open>
	<form id="ticket-form" class="stack" onsubmit={create}>
		{#if rooms.length > 12}<SearchBox label={t('rooms.find')} bind:value={roomFind} delay={0} />{/if}
		<Select label={t('rooms.number')} options={roomOptions} bind:value={room} />
		{#if message}<p class="notice danger" role="alert">{message}</p>{/if}
		<Field label={t('issues.problem')} bind:value={description} maxlength={1000} rows={4} error={problemError} />
		<div class="file">
				<FileButton label={t('issues.photoAdd')} accept="image/*" capture="environment" onfile={(f) => (photo = f)} />
				<span id="issue-photo-help" class="muted">{photo ? photo.name : t('issues.photoHelp')}</span>
			</div>
		<p class="muted">{t('issues.blockHelp')}</p>
		<div class="pair">
			<DatePick label={t('issues.blockFrom')} bind:value={blocksFrom} />
			<DatePick label={t('issues.blockTo')} bind:value={blocksTo} />
		</div>
	</form>
	{#snippet actions()}
		<Button variant="quiet" onclick={() => (open = false)}>{t('common.cancel')}</Button>
		<Button type="submit" form="ticket-form" >{t('issues.create')}</Button>
	{/snippet}
</SidePanel>

<SidePanel title={t('issues.clashTitle', { room: clashRoom })} bind:open={clashOpen}>
	{#if clashRoom}<p class="notice danger" role="alert">{t('issues.clashNote', { room: clashRoom })}</p>{/if}
	<ul class="clashes">
		{#each clashes as c (c.id)}
			<li>
				<span>{c.guest.name}, {t('common.dayRange', { from: formatDay(c.rooms[0].from), to: formatDay(c.rooms[0].to) })}</span>
				<Button variant="secondary" href={`/calendar?reservation=${c.id}`}>{t('issues.moveFirst', { name: c.guest.name.split(' ')[0] })}</Button>
			</li>
		{/each}
	</ul>
</SidePanel>

<SidePanel title={t('issues.closeTitle', { room: closing?.roomNumber ?? '' })} bind:open={closeOpen}>
	<form id="close-form" class="stack" onsubmit={close}>
			{#if closeNotice}<p class="notice danger" role="alert">{closeNotice}</p>{/if}
		<Field label={t('issues.resolution')} bind:value={resolution} maxlength={1000} rows={4} />
	</form>
	{#snippet actions()}
		<Button variant="quiet" onclick={() => (closeOpen = false)}>{t('common.cancel')}</Button>
		<Button type="submit" form="close-form">{t('issues.close')}</Button>
	{/snippet}
</SidePanel>

<style>
	/* Row buttons are not filled, so the page has one filled button, and no label wraps. */
	.row-actions :global(.button) {
		white-space: nowrap;
	}
	/* the filled button sits last, where panels keep their main action */
	.row-actions :global(.primary) {
		order: 1;
	}
	.short {
		white-space: nowrap;
	}
	.row-actions {
		display: inline-flex;
		flex-wrap: wrap;
		justify-content: flex-end;
		gap: var(--gap-tight);
		max-inline-size: 100%;
	}
	/* a long label wraps inside the card on a 320 px phone instead of widening the table */
	.row-actions :global(.button) {
		white-space: normal;
		max-inline-size: 100%;
	}
	/* the status and the escalated badge sit side by side, right of the room number */
	.badges { display: inline-flex; flex-wrap: wrap; justify-content: flex-end; gap: var(--gap-tight); }
	@media (width < 640px) {
		/* equal columns, clear of the text above */
		.row-actions {
			display: grid;
			grid-auto-flow: column;
			grid-auto-columns: 1fr;
			inline-size: 100%;
			margin-block-start: var(--space-3);
		}
		/* narrow padding, so a long label takes two lines at most in a third of the row */
		.row-actions :global(.button.button) {
			padding-inline: var(--space-1);
		}
	}
	.file {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
		font: var(--font-label);
	}
	.waiting {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
		padding: var(--pad-control-x);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		background: var(--color-surface);
	}
	.waiting h2,
	.all {
		margin: 0;
		font: var(--font-heading);
	}
	.waiting ul {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.waiting li {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: var(--gap-related);
	}
	.muted {
		color: var(--color-text-muted);
	}
	.clashes {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
		padding: 0;
		list-style: none;
	}
	.clashes li {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: var(--gap-related);
	}
	.pair {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: var(--gap-related);
	}
	p {
		margin: 0;
	}
</style>
