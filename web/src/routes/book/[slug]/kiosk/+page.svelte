<script lang="ts">
	import { page } from '$app/state';
	import Kiosk from '#lib/guest/kiosk/Kiosk.svelte';
	import { createKiosk } from '#lib/guest/kiosk/kiosk.svelte.ts';
	import { offered } from '#lib/guest/locale.ts';
	import '#lib/guest/themes/fonts-scripts.css';
	import type { Info } from '#lib/guest/types.ts';

	let { data }: { data: { info: Info } } = $props();

	// Each theme's tablet rules, scoped to :root[data-theme='<name>'] inside the file.
	import.meta.glob('#lib/guest/themes/*/kiosk.css', { eager: true });

	const photo = $derived(data.info.site.photos.find((p) => p.cover) ?? data.info.site.photos[0]);
	const cover = $derived(photo ? `/api/public/${page.params.slug}/photos/${photo.id}` : '');
	const kiosk = createKiosk(page.params.slug ?? '');
	$effect(() => {
		// the hotel's own language first; a guest picks another on Welcome
		if (offered().some((l) => l.code === data.info.defaultLocale)) kiosk.locale = data.info.defaultLocale;
		kiosk.boot();
	});
</script>

<svelte:head>
	<title>{data.info.name}</title>
	<meta name="robots" content="noindex, nofollow" />
</svelte:head>
<svelte:window onpageshow={(e) => e.persisted && kiosk.reset()} />

<Kiosk {kiosk} name={data.info.name} {cover} />
