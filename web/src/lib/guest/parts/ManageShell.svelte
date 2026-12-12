<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { Booking } from '../booking.svelte.ts';
	import GuestFooter from '../GuestFooter.svelte';
	import { page } from '$app/state';
	import { themeFor } from '../themes/index.ts';
	import BusyHeader from '../themes/busy/Header.svelte';
	import TechHeader from '../themes/tech/Header.svelte';
	import RetreatTop from '../themes/retreat/Top.svelte';
	import GuestHeader from './GuestHeader.svelte';

	// The manage page wears the same header, footer and theme tokens as the booking page, in whichever of the seven themes the hotel chose.
	let { b, children }: { b: Booking; children: Snippet } = $props();
	const name = $derived(themeFor((page.url.searchParams.get('preview') === '1' ? page.url.searchParams.get('theme') : null) ?? b.info.site.theme).name);
</script>

<div data-guest={name}>
	<a class="skip" href="#main">{b.t('guest.skip')}</a>
	{#if name === 'busy'}<BusyHeader {b} title />
	{:else if name === 'tech'}<TechHeader {b} />
	{:else if name === 'retreat'}<RetreatTop {b} />
	{:else}<GuestHeader {b} noManage compact />{/if}
	{@render children()}
	<GuestFooter legal={b.info.legal} slug={b.slug} t={b.t} />
</div>
