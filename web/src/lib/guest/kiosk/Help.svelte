<script lang="ts">
	import Button from '#lib/ui/Button.svelte';
	import type { Kiosk } from './kiosk.svelte.ts';

	let { kiosk }: { kiosk: Kiosk } = $props();
</script>

<section data-part="help" aria-labelledby="k-help">
	<h1 id="k-help">{kiosk.t('guest.kiosk.help.title')}</h1>
	<p>{kiosk.t('guest.kiosk.help.body')}</p>
	<p data-part="hint">{kiosk.t('guest.kiosk.help.stays')}</p>
	<div data-part="actions">
		<Button variant="quiet" icon="close" onclick={() => kiosk.reset()}>{kiosk.t('guest.kiosk.startOver')}</Button>
		<Button onclick={() => kiosk.unhelp()}>{kiosk.t('guest.kiosk.help.back')}</Button>
	</div>
</section>
