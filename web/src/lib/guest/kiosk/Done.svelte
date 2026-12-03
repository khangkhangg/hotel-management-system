<script lang="ts">
	import Button from '#lib/ui/Button.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import type { Kiosk } from './kiosk.svelte.ts';

	let { kiosk }: { kiosk: Kiosk } = $props();
	const d = $derived(kiosk.finished!);

	// The next guest must not see this one: the screen clears itself after 60 seconds.
	$effect(() => {
		const timer = setTimeout(() => kiosk.reset(), 60_000);
		return () => clearTimeout(timer);
	});
</script>

<section data-part="done" aria-labelledby="k-done">
	<Icon name="check" />
	<h1 id="k-done">{kiosk.t('guest.kiosk.done.title')}</h1>
	<p>{kiosk.t('guest.kiosk.done.thanks', { name: d.firstName })}</p>
	<h2>{kiosk.t('guest.kiosk.done.info')}</h2>
	<dl data-part="facts">
		<div><dt>{kiosk.t('guest.kiosk.done.room')}</dt><dd>{#if d.room}<bdi>{d.room}</bdi>{:else}{kiosk.t('guest.kiosk.done.roomWait')}{/if}</dd></div>
		{#if d.keyText}<div><dt>{kiosk.t('guest.kiosk.done.key')}</dt><dd>{d.keyText}</dd></div>{/if}
		{#if d.wifiName}<div><dt>{kiosk.t('guest.kiosk.done.wifi')}</dt><dd><bdi>{d.wifiName}</bdi>{#if d.wifiPassword}<br /><bdi>{kiosk.t('guest.kiosk.done.password', { password: d.wifiPassword })}</bdi>{/if}</dd></div>{/if}
		{#if d.breakfast}<div><dt>{kiosk.t('guest.kiosk.done.breakfast')}</dt><dd><bdi>{d.breakfast}</bdi></dd></div>{/if}
	</dl>
	<p data-part="hint">{kiosk.t('guest.kiosk.done.clears')}</p>
	<div data-part="actions"><Button onclick={() => kiosk.reset()}>{kiosk.t('guest.kiosk.done.clear')}</Button></div>
</section>
