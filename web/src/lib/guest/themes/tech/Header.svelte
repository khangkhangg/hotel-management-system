<script lang="ts">
	import Icon from '#lib/ui/Icon.svelte';
	import GuestHeader from '../../parts/GuestHeader.svelte';
	import type { Booking } from '../../booking.svelte.ts';
	import Mark from './Mark.svelte';

	// On the home screen the hero line is the h1, so the name here is only a link.
	let { b, home = false }: { b: Booking; home?: boolean } = $props();
	const phone = $derived(b.info.legal.phone);
</script>

{#snippet logo()}<Mark {b} /><span class="name">{b.info.name}</span>{/snippet}

<GuestHeader {b}>
	{#snippet brand()}
		{#if home}
			<a class="brand" href="/book/{b.slug}">{@render logo()}</a>
		{:else}
			<h1 class="brand">{@render logo()}</h1>
		{/if}
	{/snippet}
	{#snippet links()}
		<span class="space"></span>
		{#if home}
			<a class="jump" href="#rooms">{b.t('guest.rooms')}</a>
			<a class="jump" href="#arrive">{b.t('guest.arrive')}</a>
		{/if}
		<details class="menu">
			<summary><Icon name="list" /><span class="mtext">&nbsp;{b.t('guest.menu')}</span></summary>
			<div>
				{#if home}
					<a href="#rooms">{b.t('guest.rooms')}</a>
					<a href="#arrive">{b.t('guest.arrive')}</a>
				{/if}
				<a href="/book/{b.slug}/manage">{b.t('guest.manage')}</a>
				{#if phone}<a href="tel:{phone.replace(/[^+\d]/g, '')}">{b.t('guest.call')}</a>{/if}
			</div>
		</details>
	{/snippet}
</GuestHeader>

<style>
	.brand {
		display: flex;
		align-items: center;
		gap: 12px;
		flex: 1 1 120px;
		min-inline-size: 0;
		min-block-size: var(--control-height);
		margin: 0;
		color: var(--color-text);
		font: 500 16px / 20px var(--tech-sans);
		text-decoration: none;
	}
	.name {
		min-inline-size: 0;
		overflow-wrap: normal;
		hyphens: manual;
	}
	.space {
		flex: 0;
	}
	a.jump {
		display: none;
		align-items: center;
		justify-content: center;
		min-inline-size: var(--control-height);
		min-block-size: var(--control-height);
		color: var(--color-text);
		font: 500 14px / 20px var(--tech-sans);
		padding-inline: 12px;
		text-decoration: none;
	}
	.menu {
		position: relative;
		order: 2;
	}
	summary {
		display: flex;
		align-items: center;
		justify-content: center;
		min-inline-size: var(--control-height);
		padding-inline: 12px;
		block-size: var(--control-height);
		border-radius: 12px;
		background: var(--palette-surface-muted);
		color: var(--color-text);
		list-style: none;
		cursor: pointer;
	}
	summary::-webkit-details-marker {
		display: none;
	}
	.menu > div {
		position: absolute;
		z-index: 5;
		inset-block-start: 52px;
		inset-inline-end: 0;
		display: flex;
		flex-direction: column;
		min-inline-size: 200px;
		padding: 8px;
		border: 1px solid var(--palette-border);
		border-radius: 12px;
		background: var(--palette-surface);
	}
	.menu a {
		display: flex;
		align-items: center;
		min-block-size: var(--control-height);
		padding-inline: 12px;
		color: var(--color-text);
		text-decoration: none;
	}
	@media (min-width: 1024px) {
		a.jump {
			display: inline-flex;
		}
		.menu {
			display: none;
		}
	}
	:global(:root[data-theme='tech'] [data-part='header']) {
		padding-block: 2px;
	}
	/* On a phone the menu is an icon and the language box is short, so the name gets the row. */
	@media (max-width: 479px) {
		.brand {
			gap: 8px;
			font-size: 14px;
			line-height: 18px;
		}
		.mtext {
			position: absolute;
			inline-size: var(--size-hidden);
			block-size: var(--size-hidden);
			overflow: hidden;
			clip-path: inset(50%);
		}
		summary {
			inline-size: 44px;
			padding-inline: 0;
		}
		:global([data-part='header'] select) {
			inline-size: 96px;
			padding-inline: 4px 0;
			min-inline-size: 0;
		}
	}
</style>
