<script lang="ts">
	import { tick, untrack } from 'svelte';
	import { api } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import { locales } from '#lib/guest/locale.ts';
	import { below } from '#lib/guest/narrow.ts';
	import { themes } from '#lib/guest/themes/index.ts';
	import { themeNames, type ThemeName } from '#lib/guest/themes/names.ts';
	import Button from '#lib/ui/Button.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import Section from '#lib/ui/Section.svelte';
	import Segmented from '#lib/ui/Segmented.svelte';
	import Select from '#lib/ui/Select.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import ThemeDrawing from './ThemeDrawing.svelte';

	type Site = { slug: string; theme: string; texts: Record<string, Record<string, string>>; photos: unknown[] };
	// `version` changes when the saved colour or logo does, so the preview loads again.
	let { site, version }: { site: Site; version: string } = $props();

	const built = themeNames.filter((n) => themes[n]);
	const nameOf = (n: ThemeName) => t(`theme.name.${n}`);
	let live = $state(untrack(() => site.theme as ThemeName));
	let chosen = $state(untrack(() => live));
	let busy = $state(false);
	let failed = $state(false);
	// Minutes the server asked the owner to wait, when the save was refused for going too fast.
	let wait = $state(0);
	let open = $state(false);
	const phone = below(640);

	async function save(name: ThemeName) {
		busy = true;
		failed = false;
		try {
			await api.put('/api/site/theme', { theme: name });
			live = chosen = name;
			return true;
		} catch (e) {
			const slow = e as { status?: number; retryAfter?: number };
			wait = slow.status === 429 ? Math.max(1, Math.ceil((slow.retryAfter ?? 300) / 60)) : 0;
			failed = true;
			return false;
		} finally {
			busy = false;
		}
	}

	async function use() {
		const previous = live;
		if (!(await save(chosen))) return;
		open = false;
		// The toast must not move into the dialog that is closing.
		await tick();
		toasts.show(t('theme.changed', { name: nameOf(live) }), { undo: { label: t('theme.undo'), run: () => void save(previous) } });
	}

	let roomsWithoutPhoto = $state(0);
	$effect(() => {
		api.get<{ photos: unknown[] }[]>('/api/site/rooms')
			.then((rooms) => (roomsWithoutPhoto = rooms.filter((r) => !r.photos.length).length))
			// No hint when the room list cannot be read.
			.catch(() => {});
	});
	// Guests see the first photo as the cover when none is marked.
	const cover = $derived(site.photos.length > 0);
	const written = (field: string) => Object.values(site.texts).some((text) => text[field]);
	const content = '/setup/site-content';
	const hints = $derived(
		[
			!cover && { label: t('theme.hint.cover'), href: content },
			!written('description') && { label: t('theme.hint.description'), href: content },
			roomsWithoutPhoto > 0 && { label: t(`theme.hint.roomPhoto.${roomsWithoutPhoto === 1 ? 'one' : 'other'}`, { count: roomsWithoutPhoto }), href: content },
			!written('tagline') && { label: t('theme.hint.tagline'), href: content }
		]
			.filter((h) => !!h)
			.slice(0, 3)
	);

	const sizes = { phone: [390, 640], desktop: [1280, 800] };
	let device = $state<'phone' | 'desktop'>('phone');
	let lang = $state('en');
	let room = $state(0);
	const size = $derived(sizes[device]);
	const scale = $derived(room ? Math.min(1, room / size[0]) : 1);
	function measure(column: HTMLElement) {
		if (typeof ResizeObserver !== 'function') return; // not in the test DOM
		const observer = new ResizeObserver(() => (room = column.clientWidth));
		observer.observe(column);
		return () => observer.disconnect();
	}

	let attempt = $state(0);
	let loaded = $state('');
	let broken = $state('');
	const src = $derived(`/book/${site.slug}?preview=1&theme=${chosen}&lang=${lang}`);
	// A new frame for each address, so the browser's Back button does not step through old previews.
	const key = $derived(`${src}|${version}|${attempt}`);
	function check(event: Event) {
		// An error page also fires load, so look for the guest page itself.
		if ((event.currentTarget as HTMLIFrameElement).contentDocument?.querySelector('[data-guest]')) loaded = key;
		else broken = key;
	}
</script>

{#snippet preview(frame: string, box: string)}
	<div class="clip" dir="ltr" style={box}>
		{#key key}<iframe inert aria-hidden="true" title={t('theme.previewOf', { name: nameOf(chosen) })} {src} style={frame} onload={check}></iframe>{/key}
		{#if broken === key}
			<div class="cover failed" role="alert">
				<StatusBadge tone="danger">{t('theme.previewFailed')}</StatusBadge>
				<Button variant="secondary" onclick={() => attempt++}>{t('theme.retry')}</Button>
			</div>
		{:else if loaded !== key}
			<div class="cover loading" aria-busy="true"><span class="visually-hidden">{t('theme.loadingPreview')}</span></div>
		{/if}
	</div>
{/snippet}

{#snippet useButton()}
	<Button disabled={busy} onclick={use}>{t('theme.use')}</Button>
	{#if failed}<span role="alert"><StatusBadge tone="danger">{wait ? t('theme.slowDown', { minutes: wait }) : t('theme.saveFailed')}</StatusBadge></span>{/if}
{/snippet}

<Section title={t('theme.title')}>
	<p class="muted">{t('theme.live', { name: nameOf(live) })}</p>
	<div class="grid" class:desktop={device === 'desktop'}>
		<div class="stack">
			<fieldset>
				<legend class="visually-hidden">{t('theme.listLabel')}</legend>
				{#each built as name (name)}
					<label>
						<input type="radio" name="theme" value={name} bind:group={chosen} onchange={() => (failed = false)} />
						<ThemeDrawing {name} />
						<span class="words">
							<strong>{nameOf(name)}</strong>
							{#if name === 'retreat' && cover}<span class="suggested"><StatusBadge tone="info">{t('theme.suggested', { reason: t('theme.suggested.cover') })}</StatusBadge></span>{/if}
							<span class="muted">{t(`theme.for.${name}`)}</span>
						</span>
					</label>
				{/each}
			</fieldset>
			{#if hints.length}
				<ul>
					{#each hints as hint (hint.label)}<li><a href={hint.href}>{hint.label}</a></li>{/each}
				</ul>
			{/if}
			<div class="row">
				{#if phone.current}<Button variant="secondary" onclick={() => (open = true)}>{t('theme.preview')}</Button>{/if}
				{#if chosen !== live && !open}{@render useButton()}{/if}
			</div>
		</div>
		{#if !phone.current}
			<div class="stack side">
				<!-- Measured here, because the frame's own size changes the column's height. -->
				<div class="row" {@attach measure}>
					<div role="group" aria-label={t('theme.previewSize')}>
						<Segmented options={[{ id: 'phone', label: t('theme.phone') }, { id: 'desktop', label: t('theme.desktop') }]} bind:value={device} />
					</div>
					<Select label={t('theme.previewLanguage')} hideLabel options={locales.map((l) => ({ id: l.code, label: l.name }))} bind:value={lang} />
					<a href={src} target="_blank" rel="noopener">{t('theme.openTab')}</a>
				</div>
				{@render preview(
					`width: ${size[0]}px; height: ${size[1]}px; transform: scale(${scale})`,
					`width: ${size[0] * scale}px; height: ${size[1] * scale}px`
				)}
			</div>
		{/if}
	</div>
</Section>

{#if phone.current && open}
	<Dialog title={t('theme.previewOf', { name: nameOf(chosen) })} full closeLabel={t('theme.back')} bind:open>
		{@render preview('width: 100%; height: 100%', 'width: 100%; height: calc(100dvh - 4 * var(--control-height))')}
		{#snippet actions()}{#if chosen !== live}{@render useButton()}{/if}{/snippet}
	</Dialog>
{/if}

<style>
	p, ul {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.grid {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
	}
	.stack, .words {
		display: flex;
		flex-direction: column;
		min-inline-size: 0;
	}
	.words {
		align-items: flex-start;
	}
	fieldset {
		margin: 0;
		padding: 0;
		border: 0;
		min-inline-size: 0;
	}
	label {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		min-block-size: calc(var(--control-height) + var(--space-3));
		padding: var(--space-1) var(--space-2);
		border-block-end: var(--border-width) solid var(--color-divider);
		cursor: pointer;
	}
	label:has(:checked) {
		background: var(--color-row-marked);
	}
	input {
		flex: none;
		inline-size: var(--space-4);
		block-size: var(--space-4);
		accent-color: var(--color-action);
	}
	/* A long reason wraps on a phone. */
	.suggested :global(.badge) {
		block-size: auto;
		white-space: normal;
	}
	a {
		display: inline-flex;
		align-items: center;
		min-block-size: var(--control-height);
		color: var(--color-text);
	}
	.row {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--gap-related);
	}
	.clip {
		position: relative;
		overflow: hidden;
		max-inline-size: 100%;
		box-shadow: 0 0 0 var(--border-width) var(--color-border-input);
	}
	iframe {
		display: block;
		border: 0;
		transform-origin: top left;
	}
	.cover {
		position: absolute;
		inset: 0;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: var(--gap-group);
		background: var(--color-surface);
	}
	.loading {
		background: var(--color-surface-muted);
	}
	@media (min-width: 1024px) {
		.grid {
			display: grid;
			grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
			align-items: start;
		}
		.grid.desktop {
			grid-template-columns: minmax(0, 2fr) minmax(0, 3fr);
		}
	}
</style>
