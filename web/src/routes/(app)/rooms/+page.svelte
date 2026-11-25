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
	import { forPerson } from '#lib/housekeeping.ts';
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
	const statusWord = (v: string) => { const w = v.replace('_', ' '); return w.charAt(0).toLocaleUpperCase('en') + w.slice(1); };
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
	// Rooms that need work come first, so housekeeping sees the day's job before anything else.
	const byRoom = (a: Room, b: Room) => a.floor - b.floor || a.number.localeCompare(b.number, undefined, { numeric: true });
	const columns = [
		{ id: 'room', label: t('rooms.number'), value: (r: Room) => r.number, priority: 'main' as const },
		{ id: 'type', label: t('booking.roomType'), value: (r: Room) => types.find((x) => x.id === r.roomTypeId)?.name ?? '', priority: 'detail' as const },
		{ id: 'floor', label: t('rooms.floorLabel'), value: (r: Room) => String(r.floor), priority: 'extra' as const },
		{ id: 'status', label: t('arrivals.status'), value: (r: Room) => statusWord(r.status), priority: 'status' as const },
		{ id: 'actions', label: t('staff.col.actions'), value: () => '', priority: 'detail' as const, align: 'end' as const, hideLabel: true }
	];
	const split = $derived(splitRooms(rooms, tasks));
	// A manager gives a room to a housekeeper; the housekeeper then sees it first on their phone.
	let housekeepers = $state<{ id: string; label: string }[]>([]);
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

{#if tasks.length}
	<section class="stack-tight" aria-label={t('rooms.tasks')}>
		<h2>{t('rooms.tasks')}</h2>
		<ul class="tasks">
			{#each forPerson(tasks, session.current?.user.id ?? '', session.effectiveRole ?? '') as task (task.id)}
				<li class:done={task.status === 'done'}>
					<span><strong>{t('rooms.room', { number: task.roomNumber })}</strong>, {t('rooms.floor', { floor: task.floor })}
						{#if task.arrivalToday}<StatusBadge tone="info">{t('rooms.arrivalToday')}</StatusBadge>{/if}</span>
					{#if canSetUp && housekeepers.length}
						<Select label={t('rooms.assignTo')} hideLabel options={[{ id: '', label: t('rooms.unassigned') }, ...housekeepers]} value={task.assignedTo ?? ''} onchange={(id) => assign(task, id)} />
					{:else if task.assignedTo && task.assignedTo === session.current?.user.id}
						<StatusBadge tone="info">{t('rooms.mine')}</StatusBadge>
					{/if}
					<span class="row-actions">
						<StatusBadge tone={task.status === 'done' ? 'success' : task.status === 'in_progress' ? 'info' : 'warning'}>{statusWord(task.status)}</StatusBadge>
						{#if task.status === 'todo'}<Button variant="secondary" onclick={() => setTask(task, 'in_progress')}>{t('rooms.start')}</Button>{/if}
						{#if task.status !== 'done'}<Button onclick={() => setTask(task, 'done')}>{t('rooms.markClean')}</Button>{/if}
					</span>
				</li>
			{/each}
		</ul>
	</section>
{/if}

{#snippet roomTable(list: Room[], label: string)}
	<DataTable {label} rows={list} {columns} rowKey={(r) => r.id}>
		{#snippet cell(r, column)}
			{#if column.id === 'room'}
				<strong>{r.number}</strong>
			{:else if column.id === 'status'}
				<StatusBadge tone={tones[r.status as keyof typeof tones] ?? 'neutral'}>{statusWord(r.status)}</StatusBadge>
			{:else if column.id === 'actions'}
				<span class="actions">
					{#if r.status === 'dirty' || r.status === 'inspect'}
						<Button onclick={() => setStatus(r, 'clean')}>{t('rooms.clean')}<span class="visually-hidden"> {r.number}</span></Button>
					{/if}
					{#if r.status === 'dirty'}
						<Button variant="secondary" onclick={() => setStatus(r, 'inspect')}>{t('rooms.inspect')}<span class="visually-hidden"> {r.number}</span></Button>
					{/if}
					{#if r.status === 'clean'}
						<Button variant="secondary" onclick={() => setStatus(r, 'dirty')}>{t('rooms.dirty')}<span class="visually-hidden"> {r.number}</span></Button>
					{/if}
					<Button variant="quiet" href={`/issues?room=${r.id}`}>{t('rooms.report')}<span class="visually-hidden"> {r.number}</span></Button>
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
	{#if split.toClean.length}
		<h2>{t('rooms.toClean', { n: split.toClean.length })}</h2>
		{@render roomTable(split.toClean, t('rooms.toClean', { n: split.toClean.length }))}
	{:else if !tasks.length}
		<p class="muted">{t('rooms.allClean')}</p>
	{/if}
	{#if split.others.length}
		<h2>{t('rooms.others', { n: split.others.length })}</h2>
		{@render roomTable(split.others, t('rooms.others', { n: split.others.length }))}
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
	p {
		margin: 0;
	}
	.tasks {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
	}
	.tasks li {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		align-items: center;
		gap: var(--gap-related);
		padding: var(--space-3) 0;
		border-block-end: var(--border-width) solid var(--color-divider);
		font: var(--font-body);
	}
	.tasks li.done {
		color: var(--color-text-muted);
	}
	.actions {
		display: inline-flex;
		flex-wrap: wrap;
		justify-content: flex-end;
		gap: var(--gap-related);
	}
	.muted {
		color: var(--color-text-muted);
	}
</style>
