<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import Field from '#lib/ui/Field.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Section from '#lib/ui/Section.svelte';
	import Switch from '#lib/ui/Switch.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';

	type Setting = { kind: string; enabled: boolean; cutoff: string };
	const titles: Record<string, string> = { no_show: 'automation.noShow.title', room_ready: 'automation.roomReady.title', review_request: 'automation.review.title' };
	const notes: Record<string, string> = { no_show: 'automation.noShow.note', room_ready: 'automation.roomReady.note', review_request: 'automation.review.note' };

	let settings = $state<Setting[]>([]);
	let cutoff = $state('18:00');
	let saved = $state('18:00');
	let loaded = $state(false);
	let message = $state('');
	let busy = $state(false);

	async function load() {
		try {
			message = '';
			settings = await api.get<Setting[]>('/api/automations');
			cutoff = saved = settings.find((s) => s.kind === 'no_show')?.cutoff ?? '18:00';
			loaded = true;
		} catch (e) {
			message = errorText(e);
		}
	}
	// Reload when the person switches property.
	$effect(() => {
		void session.activeProperty;
		load();
	});

	// Marking guests as no-shows changes a booking and can charge a fee, so turning it on asks first.
	let askNoShow = $state(false);
	const toggle = (kind: string, on: boolean) => (kind === 'no_show' && on ? (askNoShow = true) : void save(kind, on));

	async function save(kind: string, enabled: boolean, time = '') {
		busy = true;
		message = '';
		try {
			await api.put(`/api/automations/${kind}`, { enabled, cutoff: time });
			toasts.show(t('automation.saved'));
			await load();
		} catch (e) {
			message = errorText(e);
		} finally {
			busy = false;
		}
	}
</script>

<svelte:head><title>{t('automation.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('automation.title')} note={t('automation.note')} />

<LoadState {loaded} {message} what={t('automation.title')} onretry={load} />

{#if loaded}
	<div class="stack">
		{#each settings as s (s.kind)}
			<Section title={t(titles[s.kind])} note={t(notes[s.kind])}>
				<div class="switch-row"><Switch label={t(titles[s.kind])} checked={s.enabled} on={t('automation.on')} off={t('automation.off')} disabled={busy} onchange={(v) => toggle(s.kind, v)} /></div>
				{#if s.kind === 'no_show' && s.enabled}
					<form
						class="cutoff"
						onsubmit={(e) => {
							e.preventDefault();
							void save(s.kind, s.enabled, cutoff);
						}}
					>
						<Field label={t('automation.cutoff')} type="time" bind:value={cutoff} />
						<Button type="submit" variant="secondary" disabled={busy || cutoff === saved || cutoff === ''}>{t('common.save')}</Button>
					</form>
					<p class="hint">{t('automation.cutoffNote')}</p>
				{/if}
			</Section>
		{/each}
	</div>
{/if}

{#if askNoShow}
	<Dialog title={t('automation.noShow.confirmTitle')} open={true} onclose={() => (askNoShow = false)}>
		<p>{t('automation.noShow.confirmBody', { time: cutoff })}</p>
		{#snippet actions()}
			<Button onclick={() => { askNoShow = false; void save('no_show', true); }}>{t('automation.noShow.confirmYes')}</Button>
			<Button variant="secondary" onclick={() => (askNoShow = false)}>{t('common.cancel')}</Button>
		{/snippet}
	</Dialog>
{/if}

<style>
	.switch-row {
		margin-inline-start: calc(var(--space-2) * -1);
	}
	.cutoff {
		display: flex;
		flex-wrap: wrap;
		align-items: end;
		gap: var(--gap-related);
	}
	.hint {
		margin: var(--space-2) 0 0;
		color: var(--color-text-muted);
		font: var(--font-caption);
	}
</style>
