<script lang="ts">
	import Button from '#lib/ui/Button.svelte';
	import type { Kiosk } from './kiosk.svelte.ts';

	let { kiosk, name }: { kiosk: Kiosk; name: string } = $props();
	const t = (key: string) => kiosk.t(key);
	const stepNames = ['guest.kiosk.step.booking', 'guest.kiosk.step.guests', 'guest.kiosk.step.sign', 'guest.kiosk.step.finish'];
	// Welcome is step 1 and Find and Confirm are step 2 and 3 of 7, which the 4 named steps group.
	const current = $derived(kiosk.step <= 3 ? 0 : kiosk.step === 4 ? 1 : kiosk.step === 5 ? 2 : 3);
</script>

<header data-part="header">
	<div data-part="brand"><span data-part="mark" aria-hidden="true">{name.slice(0, 1)}</span><span>{name}</span></div>
	{#if kiosk.step > 1}
		<ol data-part="steps" aria-label={t('guest.kiosk.step.label')}>
			{#each stepNames as key, i (key)}
				<li aria-current={i === current ? 'step' : undefined} data-done={i < current ? '' : undefined}>{t(key)}</li>
			{/each}
		</ol>
	{/if}
	<div data-part="header-actions">
		{#if kiosk.showsHelp}<Button variant="secondary" icon="alert" onclick={() => kiosk.help()}>{t('guest.kiosk.helpButton')}</Button>{/if}
	</div>
</header>
