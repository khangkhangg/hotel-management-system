<script lang="ts">
	import type { Line } from '../chart.ts';
	import { locale } from '#lib/i18n.ts';
	// Chart card with direct labels (COMPONENTS 3.15): each line is named at its end, no legend. Points are buttons,
	// so a keyboard or a finger reads a value without hover; the chosen point is written under the plot.
	type Props = { label: string; lines: Line[]; xLabels: string[]; format: (v: number) => string };
	let { label, lines, xLabels, format }: Props = $props();

	let box = $state(0); // shortcut: drawn at the real width so text keeps its size, not scaled down on a phone
	const H = 240, left = 8, top = 12, bottom = 28;
	const W = $derived(Math.max(box, 280)), right = $derived(Math.min(190, Math.round(W * 0.42)));
	let picked = $state<[string, number] | null>(null);

	const max = $derived(Math.max(1, ...lines.flatMap((l) => l.values)));
	const x = (i: number) => left + (xLabels.length < 2 ? 0 : (i * (W - left - right)) / (xLabels.length - 1));
	const y = (v: number) => top + (1 - v / max) * (H - top - bottom);
	// short forms (1.5M) only on the axis; the full amount is in the tooltip
	const short = (v: number) => new Intl.NumberFormat(locale, { notation: 'compact', maximumFractionDigits: 1 }).format(v);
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

<div class="chart" bind:clientWidth={box}>
	<svg viewBox="0 0 {W} {H}" width="100%" role="group" aria-label={label}>
		{#each [max, 0] as v}<text class="yaxis" x={left + 4} y={y(v) + (v === 0 ? -4 : -2)}>{short(v)}<title>{format(v)}</title></text>{/each}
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
			{#if i === 0 || i === xLabels.length - 1 || (W - left - right) / (xLabels.length - 1) > 14 * Math.max(...xLabels.map((l) => l.length))}<text x={x(i)} y={H - 8} text-anchor={i === 0 ? 'start' : i === xLabels.length - 1 ? 'end' : 'middle'} class="axis">{t}</text>{/if}
		{/each}
		{#each lines as l (l.id)}
			{#each l.values as v, i}
				<!-- a point is a button with a 24 px target around a small dot -->
				<g class="point" class:on={picked?.[0] === l.id && picked[1] === i}>
					<circle class="hit" role="button" tabindex="0" aria-label="{l.label}, {xLabels[i]}, {format(v)}" cx={x(i)} cy={y(v)} r="23" fill="transparent" onclick={() => (picked = [l.id, i])} onkeydown={(e) => (e.key === 'Enter' || e.key === ' ') && (picked = [l.id, i])} />
					<circle cx={x(i)} cy={y(v)} r="3" class="dot" stroke={stroke(l)} pointer-events="none" />
				</g>
			{/each}
		{/each}
		{#each ends as e (e.l.id)}
			<text x={W - right + 8} y={e.y + 4} class="name" fill={stroke(e.l)} class:bold={bold(e.l)}>{e.l.label} {format(e.l.values[e.l.values.length - 1] ?? 0)}</text>
		{/each}
	</svg>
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
	.axis,
	.yaxis {
		font: var(--font-caption);
		fill: var(--color-text-muted);
	}
	.name.bold {
		font-weight: var(--font-weight-semibold);
	}
	.name {
		font: var(--font-caption);
	}
	.point {
		cursor: pointer;
	}
	.dot {
		fill: var(--color-surface);
	}
	.point.on .dot {
		fill: var(--color-ink);
	}
	.hit {
		cursor: pointer;
	}
	.hit:focus-visible {
		outline: var(--border-width-strong) solid var(--color-focus);
	}
	.readout {
		margin: 0;
		font: var(--font-caption);
		color: var(--color-text-muted);
	}
</style>
