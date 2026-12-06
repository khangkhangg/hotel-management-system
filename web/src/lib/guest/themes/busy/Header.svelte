<script lang="ts">
	import GuestHeader from '../../parts/GuestHeader.svelte';
	import type { Booking } from '../../booking.svelte.ts';
	import Crest from './Crest.svelte';

	// On the home screen the name on the photo is the h1, so the crest is only a link there.
	let { b, title = false }: { b: Booking; title?: boolean } = $props();
	const phone = $derived(b.info.legal.phone);
</script>

<GuestHeader {b}>
	{#snippet brand()}
		{#if title}
			<h1 class="crest-link"><Crest {b} size={38} /><span class="visually-hidden">{b.info.name}</span></h1>
		{:else}
			<a class="crest-link" href="/book/{b.slug}" aria-label={b.info.name}><Crest {b} size={38} /></a>
		{/if}
	{/snippet}
	{#snippet links()}
		{#if phone && !title}
			<span class="tools"><a href="tel:{phone.replace(/[^+\d]/g, '')}"><bdi dir="ltr">{phone}</bdi></a></span>
		{/if}
	{/snippet}
</GuestHeader>

<style>
	h1 {
		display: flex;
		margin: 0;
		color: var(--busy-lagoon);
	}
	a.crest-link {
		display: flex;
		justify-content: center;
		min-inline-size: var(--control-height);
		color: inherit;
		text-decoration: none;
	}
	.tools {
		display: none;
	}
	.tools a {
		display: inline-flex;
		align-items: center;
		min-block-size: var(--control-height);
		color: inherit;
		font: var(--font-label);
		text-decoration: none;
	}
	.visually-hidden {
		position: absolute;
		inline-size: var(--size-hidden);
		block-size: var(--size-hidden);
		overflow: hidden;
		clip-path: inset(50%);
		white-space: nowrap;
	}
	@media (min-width: 640px) {
		.tools {
			display: block;
		}
	}
</style>
