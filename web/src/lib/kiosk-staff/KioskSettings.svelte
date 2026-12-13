<script lang="ts">
	import { session } from '#lib/session.svelte.ts';
	import { formatTime } from '#lib/format.ts';
	import { api, errorText } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import Button from '#lib/ui/Button.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Field from '#lib/ui/Field.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import Section from '#lib/ui/Section.svelte';
	import Switch from '#lib/ui/Switch.svelte';

	type Settings = { enabled: boolean; rules: string; keyText: string; wifiName: string; wifiPassword: string; breakfast: string };
	type Device = { id: string; name: string; lastSeenAt: string };

	let s = $state<Settings>({ enabled: false, rules: '', keyText: '', wifiName: '', wifiPassword: '', breakfast: '' });
	let devices = $state<Device[]>([]);
	let slug = $state('');
	let loaded = $state(false);
	let message = $state('');
	let note = $state('');
	let busy = $state(false);
	let name = $state('');
	let code = $state<{ code: string; expiresAt: string } | null>(null);
	let removing = $state<Device | null>(null);

	const time = (iso: string) => formatTime(new Date(iso), session.timeZone);
	const address = $derived(`${location.origin}/book/${slug}/kiosk`);

	async function load() {
		try {
			message = '';
			[s, devices, { slug }] = await Promise.all([api.get<Settings>('/api/kiosk/settings'), api.get<Device[]>('/api/kiosk/devices'), api.get<{ slug: string }>('/api/site')]);
			loaded = true;
		} catch (e) {
			message = errorText(e);
		}
	}
	$effect(() => {
		load();
	});

	async function save() {
		busy = true;
		note = '';
		try {
			await api.put('/api/kiosk/settings', s);
			note = t('selfcheckin.saved');
		} catch {
			note = t('selfcheckin.saveFailed'); // the typed text stays in the form
		}
		busy = false;
	}

	async function pair() {
		if (!name.trim()) return;
		try {
			code = await api.post('/api/kiosk/pairing-codes', { name });
			name = '';
		} catch (e) {
			message = errorText(e);
		}
	}

	async function remove() {
		const d = removing;
		removing = null;
		if (!d) return;
		try {
			await api.delete(`/api/kiosk/devices/${d.id}`);
			devices = devices.filter((x) => x.id !== d.id);
		} catch (e) {
			message = errorText(e);
		}
	}
</script>

<LoadState {loaded} {message} what={t('selfcheckin.title')} onretry={load} />

{#if loaded}
	<div class="stack">
		<Section title={t('selfcheckin.section')} note={t('selfcheckin.intro')}>
			<form class="stack" onsubmit={(e) => { e.preventDefault(); save(); }}>
				<Switch label={t('selfcheckin.enabled')} on={t('selfcheckin.on')} off={t('selfcheckin.off')} checked={s.enabled} onchange={(v) => (s.enabled = v)} />
				<p class="muted">{t('selfcheckin.enabledHint')}</p>
				<label class="area">
					<span>{t('selfcheckin.rules')}</span>
					<textarea rows="6" maxlength="4000" bind:value={s.rules}></textarea>
					<small>{t('selfcheckin.rulesHint')}</small>
				</label>
				<fieldset class="group">
					<legend>{t('selfcheckin.arrivalInfo')}</legend>
					<Field label={t('selfcheckin.keyText')} bind:value={s.keyText} />
				<Field label={t('selfcheckin.wifiName')} bind:value={s.wifiName} />
				<Field label={t('selfcheckin.wifiPassword')} bind:value={s.wifiPassword} autocomplete="off" />
				<Field label={t('selfcheckin.breakfast')} bind:value={s.breakfast} />
				</fieldset>
				<div class="row">
					<Button type="submit" disabled={busy}>{t('selfcheckin.save')}</Button>
					{#if note}<p role="status">{note}</p>{/if}
				</div>
			</form>
		</Section>

		<Section title={t('selfcheckin.pairTitle')}>
			<form class="stack" onsubmit={(e) => { e.preventDefault(); pair(); }}>
				<Field label={t('selfcheckin.pairName')} placeholder={t('selfcheckin.pairNameHint')} bind:value={name} />
				<div><Button type="submit" variant="secondary">{t('selfcheckin.pairGet')}</Button></div>
			</form>
			{#if code}
				<div class="code" role="status">
					<p class="muted">{t('selfcheckin.pairCode')}</p>
					<p class="digits"><bdi>{code.code}</bdi></p>
					<p>{t('selfcheckin.pairExpires', { time: time(code.expiresAt) })}</p>
					<p>{t('selfcheckin.pairOpen', { address })}</p>
				</div>
			{/if}
			<p class="muted">{t('selfcheckin.guided1')}</p>
			<p class="muted">{t('selfcheckin.guided2')}</p>
		</Section>

		<Section title={t('selfcheckin.devices')}>
			{#if devices.length === 0}
				<EmptyState title={t('selfcheckin.noDevices')} text={t('selfcheckin.noDevicesText')} />
			{:else}
				<ul class="plain">
					{#each devices as d (d.id)}
						<li>
							<span><strong>{d.name}</strong> <span class="muted">{t('selfcheckin.deviceSeen', { time: time(d.lastSeenAt) })}</span></span>
							<Button variant="quiet" onclick={() => (removing = d)}>{t('selfcheckin.remove')} {d.name}</Button>
						</li>
					{/each}
				</ul>
			{/if}
		</Section>
	</div>

	<Dialog title={t('selfcheckin.remove')} open={removing !== null} onclose={() => (removing = null)}>
		{#if removing}<p>{t('selfcheckin.removeAsk', { name: removing.name })}</p>{/if}
		{#snippet actions()}
			<Button variant="secondary" onclick={() => (removing = null)}>{t('selfcheckin.cancel')}</Button>
			<Button onclick={remove}>{t('selfcheckin.removeYes')}</Button>
		{/snippet}
	</Dialog>
{/if}

<style>
	.stack { display: flex; flex-direction: column; gap: var(--space-4); }
	.row { display: flex; align-items: center; gap: var(--gap-related); }
	.muted { margin: 0; color: var(--color-text-muted); font: var(--font-caption); }
	.plain { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: var(--gap-related); }
	.plain li { display: flex; align-items: center; justify-content: space-between; gap: var(--gap-related); }
	.area { display: flex; flex-direction: column; gap: var(--gap-tight); font: var(--font-label); }
	.area textarea { font: var(--font-body); padding: var(--space-2); border: var(--border-width) solid var(--color-border); border-radius: var(--radius-md); max-inline-size: var(--form-width); }
	.area small { color: var(--color-text-muted); font: var(--font-caption); }
	.group { display: flex; flex-direction: column; gap: var(--space-4); margin: 0; padding: var(--space-4); border: var(--border-width) solid var(--color-border); border-radius: var(--radius-md); }
	.group legend { padding-inline: var(--space-2); font: var(--font-label); }
	.code { padding: var(--space-4); border: var(--border-width) solid var(--color-border); border-radius: var(--radius-md); }
	.digits { margin: 0; font: var(--font-heading); letter-spacing: var(--space-1); }
</style>
