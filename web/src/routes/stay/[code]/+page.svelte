<script lang="ts">
	import { page } from '$app/state';
	import { onMount } from 'svelte';
	import { api, ApiError } from '#lib/api.ts';
	import { direction, offered, pickLocale, translate } from '#lib/guest/locale.ts';
	import { stayTokenKey } from '#lib/guest/mystay/mystay.ts';
	import MyStay from '#lib/guest/mystay/MyStay.svelte';
	import { themeNames } from '#lib/guest/themes/names.ts';
	import StatusChip from '#lib/guest/parts/StatusChip.svelte';
	import '#lib/guest/themes/fonts-scripts.css';
	import '#lib/guest/parts/parts.css';
	import Button from '#lib/ui/Button.svelte';
	import Field from '#lib/ui/Field.svelte';
	import Select from '#lib/ui/Select.svelte';

	// Every theme's tokens, each scoped to :root[data-theme='<name>'].
	import.meta.glob('#lib/guest/themes/*/theme.css', { eager: true });

	const room = page.params.code ?? '';
	const store = (k: string, v?: string) => {
		try {
			if (v === undefined) return localStorage.getItem(k) ?? '';
			if (v) localStorage.setItem(k, v);
			else localStorage.removeItem(k);
		} catch {
			/* storage blocked: the guest signs in again next time */
		}
		return '';
	};

	let locale = $state(pickLocale({ url: page.url.searchParams.get('lang') ?? undefined, saved: store('guest-locale') || undefined, browser: typeof navigator === 'undefined' ? [] : navigator.languages, fallback: 'en' }));
	const t = (key: string, params: Record<string, string | number> = {}) => translate(locale, key, params);

	let info = $state<{ hotel: string; slug: string; room: string } | null>(null);
	let missing = $state(false);
	let contact = $state<{ phone?: string; email?: string }>({});
	let zone = $state<string>();
	let token = $state('');
	let code = $state('');
	let name = $state('');
	let wrong = $state(false);
	let busy = $state(false);

	function look(site?: { color?: string; theme?: string }) {
		const root = document.documentElement;
		root.dataset.theme = themeNames.find((n) => n === site?.theme) ?? 'classic';
		root.setAttribute('data-brand-scope', '');
		if (site?.color) root.style.setProperty('--brand', site.color);
	}

	onMount(() => {
		document.documentElement.lang = locale;
		document.documentElement.dir = direction(locale);
		api
			.get<{ hotel: string; slug: string; room: string }>(`/api/stay/${room}`)
			.then(async (i) => {
				info = i;
				token = store(stayTokenKey(room));
				const pub = await api.get<{ site?: { color?: string; theme?: string }; legal?: { phone?: string; email?: string }; timeZone?: string }>(`/api/public/${i.slug}`).catch(() => undefined);
				look(pub?.site);
				contact = pub?.legal ?? {};
				zone = pub?.timeZone;
			})
			.catch(() => (missing = true));
		return () => {
			const root = document.documentElement;
			root.removeAttribute('data-theme');
			root.removeAttribute('data-brand-scope');
			root.style.removeProperty('--brand');
		};
	});

	async function enter(event: SubmitEvent) {
		event.preventDefault();
		busy = true;
		wrong = false;
		try {
			const r = await api.post<{ token: string }>(`/api/stay/${room}/enter`, { code, name });
			token = r.token;
			store(stayTokenKey(room), token);
		} catch (e) {
			wrong = e instanceof ApiError && e.status === 404;
		} finally {
			busy = false;
		}
	}

	function signOut() {
		store(stayTokenKey(room), '');
		token = '';
	}

	function pick(id: string) {
		locale = id;
		store('guest-locale', id);
		document.documentElement.lang = id;
		document.documentElement.dir = direction(id);
	}
</script>

<svelte:head>
	<title>{t('guest.mystay.title')}</title>
	<meta name="robots" content="noindex,nofollow" />
</svelte:head>

<main id="main" class="page">
	{#if missing}
		<h1>{t('guest.mystay.title')}</h1>
		<StatusChip tone="error" text={t('manage.invalid')} />
		<p class="muted" dir="auto">{t('guest.mystay.askDesk')}</p>
	{:else if info}
		<header class="head">
			<p class="muted" dir="auto">{info.hotel}</p>
			<h1>{t('guest.mystay.title')}</h1>
			<p>{t('guest.mystay.room', { room: info.room })}</p>
			<Select label={t('guest.language')} options={offered().map((l) => ({ id: l.code, label: l.name }))} value={locale} onchange={pick} />
		</header>
		{#if token}
			<MyStay {token} slug={info.slug} {locale} {t} {contact} {zone} oninvalid={signOut} />
		{:else}
			<form class="stack" onsubmit={enter}>
				<p class="muted">{t('guest.mystay.proof.intro')}</p>
				<Field label={t('guest.done.code')} bind:value={code} autocomplete="off" />
				<Field label={t('guest.mystay.proof.name')} bind:value={name} autocomplete="family-name" />
				{#if wrong}<StatusChip tone="error" text={t('guest.mystay.proof.wrong')} />{/if}
				<div><Button type="submit" disabled={busy || !code.trim() || !name.trim()}>{t('guest.mystay.proof.open')}</Button></div>
			</form>
		{/if}
	{/if}
</main>

<style>
	h1,
	p {
		margin: 0;
	}
	h1 {
		font: var(--font-heading);
	}
	.page {
		max-inline-size: var(--page-width);
		margin-inline: auto;
		padding: var(--space-4);
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
		font: var(--font-body);
	}
	.head,
	.stack {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
	}
	.muted {
		color: var(--color-text-muted);
	}
</style>
