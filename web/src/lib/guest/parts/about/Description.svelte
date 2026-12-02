<script lang="ts">
	import type { Booking } from '../../booking.svelte.ts';

	let { b }: { b: Booking } = $props();
</script>

{#if b.siteText('tagline')}
	<p class="lead" dir="auto">{b.siteText('tagline')}</p>
	{#if b.note('tagline')}<p class="muted">{b.note('tagline')}</p>{/if}
{/if}
{#if b.siteText('description')}
	<h2>{b.t('guest.about')}</h2>
	<p class="text" dir="auto">{b.siteText('description')}</p>
	{#if b.note('description')}<p class="muted">{b.note('description')}</p>{/if}
{/if}

<style>
	.lead {
		font: var(--font-heading);
		color: var(--color-text-muted);
	}
</style>
