<script lang="ts">
	// The check-in tablet: one set of screens. Themes change only its CSS (themes/<name>/kiosk.css).
	import IdleWarning from './IdleWarning.svelte';
	import { watchIdle } from './idle.ts';
	import Button from '#lib/ui/Button.svelte';
	import Done from './Done.svelte';
	import Guests from './Guests.svelte';
	import Help from './Help.svelte';
	import Pay from './Pay.svelte';
	import Sign from './Sign.svelte';
	import Confirm from './Confirm.svelte';
	import Find from './Find.svelte';
	import KioskHeader from './KioskHeader.svelte';
	import Notice from './Notice.svelte';
	import Welcome from './Welcome.svelte';
	import type { Kiosk } from './kiosk.svelte.ts';
	import './kiosk.css';

	let { kiosk, name, cover = '' }: { kiosk: Kiosk; name: string; cover?: string } = $props();
	// Welcome has no timer: nobody is mid-way. Done clears itself after 60 seconds.
	const watched = $derived(['find', 'confirm', 'guests', 'sign', 'pay', 'help'].includes(kiosk.screen));
	let warning = $state(false);
	let idle: ReturnType<typeof watchIdle> | undefined;
	$effect(() => {
		if (!watched) return;
		idle = watchIdle(() => (warning = true), () => kiosk.reset());
		return () => {
			idle?.stop();
			warning = false;
		};
	});
	const unusable = $derived(['boot', 'pair', 'off', 'offline'].includes(kiosk.screen));
</script>

<div data-guest data-part="kiosk" data-screen={kiosk.screen} dir={kiosk.dir} lang={kiosk.locale}>
	<KioskHeader {kiosk} {name} />
	<main data-part="main">
		{#if unusable}
			{#if kiosk.screen !== 'boot'}<Notice {kiosk} />{/if}
		{:else if kiosk.screen === 'welcome'}<Welcome {kiosk} {name} {cover} />
		{:else if kiosk.screen === 'find'}<Find {kiosk} />
		{:else if kiosk.screen === 'confirm'}<Confirm {kiosk} />
		{:else if kiosk.screen === 'guests'}<Guests {kiosk} />
		{:else if kiosk.screen === 'sign'}<Sign {kiosk} />
		{:else if kiosk.screen === 'pay'}<Pay {kiosk} />
		{:else if kiosk.screen === 'done'}<Done {kiosk} />
		{:else if kiosk.screen === 'help'}<Help {kiosk} />
		{/if}
	</main>
	{#if kiosk.screen !== 'welcome' && kiosk.screen !== 'done' && kiosk.screen !== 'help' && !unusable}
		<footer data-part="footer">
			{#if kiosk.canGoBack}<Button variant="secondary" icon="left" onclick={() => kiosk.goBack()}>{kiosk.t('guest.kiosk.back')}</Button>{/if}
			{#if kiosk.canGoBack}<Button variant="quiet" icon="close" onclick={() => kiosk.reset()}>{kiosk.t('guest.kiosk.startOver')}</Button>{/if}
		</footer>
	{/if}
	{#if warning}<IdleWarning t={kiosk.t} onmore={() => ((warning = false), idle?.more())} onnow={() => kiosk.reset()} />{/if}
</div>
