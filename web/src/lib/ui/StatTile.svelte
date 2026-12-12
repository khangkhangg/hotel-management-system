<script lang="ts">
	import { t } from '#lib/i18n.ts';
	type Props = { label: string; value: string; unit?: string; note?: string; title?: string; tone?: 'plain' | 'up' | 'down'; loading?: boolean };
	let { label, value, unit = '', note = '', title, tone = 'plain', loading = false }: Props = $props();
</script>

<div class="tile" {title}>
	<div class="label" data-line>{label}</div>
	{#if loading}
		<div class="value" data-line aria-busy="true"><span class="visually-hidden">{t('shell.loading')}</span><span class="placeholder" aria-hidden="true"></span></div>
	{:else}
		<div class="value" data-line><span class="figure" style="--chars: {value.length + unit.length}">{value}<span class="unit">{unit}</span></span></div>
		{#if note}<div class="note {tone}" data-line>{note}</div>{/if}
	{/if}
</div>

<style>
	.tile {
		box-sizing: border-box;
		block-size: 100%;
		display: flex;
		flex-direction: column;
		gap: var(--gap-tight);
		padding: var(--pad-card);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		background: var(--color-surface);
		color: var(--color-text);
	}
	.label {
		font: var(--font-body);
		color: var(--color-text-muted);
	}
	.value {
		font: var(--font-display);
		font-variant-numeric: tabular-nums;
		container-type: inline-size;
	}
	/* A long figure shrinks to its card; 0.58 is a little over the average glyph width in em. */
	.figure {
		font-size: min(var(--font-size-xl), calc(100cqi / (var(--chars) * 0.58)));
		white-space: nowrap;
	}
	.placeholder {
		display: inline-block;
		inline-size: 40%;
		block-size: var(--font-size-xl);
		border-radius: var(--radius-control);
		background: var(--color-surface-muted);
	}
	.unit {
		color: var(--color-text-muted);
	}
	.note {
		font: var(--font-label);
		color: var(--color-text-muted);
	}
	.up { color: var(--color-trend-up); }
	.down { color: var(--color-trend-down); }
</style>
