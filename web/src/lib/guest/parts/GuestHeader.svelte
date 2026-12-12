<script lang="ts">
	import type { Snippet } from 'svelte';
	import Button from '#lib/ui/Button.svelte';
	import type { Booking } from '../booking.svelte.ts';
	import { offered } from '../locale.ts';
	import Logo from './Logo.svelte';
	import { headerHeight } from './headerHeight.ts';

	let { b, brand, links, actions, noManage = false, compact = false }: { b: Booking; brand?: Snippet; links?: Snippet; actions?: Snippet; noManage?: boolean; compact?: boolean } = $props();
</script>

<header data-part="header" class:long={b.info.name.length > 24} use:headerHeight>
	{#if brand}
		{@render brand()}
	{:else}
		<h1 class:compact>{#if !compact}<Logo {b} />{/if}{b.info.name}</h1>
	{/if}
	{@render links?.()}
	<div class="actions">
		{#if actions}
			{@render actions()}
		{:else}
			{#if !noManage}<Button variant="quiet" href={`/book/${b.slug}/manage`}>{b.t('guest.manage')}</Button>{/if}
			{#if offered().length > 1}
				<label>
					<span class="visually-hidden">{b.t('guest.language')}</span>
					<select value={b.locale} onchange={(e) => b.pickLanguage(e.currentTarget.value)}>
						{#each offered() as l (l.code)}<option value={l.code} lang={l.code}>{l.name}</option>{/each}
					</select>
				</label>
			{/if}
		{/if}
	</div>
</header>

<style>
	header {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		align-items: center;
		gap: var(--gap-related);
		/* The header lines up with the page column below it on a wide screen. */
		padding: var(--space-4) max(var(--space-4), calc((100% - var(--page-width)) / 2 + var(--space-4)));
		border-block-end: var(--border-width) solid var(--color-border);
		background: var(--color-surface);
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--gap-related);
	}
	h1 {
		display: flex;
		flex: 1 1 calc(var(--control-height) * 4);
		min-inline-size: 0;
		overflow-wrap: anywhere;
		align-items: center;
		gap: var(--space-2);
	}
	select {
		min-block-size: var(--control-height);
		padding-inline: var(--space-3);
		border: var(--border-width) solid var(--color-border-input);
		border-radius: var(--radius-control);
		background: var(--color-surface);
		color: var(--color-text);
		font: var(--font-input);
	}
	h1.compact { display: block; overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
</style>
