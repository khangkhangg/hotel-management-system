<script lang="ts">
	import { notReadyText } from '#lib/alerts/alertText.ts';
	import { api, errorText } from '#lib/api.ts';
	import type { CalendarData } from '#lib/booking/types.ts';
	import { locale, status, t } from '#lib/i18n.ts';
	import Button from '#lib/ui/Button.svelte';
	import Field from '#lib/ui/Field.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import Section from '#lib/ui/Section.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import type { Now } from '#lib/team/team.ts';
	import { type ClockFix, doneBy, freeCleanRooms, movements, openIssues, planAfter, sendOption, shiftLoad, stuckToday, suggestedAssignments, suggestionsByPerson, type Person, type Task, type Ticket } from './manager.ts';
	import { formatWait, type Today } from './today.ts';
	import { clockTime } from './roles.ts';
	import { session } from '#lib/session.svelte.ts';
	import { formatDay } from '#lib/booking/dates.ts';
	import { hotelDay } from '#lib/format.ts';

	// The manager and owner sections of Today, after the decisions (docs/target-model.md 4.1).
	let { view, data, today, onopen }: { view: Today; data: CalendarData; today: string; onopen: (reservationId: string) => void } = $props();

	let tasks = $state<Task[]>([]);
	let people = $state<Person[]>([]);
	let onShift = $state(new Set<string>());
	let tickets = $state<Ticket[]>([]);
	let fixes = $state<ClockFix[]>([]);
	let message = $state('');

	async function load() {
		try {
			let team: Now | null;
			[team, tasks, people, tickets, fixes] = await Promise.all([
				api.get<Now>('/api/team/now'),
				api.get<Task[]>(`/api/housekeeping/tasks?date=${today}`), api.get<Person[]>('/api/colleagues?q='), api.get<Ticket[]>('/api/maintenance-tickets'),
				api.get<ClockFix[]>('/api/duty/fixes').catch(() => [] as ClockFix[]),
			]);
			onShift = new Set(team?.today?.filter((m) => m.status === 'on_shift').map((m) => m.id));
		} catch (e) {
			message = errorText(e);
		}
	}
	$effect(() => {
		load();
	});

	const at = (iso: string) => clockTime(iso, session.timeZone);

	// A manager names the end of the shift; the same call the Team screen uses. Nothing is changed before this tap.
	async function fixShift(f: ClockFix, end: string) {
		message = '';
		try {
			await api.post(`/api/duty/shifts/${f.shiftId}/correct`, { endedAt: new Date(end).toISOString(), note: t('today.fixNote') });
			toasts.show(t(end === f.endedAt ? 'today.fixKept' : 'today.fixDone'));
			await load();
		} catch (e) {
			message = errorText(e);
		}
	}

	// The new time is the first time the clock shows it after the shift started, so night shifts need no date.
	let changing = $state<ClockFix | null>(null);
	let changeOpen = $state(false);
	let newTime = $state('');
	const minutes = (hhmm: string) => Number(hhmm.slice(0, 2)) * 60 + Number(hhmm.slice(3, 5));
	const hhmm = (iso: string) => new Intl.DateTimeFormat('en-GB', { hour: '2-digit', minute: '2-digit', hourCycle: 'h23', timeZone: session.timeZone || undefined }).format(new Date(iso));
	const newEnd = $derived(changing && /^([01]\d|2[0-3]):[0-5]\d$/.test(newTime)
		? new Date((Math.floor(Date.parse(changing.startedAt) / 60000) + ((minutes(newTime) - minutes(hhmm(changing.startedAt)) + 1440) % 1440)) * 60000).toISOString()
		: null);
	async function saveTime(event: SubmitEvent) {
		event.preventDefault();
		if (!changing || !newEnd) return;
		changeOpen = false;
		await fixShift(changing, newEnd);
	}

	async function send(task: Task, roomNumber: string, to: { id: string; name: string }) {
		message = '';
		try {
			await api.patch(`/api/housekeeping/tasks/${task.id}`, { assignedTo: to.id });
			toasts.show(t('today.sent', { room: roomNumber, name: to.name }));
			await load();
		} catch (e) {
			message = errorText(e);
		}
	}

	const stuck = $derived(stuckToday(view));
	const moves = $derived(movements(data, today));
	const shift = $derived(shiftLoad(tasks, people, onShift));
	const suggestions = $derived(suggestedAssignments(tasks, people, onShift));
	const groups = $derived(suggestionsByPerson(suggestions));
	let planOpen = $state(false);
	const plan = $derived(planAfter(shift.crew, suggestions));

	async function giveGroup(g: (typeof groups)[number]) {
		message = '';
		try {
			for (const x of g.tasks) await api.patch(`/api/housekeeping/tasks/${x.id}`, { assignedTo: g.to.id });
			toasts.show(g.tasks.length === 1 ? t('today.sent', { room: g.tasks[0].roomNumber, name: g.to.name }) : t('today.planGiven', { count: g.tasks.length }));
			await load();
		} catch (e) {
			message = errorText(e);
		}
	}

	async function giveAll() {
		message = '';
		try {
			for (const s of suggestions) await api.patch(`/api/housekeeping/tasks/${s.task.id}`, { assignedTo: s.to.id });
			toasts.show(t('today.planGiven', { count: suggestions.length }));
			planOpen = false;
			await load();
		} catch (e) {
			message = errorText(e);
		}
	}
	const issues = $derived(openIssues(tickets, new Date()));

	const options = $derived.by(() => {
		let n = 0;
		return new Map(stuck.map((r) => {
			// A guest with a clean room waiting only needs it assigned; otherwise only a room of their type is worth cleaning for them.
			if (r.kind === 'no_room' && freeCleanRooms(data, today, r.typeId).length) return [r.reservationId, undefined];
			const other = new Set(r.kind === 'no_room' ? data.rooms.filter((x) => x.roomTypeId !== r.typeId).map((x) => x.id) : []);
			return [r.reservationId, sendOption(r.roomId, tasks.filter((x) => !other.has(x.roomId)), shift.crew, r.kind === 'no_room' ? n++ : 0, shift.away)];
		}));
	});
	const stuckWhy = (r: (typeof stuck)[number]) => {
		const o = options.get(r.reservationId);
		const free = freeCleanRooms(data, today, r.typeId);
		// Three numbers are enough to act on, and Assign room lists the rest.
		const vacant = free.length ? t('today.cleanFree', { rooms: free.slice(0, 3).join(', ') + (free.length > 3 ? ` +${free.length - 3}` : '') }) : t('today.noCleanFree');
		if (r.kind === 'not_ready') return `${notReadyText(r.room ?? '', r.state)} ${vacant}`;
		const clean = o?.kind === 'send' ? ` ${t('today.notReady', { room: o.task.roomNumber, state: status(o.task.roomStatus ?? 'dirty').toLocaleLowerCase(locale) })}` : '';
		return `${t('today.noRoom')} ${vacant}${clean}`;
	};
	const roomList = (rooms: string[]) => (rooms.length === 0 ? t('today.shiftNone') : rooms.length === 1 ? t('today.shiftRoomsOne', { list: rooms[0] }) : t('today.shiftRooms', { count: rooms.length, list: rooms.join(', ') }));

	const stuckCols = [
		{ id: 'guest', label: t('arrivals.guest'), value: (r: (typeof stuck)[number]) => r.guest, priority: 'main' as const },
		{ id: 'why', label: t('today.why'), value: stuckWhy, priority: 'detail' as const },
		{ id: 'actions', label: t('staff.col.actions'), value: () => '', priority: 'detail' as const, align: 'end' as const, hideLabel: true }
	];
	const moveCols = [
		{ id: 'guest', label: t('arrivals.guest'), value: (m: (typeof moves)[number]) => m.guest, priority: 'main' as const },
		{ id: 'room', label: t('arrivals.room'), value: (m: (typeof moves)[number]) => m.room ?? t('arrivals.noRoom'), priority: 'detail' as const },
		{ id: 'status', label: t('arrivals.status'), value: (m: (typeof moves)[number]) => (m.direction === 'arriving' ? t('today.arriving') : t('today.leaving')), priority: 'status' as const }
	];
</script>

{#if message}<p class="notice danger" role="alert">{message}</p>{/if}

<section class="stack-tight today-list" aria-label={t('today.stuckTitle', { count: stuck.length })}>
	<h2>{t('today.stuckTitle', { count: stuck.length })}</h2>
	<DataTable label={t('today.stuckTitle', { count: stuck.length })} rows={stuck} rowKey={(r) => r.reservationId} columns={stuckCols} onopen={(r) => onopen(r.reservationId)}>
		{#snippet cell(r, column)}
			{#if column.id === 'actions'}
				{@const option = options.get(r.reservationId)}
				<span class="row-actions">
					{#if option?.kind === 'send'}
						<Button variant="secondary" onclick={() => send(option.task, option.task.roomNumber, option.to)}>{t('today.sendTo', { name: option.to.name })}</Button>
					{:else if option?.kind === 'held'}
						<span class="muted">{t('today.heldBy', { name: option.by })}</span>
					{:else if option?.kind === 'nobody'}
						<span class="muted">{t('team.panel.none')}</span>
					{:else if r.kind === 'not_ready'}
						<span class="muted">{t('today.noTask')}</span>
					{/if}
					{#if r.kind === 'no_room' || r.kind === 'not_ready'}
						<Button variant="secondary" onclick={() => onopen(r.reservationId)}>{t('panel.assign')}</Button>
					{/if}
				</span>
			{:else}
				{column.value(r)}
			{/if}
		{/snippet}
		{#snippet empty()}<p class="muted">{t('today.stuckEmpty')}</p>{/snippet}
	</DataTable>
</section>

{#if suggestions.length}
	<section class="stack-tight today-list" aria-label={t('today.suggestTitle', { count: groups.length })}>
		<h2>{t('today.suggestTitle', { count: groups.length })}</h2>
		<ul class="plain suggest">
			{#each groups as g (g.to.id)}
				<li>
					<span>{g.tasks.length === 1 ? t('today.suggestRow', { room: g.tasks[0].roomNumber, name: g.to.name }) : t('today.suggestRows', { rooms: g.tasks.map((x) => x.roomNumber).join(', '), name: g.to.name })}</span>
					<Button variant="secondary" onclick={() => giveGroup(g)}>{g.tasks.length === 1 ? t('today.suggestGive', { name: g.to.name }) : t('today.suggestGiveMany', { count: g.tasks.length, name: g.to.name })}</Button>
				</li>
			{/each}
		</ul>
		<p><Button variant="secondary" onclick={() => (planOpen = true)}>{t('today.planOpen')}</Button></p>
	</section>
{/if}

{#if fixes.length}
	<section class="stack-tight today-list" aria-label={t('today.fixTitle', { count: fixes.length })}>
		<h2>{t('today.fixTitle', { count: fixes.length })}</h2>
		<ul class="plain fixes">
			{#each fixes as f (f.shiftId)}
				<li>
					<span>{t('today.fixRow', { name: f.name, closed: at(f.endedAt), day: formatDay(hotelDay(f.endedAt)) })}</span>
					<span class="row-actions">
						{#if f.suggestedEnd}<Button variant="secondary" onclick={() => fixShift(f, f.suggestedEnd!)}>{t('today.fixUse', { time: at(f.suggestedEnd) })}</Button>{/if}
						<Button variant={f.suggestedEnd ? 'quiet' : 'secondary'} onclick={() => fixShift(f, f.endedAt)}>{t('today.fixKeep', { time: at(f.endedAt) })}</Button>
						<Button variant="quiet" onclick={() => ((changing = f), (newTime = hhmm(f.endedAt)), (changeOpen = true))}>{t('today.fixChange')}<span class="visually-hidden"> {f.name}</span></Button>
					</span>
				</li>
			{/each}
		</ul>
	</section>
{/if}

<section class="stack-tight today-list" aria-label={t('today.movesTitle', { count: moves.length })}>
	<h2>{t('today.movesTitle', { count: moves.length })}</h2>
	<DataTable label={t('today.movesTitle', { count: moves.length })} rows={moves} rowKey={(m) => m.direction + m.reservationId} columns={moveCols} onopen={(m) => onopen(m.reservationId)}>
		{#snippet cell(m, column)}
			{#if column.id === 'status'}
				<StatusBadge tone={m.direction === 'arriving' ? 'info' : 'neutral'}>{column.value(m)}</StatusBadge>
			{:else}
				{column.value(m)}
			{/if}
		{/snippet}
		{#snippet empty()}<p class="muted">{t('today.movesEmpty')}</p>{/snippet}
	</DataTable>
</section>

<Section title={t('today.shiftTitle', { count: shift.crew.length })}>
	{#if shift.crew.length + shift.away.length + shift.unheld.length === 0}
		<p class="muted">{t('today.shiftEmpty')}</p>
	{:else}
		<ul class="plain">
			{#each shift.crew as p (p.id)}
				<li><strong>{p.name}</strong><span class="muted">{!p.rooms.length && doneBy(tasks, p.id) ? t('today.shiftDone', { n: doneBy(tasks, p.id) }) : roomList(p.rooms)}</span></li>
			{/each}
			{#each shift.away as p (p.id)}
				<li><strong>{p.name}</strong><span class="muted">{t('today.awayRooms', { rooms: roomList(p.rooms) })}</span></li>
			{/each}
			{#if shift.unheld.length}<li><strong>{t('today.unheld', { list: shift.unheld.join(', ') })}</strong></li>{/if}
		</ul>
	{/if}
	<p><Button variant="secondary" href="/rooms">{t('today.openRooms')}</Button></p>
</Section>

<Section title={t('today.issuesTitle', { count: issues.length })}>
	{#if issues.length === 0}
		<p class="muted">{t('today.issuesEmpty')}</p>
	{:else}
		<ul class="plain">
			{#each issues as i (i.id)}
				<li><span>{t('today.issueRow', { room: i.roomNumber, text: i.description })}</span><span class="muted">{formatWait(i.minutes)}</span></li>
			{/each}
		</ul>
	{/if}
	<p><Button variant="secondary" href="/issues">{t('today.openIssues')}</Button></p>
</Section>

<SidePanel title={t('today.fixChange')} bind:open={changeOpen}>
	<form id="clock-form" class="stack-tight" onsubmit={saveTime}>
		<p>{changing?.name}</p>
		<Field label={t('today.fixField')} type="time" bind:value={newTime} />
	</form>
	{#snippet actions()}<Button type="submit" form="clock-form" disabled={!newEnd}>{t('today.fixSave')}</Button>{/snippet}
</SidePanel>

<SidePanel title={t('today.planTitle')} bind:open={planOpen}>
	<ul class="plain">
		{#each plan as p (p.id)}
			<li><strong>{p.name}</strong><span>{p.rooms.length ? t('today.planHolds', { list: p.rooms.join(', ') }) : t('today.shiftNone')}{p.adds.length ? t('today.planAdds', { list: p.adds.join(', ') }) : ''}</span></li>
		{/each}
	</ul>
	{#snippet actions()}
		<Button onclick={giveAll}>{t('today.planGive', { count: suggestions.length })}</Button>
	{/snippet}
</SidePanel>

<style>
	h2 { margin: 0; font: var(--font-heading); }
	.muted { color: var(--color-text-muted); }
	.row-actions { display: inline-flex; flex-wrap: wrap; gap: var(--gap-related); justify-content: flex-end; }
	/* without this a phone card squeezes the button narrower than its words */
	.row-actions :global(.button), .plain li :global(.button) { min-inline-size: max-content; }
	.plain { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: var(--space-2); }
	.plain .muted { flex: none; white-space: nowrap; }
	.plain li { display: flex; align-items: center; justify-content: space-between; gap: var(--gap-related); }
	/* The buttons share one column with one width, so no row has a button of its own size. */
	/* the sentence takes the full width on a phone, so its buttons sit in one row under it */
	@media (width < 640px) { .fixes li { flex-direction: column; align-items: flex-start; } }
	.suggest li { display: grid; grid-template-columns: minmax(0, 1fr) var(--size-action-column); }
	.suggest li :global(.button) { inline-size: 100%; min-inline-size: 0; white-space: normal; }
	@media (width < 640px) { .suggest li { grid-template-columns: minmax(0, 1fr); } }
	/* A guest name stays on one line; the reason column takes the squeeze. */
	.today-list :global(td[data-priority='main']) { white-space: nowrap; }
</style>
