<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import { formatWhen } from '#lib/format.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import Field from '#lib/ui/Field.svelte';
	import Select from '#lib/ui/Select.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';

	type Room = { roomTypeId: string; name: string };
	type Feed = { id: string; roomTypeId: string; name: string; url: string; lastSyncAt: string | null; lastError: string; nights: number; conflicts: number };

	let { rooms }: { rooms: Room[] } = $props();
	let feeds = $state<Feed[]>([]);
	let roomTypeId = $state('');
	let name = $state('');
	let url = $state('');
	let busy = $state(false);
	let message = $state('');

	const roomName = (id: string) => rooms.find((r) => r.roomTypeId === id)?.name ?? '';
	const options = $derived(rooms.map((r) => ({ id: r.roomTypeId, label: r.name })));

	async function load() {
		feeds = await api.get<Feed[]>('/api/channel/ical-imports');
	}
	async function run(f: () => Promise<unknown>) {
		busy = true;
		message = '';
		try {
			await f();
			await load();
		} catch (e) {
			message = errorText(e);
		} finally {
			busy = false;
		}
	}
	const add = () =>
		run(async () => {
			const r = await api.post<{ id: string }>('/api/channel/ical-imports', { roomTypeId: roomTypeId || rooms[0]?.roomTypeId, name, url });
			name = url = '';
			await api.post(`/api/channel/ical-imports/${r.id}/sync`, {});
		});
	const sync = (f: Feed) => run(() => api.post(`/api/channel/ical-imports/${f.id}/sync`, {}));
	const remove = (f: Feed) => run(() => api.delete(`/api/channel/ical-imports/${f.id}`));

	$effect(() => {
		load().catch((e) => (message = errorText(e)));
	});
</script>

<h3 class="sub">{t('channels.import.title')}</h3>
<p class="muted">{t('channels.import.note')}</p>
{#each feeds as f (f.id)}
	<div class="feed">
		<div class="head">
			<strong>{f.name}</strong>
			<span class="muted">{roomName(f.roomTypeId)}</span>
			<StatusBadge tone={f.lastError ? 'danger' : f.lastSyncAt ? 'success' : 'neutral'}>
				{f.lastError ? t('channels.import.failed') : f.lastSyncAt ? t('channels.import.ok') : t('channels.import.waiting')}
			</StatusBadge>
		</div>
		<p class="muted">
			{f.lastSyncAt ? t('channels.import.last', { when: formatWhen(f.lastSyncAt, session.timeZone) }) : t('channels.import.never')}
			{#if f.lastSyncAt && !f.lastError}· {t('channels.import.nights', { n: f.nights })}{/if}
		</p>
		{#if f.lastError}<p class="notice" role="note">{t('channels.import.error', { reason: f.lastError })}</p>{/if}
		{#if f.conflicts}<p class="notice" role="note">{t('channels.import.conflicts', { n: f.conflicts })}</p>{/if}
		<div class="row">
			<Button variant="secondary" disabled={busy} onclick={() => sync(f)}>{t('channels.import.syncNow')}</Button>
			<Button variant="quiet" disabled={busy} onclick={() => remove(f)}>{t('channels.import.remove')}</Button>
		</div>
	</div>
{/each}
<form class="stack" onsubmit={(e) => (e.preventDefault(), add())}>
	<Select label={t('channels.import.room')} {options} value={roomTypeId || rooms[0]?.roomTypeId || ''} onchange={(id) => (roomTypeId = id)} />
	<Field label={t('channels.import.name')} placeholder="Airbnb" bind:value={name} />
	<Field label={t('channels.import.url')} placeholder="https://" type="text" inputmode="text" bind:value={url} />
	{#if message}<p class="notice danger" role="alert">{message}</p>{/if}
	<div><Button type="submit" disabled={busy || !name || !url || !rooms.length}>{t('channels.import.add')}</Button></div>
</form>

<style>
	.sub { font: var(--font-heading); margin: 0; }
	.muted { color: var(--color-text-muted); margin: 0; }
	.feed { display: flex; flex-direction: column; gap: var(--gap-tight); padding: var(--space-3); border: var(--border-width) solid var(--color-border); border-radius: var(--radius-md); }
	.head, .row { display: flex; flex-wrap: wrap; align-items: center; gap: var(--gap-related); }
	.stack { display: flex; flex-direction: column; gap: var(--gap-related); }
</style>
