<script lang="ts">
	import type { Booking } from '../../booking.svelte.ts';

	let { b }: { b: Booking } = $props();
</script>

{#if b.siteText('tagline')}
	<p class="lead" dir="auto">{b.siteText('tagline')}</p>
	{#if b.machine('tagline')}<p class="muted">{b.t('guest.machine')}</p>{/if}
{/if}
{#if b.siteText('description')}
	<h2>{b.t('guest.about')}</h2>
	<p class="text" dir="auto">{b.siteText('description')}</p>
	{#if b.machine('description')}<p class="muted">{b.t('guest.machine')}</p>{:else if b.untranslated('description')}<p class="muted">{b.t('guest.notTranslated')}</p>{/if}
{/if}

<style>
	.lead {
		font: var(--font-heading);
		color: var(--color-text-muted);
	}
</style>
