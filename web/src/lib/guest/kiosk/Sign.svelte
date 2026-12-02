<script lang="ts">
	import Button from '#lib/ui/Button.svelte';
	import Checkbox from '#lib/ui/Checkbox.svelte';
	import SignaturePad from './SignaturePad.svelte';
	import type { Kiosk } from './kiosk.svelte.ts';

	let { kiosk }: { kiosk: Kiosk } = $props();
	let agreed = $state(false);
	let ink = $state(false);
	let pad = $state<{ clear: () => void; png: () => string }>();
</script>

<section data-part="sign" aria-labelledby="k-sign">
	<h1 id="k-sign">{kiosk.t('guest.kiosk.sign.rules')}</h1>
	<p data-part="rules">{kiosk.visit?.rules || kiosk.t('guest.kiosk.sign.noRules')}</p>
	<Checkbox label={kiosk.t('guest.kiosk.sign.consent')} bind:checked={agreed} />
	<p>{kiosk.t('guest.kiosk.sign.with')}</p>
	<SignaturePad label={kiosk.t('guest.kiosk.sign.pad')} bind:ink bind:pad />
	{#if kiosk.message}<p role="alert" data-part="message">{kiosk.t(kiosk.message)}</p>{/if}
	{#if kiosk.lost}<p role="alert" data-part="message">{kiosk.t('guest.kiosk.lost')}</p>{/if}
	<div data-part="actions">
		<Button variant="secondary" onclick={() => pad?.clear()}>{kiosk.t('guest.kiosk.sign.clear')}</Button>
		<Button variant="secondary" onclick={() => kiosk.afterSign(true)}>{kiosk.t('guest.kiosk.sign.paper')}</Button>
		<Button disabled={!agreed || !ink || kiosk.busy} onclick={() => kiosk.sign(pad!.png())}>{kiosk.t('guest.kiosk.sign.submit')}</Button>
	</div>
</section>
