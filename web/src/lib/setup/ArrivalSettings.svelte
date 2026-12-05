<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import Button from '#lib/ui/Button.svelte';
	import Field from '#lib/ui/Field.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import Section from '#lib/ui/Section.svelte';
	import Select from '#lib/ui/Select.svelte';

	type Settings = { releaseRule: string; keyText: string; wifiName: string; wifiPassword: string };
	type Room = { id: string; number: string; pin: string; wifiName: string; wifiPassword: string; note: string };

	let s = $state<Settings>({ releaseRule: 'after_checkin', keyText: '', wifiName: '', wifiPassword: '' });
	let rooms = $state<Room[]>([]);
	let loaded = $state(false);
	let message = $state('');
	let busy = $state('');
	let note = $state('');

	const rules = ['after_checkin', 'arrival_day_after_id', 'after_payment'].map((id) => ({ id, label: t(`arrival.rule.${id}`) }));

	async function load() {
		try {
			[s, rooms] = await Promise.all([api.get<Settings>('/api/arrival/settings'), api.get<Room[]>('/api/arrival/rooms')]);
			loaded = true;
			message = '';
		} catch (e) {
			message = errorText(e);
		}
	}
	$effect(() => {
		load();
	});

	async function saveSettings() {
		busy = 'settings';
		note = '';
		try {
			await api.put('/api/arrival/settings', s);
			note = t('arrival.saved');
		} catch (e) {
			note = errorText(e);
		}
		busy = '';
	}

	async function saveRoom(r: Room) {
		busy = r.id;
		note = '';
		try {
			await api.put(`/api/arrival/rooms/${r.id}`, { pin: r.pin, wifiName: r.wifiName, wifiPassword: r.wifiPassword, note: r.note });
			note = t('arrival.roomSaved', { number: r.number });
		} catch (e) {
			note = errorText(e);
		}
		busy = '';
	}
</script>

<LoadState {loaded} {message} what={t('arrival.title')} onretry={load} />
{#if loaded}
	<div class="stack">
		<Section title={t('arrival.section')} note={t('arrival.intro')}>
			<form class="stack" onsubmit={(e) => { e.preventDefault(); saveSettings(); }}>
				<Select label={t('arrival.rule')} options={rules} bind:value={s.releaseRule} />
				<label class="area">
					<span>{t('arrival.text')}</span>
					<textarea rows="4" maxlength="500" bind:value={s.keyText}></textarea>
				</label>
				<Field label={t('arrival.wifiName')} bind:value={s.wifiName} />
				<Field label={t('arrival.wifiPassword')} bind:value={s.wifiPassword} autocomplete="off" reveal />
				<div class="row"><Button type="submit" disabled={busy === 'settings'}>{t('arrival.save')}</Button></div>
			</form>
		</Section>
		<Section title={t('arrival.rooms')} note={t('arrival.roomsNote')}>
			{#each rooms as r (r.id)}
				<details class="fold">
					<summary><span>{t('arrival.room', { number: r.number })}</span>{#if r.pin || r.wifiName || r.wifiPassword || r.note}<span class="muted">{t('setup.set.yes')}</span>{/if}</summary>
				<form class="room" onsubmit={(e) => { e.preventDefault(); saveRoom(r); }}>
					<Field label={t('arrival.pin')} bind:value={r.pin} autocomplete="off" reveal />
					<Field label={t('arrival.roomWifiName')} bind:value={r.wifiName} />
					<Field label={t('arrival.roomWifiPassword')} bind:value={r.wifiPassword} autocomplete="off" reveal />
					<Field label={t('arrival.note')} bind:value={r.note} />
					<div class="row"><Button type="submit" variant="secondary" disabled={busy === r.id}>{t('arrival.save')}</Button></div>
				</form>
				</details>
			{/each}
		</Section>
		{#if note}<p class="muted" role="status">{note}</p>{/if}
	</div>
{/if}

<style>
	.stack { display: flex; flex-direction: column; gap: var(--space-4); }
	.row { display: flex; align-items: center; gap: var(--gap-related); }
	.muted { margin: 0; color: var(--color-text-muted); font: var(--font-caption); }
	.area { display: flex; flex-direction: column; gap: var(--gap-tight); font: var(--font-label); }
	.area textarea { font: var(--font-body); padding: var(--space-2); border: var(--border-width) solid var(--color-border); border-radius: var(--radius-md); max-inline-size: var(--form-width); }
	.room { display: grid; grid-template-columns: repeat(auto-fit, minmax(calc(var(--form-width) / 2), 1fr)); gap: var(--space-4); align-items: end; padding-block: var(--space-4); border-block-end: var(--border-width) solid var(--color-border); }
	.fold { border-block-end: var(--border-width) solid var(--color-border); }
	.fold summary { display: flex; align-items: center; justify-content: space-between; gap: var(--gap-related); min-block-size: var(--control-height); font: var(--font-heading); cursor: pointer; }
	.fold .room { border-block-end: 0; padding-block-start: 0; }
	.room .row { align-self: end; }
</style>
