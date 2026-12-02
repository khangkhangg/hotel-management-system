<script lang="ts">
	import type { ComponentProps } from 'svelte';
	import { api, errorText } from '#lib/api.ts';
	import ThemePicker from '#lib/setup/ThemePicker.svelte';
	import { brandPresets, carriesWhiteText } from '#lib/brand.ts';
	import { readBase64 } from '#lib/file.ts';
	import { t } from '#lib/i18n.ts';
	import Button from '#lib/ui/Button.svelte';
	import Field from '#lib/ui/Field.svelte';
	import Section from '#lib/ui/Section.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import Segmented from '#lib/ui/Segmented.svelte';

	type Site = ComponentProps<typeof ThemePicker>['site'] & { color: string; logo: string; name: string; displayName: string };

	let site = $state<Site>();
	let slug = $state('');
	let saved = $state('');
	let color = $state<string>(brandPresets[0].color);
	let logo = $state('');
	let name = $state('');
	let displayName = $state('');
	let message = $state('');
	let ok = $state('');
	let busy = $state(false);
	let colourOpen = $state(false);
	let logoOpen = $state(false);
	// The forms appear once the saved values are in, so typing cannot be overwritten by them.
	let loaded = $state(false);

	const valid = $derived(/^#[0-9A-Fa-f]{6}$/.test(color));
	const readable = $derived(carriesWhiteText(color));

	async function load() {
		try {
			message = '';
			const s = await api.get<Site>('/api/site');
			site = s;
			slug = s.slug;
			saved = s.color;
			if (s.color) color = s.color;
			logo = s.logo;
			name = s.name;
			displayName = s.displayName;
			loaded = true;
		} catch (e) {
			message = errorText(e);
		}
	}

	$effect(() => {
		load();
	});

	async function run(f: () => Promise<void>, done: string) {
		message = ok = '';
		busy = true;
		try {
			await f();
			ok = done;
		} catch (e) {
			message = errorText(e);
		} finally {
			busy = false;
		}
	}

	const save = (event: SubmitEvent) => {
		event.preventDefault();
		return run(async () => {
			await api.put('/api/site/brand', { color });
			saved = color;
			colourOpen = false;
		}, t('branding.saved'));
	};

	const saveNames = (event: SubmitEvent) => {
		event.preventDefault();
		return run(async () => {
			await api.put('/api/site/name', { name, displayName });
		}, t('branding.namesSaved'));
	};

	const upload = (event: Event) => {
		const input = event.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;
		return run(async () => {
			const made = await api.post<{ id: string }>('/api/site/photos', { kind: 'logo', caption: '', data: await readBase64(file) });
			logo = made.id;
			input.value = '';
		}, t('branding.logoSaved'));
	};

	const remove = () =>
		run(async () => {
			await api.delete(`/api/site/photos/${logo}`);
			logo = '';
		}, t('branding.logoRemoved'));
</script>

<svelte:head><title>{t('branding.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('branding.title')} note={t('branding.note')} />
<LoadState {loaded} {message} what={t('branding.title')} onretry={load} rows={3} shape="form" />
{#if ok}<p class="notice success" role="status">{ok}</p>{/if}

{#if loaded && site}
<ThemePicker {site} version={`${saved}|${logo}`} />

<Section title={t('branding.colour')}>
<div class="row"><Button variant="secondary" onclick={() => (colourOpen = true)}>{t('branding.changeColour')}</Button></div>
</Section>

<Section title={t('branding.logo')}>
{#if logo}<img class="logo" src={`/api/public/${slug}/photos/${logo}`} alt={t('branding.logoAlt')} />{/if}
<p class="muted">{t('branding.logoNote')}</p>
<div class="row"><Button variant="secondary" onclick={() => (logoOpen = true)}>{t('branding.changeLogo')}</Button></div>
</Section>

		<Section title={t('branding.names')}>
			<form class="stack" onsubmit={saveNames}>
				<Field label={t('branding.hotelName')} bind:value={name} />
				<Field label={t('branding.displayName')} bind:value={displayName} />
				<p class="muted">{t('branding.namesNote')}</p>
				<div class="row"><Button type="submit" disabled={busy || !name.trim()}>{t('branding.saveNames')}</Button></div>
			</form>
		</Section>

<SidePanel title={t('branding.changeColour')} bind:open={colourOpen}>
<form id="colour-form" class="stack" onsubmit={save}>
<Segmented options={brandPresets.map((p) => ({ id: p.color, label: p.name }))} bind:value={color} />
<Field label={t('branding.code')} placeholder="#1F5F4F" bind:value={color} error={!valid ? t('branding.codeHelp') : readable ? undefined : t('branding.tooLight')} />
<p class="muted">{t('branding.contrast')}</p>
</form>
{#snippet actions()}<Button type="submit" form="colour-form" disabled={busy || !readable}>{t('common.save')}</Button>{/snippet}
</SidePanel>

<SidePanel title={t('branding.changeLogo')} bind:open={logoOpen}>
<p class="muted">{t('branding.logoNote')}</p>
<label class="file">
<span>{t('branding.chooseLogo')}</span>
<input type="file" accept="image/png,image/jpeg,image/webp" onchange={upload} disabled={busy} />
</label>
{#if logo}<div class="row"><Button variant="secondary" disabled={busy} onclick={remove}>{t('branding.removeLogo')}</Button></div>{/if}
</SidePanel>
{/if}

<style>
	p {
		margin: 0;
	}
	.logo {
		block-size: var(--space-8);
		inline-size: auto;
		align-self: flex-start;
	}
	.row {
		display: flex;
		flex-wrap: wrap;
		gap: var(--gap-related);
	}
	.file {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
		font: var(--font-label);
	}
	.stack {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
	}

	.muted {
		color: var(--color-text-muted);
	}
</style>
