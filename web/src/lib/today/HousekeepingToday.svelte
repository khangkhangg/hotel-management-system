<script lang="ts">
	import { onMount } from 'svelte';
	import { api, errorText } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import Section from '#lib/ui/Section.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import { myRooms } from './roles.ts';

	// Housekeeping's Today is their rooms: the ones to clean first, arrivals before the rest. One button each.
	let { today }: { today: string } = $props();
	type Task = { id: string; roomId: string; roomNumber: string; status: string; roomStatus: string; assignedTo: string | null; arrivalToday: boolean; departureToday: boolean };

	let tasks = $state<Task[]>([]);
	let loaded = $state(false);
	let message = $state('');

	async function load() {
		try {
			tasks = await api.get<Task[]>(`/api/housekeeping/tasks?date=${today}`);
			loaded = true;
			message = '';
		} catch (e) {
			message = errorText(e);
		}
	}
	onMount(load);

	const rooms = $derived(myRooms(tasks, session.current?.user.id ?? '', new Set(tasks.filter((x) => x.arrivalToday).map((x) => x.roomId))));
	const why = (r: { roomId: string }) => (tasks.find((x) => x.roomId === r.roomId)?.arrivalToday ? t('today.hk.arrives') : t('today.hk.noArrival'));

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
		<Section title={t('today.hk.title', { count: rooms.length })}>
			{#if rooms.length === 0}
				<p class="muted">{t('today.hk.allDone')}</p>
			{:else}
				<ul class="rooms">
					{#each rooms as r (r.id)}
						<li>
							<strong class="room">{r.roomNumber}</strong>
							<StatusBadge tone={r.arrives ? 'warning' : 'neutral'}>{r.roomStatus}</StatusBadge>
							<span class="why">{why(r)}</span>
							<Button variant="secondary" onclick={() => start(r.id, r.roomNumber)}>{t('today.hk.start', { room: r.roomNumber })}</Button>
						</li>
					{/each}
				</ul>
			{/if}
		</Section>
	</div>
{/if}

<style>
	.muted { color: var(--color-text-muted); margin: 0; }
	.rooms { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: var(--space-3); }
	li { display: flex; flex-wrap: wrap; align-items: center; gap: var(--gap-related, var(--space-3)); }
	.room { font: var(--font-heading); min-inline-size: 3rem; }
	.why { flex: 1 1 10rem; min-inline-size: 0; }
</style>
