<script lang="ts">
	import { session } from '#lib/session.svelte.ts';
	import { formatTime } from '#lib/format.ts';
	import { api } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import Button from '#lib/ui/Button.svelte';
	import Section from '#lib/ui/Section.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';

	type Visit = { id: string; reservationId: string | null; code: string; guest: string; device: string; state: 'filling' | 'waiting' | 'help'; since: string };
	let { onopen }: { onopen: (reservationId: string) => void } = $props();

	let visits = $state<Visit[]>([]);
	const sorted = $derived([...visits].sort((a, b) => Number(b.state === 'help') - Number(a.state === 'help')));
	const time = (iso: string) => formatTime(new Date(iso), session.timeZone);

	const load = () => api.get<Visit[]>('/api/kiosk/visits').then((v) => (visits = Array.isArray(v) ? v : []), () => {});
	$effect(() => {
		load();
		// the same stream that moves the notification bell tells the desk a tablet guest is waiting
		if (typeof EventSource === 'undefined') return;
		const stream = new EventSource('/api/notifications/stream');
		stream.addEventListener('notification', load);
		return () => stream.close();
	});

	async function close(v: Visit) {
		await api.post(`/api/kiosk/visits/${v.id}/close`);
		visits = visits.filter((x) => x.id !== v.id);
	}
</script>

{#if visits.length > 0}
	<Section title={t('selfcheckin.visits')}>
		<ul class="plain">
			{#each sorted as v (v.id)}
				<li>
					<StatusBadge tone={v.state === 'help' ? 'danger' : v.state === 'waiting' ? 'warning' : 'neutral'}>{v.state === 'help' ? t('selfcheckin.help') : v.state === 'waiting' ? t('selfcheckin.waiting') : t('selfcheckin.filling')}</StatusBadge>
					{#if v.reservationId}
						<Button variant="quiet" onclick={() => onopen(v.reservationId!)}>{v.guest} <bdi>{v.code}</bdi></Button>
					{:else}
						<span>{v.device}</span>
					{/if}
					<span class="muted">{t('selfcheckin.since', { time: time(v.since) })}</span>
					{#if v.state === 'help'}<Button variant="secondary" onclick={() => close(v)}>{t('selfcheckin.closeVisit')}</Button>{/if}
				</li>
			{/each}
		</ul>
	</Section>
{/if}

<style>
	.plain { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: var(--gap-related); }
	li { display: flex; align-items: center; gap: var(--gap-related); flex-wrap: wrap; }
	.muted { color: var(--color-text-muted); font: var(--font-caption); }
</style>
