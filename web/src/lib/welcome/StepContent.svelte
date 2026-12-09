<script lang="ts">
	import { onMount } from 'svelte';
	import { api, errorText } from '#lib/api.ts';
	import { readBase64 } from '#lib/file.ts';
	import { shrinkPhoto } from '#lib/photo.ts';
	import { t } from '#lib/i18n.ts';
	import Button from '#lib/ui/Button.svelte';
	import Field from '#lib/ui/Field.svelte';
	import FileButton from '#lib/ui/FileButton.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';

	let description = $state('');
	let photos = $state(0);
	let busy = $state(false);
	let loaded = $state(false);
	let message = $state('');
	let notice = $state('');

	function load() {
		message = '';
		api
			.get<{ photos: unknown[]; texts?: Record<string, Record<string, string>> }>('/api/site')
			.then((s) => ((photos = s.photos.length), (description = s.texts?.en?.description ?? ''), (loaded = true)))
			.catch((e) => (message = errorText(e)));
	}
	onMount(load);

	async function addPhoto(file: File) {
		busy = true;
		notice = '';
		try {
			await api.post('/api/site/photos', { kind: 'gallery', caption: '', data: await readBase64(await shrinkPhoto(file, 1200)) });
			photos += 1;
		} catch (e) {
			notice = errorText(e);
		} finally {
			busy = false;
		}
	}

	/** The photos are saved as they are picked; the text is saved here. An empty text adds nothing. */
	export async function save(): Promise<void> {
		if (description.trim()) await api.put('/api/site/texts/en/description', { body: description.trim() });
	}
</script>

<LoadState {loaded} {message} what={t('welcome.step.content')} onretry={load} />
{#if loaded}
	<Field label={t('welcome.content.description')} rows={4} bind:value={description} />
	<div class="photos">
		<FileButton label={t('siteContent.choosePhoto')} accept="image/png,image/jpeg,image/webp" onfile={addPhoto} disabled={busy} />
		<span class="muted" role="status">{photos === 0 ? t('welcome.content.noPhotos') : t('welcome.content.photos', { n: photos })}</span>
	</div>
	{#if notice}<p class="notice danger" role="alert">{notice}</p>{/if}
	<div><Button variant="quiet" href="/setup/site-content">{t('welcome.content.more')}</Button></div>
{/if}

<style>
	.photos {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--gap-related);
	}
	.muted {
		color: var(--color-text-muted);
		font: var(--font-body);
	}
</style>
