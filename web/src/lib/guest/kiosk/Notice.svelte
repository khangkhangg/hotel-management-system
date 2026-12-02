<script lang="ts">
	// The screens of a tablet that cannot be used: not paired, turned off, or no connection.
	import Button from '#lib/ui/Button.svelte';
	import Field from '#lib/ui/Field.svelte';
	import type { Kiosk } from './kiosk.svelte.ts';

	let { kiosk }: { kiosk: Kiosk } = $props();
	let code = $state('');
	let bad = $state('');
	async function pair(event: SubmitEvent) {
		event.preventDefault();
		const r = await kiosk.pair(code);
		bad = r === 'bad' ? 'guest.kiosk.pair.bad' : r === 'slow' ? 'guest.kiosk.find.slowDown' : '';
	}
</script>

<section data-part="notice" aria-live="polite">
	{#if kiosk.screen === 'pair'}
		<h1>{kiosk.t('guest.kiosk.pair.title')}</h1>
		<p>{kiosk.t('guest.kiosk.pair.body')}</p>
		<form data-part="form" onsubmit={pair} autocomplete="off">
			<Field label={kiosk.t('guest.kiosk.pair.code')} bind:value={code} inputmode="numeric" autocomplete="off" error={bad ? kiosk.t(bad) : undefined} />
			<Button type="submit" disabled={kiosk.busy}>{kiosk.t('guest.kiosk.pair.submit')}</Button>
		</form>
	{:else if kiosk.screen === 'off'}
		<h1>{kiosk.t('guest.kiosk.off.title')}</h1>
		<p>{kiosk.t('guest.kiosk.off.body')}</p>
	{:else}
		<h1>{kiosk.t('guest.kiosk.offline.title')}</h1>
		<p>{kiosk.t('guest.kiosk.offline.body')}</p>
		<Button variant="secondary" onclick={() => kiosk.boot()}>{kiosk.t('guest.kiosk.retry')}</Button>
	{/if}
</section>
