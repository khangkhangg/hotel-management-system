<script lang="ts">
	import type { Line } from '../chart.ts';
	// Chart card with direct labels (COMPONENTS 3.15): each line is named at its end, no legend. Points are buttons,
	// so a keyboard or a finger reads a value without hover; the chosen point is written under the plot.
	type Props = { label: string; lines: Line[]; xLabels: string[]; format: (v: number) => string };
	let { label, lines, xLabels, format }: Props = $props();

	const W = 560, H = 200, left = 8, right = 150, top = 12, bottom = 28;
	let picked = $state<[string, number] | null>(null);

	const max = $derived(Math.max(1, ...lines.flatMap((l) => l.values)));
	const x = (i: number) => left + (xLabels.length < 2 ? 0 : (i * (W - left - right)) / (xLabels.length - 1));
	const y = (v: number) => top + (1 - v / max) * (H - top - bottom);
	const grid = $derived([0, 0.5, 1].map((f) => f * max));
	const stroke = (l: Line) => (l.tone === 'main' ? 'var(--color-ink)' : l.tone === 'brand' ? 'var(--brand)' : 'var(--color-text-muted)');
	const bold = (l: Line) => l.tone === 'main' || l.tone === 'brand';

	// Labels sit at the line ends; any two closer than 14 px are pushed apart so no name covers another.
	const ends = $derived.by(() => {
		const e = lines.map((l) => ({ l, y: y(l.values[l.values.length - 1] ?? 0) })).sort((a, b) => a.y - b.y);
		for (let i = 1; i < e.length; i++) if (e[i].y - e[i - 1].y < 14) e[i].y = e[i - 1].y + 14;
		return e;
	});
	const readout = $derived(picked ? lines.find((l) => l.id === picked![0]) : undefined);
</script>

<div class="chart">
	<svg viewBox="0 0 {W} {H}" width="100%" role="img" aria-label={label}>
		{#each grid as g}
			<line x1={left} x2={W - right} y1={y(g)} y2={y(g)} stroke="var(--color-divider)" />
		{/each}
		{#each lines as l (l.id)}
			<polyline
				fill="none"
				stroke={stroke(l)}
				stroke-width={bold(l) ? 2 : 1}
				stroke-dasharray={l.dashed ? '4 3' : undefined}
				points={l.values.map((v, i) => `${x(i)},${y(v)}`).join(' ')}
			/>
		{/each}
		{#each xLabels as t, i}
			<text x={x(i)} y={H - 8} text-anchor={i === 0 ? 'start' : i === xLabels.length - 1 ? 'end' : 'middle'} class="axis">{t}</text>
		{/each}
		{#each ends as e (e.l.id)}
			<text x={W - right + 8} y={e.y + 4} class="name" fill={stroke(e.l)} class:bold={bold(e.l)}>{e.l.label} {format(e.l.values[e.l.values.length - 1] ?? 0)}</text>
		{/each}
	</svg>
	<div class="points" role="group" aria-label={label}>
		{#each lines as l (l.id)}
			{#each l.values as v, i}
				<button type="button" class="point" class:on={picked?.[0] === l.id && picked[1] === i} onclick={() => (picked = [l.id, i])}>
					<span class="visually-hidden">{l.label}, {xLabels[i]}, {format(v)}</span>
				</button>
			{/each}
		{/each}
	</div>
	{#if readout && picked}
		<p class="readout" role="status">{readout.label}, {xLabels[picked[1]]}: {format(readout.values[picked[1]])}</p>
	{/if}
</div>

<style>
	.chart {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
	}
	svg {
		display: block;
		max-inline-size: 100%;
	}
	.axis {
		font: var(--font-caption);
		fill: var(--color-text-muted);
	}
	.name.bold {
		font-weight: var(--font-weight-semibold);
	}
	.name {
		font: var(--font-caption);
	}
	/* One row of small targets under the plot, so a point is reachable at touch size without crowding the lines. */
	.points {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1);
	}
	.point {
		inline-size: var(--control-height-compact);
		block-size: var(--control-height-compact);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
		cursor: pointer;
	}
	.point.on {
		background: var(--color-ink);
	}
	.point:focus-visible {
		outline: var(--border-width-strong) solid var(--color-focus);
	}
	.readout {
		margin: 0;
		font: var(--font-caption);
		color: var(--color-text-muted);
	}
</style>
