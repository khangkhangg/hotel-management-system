<script lang="ts">
	import { onMount, untrack } from 'svelte';
	import { page } from '$app/state';
	import { createBooking } from '#lib/guest/booking.svelte.ts';
	import { translate } from '#lib/guest/locale.ts';
	import { canonicalUrl, hotelJsonLd, metaDescription, serializeJsonLd } from '#lib/guest/seo.ts';
	import { themeFor } from '#lib/guest/themes/index.ts';
	import StatusChip from '#lib/guest/parts/StatusChip.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Field from '#lib/ui/Field.svelte';
	import type { Info } from '#lib/guest/types.ts';

	let { data }: { data: { info: Info } } = $props();
	const info = $derived<Info | null>(data.info);
	const slug = page.params.slug ?? '';
	const preview = page.url.searchParams.get('preview') === '1';
	const b = createBooking(() => data.info, slug, { preview });
	const theme = $derived(themeFor((preview ? page.url.searchParams.get('theme') : null) ?? data.info.site.theme));
	const Layout = $derived(b.step === 'room' ? theme.Home : b.step === 'details' ? theme.Details : theme.Done);

	// The hotel arrives with the page, so search engines read it. The guest's own language is picked here, in the browser.
	onMount(() => untrack(b.start));

	$effect(() => {
		document.documentElement.lang = b.locale;
		document.documentElement.dir = b.dir;
	});

	const origin = $derived(page.url.origin);
	const description = $derived(info ? metaDescription(info, b.siteText('tagline'), b.siteText('description')) : '');
	const canonical = $derived(canonicalUrl(origin, slug));
	const ogImage = $derived(info?.site.photos[0] ? `${origin}/api/public/${slug}/photos/${info.site.photos[0].id}` : info?.site.logo ? `${origin}/api/public/${slug}/photos/${info.site.logo}` : '');
	const ldText = $derived(info ? serializeJsonLd(hotelJsonLd(info, { origin, slug, description })) : '');
</script>

<svelte:head>
	<title>{info?.name ?? 'Book'}</title>
	{#if info}
		<meta name="description" content={description} />
		<link rel="canonical" href={canonical} />
		<meta name="robots" content={preview || page.params.code ? 'noindex,nofollow' : 'index,follow,max-image-preview:large'} />
		<meta property="og:type" content="website" />
		<meta property="og:title" content={info.name} />
		<meta property="og:description" content={description} />
		<meta property="og:url" content={canonical} />
		{#if ogImage}<meta property="og:image" content={ogImage} />{/if}
		<meta name="twitter:card" content={ogImage ? 'summary_large_image' : 'summary'} />
		{@html '<script type="application/ld+json">' + ldText + '</' + 'script>'}
	{/if}
</svelte:head>

{#if b.gone}
	<main class="page"><p>{translate('en', 'guest.empty')}</p></main>
{:else if info && b.needsProof}
	<div data-guest={theme.name}>
		<main id="main" class="page">
			<form class="stack" onsubmit={b.prove}>
				<h1>{b.t('guest.proof.title')}</h1>
				<p>{b.t('guest.proof.body')}</p>
				<Field label={b.t('guest.email')} type="email" autocomplete="email" bind:value={b.proofEmail} />
				{#if b.error}<StatusChip tone="error" text={b.error} />{/if}
				<div class="row"><Button type="submit" disabled={b.busy || !b.proofEmail.trim()}>{b.t('guest.proof.open')}</Button></div>
			</form>
		</main>
	</div>
{:else if info}
	<div data-guest={theme.name}>
		<a class="skip" href="#main">{b.t('guest.skip')}</a>
		<Layout {b} />
	</div>
{/if}
