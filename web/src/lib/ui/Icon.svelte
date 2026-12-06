<script module lang="ts">
	import Ellipsis from '@lucide/svelte/icons/ellipsis';
	import Copy from '@lucide/svelte/icons/copy';
	import Mail from '@lucide/svelte/icons/mail';
	import MapPin from '@lucide/svelte/icons/map-pin';
	import Phone from '@lucide/svelte/icons/phone';
	import { hairline } from './icons/hairline';

	// Hairline UI draws every icon; "more" has no horizontal ellipsis there, so it stays lucide.
	const lucide = { copy: Copy, more: Ellipsis, pin: MapPin, phone: Phone, mail: Mail } as const;
	const names = [...Object.keys(hairline), ...Object.keys(lucide)] as const;

	export type IconName =
		| 'calendar' | 'arrivals' | 'today' | 'guests' | 'card' | 'moon' | 'grid' | 'tag' | 'link'
		| 'list' | 'users' | 'chart' | 'utensils' | 'basket' | 'logout' | 'activity' | 'file'
		| 'globe' | 'shield' | 'bed' | 'alert' | 'box' | 'panel' | 'clock' | 'plus' | 'search'
		| 'copy' | 'swap' | 'check' | 'bell' | 'close' | 'more' | 'chat' | 'left' | 'right' | 'up' | 'down'
		| 'minus' | 'offline' | 'dashboard' | 'building' | 'door' | 'coffee' | 'chef' | 'key'
		| 'pin' | 'phone' | 'mail' | 'inbox' | 'star' | 'flag' | 'gift' | 'lostfound' | 'tablet' | 'settings';
	export const iconNames = names as unknown as IconName[];
</script>

<script lang="ts">
	let { name }: { name: IconName } = $props();
	const Glyph = $derived(name in lucide ? lucide[name as keyof typeof lucide] : null);
</script>

<span class="icon">
	{#if Glyph}
		<Glyph aria-hidden="true" />
	{:else}
		<svg viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">{@html hairline[name]}</svg>
	{/if}
</span>

<style>
	.icon {
		display: inline-flex;
		flex: 0 0 auto;
	}
	.icon :global(svg) {
		inline-size: var(--icon-size);
		block-size: var(--icon-size);
		stroke-width: var(--icon-stroke);
	}
</style>
