<script lang="ts">
	import { onMount } from 'svelte';
	import { api, errorText } from '#lib/api.ts';
	import { status, t } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import Section from '#lib/ui/Section.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import { myRooms } from './roles.ts';
	import { minuteOfDay, shiftState, type PlannedShift } from './shift.ts';
	import { mondayOf } from '#lib/schedule.ts';

	// Housekeeping's Today is their rooms: the ones to clean first, arrivals before the rest. One button each.
	let { today }: { today: string } = $props();
	type Task = { id: string; roomId: string; roomNumber: string; status: string; roomStatus: string; assignedTo: string | null; arrivalToday: boolean; departureToday: boolean };

	let tasks = $state<Task[]>([]);
	let setups = $state<{ room: string; time: string; note: string }[]>([]);
	let loaded = $state(false);
	let shift = $state<ReturnType<typeof shiftState> | null>(null);
	let message = $state('');

	async function load() {
		try {
			tasks = await api.get<Task[]>(`/api/housekeeping/tasks?date=${today}`);
			setups = (await api.get<typeof setups>('/api/meals/setups').catch(() => [])) ?? [];
			// The week must be published, or the person has no plan to show yet.
			const [plan, duty] = await Promise.all([
				api.get<{ published: boolean; shifts: PlannedShift[] }>(`/api/schedule/mine?start=${mondayOf(today)}`).catch(() => null),
				api.get<{ timeZone: string; shift: unknown }>('/api/duty/me').catch(() => null)
			]);
			shift = plan?.published && duty ? shiftState(plan.shifts, today, minuteOfDay(new Date(), duty.timeZone), !!duty.shift) : null;
			loaded = true;
			message = '';
		} catch (e) {
			message = errorText(e);
		}
	}
	onMount(load);

	const rooms = $derived(myRooms(tasks, session.current?.user.id ?? '', new Set(tasks.filter((x) => x.arrivalToday).map((x) => x.roomId))));
	// rooms that still need cleaning and are not mine, so an empty list can point to Rooms
	const othersNeed = $derived(tasks.some((x) => x.status !== 'done' && x.assignedTo !== session.current?.user.id));
	const toClean = $derived(tasks.filter((x) => x.status !== 'done' && x.assignedTo !== session.current?.user.id));
	const why = (r: { roomId: string }) => (tasks.find((x) => x.roomId === r.roomId)?.arrivalToday ? t('today.hk.arrives') : '');

	const free = $derived(toClean.filter((x) => !x.assignedTo));
	async function take(id: string, room: string) {
		try {
			await api.patch(`/api/housekeeping/tasks/${id}`, { assignedTo: session.current?.user.id });
			toasts.show(t('today.hk.taken', { room }));
			await load();
		} catch (e) {
			message = errorText(e);
		}
	}

	async function start(id: string, room: string) {
		try {
			await api.patch(`/api/housekeeping/tasks/${id}`, { status: 'in_progress' });
			toasts.show(t('today.hk.started', { room }));
			await load();
		} catch (e) {
			message = errorText(e);
		}
	}
</script>

{#if !loaded}
	<div data-block="loading"><LoadState {loaded} {message} what={t('today.title')} onretry={load} /></div>
{:else}
	<div data-block="rooms">
		{#if shift}<p class="shift" role="status">{shift.kind === 'off' ? t('today.hk.off') : t('today.hk.' + shift.kind, { start: shift.start, end: shift.end })}</p>{/if}
		{#each setups as s, i (i)}<p class="shift">{t('meals.setup.room', { room: s.room, time: s.time, note: s.note })}</p>{/each}
		{#if shift?.kind !== 'off'}
		<Section title={rooms.length || !othersNeed ? t('today.hk.title', { count: rooms.length }) : t('today.hk.othersTitle')}>
			{#if rooms.length}
				<ul class="rooms">
					{#each rooms as r, i (r.id)}
						<li>
							<strong class="room">{r.roomNumber}</strong>
							<StatusBadge tone={r.arrives ? 'warning' : 'neutral'}>{status(r.status === 'in_progress' ? 'in_progress' : (r.roomStatus ?? 'dirty'))}</StatusBadge>
							<span class="why">{why(r)}</span>
							{#if r.status !== 'in_progress'}<Button variant={i === 0 ? 'primary' : 'quiet'} onclick={() => start(r.id, r.roomNumber)}>{t('today.hk.start', { room: r.roomNumber })}</Button>{/if}
						</li>
					{/each}
				</ul>
			{/if}{#if othersNeed}<p class="muted">{t(toClean.length === 1 ? 'today.hk.leftOne' : 'today.hk.left', { count: toClean.length, arrivals: toClean.filter((x) => x.arrivalToday).length })}</p>{#if !rooms.length}<p class="muted">{t('today.hk.none')}</p>{/if}<div><Button variant="secondary" href="/rooms">{t('today.hk.openRooms')}</Button></div>{#if free.length}<ul class="rooms">{#each free as r (r.id)}<li><strong class="room">{r.roomNumber}</strong><span class="why">{why(r)}</span><Button variant="secondary" onclick={() => take(r.id, r.roomNumber)}>{t('today.hk.take', { room: r.roomNumber })}</Button></li>{/each}</ul>{/if}{:else if !rooms.length}<p class="muted">{t('today.hk.allDone')}</p>{/if}
		</Section>
		{/if}
	</div>
{/if}

<style>
	.shift { margin: 0; font: var(--font-body-strong); }
	.muted { color: var(--color-text-muted); margin: 0 0 var(--space-3); }
	.rooms { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: var(--space-3); }
	li { display: flex; flex-wrap: wrap; align-items: center; gap: var(--gap-related, var(--space-3)); }
	.room { font: var(--font-heading); }
	.why { flex: 1; min-inline-size: 0; }
</style>
