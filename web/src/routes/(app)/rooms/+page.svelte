<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import type { Room, RoomType } from '#lib/booking/types.ts';
	import { t } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import Choice from '#lib/ui/Choice.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import Field from '#lib/ui/Field.svelte';
	import { yoursAndRest } from '#lib/housekeeping.ts';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Select from '#lib/ui/Select.svelte';
	import { splitRooms } from '#lib/housekeeping/rooms.ts';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';

	type Task = { id: string; roomId: string; roomNumber: string; floor: number; roomType: string; status: string; roomStatus: string; arrivalToday: boolean; departureToday: boolean; assignedTo: string | null };

	const today = session.today;
	let rooms = $state<Room[]>([]);
	let types = $state<RoomType[]>([]);
	let tasks = $state<Task[]>([]);
	let loaded = $state(false);
	let message = $state('');
	let typeOpen = $state(false);
	let roomOpen = $state(false);
	let typeName = $state('');
	let base = $state('2');
	let max = $state('3');
	let roomType = $state('');
	let number = $state('');
	let floor = $state('1');

	const tones = { clean: 'success', dirty: 'warning', inspect: 'info', out_of_order: 'danger' } as const;
	const canSetUp = $derived(session.effectiveRole === 'owner' || session.effectiveRole === 'manager');
	const byFloor = $derived(
		Object.entries(
			rooms.reduce<Record<number, Room[]>>((out, r) => {
				(out[r.floor] ??= []).push(r);
				return out;
			}, {})
		).sort(([a], [b]) => +a - +b)
	);

	async function load() {
		try {
			[rooms, types, tasks] = await Promise.all([api.get<Room[]>('/api/rooms'), api.get<RoomType[]>('/api/room-types'), api.get<Task[]>(`/api/housekeeping/tasks?date=${today}`)]);
			roomType = roomType || types[0]?.id || '';
			loaded = true;
		} catch (e) {
			message = errorText(e);
		}
	}
	$effect(() => {
		load();
	});

	async function run(f: () => Promise<unknown>, done?: string, undo?: () => void) {
		message = '';
		try {
			await f();
			await load();
		} catch (e) {
			message = errorText(e);
		}
	}
	const statusWord = (v: string) => { const w = v.replaceAll('_', ' '); return w.charAt(0).toLocaleUpperCase('en') + w.slice(1); };
	const count = (v: string) => rooms.filter((r) => r.status === v).length;
	const setStatus = (r: Room, status: string) => {
		const before = r.status;
		const said = t('rooms.statusSet', { room: r.number, status: statusWord(status) });
		return run(
			() => api.patch(`/api/rooms/${r.id}/status`, { status }),
			said,
			() => run(() => api.patch(`/api/rooms/${r.id}/status`, { status: before }), t('rooms.statusSet', { room: r.number, status: statusWord(before) }))
		);
	};
	let housekeepers = $state<{ id: string; label: string }[]>([]);
	// One row shape for the day's tasks and for the other rooms, so both lists look the same.
	type Line = { id: string; roomId: string; number: string; type: string; floor: number; arrival: boolean; mine: boolean; status: string; tone: string; task?: Task };
	const taskTones: Record<string, string> = { done: 'success', in_progress: 'info', todo: 'warning' };
	const me = $derived(session.current?.user.id ?? '');
	const groups = $derived(yoursAndRest(tasks, me, session.effectiveRole ?? ''));
	// A housekeeper's one filled button is the next room to clean. Managers already have Add room.
	const nextId = $derived(session.effectiveRole !== 'housekeeping' ? undefined : [...groups.yours, ...groups.rest].find((x) => x.status !== 'done')?.id);
	const taskLine = (x: Task): Line => ({ id: x.id, roomId: x.roomId, number: x.roomNumber, type: x.roomType, floor: x.floor, arrival: x.arrivalToday, mine: x.assignedTo === me, status: statusWord(x.status), tone: taskTones[x.status] ?? 'neutral', task: x });
	const roomLine = (r: Room): Line => ({ id: r.id, roomId: r.id, number: r.number, type: types.find((x) => x.id === r.roomTypeId)?.name ?? '', floor: r.floor, arrival: false, mine: false, status: statusWord(r.status), tone: tones[r.status as keyof typeof tones] ?? 'neutral' });
	const columns = (assignable: boolean) => [
		{ id: 'room', label: t('rooms.number'), value: (r: Line) => r.number, priority: 'main' as const },
		{ id: 'type', label: t('booking.roomType'), value: (r: Line) => `${r.type}, ${t('rooms.floor', { floor: r.floor })}`, priority: 'detail' as const },
		{ id: 'status', label: t('arrivals.status'), value: (r: Line) => r.status, priority: 'status' as const },
		...(assignable && canSetUp && housekeepers.length ? [{ id: 'assign', label: t('rooms.assignTo'), value: () => '', priority: 'detail' as const }] : []),
		{ id: 'actions', label: t('staff.col.actions'), value: () => '', priority: 'detail' as const, align: 'end' as const, hideLabel: true }
	];
	const split = $derived(splitRooms(rooms, tasks));
	// A manager gives a room to a housekeeper; the housekeeper then sees it first on their phone.
	$effect(() => {
		if (!canSetUp) return;
		api.get<{ id: string; name: string; role: string }[]>('/api/colleagues?q=')
			.then((l) => (housekeepers = l.filter((c) => c.role === 'housekeeping').map((c) => ({ id: c.id, label: c.name }))))
			.catch(() => (housekeepers = []));
	});
	const assign = (task: Task, person: string) => person && run(async () => (await api.patch(`/api/housekeeping/tasks/${task.id}`, { assignedTo: person }), toasts.show(t('rooms.assigned'))));
	const setTask = (task: Task, status: string) => run(() => api.patch(`/api/housekeeping/tasks/${task.id}`, { status }));

	async function addType(event: SubmitEvent) {
		event.preventDefault();
		await run(async () => {
			await api.post('/api/room-types', { name: typeName, baseGuests: +base, maxGuests: +max });
			typeOpen = false;
			typeName = '';
		});
	}
	async function addRoom(event: SubmitEvent) {
		event.preventDefault();
		await run(async () => {
			await api.post('/api/rooms', { roomTypeId: roomType, number, floor: +floor || 0 });
			roomOpen = false;
			number = '';
		});
	}
</script>

<svelte:head><title>{t('rooms.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('rooms.title')} note={t('rooms.note')}>
	{#snippet secondary()}{#if canSetUp}<Button variant="secondary" onclick={() => (typeOpen = true)}>{t('rooms.addType')}</Button>{/if}{/snippet}
	{#snippet primary()}{#if canSetUp}<Button icon="plus" disabled={types.length === 0} onclick={() => (roomOpen = true)}>{t('rooms.addRoom')}</Button>{/if}{/snippet}
</PageHeader>
{#if message}<p class="notice danger" role="alert">{message}</p>{/if}

{#snippet roomTable(list: Line[], label: string, assignable = false)}
	<DataTable {label} rows={list} columns={columns(assignable)} rowKey={(r) => r.id}>
		{#snippet cell(r, column)}
			{#if column.id === 'room'}
				<span class="room"><strong>{r.number}</strong>
					{#if r.arrival}<StatusBadge tone="info">{t('rooms.arrivalToday')}</StatusBadge>{/if}
					{#if r.mine}<StatusBadge tone="success">{t('rooms.mine')}</StatusBadge>{/if}</span>
			{:else if column.id === 'type'}
				<span class="nowrap">{column.value(r)}</span>
			{:else if column.id === 'status'}
				<StatusBadge tone={r.tone as 'neutral'}>{r.status}</StatusBadge>
			{:else if column.id === 'assign' && r.task}
				<span class="assignee"><Select label={t('rooms.assignTo')} hideLabel options={[{ id: '', label: t('rooms.unassigned') }, ...housekeepers]} value={r.task.assignedTo ?? ''} onchange={(id) => assign(r.task!, id)} /></span>
			{:else if column.id === 'actions'}
				<span class="actions">
					{#if r.task}
						{#if r.task.status === 'todo'}<Button variant={r.id === nextId ? 'primary' : 'secondary'} onclick={() => setTask(r.task!, 'in_progress')}>{t('rooms.start')}<span class="visually-hidden"> {r.number}</span></Button>{/if}
						{#if r.task.status === 'in_progress'}<Button variant={r.id === nextId ? 'primary' : 'secondary'} onclick={() => setTask(r.task!, 'done')}>{t('rooms.markClean')}<span class="visually-hidden"> {r.number}</span></Button>{/if}
					{:else}
						{#if r.status === 'Dirty' || r.status === 'Inspect'}<Button variant="secondary" onclick={() => setStatus(rooms.find((x) => x.id === r.id)!, 'clean')}>{t('rooms.clean')}<span class="visually-hidden"> {r.number}</span></Button>{/if}
						{#if r.status === 'Dirty'}<Button variant="secondary" onclick={() => setStatus(rooms.find((x) => x.id === r.id)!, 'inspect')}>{t('rooms.inspect')}<span class="visually-hidden"> {r.number}</span></Button>{/if}
						{#if r.status === 'Clean'}<Button variant="secondary" onclick={() => setStatus(rooms.find((x) => x.id === r.id)!, 'dirty')}>{t('rooms.dirty')}<span class="visually-hidden"> {r.number}</span></Button>{/if}
					{/if}
					<Button variant="quiet" href={`/issues?room=${r.roomId}`}>{t('rooms.report')}<span class="visually-hidden"> {r.number}</span></Button>
				</span>
			{:else}
				{column.value(r)}
			{/if}
		{/snippet}
	</DataTable>
{/snippet}

{#if loaded && rooms.length === 0}
	<p class="muted">{t('rooms.empty')}</p>
{:else if loaded}
	{#if groups.yours.length}
		<section class="stack-tight yours" aria-label={t('rooms.mine')}>
			<h2>{t('rooms.mineCount', { n: groups.yours.length })}</h2>
			{@render roomTable(groups.yours.map(taskLine), t('rooms.mine'))}
		</section>
	{/if}
	{#if groups.rest.length}
		<section class="stack-tight" aria-label={t('rooms.tasks')}>
			<h2>{t('rooms.tasks')}</h2>
			{@render roomTable(groups.rest.map(taskLine), t('rooms.tasks'), true)}
		</section>
	{/if}
	{#if split.toClean.length}
		<h2>{t('rooms.toClean', { n: split.toClean.length })}</h2>
		{@render roomTable(split.toClean.map(roomLine), t('rooms.toClean', { n: split.toClean.length }))}
	{:else if !tasks.length}
		<p class="muted">{t('rooms.allClean')}</p>
	{/if}
	{#if split.others.length}
		<h2>{t('rooms.others', { n: split.others.length })}</h2>
		{@render roomTable(split.others.map(roomLine), t('rooms.others', { n: split.others.length }))}
	{/if}
{/if}

<SidePanel title={t('rooms.addType')} bind:open={typeOpen}>
	<form id="type-form" class="stack" onsubmit={addType}>
		<Field label={t('rooms.typeName')} bind:value={typeName} />
		<Field label={t('rooms.baseGuests')} inputmode="numeric" bind:value={base} />
		<Field label={t('rooms.maxGuests')} inputmode="numeric" bind:value={max} />
	</form>
	{#snippet actions()}
		<Button variant="quiet" onclick={() => (typeOpen = false)}>{t('common.cancel')}</Button>
		<Button type="submit" form="type-form" disabled={typeName.trim() === ''}>{t('rooms.createType')}</Button>
	{/snippet}
</SidePanel>

<SidePanel title={t('rooms.addRoom')} bind:open={roomOpen}>
	<form id="room-form" class="stack" onsubmit={addRoom}>
		<Choice label={t('booking.roomType')} options={types.map((x) => ({ id: x.id, label: x.name }))} value={roomType} onchange={(id) => (roomType = id)} />
		<Field label={t('rooms.number')} bind:value={number} />
		<Field label={t('rooms.floorLabel')} inputmode="numeric" bind:value={floor} />
	</form>
	{#snippet actions()}
		<Button variant="quiet" onclick={() => (roomOpen = false)}>{t('common.cancel')}</Button>
		<Button type="submit" form="room-form" disabled={number.trim() === ''}>{t('rooms.createRoom')}</Button>
	{/snippet}
</SidePanel>

<style>
	h2 {
		margin: 0;
		font: var(--font-heading);
	}
	.yours h2 {
		color: var(--color-action-ink);
	}
	p {
		margin: 0;
	}
	.room {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--gap-related);
	}
	.actions {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
		inline-size: 100%;
	}
	/* Under 1024px: a stack of full-width 44px buttons, so a narrow cell never wraps them raggedly. */
	.actions :global(.button.button) {
		inline-size: 100%;
		block-size: var(--control-height);
		min-block-size: var(--control-height);
	}
	@media (width >= 1024px) {
		.actions {
			flex-direction: row;
			justify-content: flex-end;
			inline-size: auto;
		}
		.actions :global(.button.button) {
			inline-size: auto;
			block-size: var(--control-height-compact);
			min-block-size: var(--control-height-compact);
		}
	}
	.assignee {
		display: block;
		min-inline-size: var(--field-min);
	}
	.nowrap {
		white-space: nowrap;
	}
	.muted {
		color: var(--color-text-muted);
	}
</style>
