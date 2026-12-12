<script lang="ts">
	import { t } from '#lib/i18n.ts';
	// What a list looks like while it loads: bars in the shape of the screen to come (a list, a table, a form or cards), so nothing jumps when the data arrives.
	let { rows = 3, shape = 'rows' }: { rows?: number; shape?: 'rows' | 'table' | 'form' | 'cards' } = $props();
	const n = $derived(Array.from({ length: rows }, (_, i) => i));
</script>

<div class="skeleton {shape}" data-shape={shape} aria-busy="true">
	<span class="visually-hidden">{t('shell.loading')}</span>
	{#if shape === 'table'}
		<div class="line head" aria-hidden="true">{#each [0, 1, 2, 3] as c (c)}<span class="bar cell"></span>{/each}</div>
		{#each n as i (i)}<div class="line" aria-hidden="true">{#each [0, 1, 2, 3] as c (c)}<span class="bar cell"></span>{/each}</div>{/each}
	{:else if shape === 'form'}
		{#each n as i (i)}<div class="field" aria-hidden="true"><span class="bar label"></span><span class="bar control"></span></div>{/each}
	{:else if shape === 'cards'}
		{#each n as i (i)}<span class="bar card" aria-hidden="true"></span>{/each}
	{:else}
		{#each n as i (i)}<span class="bar" aria-hidden="true"></span>{/each}
	{/if}
</div>

<style>
	.skeleton {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
	}
	.cards {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(var(--hovercard-width), 1fr));
		gap: var(--gap-group);
	}
	.line {
		display: grid;
		grid-template-columns: 2fr 1fr 1fr 1fr;
		gap: var(--gap-related);
	}
	.head .bar {
		block-size: var(--space-4);
	}
	.field {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
		max-inline-size: var(--form-width);
	}
	.label {
		inline-size: 30%;
		block-size: var(--space-4);
	}
	.card {
		block-size: calc(var(--row-height) * 2);
		border-radius: var(--radius-card);
	}
	.bar {
		display: block;
		block-size: var(--row-height);
		border-radius: var(--radius-control);
		background: var(--color-surface-muted);
		animation: pulse var(--duration-skeleton) var(--ease-standard) infinite alternate;
	}
	.field .control {
		block-size: var(--control-height);
	}

	@keyframes pulse {
		from {
			opacity: 1;
		}
		to {
			opacity: 0.5;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.bar {
			animation: none;
		}
	}
</style>
