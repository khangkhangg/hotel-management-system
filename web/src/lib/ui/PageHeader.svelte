<script lang="ts">
	import type { Snippet } from 'svelte';
	import { t } from '#lib/i18n.ts';

	type Props = { title: string; note?: string; secondary?: Snippet; primary?: Snippet };
	let { title, note, secondary, primary }: Props = $props();
	let open = $state(false);
	let clamped = $state(false);
	let noteEl = $state<HTMLElement>();
	// A phone shows two lines of the description; the button appears only when the text is longer.
	const measure = () => {
		if (noteEl && !open) clamped = noteEl.scrollHeight > noteEl.clientHeight + 1;
	};
	$effect(() => {
		note;
		measure();
	});
</script>

<svelte:window onresize={measure} />

<header class="page-header">
	<div class="text">
		<h1>{title}</h1>
		{#if note}
			<div class="note" class:cut={!open} bind:this={noteEl}>{note}</div>
			{#if clamped || open}<button type="button" class="more" aria-expanded={open} onclick={() => (open = !open)}>{open ? t('common.showLess') : t('common.showMore')}</button>{/if}
		{/if}
	</div>
	<div class="actions">
		{#if secondary}{@render secondary()}{/if}
		{#if primary}{@render primary()}{/if}
	</div>
</header>

<style>
	.page-header {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--gap-group);
		color: var(--color-text);
	}
	.text {
		flex: 1 1 var(--hovercard-width);
		min-inline-size: 0;
	}
	h1 {
		margin: 0;
		font: var(--font-heading);
	}
	.note {
		font: var(--font-body);
		color: var(--color-text-muted);
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--gap-related);
	}
	.cut {
		display: -webkit-box;
		-webkit-box-orient: vertical;
		-webkit-line-clamp: 2;
		line-clamp: 2;
		overflow: hidden;
	}
	.more {
		min-block-size: var(--control-height);
		padding: 0;
		border: 0;
		background: none;
		font: var(--font-label);
		color: var(--color-text);
		text-decoration: underline;
		cursor: pointer;
	}
	@media (min-width: 1024px) {
		.cut {
			display: block;
		}
	}
</style>
