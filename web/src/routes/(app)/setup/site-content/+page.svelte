<script lang="ts">
	import { tick } from 'svelte';
	import { api, errorText } from '#lib/api.ts';
	import { readBase64 } from '#lib/file.ts';
	import { shrinkPhoto } from '#lib/photo.ts';
	import { locales, translate } from '#lib/guest/locale.ts';
	import { t } from '#lib/i18n.ts';
	import Button from '#lib/ui/Button.svelte';
	import Checkbox from '#lib/ui/Checkbox.svelte';
	import Switch from '#lib/ui/Switch.svelte';
	import Field from '#lib/ui/Field.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import FileButton from '#lib/ui/FileButton.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import RoomContent from '#lib/setup/RoomContent.svelte';

	type Photo = { id: string; caption: string; cover?: boolean };
	type Site = {
		slug: string;
		catalog: string[];
		texts: Record<string, Record<string, string>>;
		amenities: string[];
		photos: Photo[];
		auto: Record<string, string[]>;
		policyAck: boolean;
		indexable: boolean;
	};

	const policyNames = ['checkIn', 'checkOut', 'children', 'pets', 'smoking', 'houseRules', 'paymentDeposit', 'policies'] as const;
	const fieldNames = ['tagline', 'description', ...policyNames] as const;

	let slug = $state('');
	let catalog = $state<string[]>([]);
	let texts = $state<Record<string, Record<string, string>>>({});
	let picked = $state<Record<string, boolean>>({});
	let auto = $state<Record<string, string[]>>({});
	let photos = $state<Photo[]>([]);
	let locale = $state('en');
	let draft = $state<Record<string, string>>(Object.fromEntries(fieldNames.map((f) => [f, ''])));
	let policyAck = $state(true);
	let indexable = $state(false);
	let caption = $state('');
	let message = $state('');
	let busy = $state(false);
	let loaded = $state(false);
	let textOpen = $state(false);
	let amenOpen = $state(false);
	let capOpen = $state(false);
	let editing = $state<Photo | null>(null);
	let capText = $state('');
	let removing = $state<string | null>(null);
	let removeOpen = $state(false);

	const language = (code: string) => locales.find((l) => l.code === code);
	const written = (code: string) => fieldNames.some((f) => texts[code]?.[f]);
	const stateOf = (code: string) => ((auto[code] ?? []).length > 0 ? 'draft' : written(code) ? 'written' : 'none');
	const tone = { written: 'success', draft: 'warning', none: 'neutral' } as const;
	// Machine drafts are filled from the first language a person wrote.
	const source = $derived(locales.find((l) => written(l.code) && stateOf(l.code) === 'written')?.code);
	const chosen = $derived(catalog.filter((c) => picked[c]));

	async function load() {
		try {
			message = '';
			const s = await api.get<Site>('/api/site');
			slug = s.slug;
			catalog = s.catalog;
			texts = s.texts;
			auto = s.auto ?? {};
			policyAck = s.policyAck;
			indexable = s.indexable;
			picked = Object.fromEntries(s.catalog.map((c) => [c, s.amenities.includes(c)]));
			photos = s.photos;
			loaded = true;
		} catch (e) {
			message = errorText(e);
		}
	}

	$effect(() => {
		load();
	});

	async function run(f: () => Promise<void>, done: string) {
		message = '';
		busy = true;
		try {
			await f();
			if (done) toasts.show(done);
			return true;
		} catch (e) {
			message = errorText(e);
			return false;
		} finally {
			busy = false;
		}
	}

	function editText(code: string) {
		locale = code;
		for (const f of fieldNames) draft[f] = texts[code]?.[f] ?? '';
		textOpen = true;
	}

	const savePolicyAck = (required: boolean) =>
		run(async () => {
			await api.put('/api/site/policy-ack', { required });
			policyAck = required;
		}, t('siteContent.policyAckSaved'));

	const saveIndexable = (on: boolean) =>
		run(async () => {
			await api.put('/api/site/indexable', { on });
			indexable = on;
		}, t('siteContent.policyAckSaved'));

	async function translateAll() {
		let created = 0;
		await run(async () => {
			created = (await api.post<{ created: number }>('/api/site/translate', { from: source })).created;
			await load();
		}, '');
		if (!message) toasts.show(t(created ? 'siteContent.translated' : 'siteContent.translatedNone', { count: created }));
	}

	const isDraft = $derived((auto[locale] ?? []).length > 0);

	const saveTexts = async (event: SubmitEvent) => {
		event.preventDefault();
		const done = await run(async () => {
			for (const f of fieldNames) if (draft[f].trim() !== (texts[locale]?.[f] ?? '')) await api.put(`/api/site/texts/${locale}/${f}`, { body: draft[f].trim() });
			texts[locale] = Object.fromEntries(fieldNames.filter((f) => draft[f].trim()).map((f) => [f, draft[f].trim()]));
			auto[locale] = [];
		}, t('siteContent.textsSaved', { language: language(locale)?.name ?? locale }));
		if (done) textOpen = false;
	};

	const saveAmenities = async () => {
		const done = await run(() => api.put('/api/site/amenities', { codes: catalog.filter((c) => picked[c]) }), t('siteContent.amenitiesSaved'));
		if (done) amenOpen = false;
	};

	const addPhoto = (file: File) =>
		run(async () => {
			const made = await api.post<{ id: string }>('/api/site/photos', { kind: 'gallery', caption, data: await readBase64(await shrinkPhoto(file, 1200)) });
			photos = [...photos, { id: made.id, caption: caption.trim() }];
			caption = '';
		}, t('siteContent.photoAdded'));

	function editCaption(p: Photo) {
		editing = p;
		capText = p.caption;
		capOpen = true;
	}

	const saveCaption = async (event: SubmitEvent) => {
		event.preventDefault();
		const p = editing!;
		const done = await run(async () => {
			await api.put(`/api/site/photos/${p.id}`, { caption: capText.trim() });
			photos = photos.map((x) => (x.id === p.id ? { ...x, caption: capText.trim() } : x));
		}, t('siteContent.captionSaved'));
		if (done) capOpen = false;
	};

	const removePhoto = (id: string) =>
		run(async () => {
			await api.delete(`/api/site/photos/${id}`);
			photos = photos.filter((p) => p.id !== id);
		}, t('siteContent.photoRemoved'));
	// A link from the setup checklist lands on its part: the policies open the text editor, the others scroll into view.
	let jumped = false;
	$effect(() => {
		if (!loaded || jumped) return;
		jumped = true;
		const id = location.hash.slice(1);
		if (id === 'policies') editText(locale);
		else if (id) void tick().then(() => document.getElementById(id)?.scrollIntoView());
	});
</script>

<svelte:head><title>{t('siteContent.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('siteContent.title')} note={t('siteContent.note')}>
	{#snippet primary()}{#if slug}<Button variant="secondary" href={`/book/${slug}`}>{t('siteContent.preview')}</Button>{/if}{/snippet}
</PageHeader>

<LoadState {loaded} {message} what={t('siteContent.title')} onretry={load} rows={4} shape="form" />


{#if loaded}
	<section class="card" id="policies">
		<h2>{t('siteContent.texts')}</h2>
		<p class="muted">{t('siteContent.textsNote')}</p>
		<ul class="langs">
			{#each locales as l (l.code)}
				<li>
					<span class="lang"><bdi lang={l.code} dir={l.dir}>{l.name}</bdi></span>
					<StatusBadge tone={tone[stateOf(l.code)]}>{t(`siteContent.state.${stateOf(l.code)}`)}</StatusBadge>
					<Button variant="secondary" onclick={() => editText(l.code)}>{t('siteContent.edit')} <span class="visually-hidden">{l.name}</span></Button>
				</li>
			{/each}
		</ul>
		<div class="row">
			<Button variant="secondary" disabled={busy || !source} onclick={translateAll}>{t('siteContent.translate')}</Button>
		</div>
		<p class="muted">{t('siteContent.translateNote', { language: language(source ?? 'en')?.name ?? '' })}</p>
	</section>

		<section class="card">
			<h2>{t('siteContent.indexable')}</h2>
			<p class="muted">{t('siteContent.indexableNote')}</p>
			<div class="row"><Switch label={t('siteContent.indexableLabel')} checked={indexable} on={t('siteContent.on')} off={t('siteContent.off')} disabled={busy} onchange={saveIndexable} /></div>
		</section>

		<section class="card">
			<h2>{t('siteContent.policyAck')}</h2>
			<p class="muted">{t('siteContent.policyAckNote')}</p>
			<div class="row"><Switch label={t('siteContent.policyAckLabel')} checked={policyAck} on={t('siteContent.on')} off={t('siteContent.off')} disabled={busy} onchange={savePolicyAck} /></div>
		</section>

	<section class="card">
		<h2>{t('siteContent.amenities')}</h2>
		{#if chosen.length}
			<ul class="chips">
				{#each chosen as code (code)}<li>{translate('en', `amenity.${code}`)}</li>{/each}
			</ul>
		{:else}
			<p class="muted">{t('siteContent.amenitiesNone')}</p>
		{/if}
		<div class="row"><Button variant="secondary" onclick={() => (amenOpen = true)}>{t('siteContent.editAmenities')}</Button></div>
	</section>

	<section class="card" id="photos">
		<h2>{t('siteContent.photos')}</h2>
		<p class="muted">{t('siteContent.photosNote')}</p>
		<Field label={t('siteContent.caption')} bind:value={caption} />
		<p class="muted">{t('siteContent.captionFirst')}</p>
		<div class="row"><FileButton label={t('siteContent.choosePhoto')} accept="image/png,image/jpeg,image/webp" onfile={addPhoto} disabled={busy} /></div>
		{#if photos.length}
			<ul class="gallery">
				{#each photos as p (p.id)}
					<li>
						<img src={`/api/public/${slug}/photos/${p.id}`} alt={p.caption || t('siteContent.photos')} loading="lazy" />
						{#if p.caption}<span class="muted">{p.caption}</span>{/if}
						<div class="row">
							<Button variant="secondary" onclick={() => editCaption(p)}>{t('siteContent.editCaption')}</Button>
							<Button variant="secondary" disabled={busy} onclick={() => ((removing = p.id), (removeOpen = true))}>{t('siteContent.removePhoto')}</Button>
						</div>
					</li>
				{/each}
			</ul>
		{/if}
	</section>

	<div id="rooms"><RoomContent {slug} /></div>

	<SidePanel title={t('siteContent.panelTitle', { language: language(locale)?.name ?? locale })} bind:open={textOpen}>
		<form id="text-form" class="stack" onsubmit={saveTexts}>
			{#if isDraft}<p class="muted" role="note">{t('siteContent.draftNote')}</p>{/if}
			<Field label={t('siteContent.tagline')} bind:value={draft.tagline} maxlength={120} />
			<label class="area">
				<span>{t('siteContent.description')}</span>
				<textarea rows="6" bind:value={draft.description} dir={language(locale)?.dir}></textarea>
			</label>
			{#each policyNames as f (f)}
				<label class="area">
					<span>{t(`siteContent.policy.${f}`)}</span>
					<textarea rows="3" bind:value={draft[f]} dir={language(locale)?.dir}></textarea>
				</label>
			{/each}
		</form>
		{#snippet actions()}<Button type="submit" form="text-form" disabled={busy}>{t('common.save')}</Button>{/snippet}
	</SidePanel>

	<SidePanel title={t('siteContent.amenities')} bind:open={amenOpen}>
		<div class="checks" role="group" aria-label={t('siteContent.amenities')}>
			{#each catalog as code (code)}
				<Checkbox label={translate('en', `amenity.${code}`)} bind:checked={picked[code]} />
			{/each}
		</div>
		{#snippet actions()}<Button disabled={busy} onclick={saveAmenities}>{t('common.save')}</Button>{/snippet}
	</SidePanel>

	<SidePanel title={t('siteContent.captionTitle')} bind:open={capOpen}>
		<form id="caption-form" class="stack" onsubmit={saveCaption}>
			<Field label={t('siteContent.caption')} bind:value={capText} />
		</form>
		{#snippet actions()}<Button type="submit" form="caption-form" disabled={busy}>{t('common.save')}</Button>{/snippet}
	</SidePanel>

	<Dialog title={t('siteContent.removeTitle')} bind:open={removeOpen}>
		<p class="muted">{t('siteContent.removeHelp')}</p>
		{#snippet actions()}
			<Button variant="quiet" onclick={() => (removeOpen = false)}>{t('siteContent.keepPhoto')}</Button>
			<Button
				onclick={() => {
					removeOpen = false;
					if (removing) removePhoto(removing);
				}}>{t('siteContent.removeConfirm')}</Button
			>
		{/snippet}
	</Dialog>
{/if}

<style>
	h2 {
		margin: 0;
		font: var(--font-heading);
	}
	p {
		margin: 0;
	}
	.card {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
		max-inline-size: var(--page-width);
		padding: var(--space-4);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-md);
		background: var(--color-surface);
		font: var(--font-body);
	}
	.stack {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
	}
	.area,
	textarea {
		padding: var(--space-2) var(--space-3);
		border: var(--border-width) solid var(--color-border-input);
		border-radius: var(--radius-md);
		background: var(--color-surface);
		color: var(--color-text);
		font: var(--font-body);
	}
	.langs {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
	}
	.langs li {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--gap-related);
	}
	.lang {
		flex: 1 1 0;
	}
	.chips {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}
	.chips li {
		padding: var(--space-1) var(--space-3);
		border-radius: var(--radius-full);
		background: var(--color-surface-sunken);
		font: var(--font-caption);
	}
	.checks {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(var(--card-min), 1fr));
		gap: var(--space-2);
	}
	.gallery {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(var(--card-min), 1fr));
		gap: var(--gap-related);
	}
	.gallery li {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
	}
	.gallery img {
		display: block;
		inline-size: 100%;
		aspect-ratio: 3 / 2;
		object-fit: cover;
		border-radius: var(--radius-md);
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
