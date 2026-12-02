<script lang="ts">
	import Button from '#lib/ui/Button.svelte';
	import { offered } from '../locale.ts';
	import type { Kiosk } from './kiosk.svelte.ts';

	let { kiosk, name, cover = '' }: { kiosk: Kiosk; name: string; cover?: string } = $props();
</script>

<section data-part="welcome" aria-labelledby="k-welcome">
	{#if cover}<img data-part="cover" src={cover} alt="" />{/if}
	<h1 id="k-welcome">{kiosk.t('guest.kiosk.welcome.title')}</h1>
	<p>{kiosk.t('guest.kiosk.welcome.intro')}</p>
	<p data-part="hotel">{name}</p>
	<Button onclick={() => kiosk.start()}>{kiosk.t('guest.kiosk.welcome.start')}</Button>
	<div data-part="languages" role="group" aria-label={kiosk.t('guest.kiosk.welcome.language')}>
		{#each offered() as l (l.code)}
			<button type="button" lang={l.code} dir={l.dir} aria-pressed={kiosk.locale === l.code} onclick={() => (kiosk.locale = l.code)}>{l.name}</button>
		{/each}
	</div>
	<p data-part="privacy">{kiosk.t('guest.kiosk.privacy')}</p>
</section>
