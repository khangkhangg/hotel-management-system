<script lang="ts">
	import Button from '#lib/ui/Button.svelte';
	import type { Kiosk } from './kiosk.svelte.ts';

	let { kiosk }: { kiosk: Kiosk } = $props();
	const v = $derived(kiosk.visit!);
	const day = (iso?: string) => (iso ? new Intl.DateTimeFormat(kiosk.locale, { weekday: 'short', day: 'numeric', month: 'short', year: 'numeric', timeZone: 'UTC' }).format(new Date(`${iso}T00:00:00Z`)) : '');
	const nights = $derived(Math.round((Date.parse(`${v.departure}T00:00:00Z`) - Date.parse(`${v.arrival}T00:00:00Z`)) / 86_400_000));
</script>

<section data-part="confirm" aria-labelledby="k-confirm">
	<h1 id="k-confirm">{kiosk.t('guest.kiosk.confirm.title', { name: v.firstName ?? '' })}</h1>
	<dl data-part="facts">
		<div><dt>{kiosk.t('guest.kiosk.confirm.arriving')}</dt><dd><bdi>{day(v.arrival)}</bdi></dd></div>
		<div><dt>{kiosk.t('guest.kiosk.confirm.leaving')}</dt><dd><bdi>{day(v.departure)}</bdi></dd></div>
		<div><dt>{kiosk.t('guest.kiosk.confirm.nights')}</dt><dd><bdi>{nights}</bdi></dd></div>
		<div><dt>{kiosk.t('guest.kiosk.confirm.roomType')}</dt><dd>{v.roomType}</dd></div>
		<div><dt>{kiosk.t('guest.kiosk.confirm.adults')}</dt><dd><bdi>{v.adults}</bdi></dd></div>
		{#if v.children}<div><dt>{kiosk.t('guest.kiosk.confirm.children')}</dt><dd><bdi>{v.children}</bdi></dd></div>{/if}
	</dl>
	<p data-part="hint">{kiosk.t('guest.kiosk.confirm.hidden')}</p>
	<div data-part="actions">
		<Button variant="secondary" onclick={() => kiosk.reset()}>{kiosk.t('guest.kiosk.confirm.no')}</Button>
		<Button onclick={() => kiosk.go('guests')}>{kiosk.t('guest.kiosk.confirm.yes')}</Button>
	</div>
</section>
