<script lang="ts" module>
	export type Room = {
		id: string;
		name: string;
		beds: string;
		sizeM2: number;
		photos: { id: string; caption: string; width: number; height: number }[];
		descriptions: Record<string, string>;
		auto: string[];
	};
</script>

<script lang="ts">
	import { untrack } from 'svelte';
	import { api, ApiError, errorText } from '#lib/api.ts';
	import { readBase64 } from '#lib/file.ts';
	import { locales } from '#lib/guest/locale.ts';
	import { t } from '#lib/i18n.ts';
	import { shrinkPhoto } from '#lib/photo.ts';
	import Button from '#lib/ui/Button.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import Field from '#lib/ui/Field.svelte';
	import Select from '#lib/ui/Select.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';

	let { room, slug, open = $bindable(), onsaved }: { room: Room; slug: string; open?: boolean; onsaved: () => void } = $props();

	// The parent makes a new panel on each opening, so the drafts start from the saved room.
	let drafts = $state<Record<string, string>>(untrack(() => ({ ...room.descriptions })));
	let captions = $state<Record<string, string>>({});
	let locale = $state('en');
	let uploading = $state(false);
	let busy = $state(false);
	let photoError = $state('');
	let translateError = $state('');
	let translated = $state('');
	let saveError = $state('');
	let removing = $state('');
	let removeOpen = $state(false);

	const textOf = (code: string) => (drafts[code] ?? '').trim();
	const changedTexts = $derived(locales.map((l) => l.code).filter((c) => textOf(c) !== (room.descriptions[c] ?? '')));
	const changedCaptions = $derived(room.photos.filter((p) => (captions[p.id] ?? p.caption).trim() !== p.caption));
	const dirty = $derived(changedTexts.length > 0 || changedCaptions.length > 0);
	const isDraft = (code: string) => room.auto.includes(code) && !changedTexts.includes(code);
	const languages = $derived(
		locales.map((l) => ({ id: l.code, label: t(`roomContent.${textOf(l.code) ? (isDraft(l.code) ? 'draft' : 'written') : 'empty'}`, { language: l.name }) }))
	);
	// Machine drafts are filled from the first language a person wrote.
	const source = $derived(locales.find((l) => room.descriptions[l.code] && !room.auto.includes(l.code))?.code);
	const dir = $derived(locales.find((l) => l.code === locale)?.dir);
	const src = (id: string) => `/api/public/${slug}/photos/${id}?w=400`;

	async function photoAction(f: () => Promise<void>) {
		photoError = '';
		busy = true;
		try {
			await f();
		} catch (e) {
			photoError = errorText(e);
		} finally {
			busy = false;
		}
	}

	async function add(event: Event) {
		const input = event.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;
		photoError = '';
		uploading = true;
		try {
			const data = await readBase64((await shrinkPhoto(file)) as File);
			const made = await api.post<{ id: string }>('/api/site/photos', { kind: 'room', roomTypeId: room.id, caption: '', data });
			room.photos.push({ id: made.id, caption: '', width: 0, height: 0 });
		} catch (e) {
			const refused = e instanceof ApiError && (e.status === 400 || e.status === 413);
			photoError = refused ? t('roomContent.uploadFailed', { file: file.name }) : errorText(e);
		} finally {
			input.value = '';
			uploading = false;
		}
	}

	const showFirst = (id: string) =>
		photoAction(async () => {
			await api.put(`/api/site/photos/${id}/cover`, {});
			room.photos = [...room.photos].sort((a, b) => Number(b.id === id) - Number(a.id === id));
		});

	function remove() {
		removeOpen = false;
		photoAction(async () => {
			await api.delete(`/api/site/photos/${removing}`);
			room.photos = room.photos.filter((p) => p.id !== removing);
		});
	}

	async function translate() {
		translateError = translated = '';
		busy = true;
		try {
			const { created } = await api.post<{ created: number }>(`/api/site/rooms/${room.id}/translate`, { from: source });
			const fresh = (await api.get<Room[]>('/api/site/rooms')).find((r) => r.id === room.id);
			if (fresh) {
				// Text typed here and not saved yet stays as typed.
				for (const [code, body] of Object.entries(fresh.descriptions)) if (!changedTexts.includes(code)) drafts[code] = body;
				room.descriptions = fresh.descriptions;
				room.auto = fresh.auto;
			}
			translated = t('roomContent.translated', { count: created });
		} catch (e) {
			const code = e instanceof ApiError ? e.code : '';
			translateError =
				code === 'translation_off' ? t('roomContent.translationOff') : code === 'translation_failed' ? t('roomContent.translationFailed') : errorText(e);
		} finally {
			busy = false;
		}
	}

	async function save(event: SubmitEvent) {
		event.preventDefault();
		saveError = '';
		busy = true;
		try {
			for (const p of changedCaptions) {
				const caption = captions[p.id].trim();
				await api.put(`/api/site/photos/${p.id}`, { caption });
				p.caption = caption;
			}
			for (const code of changedTexts) {
				const body = textOf(code);
				await api.put(`/api/site/rooms/${room.id}/texts/${code}`, { body });
				room.auto = room.auto.filter((c) => c !== code);
				if (body) room.descriptions[code] = body;
				else delete room.descriptions[code];
			}
			open = false;
			onsaved();
		} catch {
			saveError = t('roomContent.saveFailed');
		} finally {
			busy = false;
		}
	}
</script>

<SidePanel title={room.name} bind:open {dirty}>
	<section>
		<h3>{t('roomContent.photos', { count: room.photos.length })}</h3>
		<ul>
			{#each room.photos as p, i (p.id)}
				<li>
					<img src={src(p.id)} alt={p.caption || room.name} />
					<label>
						<span>{t('roomContent.caption')}</span>
						<input maxlength="120" value={captions[p.id] ?? p.caption} oninput={(e) => (captions[p.id] = e.currentTarget.value)} />
					</label>
					<div class="row">
						{#if i > 0}<Button variant="quiet" disabled={busy} onclick={() => showFirst(p.id)}>{t('roomContent.showFirst')}</Button>{/if}
						<Button variant="quiet" disabled={busy} onclick={() => ((removing = p.id), (removeOpen = true))}>{t('roomContent.remove')}</Button>
					</div>
				</li>
			{/each}
			{#if uploading}<li class="pending" role="status"><progress></progress>{t('roomContent.uploading')}</li>{/if}
		</ul>
		{#if room.photos.length >= 6}
			<p class="muted">{t('roomContent.full')}</p>
		{:else}
			<label class="file">
				<span>{t('roomContent.add')}</span>
				<input type="file" accept="image/png,image/jpeg,image/webp" disabled={uploading || busy} onchange={add} />
			</label>
			<p class="muted">{t('roomContent.fileRule')}</p>
		{/if}
		{#if photoError}<p class="notice danger" role="alert">{photoError}</p>{/if}
	</section>

	<form id="room-form" onsubmit={save}>
		<h3>{t('roomContent.description')}</h3>
		<Select label={t('roomContent.language')} options={languages} bind:value={locale} />
		{#if isDraft(locale)}<p class="muted" role="note">{t('siteContent.draftNote')}</p>{/if}
		<label>
			<span>{t('roomContent.descriptionLimit')}</span>
			<textarea rows="5" maxlength="300" {dir} lang={locale} value={drafts[locale] ?? ''} oninput={(e) => (drafts[locale] = e.currentTarget.value)}></textarea>
		</label>
		<div class="row">
			<Button variant="secondary" disabled={busy || !source} onclick={translate}>{t('roomContent.translate')}</Button>
		</div>
		{#if translated}<p class="notice success" role="status">{translated}</p>{/if}
		{#if translateError}<p class="notice danger" role="alert">{translateError}</p>{/if}
	</form>

	{#snippet actions()}
		{#if saveError}<small class="notice danger" role="alert">{saveError}</small>{/if}
		<Button type="submit" form="room-form" disabled={busy || uploading}>{t('roomContent.save')}</Button>
	{/snippet}
</SidePanel>

<Dialog title={t('siteContent.removeTitle')} closeLabel={t('common.close')} bind:open={removeOpen}>
	<p>{t('siteContent.removeHelp')}</p>
	{#snippet actions()}
		<Button variant="quiet" onclick={() => (removeOpen = false)}>{t('siteContent.keepPhoto')}</Button>
		<Button onclick={remove}>{t('siteContent.removeConfirm')}</Button>
	{/snippet}
</Dialog>

<style>
	section,
	form {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
	}
	h3,
	p {
		margin: 0;
	}
	h3 {
		font: var(--font-body-strong);
	}
	ul {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: var(--gap-group);
	}
	li {
		display: flex;
		flex-direction: column;
		gap: var(--gap-tight);
	}
	img {
		inline-size: 100%;
		aspect-ratio: 3 / 2;
		object-fit: cover;
		border-radius: var(--radius-md);
	}
	.pending {
		justify-content: center;
		align-items: center;
		aspect-ratio: 3 / 2;
		background: var(--color-surface-sunken);
		border-radius: var(--radius-md);
	}
	progress {
		inline-size: 60%;
	}
	label {
		display: flex;
		flex-direction: column;
		gap: var(--gap-tight);
		font: var(--font-label);
		color: var(--color-text-subtle);
	}
	input:not([type='file']),
	textarea {
		box-sizing: border-box;
		inline-size: 100%;
		min-block-size: var(--control-height);
		padding: var(--space-2) var(--space-3);
		border: var(--border-width) solid var(--color-border-input);
		border-radius: var(--radius-control);
		background: var(--color-surface);
		color: var(--color-text);
		font: var(--font-input);
	}
	.row {
		display: flex;
		flex-wrap: wrap;
		gap: var(--gap-related);
	}
	.muted {
		color: var(--color-text-muted);
	}
</style>
