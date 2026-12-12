<script lang="ts">
	import { locale, t } from '#lib/i18n.ts';

	type Pt = { label: string; value: number; partial?: boolean };
	type Fc = { label: string; value: number; low: number; high: number; all?: number; note?: string };
	type Props = {
		points: Pt[];
		forecast?: Fc[];
		expected?: number;
		lastYear?: (number | null)[];
		format: (v: number) => string;
		label: string;
		picked?: string;
		onpick: (key: string) => void;
	};
	let { points, forecast = [], expected, lastYear = [], format, label, picked = '', onpick }: Props = $props();

	// The drawing is as wide as its box, so the text keeps its size on a phone. Numbers here are screen pixels.
	let width = $state(640);
	const W = $derived(width);
	const H = $derived(width < 640 ? 200 : 240);
	
	const right = $derived(forecast.length ? (width < 640 ? 132 : 164) : 24);
	// Each holiday name gets its own row under "Today", so names never print over each other.
	const noted = $derived(width >= 640 ? forecast.flatMap((f, i) => (f.note ? [i] : [])) : []);
	const top = $derived(28 + noted.length * 20);
	const bottom = 40;
	const n = $derived(points.length + forecast.length);
	// A name needs about 34 pixels; when the points are closer than that, only every second, third... name is drawn.
	// width of the longest name plus a gap, so "Tháng 12" never runs into "Tháng 3"
	const gap = $derived(Math.max(34, 7 * Math.max(0, ...points.map((p) => p.label.length), ...forecast.map((f) => f.label.length)) + 8));
	const left = $derived(Math.max(12, Math.ceil(gap / 2) - 4)); // half a name, so the first one stays in the card
	const every = $derived(Math.max(1, Math.ceil(gap / ((width - left - right) / Math.max(1, n - 1)))));
	// A tap anywhere on the plot picks the nearest point: 15 points are closer than a finger.
	function tap(e: MouseEvent) {
		const px = e.clientX - (e.currentTarget as SVGRectElement).getBoundingClientRect().left;
		let best = 0;
		for (let i = 1; i < n; i++) if (Math.abs(x(i) - px) < Math.abs(x(best) - px)) best = i;
		onpick(best < points.length ? `a${best}` : `f${best - points.length}`);
	}
	const x = (i: number) => left + (n <= 1 ? 0 : (i * (W - left - right)) / (n - 1));
	const values = $derived([
		...points.map((p) => p.value),
		...(expected ? [expected] : []),
		...forecast.flatMap((f) => [f.low, f.high, f.all ?? f.value]),
		...lastYear.filter((v): v is number => v !== null)
	]);
	const lo = $derived(Math.min(...values) * 0.9);
	const hi = $derived(Math.max(...values) * 1.04);
	const y = (v: number) => H - bottom - ((v - lo) / (hi - lo || 1)) * (H - top - bottom);
	const line = (vs: (number | null)[], from = 0) =>
		vs.map((v, i) => (v === null ? '' : `${i === 0 || vs[i - 1] === null ? 'M' : 'L'}${x(i + from).toFixed(1)},${y(v).toFixed(1)}`)).join(' ');
	const last = $derived(points.length - 1);
	// short forms (1.5M) only on the axis; the full amount is in the title
	const short = (v: number) => new Intl.NumberFormat(locale, { notation: 'compact', maximumFractionDigits: 1 }).format(v);
	const ends = $derived(points.length ? [Math.max(...points.map((p) => p.value)), Math.min(...points.map((p) => p.value))] : []);
	const todayX = $derived(x(last));
	// the part-way point is drawn separately, with a short step to where it should end
	const solid = $derived(points.map((p) => (p.partial ? null : p.value)));
	const partial = $derived(points[last]?.partial ? points[last] : null);
	const band = $derived(
		forecast.length
			? `${forecast.map((f, i) => `${i ? 'L' : 'M'}${x(points.length + i).toFixed(1)},${y(f.high).toFixed(1)}`).join(' ')} ${[...forecast].reverse().map((f, i) => `L${x(n - 1 - i).toFixed(1)},${y(f.low).toFixed(1)}`).join(' ')} Z`
			: ''
	);
	const endY = $derived.by(() => {
		const f = forecast[forecast.length - 1];
		if (!f) return { a: 0, b: 0 };
		const a = y(f.value);
		const b = f.all !== undefined ? y(f.all) : a;
		// the two labels keep at least 34 pixels apart so neither covers the other
		return b < a ? { a: Math.max(a, b + 34), b } : { a, b: Math.max(b, a + 34) };
	});
	const hasAll = $derived(forecast.length > 0 && forecast.every((f) => f.all !== undefined));
</script>

<div class="chart" bind:clientWidth={width}>
	<svg width={W} height={H} role="group" aria-label={label}>
		{#if band}<path class="band" d={band}><title>{t('forecast.range')}</title></path>{/if}
		{#each ends as v, k (k)}{#if k === 0 || v !== ends[0]}<text class="small axis" x={left + 4} y={y(v) + (k === 0 ? -6 : 14)}>{short(v)}<title>{format(v)}</title></text>{/if}{/each}
	{#if lastYear.length}<path class="ly" d={line(lastYear)} />{/if}
		<path class="actual" d={line(solid)} />
		{#if partial && expected}
			<path class="forecast" d="M{x(last).toFixed(1)},{y(partial.value).toFixed(1)} L{x(last).toFixed(1)},{y(expected).toFixed(1)}" />
			<circle class="expected" cx={x(last)} cy={y(expected)} r="3" />
		{/if}
		{#if forecast.length}
			<path class="forecast" d="M{x(last).toFixed(1)},{y(expected ?? points[last].value).toFixed(1)} {forecast.map((f, i) => `L${x(points.length + i).toFixed(1)},${y(f.value).toFixed(1)}`).join(' ')}" />
			{#if hasAll}
				<path class="forecast accept" d="M{x(last).toFixed(1)},{y(expected ?? points[last].value).toFixed(1)} {forecast.map((f, i) => `L${x(points.length + i).toFixed(1)},${y(f.all ?? f.value).toFixed(1)}`).join(' ')}" />
			{/if}
			<line class="today" x1={todayX} x2={todayX} y1={18} y2={H - bottom} />
			<text class="small" x={todayX + 4} y={12}>{t('forecast.today')}</text>
			{@const f = forecast[forecast.length - 1]}
			<text class="end" x={x(n - 1) + 8} y={endY.a - 2}>{t('forecast.endForecast')}<tspan x={x(n - 1) + 8} dy="1.2em">{format(f.value)}</tspan></text>
			{#if hasAll && f.all !== undefined}<text class="end" x={x(n - 1) + 8} y={endY.b - 2}>{t('forecast.endAll')}<tspan x={x(n - 1) + 8} dy="1.2em">{format(f.all)}</tspan></text>{/if}
			{#each forecast as fc, i (i)}
				{#if noted.includes(i)}<text class="small" x={x(points.length + i)} y={32 + noted.indexOf(i) * 20} text-anchor="middle">{fc.note}</text>{/if}
			{/each}
		{/if}
		<!-- under the point buttons, so a point is still hit exactly and a tap elsewhere picks the nearest -->
		<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
		<rect x="0" y="0" width={W} height={H} fill="transparent" onclick={tap} />
		{#each points as p, i (i)}
			{#if i % every === 0}<text class="small" x={x(i)} y={H - 8} text-anchor="middle">{p.label}</text>{/if}
			<circle class="hit" cx={x(i)} cy={y(p.value)} r="12" role="button" tabindex="0" aria-label="{p.label} {format(p.value)}" onclick={() => onpick(`a${i}`)} onkeydown={(e) => (e.key === 'Enter' || e.key === ' ') && (e.preventDefault(), onpick(`a${i}`))}><title>{`${p.label} ${format(p.value)}`}</title></circle>
			<circle class="dot" class:picked={picked === `a${i}`} cx={x(i)} cy={y(p.value)} r={p.partial ? 5 : 4} pointer-events="none" />
		{/each}
		{#each forecast as fc, i (i)}
			{#if (points.length + i) % every === 0}<text class="small" x={x(points.length + i)} y={H - 8} text-anchor="middle">{fc.label}</text>{/if}
			<circle class="hit" cx={x(points.length + i)} cy={y(fc.value)} r="12" role="button" tabindex="0" aria-label="{fc.label} {t('forecast.forecastWord')} {format(fc.value)}" onclick={() => onpick(`f${i}`)} onkeydown={(e) => (e.key === 'Enter' || e.key === ' ') && (e.preventDefault(), onpick(`f${i}`))}><title>{`${fc.label} ${t('forecast.forecastWord')} ${format(fc.value)}`}</title></circle>
			<circle class="dot ghost" class:picked={picked === `f${i}`} cx={x(points.length + i)} cy={y(fc.value)} r="4" pointer-events="none" />
		{/each}
		</svg>
	{#if lastYear.length}<p class="key"><span class="swatch actual"></span>{t('forecast.thisYear')} <span class="swatch ly"></span>{t('forecast.lastYear')}</p>{/if}
</div>

<style>
	.chart {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
	}
	svg {
		display: block;
		overflow: visible;
	}
	path {
		fill: none;
		stroke-width: var(--border-width-strong);
		stroke-linejoin: round;
	}
	.actual {
		stroke: var(--color-action);
	}
	.ly {
		stroke: var(--color-text-muted);
		opacity: 0.5;
	}
	.forecast {
		stroke: var(--color-text-muted);
		stroke-dasharray: 6 4;
	}
	.forecast.accept {
		opacity: 0.6;
	}
	.band {
		fill: var(--color-surface-sunken);
		stroke: none;
	}
	.today {
		stroke: var(--color-border-input);
		stroke-width: var(--border-width);
	}
	.hit {
		fill: transparent;
		cursor: pointer;
	}
	.hit:focus-visible {
		outline: var(--border-width-strong) solid var(--color-focus);
		outline-offset: var(--space-1);
	}
	.dot {
		fill: var(--color-action);
		stroke: var(--color-surface);
		stroke-width: var(--border-width-strong);
		cursor: pointer;
	}
	.dot.ghost,
	.expected {
		fill: var(--color-surface);
		stroke: var(--color-text-muted);
	}
	.dot.picked {
		stroke: var(--color-ink);
	}
	.dot:focus-visible {
		outline: var(--border-width-strong) solid var(--color-focus);
		outline-offset: var(--space-1);
	}
	text {
		fill: var(--color-text-muted);
		font: var(--font-caption);
	}
	.small {
		font-size: var(--font-size-sm);
	}
	.end {
		fill: var(--color-text);
		font-size: var(--font-size-sm);
	}
	.key {
		margin: 0;
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--gap-related);
		font: var(--font-caption);
		color: var(--color-text-muted);
	}
	.swatch {
		display: inline-block;
		inline-size: var(--space-4);
		block-size: var(--border-width-strong);
		background: var(--color-action);
	}
	.swatch.ly {
		background: var(--color-text-muted);
	}
</style>
