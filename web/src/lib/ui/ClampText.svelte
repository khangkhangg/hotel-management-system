<script lang="ts">
	import { t } from '#lib/i18n.ts';

	let { text, lines = 3 }: { text: string; lines?: number } = $props();
	let open = $state(false);
	// shortcut: judged by length, not by measuring the box; replace if a clamp is ever needed for narrow columns of short text
	const long = $derived(text.length > 160);
</script>

<span class="clamp" class:cut={long && !open} style:--lines={lines}>{text}</span>
{#if long}<button type="button" class="more" aria-expanded={open} onclick={() => (open = !open)}>{open ? t('common.showLess') : t('common.showMore')}</button>{/if}

<style>
	.clamp {
		overflow-wrap: anywhere;
		white-space: pre-line;
	}
	.cut {
		display: -webkit-box;
		-webkit-box-orient: vertical;
		-webkit-line-clamp: var(--lines);
		line-clamp: var(--lines);
		overflow: hidden;
	}
	.more {
		display: block;
		min-block-size: var(--control-height);
		padding: 0;
		border: 0;
		background: none;
		font: var(--font-label);
		color: var(--color-link, var(--color-text));
		text-decoration: underline;
		cursor: pointer;
	}
</style>
