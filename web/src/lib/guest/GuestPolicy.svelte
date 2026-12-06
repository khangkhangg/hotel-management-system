<script lang="ts">
	// Terms of booking and Privacy: one page body for both, so the two stay alike.
	import { page } from '$app/state';
	import { onMount } from 'svelte';
	import { api } from '#lib/api.ts';
	import { cancellationTerms, planLabel, type Terms } from '#lib/guest/cancellation.ts';
	import GuestFooter from '#lib/guest/GuestFooter.svelte';
	import StatusChip from '#lib/guest/parts/StatusChip.svelte';
	import { direction, pickLocale, translate } from '#lib/guest/locale.ts';
	import { policyItems } from '#lib/guest/policies.ts';

	let { kind }: { kind: 'terms' | 'privacy' } = $props();
	type Info = {
		name: string;
		defaultLocale: string;
		checkIn: string;
		site: { texts: Record<string, Record<string, string>>; auto: Record<string, string[]> };
		legal: { name: string; taxCode: string; address: string; phone: string; email: string };
		roomTypes: { id: string; name: string }[];
		ratePlans: ({ id: string; roomTypeId: string; name: string } & Terms)[];
	};

	const slug = page.params.slug ?? '';
	const saved = (() => {
		try {
			return localStorage.getItem('guest-locale') ?? undefined;
		} catch {
			return undefined;
		}
	})();
	const locale = pickLocale({ url: page.url.searchParams.get('lang') ?? undefined, saved, browser: navigator.languages, fallback: 'en' });
	const t = (key: string, params: Record<string, string | number> = {}) => translate(locale, key, params);
	let info = $state<Info | null>(null);
	let missing = $state(false);
	const policies = $derived(info ? policyItems(info.site.texts, locale, info.defaultLocale) : []);

	onMount(() => {
		document.documentElement.lang = locale;
		document.documentElement.dir = direction(locale);
		api.get<Info>(`/api/public/${slug}`).then((i) => (info = i)).catch(() => (missing = true));
	});
</script>

<svelte:head>
	<title>{t(`guest.${kind}.title`)}</title>
	<meta name="robots" content="noindex,nofollow" />
</svelte:head>

<a class="skip" href="#main">{t('guest.skip')}</a>
<main id="main" class="page">
	<h1>{t(`guest.${kind}.title`)}</h1>
	{#if missing}
		<StatusChip tone="error" text={t('guest.error.generic')} />
	{:else if info}
		<p><a href={`/book/${slug}?lang=${locale}`}>{info.name}</a></p>
		{#if kind === 'terms'}
			<p>{t('guest.terms.intro', { name: info.legal.name || info.name })}</p>
			{#if info.checkIn || policies.length}
				<h2>{t('guest.policies')}</h2>
				{#if info.checkIn}<p>{t('guest.checkin.time', { time: info.checkIn })}</p>{/if}
				<dl>
					{#each policies as [field, text] (field)}
						<dt>{t(`guest.policy.${field}`)}</dt>
						<dd dir="auto">{text}</dd>
					{/each}
				</dl>
				{#if policies.some(([field]) => info?.site.auto[locale]?.includes(field))}<p>{t('guest.machine')}</p>{/if}
			{/if}
			<h2>{t('guest.terms.cancelTitle')}</h2>
			<ul>
				{#each info.ratePlans as p (p.id)}
					<li><strong><bdi>{planLabel(info.roomTypes.find((x) => x.id === p.roomTypeId)?.name, p.name)}</bdi></strong>: {t(cancellationTerms(p).key, cancellationTerms(p).params)}</li>
				{/each}
			</ul>
			<h2>{t('guest.terms.payTitle')}</h2>
			<p>{t('guest.terms.pay')}</p>
		{:else}
			<p>{t('guest.privacy.what', { name: info.legal.name || info.name })}</p>
			<p>{t('guest.privacy.use')}</p>
			<p>{t('guest.privacy.ask', { contact: info.legal.email || info.legal.phone || info.name })}</p>
		{/if}
	{/if}
</main>
{#if info}<GuestFooter legal={info.legal} {slug} {t} />{/if}

<style>
	h1,
	h2 {
		margin: 0;
		font: var(--font-heading);
	}
	p,
	ul {
		margin: 0;
	}
	ul {
		padding-inline-start: var(--space-4);
	}
	li {
		overflow-wrap: anywhere;
	}
	.skip {
		display: inline-flex;
		align-items: center;
		min-block-size: var(--control-height);
		position: absolute;
		inset-inline-start: var(--space-2);
		inset-block-start: -100px;
		padding: var(--space-2) var(--space-4);
		background: var(--color-surface);
	}
	.skip:focus {
		inset-block-start: var(--space-2);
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
	.page a:not(.skip) {
		color: var(--color-action-ink);
		text-underline-offset: var(--space-1);
		display: inline-flex;
		min-block-size: var(--control-height);
		align-items: center;
	}
	dt {
		font-weight: 600;
	}
	dd {
		margin: 0 0 var(--space-2);
	}
</style>
