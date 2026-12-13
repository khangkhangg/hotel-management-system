<script lang="ts">
	import { api, ApiError, errorText } from '#lib/api.ts';
	import type { Room, RoomType } from '#lib/booking/types.ts';
	import { t, status, has } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import Choice from '#lib/ui/Choice.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import Field from '#lib/ui/Field.svelte';
	import { cleaningOrder, yoursAndRest } from '#lib/housekeeping.ts';
	import { changedText } from '#lib/housekeeping/changed.ts';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Select from '#lib/ui/Select.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import SearchBox from '#lib/ui/SearchBox.svelte';
	import MoreMenu from '#lib/ui/MoreMenu.svelte';
	import { goto } from '$app/navigation';
	import { allDone, hotelClock, splitRooms } from '#lib/housekeeping/rooms.ts';
	import FileButton from '#lib/ui/FileButton.svelte';
	import Segmented from '#lib/ui/Segmented.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import Checkbox from '#lib/ui/Checkbox.svelte';
	import PlanBlock from '#lib/housekeeping/PlanBlock.svelte';
	import { planIdle, type Plan } from '#lib/housekeeping/plan.ts';
	import OfflineBanner from '#lib/housekeeping/OfflineBanner.svelte';
	import MeterReads from '#lib/housekeeping/MeterReads.svelte';
	import { offline, registerWorker } from '#lib/housekeeping/offline.svelte.ts';
	import { applyHolds, applyPending, inspectedRooms, sendChange, type Change } from '#lib/housekeeping/queue.ts';
	import { onMount, untrack } from 'svelte';
	import { page } from '$app/state';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import Dialog from '#lib/ui/Dialog.svelte';

	type Inspection = { inspector: string; at: string; passed: boolean; failed: string[]; fixed: string[]; note: string; second: boolean };
	type Task = { id: string; roomId: string; roomNumber: string; floor: number; roomType: string; status: string; roomStatus: string; arrivalToday: boolean; openIssueText?: string; departureToday: boolean; assignedTo: string | null; startedAt: string | null; usualMinutes: number; requests: string; kind: string; occupied: boolean; leavesBy: string; sentBack: { items: string[]; note: string } | null; careNote?: string; openIssue?: boolean };

	const today = session.today;
	let rooms = $state<Room[]>([]);
	let types = $state<RoomType[]>([]);
	let tasks = $state<Task[]>([]);
	let loaded = $state(false);
	type Hold = { roomId: string; hold: string; reason: string };
	let holds = $state<Hold[]>([]);
	// Today's occasions, by room number: the time and the setup note, nothing else.
	let setups = $state<{ room: string; time: string; note: string }[]>([]);
	let plan = $state<Plan | null>(null);
	let message = $state('');
	let typeOpen = $state(false);
	let roomOpen = $state(false);
	let numberError = $state('');
	let typeError = $state('');
	let foundError = $state('');
	let typeName = $state('');
	let base = $state('2');
	let max = $state('3');
	let roomType = $state('');
	let number = $state('');
	let floor = $state('1');

	const tones = { clean: 'success', dirty: 'warning', inspect: 'info', out_of_order: 'danger' } as const;
	// The front desk reads this screen; changing a room is for housekeeping, managers and owners.
	const isDesk = $derived(session.effectiveRole === 'front_desk');
	let inspections = $state<Inspection[]>([]);
	let previous = $state<Inspection[]>([]);
	let sickFor = $state<{ id: string; name: string } | null>(null);
	let sickOpen = $state(false);
	let sickFrom = $state('');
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
			message = '';
			[rooms, types, tasks, holds, setups] = await Promise.all([
				api.get<Room[]>('/api/rooms'),
				api.get<RoomType[]>('/api/room-types'),
				api.get<Task[]>(`/api/housekeeping/tasks?date=${today}`),
				api.get<Hold[]>(`/api/housekeeping/holds?date=${today}`).catch(() => [] as Hold[]),
				api.get<typeof setups>('/api/meals/setups').catch(() => [])
			]);
			overlay();
			roomType = roomType || types[0]?.id || '';
			if (canSetUp) plan = await api.get<Plan>('/api/team/plan').catch(() => null);
		loaded = true;
		} catch (e) {
			message = errorText(e);
		}
	}
	$effect(() => {
		load();
	});

	// Taps made with no signal show on the list at once; they are sent when the connection is back.
	function overlay() {
		tasks = applyPending(tasks, offline.queue);
		holds = applyHolds(holds, offline.queue);
	}
	onMount(() => {
		const stop = offline.start(() => void load(), session.current?.user.id ?? '');
		// after the worker is in charge, the lists are asked for once more so it keeps a copy
		void registerWorker().then(async (ok) => {
			if (!ok) return;
			await load();
			// the files and the lists are kept: from here on a reload with no signal works
			document.documentElement.dataset.offlineReady = 'true';
		});
		return stop;
	});

	async function change(c: Change) {
		message = '';
		if (offline.online) {
			try {
				await sendChange(c);
				return await load();
			} catch (e) {
				if (e instanceof ApiError) {
					const lost = changedText(e);
					if (lost) await load(); // the row shows what the other person saved
					return (message = lost ?? errorText(e));
				}
			}
		}
		offline.add(c);
		overlay();
	}
	const stamp = () => `${Date.now()}-${Math.random().toString(36).slice(2, 6)}`;
	const taskChange = (task: Task, status: string): Change => ({ id: stamp(), kind: 'task', method: 'PATCH', path: `/api/housekeeping/tasks/${task.id}`, body: { status, expected: task.status }, room: task.roomNumber, label: status === 'done' ? t('rooms.markClean') : t('rooms.start') });
	const holdWord = (h: string) => t(h === 'dnd' ? 'inspect.holdDnd' : h === 'refused' ? 'inspect.holdRefused' : 'inspect.holdNormal');
	const holdOf = (roomId: string) => holds.find((h) => h.roomId === roomId)?.hold ?? '';
	const setHold = (line: Line, hold: string) =>
		change({ id: stamp(), kind: 'hold', method: 'PUT', path: `/api/housekeeping/holds/${line.roomId}`, body: { date: today, hold }, room: line.number, label: holdWord(hold) });

	// The inspection checklist of a room that needs inspection: every item ticked passes the room.
	const items = ['bed', 'bathroom', 'floor', 'supplies', 'equipment'];
	let inspecting = $state<Line | null>(null);
	const none = () => Object.fromEntries(items.map((i) => [i, false]));
	let ok = $state<Record<string, boolean>>(none());
	let fixed = $state<Record<string, boolean>>(none());
	let inspectNote = $state('');
	let inspectOpen = $state(false);
	let photo = $state<File | null>(null);
	const maxPhoto = 2 * 1024 * 1024;
	// Every point needs its pass tick. "Fixed it myself" keeps the problem on record; alone it does not pass the point.
	const missing = $derived(items.filter((i) => !ok[i]));
	const problems = $derived(items.filter((i) => !ok[i] || fixed[i]));
	const pendingInspection = $derived(inspectedRooms(offline.queue));
	const extraMinutes = 15;
	function openInspection(line: Line) {
		inspecting = line;
		previous = [];
		if (offline.online) api.get<Inspection[]>(`/api/rooms/${line.roomId}/inspections`).then((l) => (previous = l.filter((x) => !x.passed)), () => {});
		ok = none();
		fixed = none();
		photo = null;
		inspectNote = '';
		message = '';
		inspectOpen = true;
	}
	async function submitInspection(event: SubmitEvent) {
		event.preventDefault();
		const line = inspecting;
		if (!line) return;
		const passed = missing.length === 0;
		if (photo && photo.size > maxPhoto) return void (message = t('issues.photoBig'));
		const sheet: Change = { id: stamp(), kind: 'inspection', method: 'POST', path: `/api/rooms/${line.roomId}/inspection`, body: { failed: problems, fixed: problems.filter((i) => ok[i] && fixed[i]), note: inspectNote }, room: line.number, label: t(passed ? 'inspect.labelPassed' : 'inspect.labelSentBack') };
		const file = photo;
		await change(sheet);
		if (message) return;
		inspectOpen = false;
		if (offline.queue.some((q) => q.id === sheet.id)) return void toasts.show(t('inspect.savedOffline'));
		toasts.show(t(passed ? 'inspect.passed' : 'inspect.sentBack', { room: line.number }));
		if (file && problems.length) await api.post(`/api/rooms/${line.roomId}/inspection-photo`, file).catch((e) => toasts.show(t('inspect.photoLost', { reason: errorText(e) })));
	}

	async function run(f: () => Promise<unknown>, done?: string, undo?: () => void) {
		message = '';
		try {
			await f();
			await load();
			if (done) toasts.show(done, undo ? { undo: { label: t('common.undo'), run: undo } } : {});
		} catch (e) {
			const lost = changedText(e);
			if (lost) await load(); // the row shows what the other person saved
			message = lost ?? errorText(e);
		}
	}
	const statusWord = (v: string) => {
		const w = v.replaceAll('_', ' '); return w.charAt(0).toLocaleUpperCase('en') + w.slice(1); };
	const shown = (w: string) => status(w.toLowerCase().replaceAll(' ', '_'));
	const count = (v: string) => rooms.filter((r) => r.status === v).length;
	const setStatus = (r: Room, status: string) => {
		const before = r.status;
		const said = t('rooms.statusSet', { room: r.number, status: shown(statusWord(status)) });
		return run(
			() => api.patch(`/api/rooms/${r.id}/status`, { status, expected: r.status.toLowerCase().replaceAll(' ', '_') }),
			said,
			() => run(() => api.patch(`/api/rooms/${r.id}/status`, { status: before }), t('rooms.statusSet', { room: r.number, status: shown(statusWord(before)) }))
		);
	};
	let housekeepers = $state<{ id: string; label: string }[]>([]);
	// One row shape for the day's tasks and for the other rooms, so both lists look the same.
	type Line = { roomStatus?: string; id: string; roomId: string; number: string; type: string; floor: number; arrival: boolean; mine: boolean; status: string; tone: string; task?: Task };
	const taskTones: Record<string, string> = { done: 'success', in_progress: 'info', todo: 'warning' };
	const me = $derived(session.current?.user.id ?? '');
	const groups = $derived(yoursAndRest(tasks, me, session.effectiveRole ?? ''));
	// A housekeeper's one filled button is the next room to clean. Managers already have Add room.
	const taskLine = (x: Task): Line => ({ id: x.id, roomId: x.roomId, number: x.roomNumber, type: x.roomType, floor: x.floor, arrival: x.arrivalToday, mine: x.assignedTo === me, roomStatus: x.roomStatus, status: statusWord(x.status), tone: taskTones[x.status] ?? 'neutral', task: x });
	const roomLine = (r: Room): Line => ({ id: r.id, roomId: r.id, number: r.number, type: types.find((x) => x.id === r.roomTypeId)?.name ?? '', floor: r.floor, arrival: false, mine: false, status: statusWord(r.status), tone: tones[r.status as keyof typeof tones] ?? 'neutral' });
	// The phone and tablet keep one main button per room; the rest waits behind More.
	// wide: the table has its own assign column, so the menu leaves the assign items out.
	function moreItems(r: Line, assignable: boolean, wide = false) {
		const items: { label: string; onclick: () => void }[] = [];
		if (isDesk) return items;
		if (!wide && assignable && canSetUp && r.task) for (const h of housekeepers) if (h.id !== r.task.assignedTo) items.push({ label: t(byPerson ? 'rooms.moveAction' : 'rooms.assignAction', { name: h.label }), onclick: () => assign(r.task!, h.id) });
		if (r.task || r.status === 'Dirty' || r.status === 'Inspect') for (const h of ['', 'dnd', 'refused']) if (h !== holdOf(r.roomId)) items.push({ label: holdWord(h), onclick: () => setHold(r, h) });
		if (r.status === 'Dirty') items.push({ label: t('rooms.inspect'), onclick: () => setStatus(rooms.find((x) => x.id === r.id)!, 'inspect') });
		if (r.status === 'Clean') items.push({ label: t('rooms.dirty'), onclick: () => setStatus(rooms.find((x) => x.id === r.id)!, 'dirty') });
		items.push({ label: t('rooms.report'), onclick: () => goto(`/issues?room=${r.roomId}`) });
		return items;
	}
	// A table row has room for one main button: while a room waits for inspection, its cleaning step is in More.
	function afterInspect(r: Line): { label: string; onclick: () => void }[] {
		const task = r.task;
		if (r.roomStatus !== 'inspect' || !task || task.status === 'done' || holdOf(r.roomId)) return [];
		const todo = task.status === 'todo';
		return [{ label: t(!todo ? 'rooms.markClean' : task.occupied || task.kind === 'stayover' ? 'rooms.startAnyway' : 'rooms.start'), onclick: () => moveTask(task, todo ? 'in_progress' : 'done') }];
	}
	let pickedId = $state<string | null>(null);
	let panelOpen = $state(false);
	let foundOpen = $state(false);
	let foundWhat = $state('');
	let foundWhere = $state('');
	let foundBox = $state<HTMLElement>();
	let foundValuable = $state(false);
	let foundPhoto = $state<File | null>(null);
	function open(r: Line) {
		pickedId = r.id;
		inspections = [];
		if (session.effectiveRole !== 'housekeeping') api.get<Inspection[]>(`/api/rooms/${r.roomId}/inspections`).then((l) => (inspections = l), () => {});
		panelOpen = true;
	}
	const columns = (assignable: boolean) => [
		{ id: 'room', label: t('rooms.number'), value: (r: Line) => r.number, priority: 'main' as const },
		{ id: 'type', label: t('booking.roomType'), value: (r: Line) => `${r.type}, ${t('rooms.floor', { floor: r.floor })}`, priority: 'detail' as const },
		{ id: 'status', label: t('arrivals.status'), value: (r: Line) => shown(r.status), priority: 'status' as const },
		...(assignable && canSetUp && housekeepers.length ? [{ id: 'assign', label: t(byPerson ? 'rooms.moveTo' : 'rooms.assignTo'), value: () => '', priority: 'detail' as const }] : []),
		{ id: 'actions', label: t('staff.col.actions'), value: () => '', priority: 'detail' as const, align: 'end' as const, hideLabel: true }
	];
	const split = $derived(splitRooms(rooms, tasks, isDesk));
	// A long run of clean rooms is folded by floor, so the rooms that need a person stay in view. A search lists the matches flat.
	let roomQuery = $state('');
	const foldable = $derived(split.others.length > 12);
	const found = $derived(split.others.filter((r) => `${r.number} ${types.find((x) => x.id === r.roomTypeId)?.name ?? ''} ${shown(r.status)}`.toLowerCase().includes(roomQuery.trim().toLowerCase())));
	const attention = $derived(split.others.filter((r) => r.status !== 'clean'));
	const cleanFloors = $derived(
		Object.entries(
			split.others.filter((r) => r.status === 'clean').reduce<Record<number, Room[]>>((out, r) => ((out[r.floor] ??= []).push(r), out), {})
		)
			.map(([floor, list]) => ({ floor: Number(floor), rooms: list }))
			.sort((a, b) => a.floor - b.floor)
	);
	const openMine = $derived(groups.yours.filter((x) => x.status !== 'done'));
	const doneMine = $derived(groups.yours.filter((x) => x.status === 'done'));
	const allLines = $derived([...groups.yours.map(taskLine), ...groups.rest.map(taskLine), ...split.toClean.map(roomLine), ...split.others.map(roomLine)]);
	// the header search links here with ?room=
	let wanted = $derived(page.url.searchParams.get('room'));
	$effect(() => {
		const line = allLines.find((l) => l.number === wanted);
		if (line) untrack(() => ((wanted = null), open(line)));
	});
	const picked = $derived(allLines.find((l) => l.id === pickedId));
	const nextId = $derived(session.effectiveRole !== 'housekeeping' ? undefined : [...groups.yours, ...groups.rest].find((x) => x.status !== 'done')?.id ?? split.toClean.map(roomLine)[0]?.id);
	// A manager gives a room to a housekeeper; the housekeeper then sees it first on their phone.
	$effect(() => {
		if (!canSetUp) return;
		api.get<{ id: string; name: string; role: string }[]>('/api/colleagues?q=')
			.then((l) => (housekeepers = l.filter((c) => c.role === 'housekeeping').map((c) => ({ id: c.id, label: c.name }))))
			.catch(() => (housekeepers = []));
	});
	// Owner and manager pick By room (the day's list) or By person (one list for each housekeeper, to cover an absence).
	let view = $state('room');
	// The by-room view shows one header, over its first table; the tables below line up under it.
	const firstTable = $derived(view === 'person' ? '' : openMine.length ? t('rooms.mine') : groups.rest.length ? t('rooms.tasks') : split.toClean.length ? t('rooms.toClean', { n: split.toClean.length }) : '');
	const byPerson = $derived(view === 'person' && canSetUp && housekeepers.length > 0);
	const people = $derived(
		[...housekeepers.map((h) => ({ id: h.id, name: h.label })), { id: '', name: t('rooms.unassigned') }]
			.map((p) => ({ ...p, lines: cleaningOrder(tasks.filter((x) => (x.assignedTo ?? '') === p.id)).map(taskLine) }))
			.filter((p) => p.id || p.lines.length)
	);
	const personName = (id: string) => housekeepers.find((h) => h.id === id)?.label ?? '';
	const give = (list: Task[], person: string, done: string) => {
		if (!person) return;
		const put = (to: (x: Task) => string) => () => Promise.all(list.map((x) => api.patch(`/api/housekeeping/tasks/${x.id}`, { assignedTo: to(x) })));
		// shortcut: a room nobody had cannot be taken back, because the endpoint only gives a room to a person; replace when it accepts null
		const undo = list.every((x) => x.assignedTo) ? () => void run(put((x) => x.assignedTo!), t('rooms.undone')) : undefined;
		return run(put(() => person), done, undo);
	};
	const assign = (task: Task, person: string) => give([task], person, byPerson ? t('rooms.moved', { room: task.roomNumber, name: personName(person) }) : t('rooms.assigned'));
	const moveAll = (from: string, person: string) => give(tasks.filter((x) => x.assignedTo === from && x.status !== 'done'), person, t('rooms.movedAll', { name: personName(person) }));
	const setTask = (task: Task, status: string) => change(taskChange(task, status));
	// A room with an open issue asks first, so nobody walks into a broken room unwarned.
	let issueTask = $state<{ task: Task; status: string } | null>(null);
	function moveTask(task: Task, status: string) {
		if (task.openIssue) issueTask = { task, status };
		else void doTask(task, status);
	}
	async function doTask(task: Task, status: string) {
		await setTask(task, status);
		if (status === 'done' && !message) toasts.show(t('rooms.markedClean', { room: task.roomNumber }));
	}

	// What a guest reads about a room type before choosing it. A type's own extras stay listed even when they are not in this list.
	// Saved under the English name guests read today; staff see it in their own language.
	const amenityLabel = (a: string) => {
		const k = `rooms.amenity.${a.toLowerCase().replace(/[^a-z0-9]+/g, '_')}`;
		return has(k) ? t(k) : a;
	};
	const amenityChoices = ['Wi-Fi', 'Air conditioning', 'TV', 'Balcony', 'Sea view', 'Kitchenette', 'Bathtub', 'Minibar'];
	let typeId = $state<string | null>(null);
	let beds = $state('');
	let size = $state('');
	let amenityOn = $state<Record<string, boolean>>(Object.fromEntries(amenityChoices.map((a) => [a, false])));
	const amenityList = $derived([...amenityChoices, ...Object.keys(amenityOn).filter((a) => !amenityChoices.includes(a))]);
	const factsLine = (x: RoomType) => [x.beds, x.sizeM2 ? `${x.sizeM2} m²` : '', t('rooms.upTo', { n: x.maxGuests })].filter(Boolean).join(', ');
	function openType(x?: RoomType) {
		typeId = x?.id ?? null;
		typeName = x?.name ?? '';
		base = String(x?.baseGuests ?? 2);
		max = String(x?.maxGuests ?? 3);
		beds = x?.beds ?? '';
		size = x?.sizeM2 ? String(x.sizeM2) : '';
		amenityOn = Object.fromEntries([...amenityChoices, ...(x?.amenities ?? [])].map((a) => [a, !!x?.amenities?.includes(a)]));
		typeOpen = true;
	}
	async function addType(event: SubmitEvent) {
		event.preventDefault();
		typeError = typeName.trim() ? '' : t('rooms.typeNeeded');
		if (!typeName.trim()) return;
		const body = { name: typeName.trim(), baseGuests: +base, maxGuests: +max, beds: beds.trim(), sizeM2: +size || 0, amenities: amenityList.filter((a) => amenityOn[a]) };
		await run(async () => {
			await (typeId ? api.patch(`/api/room-types/${typeId}`, body) : api.post('/api/room-types', body));
			typeOpen = false;
		}, t(typeId ? 'rooms.typeSaved' : 'rooms.typeAdded', { name: body.name }));
	}
	async function markSick(event: SubmitEvent) {
		event.preventDefault();
		const who = sickFor!;
		await run(async () => {
			await api.post('/api/team/sick', { userId: who.id, from: sickFrom });
			sickOpen = false;
			sickFrom = '';
		}, t('rooms.sickDone', { name: who.name }));
	}
	async function logFound(event: SubmitEvent) {
		event.preventDefault();
		foundError = foundWhat.trim() ? '' : t('rooms.foundNeeded');
		if (!foundWhat.trim()) return void foundBox?.querySelector<HTMLElement>('input, textarea')?.focus();
		await run(async () => {
			if (foundPhoto && foundPhoto.size > maxPhoto) throw new Error(t('lost.photoBig'));
			const made = await api.post<{ id: string }>('/api/lost-items', { description: foundWhat, location: foundWhere, foundOn: today, valuable: foundValuable });
			if (foundPhoto) await api.post(`/api/lost-items/${made.id}/photo`, foundPhoto).catch((e) => toasts.show(t('lost.photoLost', { reason: errorText(e) })));
			foundOpen = false;
			foundWhat = foundWhere = '';
			foundValuable = false;
			foundPhoto = null;
		}, t('lost.added'));
	}

	async function addRoom(event: SubmitEvent) {
		event.preventDefault();
		const added = number.trim();
		numberError = added ? '' : t('rooms.numberNeeded');
		if (!added) return;
		await run(async () => {
			await api.post('/api/rooms', { roomTypeId: roomType, number, floor: +floor || 0 });
			roomOpen = false;
			number = '';
		}, t('rooms.roomAdded', { number: added }));
	}
</script>

<svelte:head><title>{t('rooms.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('rooms.title')} note={t('rooms.note')}>
	{#snippet secondary()}{#if canSetUp}<Button variant="secondary" onclick={() => openType()}>{t('rooms.addType')}</Button>{/if}{/snippet}
	{#snippet primary()}{#if !canSetUp}<Button variant="secondary" icon="box" onclick={() => (foundOpen = true)}>{t('rooms.found')}</Button>{/if}{#if canSetUp}<Button icon="plus" onclick={() => (types.length ? (roomOpen = true) : openType())}>{t('rooms.addRoom')}</Button>{/if}{/snippet}
</PageHeader>
<OfflineBanner />
<MeterReads />
<LoadState {loaded} {message} what={t('rooms.title')} onretry={load} rows={5} shape="table" />
{#if plan && rooms.length && !planIdle(plan)}<PlanBlock {plan} onchange={load} />{/if}
{#if loaded && allDone(groups.yours)}<EmptyState title={t('rooms.allMineDone')} text={t(groups.yours.length === 1 ? 'rooms.allMineDoneNote.one' : 'rooms.allMineDoneNote', { n: groups.yours.length })} />{/if}
{#if canSetUp && housekeepers.length}
	<Segmented options={[{ id: 'room', label: t('rooms.byRoom') }, { id: 'person', label: t('rooms.byPerson') }]} bind:value={view} />
{/if}

{#snippet mainAction(r: Line, single = false, inTable = false)}{#if !isDesk}
		{#if pendingInspection.has(r.roomId)}<StatusBadge tone="info">{t('inspect.readyNotSent')}</StatusBadge>{:else if r.roomStatus === 'inspect' || (!r.task && r.status === 'Inspect')}<Button variant={r.id === nextId ? 'primary' : 'secondary'} onclick={() => openInspection(r)}>{t('inspect.open')}<span class="visually-hidden"> {r.number}</span></Button>{/if}
		{#if r.task && !(inTable && afterInspect(r).length)}
			{#if r.task.status === 'todo' && !holdOf(r.roomId)}<Button variant={r.id === nextId && r.roomStatus !== 'inspect' ? 'primary' : 'secondary'} onclick={() => moveTask(r.task!, 'in_progress')}>{t(r.task.occupied || r.task.kind === 'stayover' ? 'rooms.startAnyway' : 'rooms.start')}<span class="visually-hidden"> {r.number}</span></Button>{/if}
			{#if r.task.status === 'in_progress' && !holdOf(r.roomId)}<Button variant={r.id === nextId && r.roomStatus !== 'inspect' ? 'primary' : 'secondary'} onclick={() => moveTask(r.task!, 'done')}>{t('rooms.markClean')}<span class="visually-hidden"> {r.number}</span></Button>{/if}
		{:else}
			{#if r.status === 'Dirty' && !holdOf(r.roomId)}<Button variant={r.id === nextId ? 'primary' : 'secondary'} onclick={() => setStatus(rooms.find((x) => x.id === r.id)!, 'clean')}>{t('rooms.clean')}<span class="visually-hidden"> {r.number}</span></Button>{/if}
			{#if r.status === 'Dirty' && !single}<Button variant="secondary" onclick={() => setStatus(rooms.find((x) => x.id === r.id)!, 'inspect')}>{t('rooms.inspect')}<span class="visually-hidden"> {r.number}</span></Button>{/if}
			{#if r.status === 'Clean' && !single}<Button variant="secondary" onclick={() => setStatus(rooms.find((x) => x.id === r.id)!, 'dirty')}>{t('rooms.dirty')}<span class="visually-hidden"> {r.number}</span></Button>{/if}
		{/if}
{/if}{/snippet}

{#snippet setupLines(room: string)}{#each setups ?? [] as s, i (i)}{#if s.room === room}<span class="line due">{t('meals.setup.line', { time: s.time, note: s.note })}</span>{/if}{/each}{/snippet}

<!-- The assign column starts at 1280px; below it the row says who has the room. -->
{#snippet holder(r: Line)}{#if canSetUp && !byPerson && housekeepers.length && r.task}<span class="line holder">{r.task.assignedTo ? t('rooms.assignedTo', { name: personName(r.task.assignedTo) }) : t('rooms.unassigned')}</span>{/if}{/snippet}

{#snippet phoneList(list: Line[], assignable: boolean, work: boolean)}
	{#if work}
		<ul class="cards">
			{#each list as r (r.id)}
				<li class="card">
					<button type="button" class="peek" onclick={() => open(r)}>
						<span class="head"><strong>{r.number}</strong><StatusBadge tone={r.tone as 'neutral'}>{shown(r.status)}</StatusBadge></span>
						<span class="line">{columns(assignable).find((c) => c.id === 'type')!.value(r)}</span>
						{@render holder(r)}{@render setupLines(r.number)}{#if r.task?.kind === 'stayover'}<span class="line">{t('rooms.stayover')}</span>{/if}{#if r.task?.careNote}<span class="line due">{t('rooms.careNote', { note: r.task.careNote })}</span>{/if}
						{#if r.task?.sentBack}<span class="line due">{t('rooms.sentBack', { items: r.task.sentBack.items.map((i) => t(`inspect.item.${i}`)).join(', ') })}{r.task.sentBack.note ? `. ${r.task.sentBack.note}` : ''}</span>{/if}
{#if r.task?.status === 'in_progress' && r.task.startedAt}<span class="line">{t(r.task.usualMinutes ? 'rooms.startedUsually' : 'rooms.started', { time: hotelClock(r.task.startedAt, session.timeZone || 'UTC'), n: r.task.usualMinutes })}</span>{/if}
{#if r.task?.occupied && r.task.status === 'todo'}<span class="line">{t('rooms.guestStillIn', { time: r.task.leavesBy })}</span>{/if}{#if r.task?.requests}<span class="line">{t('rooms.requests', { what: r.task.requests })}</span>{/if}
{#if r.arrival}<span class="line due">{t('rooms.arrivalToday')}</span>{:else if holdOf(r.roomId)}<span class="line due">{holdWord(holdOf(r.roomId))}</span>{/if}
					</button>
					<div class="foot">{@render mainAction(r, true)}</div>
				</li>
			{/each}
		</ul>
	{:else}
		<ul class="rows">
			{#each list as r (r.id)}
				<li>
					<button type="button" class="rowbtn" onclick={() => open(r)}>
						<span class="main"><strong>{r.number}</strong><span class="line">{columns(assignable).find((c) => c.id === 'type')!.value(r)}{#if holdOf(r.roomId)} · {holdWord(holdOf(r.roomId))}{/if}</span>{@render setupLines(r.number)}</span>
						<StatusBadge tone={r.tone as 'neutral'}>{shown(r.status)}</StatusBadge>
					</button>
				</li>
			{/each}
		</ul>
	{/if}
{/snippet}

{#snippet roomTable(list: Line[], label: string, assignable = false, work = true)}
	<div class="phone">{@render phoneList(list, assignable, work)}</div>
	<div class="wide"><DataTable noHead={firstTable !== '' && label !== firstTable} {label} rows={list} columns={columns(assignable)} rowKey={(r) => r.id}>
		{#snippet cell(r, column)}
			{#if column.id === 'room'}
				<strong>{r.number}</strong>
				{:else if column.id === 'type'}
				{column.value(r)}<span class="room">{#if r.arrival}<StatusBadge tone="info">{t('rooms.arrivalToday')}</StatusBadge>{/if}
					{#if r.mine}<StatusBadge tone="success">{t('rooms.mine')}</StatusBadge>{/if}
					{#if holdOf(r.roomId)}<StatusBadge tone="warning">{holdWord(holdOf(r.roomId))}</StatusBadge>{/if}</span>{@render holder(r)}{@render setupLines(r.number)}{#if r.task?.kind === 'stayover'}<span class="line">{t('rooms.stayover')}</span>{/if}{#if r.task?.careNote}<span class="line due">{t('rooms.careNote', { note: r.task.careNote })}</span>{/if}
			{:else if column.id === 'status'}
				<StatusBadge tone={r.tone as 'neutral'}>{shown(r.status)}</StatusBadge>
			{:else if column.id === 'assign' && r.task}
				<span class="assignee">{#if byPerson}<Select label={t('rooms.moveRoom', { room: r.number })} hideLabel options={[{ id: '', label: t('rooms.moveTo') }, ...housekeepers.filter((h) => h.id !== r.task!.assignedTo)]} value="" onchange={(id) => assign(r.task!, id)} />{:else}<Select label={t('rooms.assignTo')} hideLabel options={[{ id: '', label: t('rooms.unassigned') }, ...housekeepers]} value={r.task.assignedTo ?? ''} onchange={(id) => assign(r.task!, id)} />{/if}</span>
			{:else if column.id === 'actions'}
				<span class="actions">
					<span class="deskonly">{@render mainAction(r, !isDesk, true)}</span>
					<span class="deskonly"><Button variant="quiet" onclick={() => open(r)}>{t('rooms.details')}<span class="visually-hidden"> {r.number}</span></Button></span>
					<span class="deskonly">{#if isDesk}<Button variant="secondary" icon="alert" href={`/issues?room=${r.roomId}`}>{t('rooms.report')}<span class="visually-hidden"> {r.number}</span></Button>{:else}<MoreMenu below label={t('rooms.more', { room: r.number })} items={[...afterInspect(r), ...moreItems(r, assignable, true)]} />{/if}</span>
					<span class="phoneonly">{@render mainAction(r, true, true)}<MoreMenu label={t('rooms.more', { room: r.number })} items={[...afterInspect(r), { label: t('rooms.details'), onclick: () => open(r) }, ...moreItems(r, assignable)]} /></span>
				</span>
			{:else}
				{column.value(r)}
			{/if}
		{/snippet}
	</DataTable></div>
{/snippet}

{#if loaded && rooms.length === 0}
	<EmptyState title={t('rooms.emptyTitle')} text={t(canSetUp ? 'rooms.empty' : 'rooms.emptyReadOnly')}>
		{#snippet action()}{#if canSetUp}<Button onclick={() => openType()}>{t('rooms.addType')}</Button>{/if}{/snippet}
	</EmptyState>
{:else if loaded && byPerson}
	{#each people as p (p.id)}
		{@const open = p.lines.filter((l) => l.task && l.task.status !== 'done').length}
		<section class="stack-tight block" aria-label={t('rooms.personCount', { name: p.name, n: p.lines.length })}>
			<div class="person">
				<h2>{t('rooms.personCount', { name: p.name, n: p.lines.length })}</h2>
					{#if p.id && !plan?.off.some((o) => o.id === p.id)}<Button variant="quiet" onclick={() => ((sickFor = p), (sickOpen = true))}>{t('rooms.markSickFor', { name: p.name })}</Button>{/if}
				{#if open}<Select label={t('rooms.moveAllFrom', { name: p.name })} hideLabel options={[{ id: '', label: t('rooms.moveAllTo') }, ...housekeepers.filter((h) => h.id !== p.id)]} value="" onchange={(id) => moveAll(p.id, id)} />{/if}
			</div>
			{#if p.lines.length}{@render roomTable(p.lines, p.name, true)}{:else}<p class="muted">{t('rooms.noneForPerson')}</p>{/if}
		</section>
	{/each}
{:else if loaded}
	{#if openMine.length}
		<section class="stack-tight block yours" aria-label={t('rooms.mine')}>
			<h2>{t('rooms.mineCount', { n: openMine.length })}</h2>
			{@render roomTable(openMine.map(taskLine), t('rooms.mine'))}
		</section>
	{/if}
	{#if doneMine.length}
		<section class="stack-tight block">
			<h2>{t('rooms.doneToday', { n: doneMine.length })}</h2>
			<ul class="rows plain done" aria-label={t('rooms.doneToday', { n: doneMine.length })}>
				{#each doneMine as x (x.id)}<li><strong>{x.roomNumber}</strong> <span class="muted">{x.roomType}</span></li>{/each}
			</ul>
		</section>
	{/if}
	{#if groups.rest.length}
		<section class="stack-tight block" aria-label={t('rooms.tasks')}>
			<h2>{t('rooms.tasks')}</h2>
			{@render roomTable(groups.rest.map(taskLine), t('rooms.tasks'), true)}
		</section>
	{/if}
	{#if split.toClean.length}<section class="stack-tight block">
		<h2>{t('rooms.toClean', { n: split.toClean.length })}</h2>
		{@render roomTable(split.toClean.map(roomLine), t('rooms.toClean', { n: split.toClean.length }))}</section>
	{:else if !tasks.length}
		<p class="muted">{t('rooms.allClean')}</p>
	{/if}
	{#if split.others.length}<section class="stack-tight block">
		<h2>{t('rooms.others', { n: split.others.length })}</h2>
		{#if foldable}<SearchBox label={t('rooms.find')} bind:value={roomQuery} onsearch={(v) => (roomQuery = v)} />{/if}
		{#if roomQuery.trim()}
			{#if found.length}
				{@render roomTable(found.map(roomLine), t('rooms.others', { n: found.length }), false, false)}
			{:else}
				<p class="muted">{t('rooms.noMatch', { q: roomQuery.trim() })}</p>
			{/if}
		{:else if foldable}
			{#if attention.length}{@render roomTable(attention.map(roomLine), t('rooms.others', { n: attention.length }), false, false)}{/if}
			<div class="stack-tight">
				{#each cleanFloors as f (f.floor)}
				<details class="fold">
					<summary><Icon name="down" />{t(f.rooms.length === 1 ? 'rooms.cleanFoldOne' : 'rooms.cleanFold', { floor: String(f.floor), n: String(f.rooms.length) })}</summary>
					{@render roomTable(f.rooms.map(roomLine), t('rooms.cleanFold', { floor: String(f.floor), n: String(f.rooms.length) }), false, false)}
				</details>
			{/each}
				</div>
		{:else}
			{@render roomTable(split.others.map(roomLine), t('rooms.others', { n: split.others.length }), false, false)}
		{/if}</section>
	{/if}
{/if}

<SidePanel title={t('rooms.roomN', { n: picked?.number ?? '' })} bind:open={panelOpen} onclose={() => (pickedId = null)}>
	{#snippet meta()}{#if picked}<StatusBadge tone={picked.tone as 'neutral'}>{shown(picked.status)}</StatusBadge>{/if}{/snippet}
	{#if picked}
		<p class="muted">{columns(true).find((c) => c.id === 'type')!.value(picked)}{#if picked.task?.kind === 'stayover'} · {t('rooms.stayover')}{/if}{#if picked.arrival} · {t('rooms.arrivalToday')}{/if}</p>
		{#if session.effectiveRole !== 'housekeeping' && inspections.length}
				<h3 class="other">{t('inspect.todayTitle')}</h3>
				<ul class="rows plain">
					{#each inspections as x (x.at)}
						<li>{x.passed ? t('inspect.entryPassed', { who: x.inspector, time: hotelClock(x.at, session.timeZone || 'UTC') }) : t('inspect.entryBack', { who: x.inspector, time: hotelClock(x.at, session.timeZone || 'UTC'), items: x.failed.map((i) => t(`inspect.item.${i}`)).join(', ') })}{x.second ? ` ${t('inspect.entrySecond')}` : ''}{x.note ? `. ${x.note}` : ''}</li>
					{/each}
				</ul>
			{/if}
			<h3 class="other">{t('rooms.otherActions')}</h3>
		<ul class="rows plain">
			{#each moreItems(picked, true) as item (item.label)}
				<li><button type="button" class="rowbtn" onclick={() => { item.onclick(); panelOpen = false; }}>{item.label}</button></li>
			{/each}
		</ul>
	{/if}
	{#snippet actions()}{#if picked}<div class="panelmain" role="presentation" onclick={() => (panelOpen = false)}>{@render mainAction(picked, true)}</div>{/if}{/snippet}
</SidePanel>

{#if loaded && canSetUp && types.length}
	<section class="stack-tight block" aria-label={t('rooms.typesTitle')}>
		<h2>{t('rooms.typesCount', { n: types.length })}</h2>
		<ul class="rows plain">
			{#each types as x (x.id)}
				<li class="typerow">
					<span><strong>{x.name}</strong> <span class="muted">{factsLine(x)}</span></span>
					<span class="typeactions">
						<Button variant="secondary" onclick={() => openType(x)}>{t('rooms.edit')} <span class="visually-hidden">{x.name}</span></Button>
						<Button variant="secondary" href="/prices/rates?type={encodeURIComponent(x.name)}">{t('rooms.setPrices')} <span class="visually-hidden">{t('rooms.forType', { name: x.name })}</span></Button>
					</span>
				</li>
			{/each}
		</ul>
	</section>
{/if}

<SidePanel title={typeId ? t('rooms.editTypeTitle', { name: typeName }) : t('rooms.addType')} bind:open={typeOpen}>
	<form id="type-form" class="stack" onsubmit={addType}>
		<Field label={t('rooms.typeName')} bind:value={typeName} error={typeError || undefined} />
		<Field label={t('rooms.bedType')} placeholder={t('rooms.bedTypeHint')} bind:value={beds} />
		<Field label={t('rooms.sizeM2')} inputmode="numeric" format={(v) => v.replace(/\D/g, '')} unit="m²" bind:value={size} />
		<Field label={t('rooms.baseGuests')} inputmode="numeric" format={(v) => v.replace(/\D/g, '')} bind:value={base} />
		<Field label={t('rooms.maxGuests')} inputmode="numeric" format={(v) => v.replace(/\D/g, '')} bind:value={max} />
		<fieldset class="amenities">
			<legend>{t('rooms.amenities')}</legend>
			{#each amenityList as a (a)}<Checkbox label={amenityLabel(a)} bind:checked={amenityOn[a]} />{/each}
		</fieldset>
	</form>
	{#snippet actions()}
		<Button variant="quiet" onclick={() => (typeOpen = false)}>{t('common.cancel')}</Button>
		<Button type="submit" form="type-form">{t(typeId ? 'rooms.saveType' : 'rooms.createType')}</Button>
	{/snippet}
</SidePanel>

<SidePanel title={t('rooms.found')} bind:open={foundOpen}>
	<form id="found-form" class="stack" onsubmit={logFound}>
		<div bind:this={foundBox}><Field label={t('lost.description')} bind:value={foundWhat} error={foundError || undefined} placeholder={t('rooms.foundWhatHint')} /></div>
		<Field label={t('lost.location')} bind:value={foundWhere} placeholder={t('rooms.foundWhereHint')} />
		<Checkbox label={t('lost.valuable')} bind:checked={foundValuable} />
		<div class="file">
			<FileButton label={foundPhoto ? foundPhoto.name : t('lost.photo')} accept="image/*" capture="environment" onfile={(f) => (foundPhoto = f)} />
			<span class="muted">{t('lost.photoHelp')}</span>
		</div>
		<p class="muted">{t('lost.valuableHint')}</p>
	</form>
	{#snippet actions()}
		<Button variant="quiet" onclick={() => (foundOpen = false)}>{t('common.cancel')}</Button>
		<Button type="submit" form="found-form">{t('lost.add')}</Button>
	{/snippet}
</SidePanel>

<SidePanel title={t('rooms.addRoom')} bind:open={roomOpen}>
	<form id="room-form" class="stack" onsubmit={addRoom}>
		<Choice label={t('booking.roomType')} options={types.map((x) => ({ id: x.id, label: x.name }))} value={roomType} onchange={(id) => (roomType = id)} />
		<Field label={t('rooms.numberLabel')} bind:value={number} error={numberError || undefined} />
		<Field label={t('rooms.floorLabel')} inputmode="numeric" format={(v) => v.replace(/\D/g, '')} bind:value={floor} />
	</form>
	{#snippet actions()}
		<Button variant="quiet" onclick={() => (roomOpen = false)}>{t('common.cancel')}</Button>
		<Button type="submit" form="room-form">{t('rooms.createRoom')}</Button>
	{/snippet}
</SidePanel>

<SidePanel title={previous.length ? t('inspect.titleSecond', { room: inspecting?.number ?? '' }) : t('inspect.title', { room: inspecting?.number ?? '' })} bind:open={inspectOpen}>
	<form id="inspect-form" class="stack" onsubmit={submitInspection}>
		{#if previous.length}<p class="notice">{t('inspect.sentBackBy', { who: previous[0].inspector, time: hotelClock(previous[0].at, session.timeZone || 'UTC'), items: previous[0].failed.map((i) => t(`inspect.item.${i}`)).join(', ') })}</p>{/if}
		<p class="muted">{t('inspect.note')}</p>
		{#each items as item (item)}
			<div class="point">
				<Checkbox label={t(`inspect.item.${item}`)} bind:checked={ok[item]} />
				<Checkbox label={t('inspect.fixedMyself', { item: t(`inspect.short.${item}`) })} short={t('inspect.fixedShort')} bind:checked={fixed[item]} />
			</div>
		{/each}
		{#if problems.length && offline.online}
			<div class="file">
				<FileButton label={photo ? photo.name : t('inspect.photo')} accept="image/*" capture="environment" icon="plus" onfile={(f) => (photo = f)} />
				<span class="muted">{t('inspect.photoHelp')}</span>
			</div>
		{/if}
		{#if missing.length}<p class="muted">{t('inspect.addsMinutes', { n: extraMinutes })}</p>{/if}
		<div class="notefield"><Field label={t('inspect.noteLabel')} bind:value={inspectNote} /></div>
		{#if message}<p class="notice danger" role="alert">{message}</p>{:else if !offline.online}<p class="notice" role="status">{t('inspect.offlineNote')}</p>{/if}
	</form>
	{#snippet actions()}
		<!-- Sending a room back is never the main button: passing is, and it waits for every point. -->
		{#if missing.length}<Button variant="secondary" type="submit" form="inspect-form">{t('inspect.sendBack', { n: missing.length })}</Button>
		{:else}<Button variant="secondary" onclick={() => (inspectOpen = false)}>{t('common.cancel')}</Button>{/if}
		<Button type="submit" form="inspect-form" disabled={missing.length > 0} reason={t('inspect.tickAll')}>{t('inspect.pass')}</Button>
	{/snippet}
</SidePanel>

{#if issueTask}
	<Dialog title={t('rooms.issueWarnTitle', { room: issueTask.task.roomNumber })} open={true} onclose={() => (issueTask = null)}>
		<p>{t('rooms.issueWarnBody')}</p>
		{#if issueTask.task.openIssueText}<p class="notice">{issueTask.task.openIssueText}</p>{/if}
		{#snippet actions()}
			<Button variant="secondary" onclick={() => (issueTask = null)}>{t('common.cancel')}</Button>
			<Button
				onclick={() => {
					const x = issueTask!;
					issueTask = null;
					void doTask(x.task, x.status);
				}}>{t(issueTask?.status === 'done' ? 'rooms.markClean' : 'rooms.start')}</Button
			>
		{/snippet}
	</Dialog>
{/if}

<SidePanel title={t('rooms.sickTitle', { name: sickFor?.name ?? '' })} bind:open={sickOpen}>
	<form id="sick-form" class="stack" onsubmit={markSick}>
		<Field label={t('rooms.sickFrom')} type="time" bind:value={sickFrom} />
		<p class="muted">{t('rooms.sickHelp')}</p>
	</form>
	{#snippet actions()}
		<Button variant="quiet" onclick={() => (sickOpen = false)}>{t('common.cancel')}</Button>
		<Button type="submit" form="sick-form">{t('rooms.sickSave')}</Button>
	{/snippet}
</SidePanel>

<style>
	h2 {
		margin: 0;
		font: var(--font-heading);
	}
	.typerow {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: var(--space-1);
		padding: var(--space-3) var(--space-4);
	}
	.typeactions {
		display: flex;
		gap: var(--gap-related);
	}
	@media (min-width: 640px) {
		.typerow {
			flex-direction: row;
			align-items: center;
			justify-content: space-between;
		}
	}
	.point {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--gap-related);
		border-block-end: var(--border-width) solid var(--color-divider);
	}
	.amenities {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(var(--field-min), 1fr));
		gap: var(--gap-related);
		margin: 0;
		padding: 0;
		border: 0;
	}
	.amenities legend {
		padding: 0;
		margin-block-end: var(--space-2);
		font: var(--font-label);
	}
	.yours h2 {
		color: var(--color-action-ink);
	}
	p {
		margin: 0;
	}
	.person {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: var(--gap-related);
	}
	.wide .line {
		display: block;
	}
	.room {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--gap-related);
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--gap-related);
		inline-size: 100%;
	}
	/* Under 1280px one main button fills the row and the rest sits behind More. */
	.actions :global(.menu .button) {
		min-block-size: var(--control-height);
		min-inline-size: var(--control-height);
	}
	.actions :global(.button.button:not(.menu .button)) {
		flex: 0 0 calc(100% - var(--control-height) - var(--gap-related)); /* every action button is as wide as the cell, so they line up in a column */
		min-inline-size: max-content; /* a narrow table cell must not squeeze a button below its words */
		block-size: var(--control-height);
		min-block-size: var(--control-height);
	}
	.phone {
		display: block;
	}
	.wide {
		display: none;
	}
	@media (width >= 640px) {
		.phone {
			display: none;
		}
		.wide {
			display: block;
		}
	}
	.cards,
	.rows {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.cards {
		display: grid;
		gap: var(--gap-related);
	}
	.card {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
		padding: var(--space-4);
		background: var(--color-surface);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
	}
	.peek,
	.rowbtn {
		display: flex;
		inline-size: 100%;
		border: 0;
		background: none;
		color: var(--color-text);
		font: var(--font-body);
		text-align: start;
		cursor: pointer;
	}
	.peek {
		flex-direction: column;
		gap: var(--gap-tight);
		padding: 0;
	}
	.head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--gap-related);
	}
	.head strong,
	.main strong {
		font: var(--font-heading);
	}
	.peek,
	.head,
	.main {
		min-inline-size: 0;
		overflow-wrap: anywhere;
	}
	.line {
		color: var(--color-text-muted);
	}
	.due {
		color: var(--color-text);
		font: var(--font-body-strong);
	}
	.foot {
		display: flex;
		flex-wrap: wrap;
		gap: var(--gap-related);
	}
	.foot :global(.button.button) {
		flex: 1 1 0;
		inline-size: auto;
		block-size: var(--control-height);
		min-block-size: var(--control-height);
	}
	.rows {
		background: var(--color-surface);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		overflow: hidden;
	}
	.rows li + li {
		border-block-start: var(--border-width) solid var(--color-divider);
	}
	.rowbtn {
		align-items: center;
		justify-content: space-between;
		gap: var(--gap-related);
		min-block-size: var(--row-height);
		padding: var(--space-2) var(--space-4);
	}
	.main {
		display: flex;
		flex-direction: column;
		min-inline-size: 0;
	}
	.rows.plain {
		border: 0;
	}
	.other {
		margin: var(--gap-group) 0 var(--gap-related);
		font: var(--font-label);
		color: var(--color-text-subtle);
	}
	.panelmain {
		display: contents;
	}
	.deskonly {
		display: none;
	}
	.phoneonly {
		display: contents;
	}
	/* The assign column needs room beside the buttons, so below 1280px its choices are in the More menu. */
	.wide :global(th:nth-child(4):nth-last-child(2)),
	:global(td:has(> .assignee)) {
		display: none;
	}
	@media (width >= 1280px) {
		.actions {
			justify-content: flex-end;
			inline-size: auto;
		}
		/* the same specificity as the phone rule above, or its flex: 1 stretches every button to the widest */
		.actions :global(.button.button:not(.menu .button)) {
			flex: none;
			inline-size: calc(var(--control-height) * 3);
			block-size: var(--control-height-compact);
			min-block-size: var(--control-height-compact);
		}
		.actions :global(.menu .button) {
			min-block-size: var(--control-height-compact);
			min-inline-size: var(--control-height-compact);
		}
		.deskonly {
			display: contents;
		}
		.phoneonly {
			display: none;
		}
		.wide :global(th:nth-child(4):nth-last-child(2)),
		:global(td:has(> .assignee)) {
			display: table-cell;
		}
		.holder {
			display: none;
		}
	}
	.assignee {
		display: block;
		min-inline-size: var(--field-min);
	}
	.file {
		display: flex;
		align-items: flex-start;
		flex-direction: column;
		gap: var(--space-1);
		font: var(--font-label);
	}
	.notefield :global(label) {
		font: var(--font-body);
	}
	/* the by-room tables share one header, so their columns share widths */
	.wide :global(table) {
		table-layout: fixed;
	}
	.wide :global(:is(th, td):nth-child(1)) {
		inline-size: 10%;
	}
	.wide :global(:is(th, td):nth-child(2)) {
		inline-size: 33%;
	}
	.wide :global(:is(th, td):nth-child(3)) {
		inline-size: 17%;
	}
	@media (width >= 1280px) {
		.wide :global(:is(th, td):nth-child(1)) {
			inline-size: 10%;
		}
		.wide :global(:is(th, td):nth-child(2)) {
			inline-size: 19%;
		}
		.wide :global(:is(th, td):nth-child(3)) {
			inline-size: 13%;
		}
		.wide :global(th:nth-child(4):nth-last-child(2)) {
			inline-size: 22%;
		}
	}
	.muted {
		color: var(--color-text-muted);
	}
		.fold summary {
		display: flex;
		align-items: center;
		min-block-size: var(--control-height);
		cursor: pointer;
		gap: var(--gap-related);
		font: var(--font-body-strong);
	}
	.fold[open] summary :global(svg) {
		transform: rotate(180deg);
	}
	/* on a phone each block is one card with its heading inside, and its rooms are rows */
	@media (width < 640px) {
		.block {
			padding: var(--space-4);
			border: var(--border-width) solid var(--color-border);
			border-radius: var(--radius-card);
			background: var(--color-surface);
		}
		.block .cards {
			gap: 0;
		}
		.block .card,
		.block .rows {
			border: 0;
			border-radius: 0;
		}
		.block .card {
			padding-inline: 0;
		}
		.block .card + .card {
			border-block-start: var(--border-width) solid var(--color-divider);
		}
		.block .rowbtn,
		.block .typerow {
			padding-inline: 0;
		}
	}
</style>
