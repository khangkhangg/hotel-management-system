<script lang="ts">
	import Button from '#lib/ui/Button.svelte';
	import type { Booking } from '../booking.svelte.ts';

	let { b }: { b: Booking } = $props();
	const monthly = $derived(b.current?.monthly);
	// The bar goes while a text field has focus, so the keyboard never covers the form.
	const typing = (el: Element | null) => !!el?.matches('textarea, input:not([type="checkbox"], [type="radio"], [type="button"], [type="submit"])');
	let hidden = $state(false);
	let height = $state(0);
	// A focused control scrolls clear of the bar, whatever height the bar has (it wraps on a narrow phone).
	$effect(() => {
		document.documentElement.style.scrollPaddingBlockEnd = height ? `${height}px` : '';
		return () => document.documentElement.style.removeProperty('scroll-padding-block-end');
	});
</script>

<svelte:window onfocusin={(e) => (hidden = typing(e.target as Element))} onfocusout={(e) => (hidden = typing(e.relatedTarget as Element | null))} />

{#if b.current && !hidden}
	<section class="bar" data-part="confirm-bar" bind:offsetHeight={height} aria-label={b.t('guest.total')}>
		<p class="what">
			{#if monthly}{b.t('monthly.bar', { amount: b.money(monthly.today), deposit: b.money(monthly.deposit) })}
			{:else}{b.t('guest.total')}: <strong><bdi>{b.money(b.current.total)}</bdi></strong>{/if}
			{#if b.why}<span class="missing">{b.why}</span>{/if}
		</p>
		<Button type="submit" form="guest-form" disabled={b.busy || !!b.missing || b.preview}>{monthly ? b.t('monthly.confirm') : b.kind === 'card' ? b.t('guest.payNow') : b.t('guest.confirm')}</Button>
	</section>
{/if}

<style>
	.bar {
		position: sticky;
		inset-block-end: 0;
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: var(--gap-related);
		padding: var(--space-3);
		background: var(--color-surface);
		border-block-start: var(--border-width) solid var(--color-border);
		font: var(--font-body);
	}
	.what {
		margin: 0;
	}
	.missing {
		display: block;
		color: var(--color-text-muted);
	}
</style>
