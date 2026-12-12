import { fireEvent, render } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import TrendChart from './TrendChart.svelte';

const months = ['Dec', 'Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov'];
const props = {
	points: months.map((label, i) => ({ label, value: 100 + i })),
	forecast: ['Dec', 'Jan', 'Feb', 'Mar'].map((label) => ({ label, value: 110, low: 100, high: 120 })),
	format: (v: number) => String(v),
	label: 'Revenue',
	onpick: () => {}
};

function withWidth(px: number) {
	const size = [{ inlineSize: px, blockSize: 200 }];
	vi.stubGlobal('ResizeObserver', class {
		constructor(private cb: (e: unknown[]) => void) {}
		observe(target: Element) { this.cb([{ target, contentRect: { width: px, height: 200 }, borderBoxSize: size, contentBoxSize: size, devicePixelContentBoxSize: size }]); }
		unobserve() {}
		disconnect() {}
	});
	Object.defineProperty(HTMLElement.prototype, 'clientWidth', { configurable: true, get: () => px });
}

test('on a phone the month names are thinned out so none covers another', () => {
	withWidth(340);
	const { container } = render(TrendChart, props);
	const labels = [...container.querySelectorAll('text.small')].map((n) => n.textContent).filter((x) => months.includes(x ?? ''));
	expect(labels.length).toBeLessThan(props.points.length + props.forecast.length);
	expect(labels.length).toBeGreaterThan(3);
});

test('on a wide screen every month keeps its name', () => {
	withWidth(900);
	const { container } = render(TrendChart, props);
	expect([...container.querySelectorAll('text.small')].filter((n) => months.includes(n.textContent ?? '')).length).toBe(props.points.length + props.forecast.length);
});

test('a tap anywhere on the plot picks the nearest point, since a finger is wider than the gap', async () => {
	withWidth(340);
	const onpick = vi.fn();
	const { container } = render(TrendChart, { ...props, onpick });
	const plot = container.querySelector('svg > rect') as SVGRectElement;
	await fireEvent.click(plot, { clientX: 0 });
	expect(onpick).toHaveBeenLastCalledWith('a0');
	await fireEvent.click(plot, { clientX: 340 });
	expect(onpick).toHaveBeenLastCalledWith('f3');
});

test('the value axis uses short forms, and the full amount is in the tooltip', () => {
	const big = { ...props, points: months.map((label, i) => ({ label, value: 1_500_000 + i * 100_000 })), forecast: [] };
	const { container } = render(TrendChart, big);
	const top = container.querySelector('text.axis')!;
	expect(top.firstChild!.textContent).toBe('2.6M');
	expect(top.querySelector('title')!.textContent).toBe(String(Math.max(...big.points.map((p) => p.value))));
});

test('each point has a tooltip with its full label and amount', () => {
	const { container } = render(TrendChart, props);
	const first = container.querySelector('circle.hit')!;
	expect(first.querySelector('title')!.textContent).toBe(`${props.points[0].label} 100`);
});

test('long names like "Tháng 12" are thinned to keep 64 pixels apart on a phone', () => {
	withWidth(340);
	const long = (l: string) => `Tháng ${l.length}${l}`;
	const { container } = render(TrendChart, { ...props, points: props.points.map((p) => ({ ...p, label: long(p.label) })), forecast: props.forecast.map((p) => ({ ...p, label: long(p.label) })) });
	const labels = [...container.querySelectorAll('text.small')].filter((n) => n.textContent?.startsWith('Tháng'));
	expect(labels.length).toBeLessThanOrEqual(4);
});

test('holiday names sit on their own rows under the today label', () => {
	const fc = (note: string) => ({ label: 'x', value: 2, low: 1, high: 3, note });
	const width = vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(800);
	const { container } = render(TrendChart, { points: [{ label: 'a', value: 1 }], forecast: [fc('Tet'), fc('Hung Kings')], format: String, label: 'Trend', onpick: () => {} });
	const rows = [...container.querySelectorAll('text')].filter((e) => /Today|Tet|Hung/.test(e.textContent!)).map((e) => Number(e.getAttribute('y')));
	width.mockRestore();
	expect(rows).toHaveLength(3);
	expect(rows[1] - rows[0]).toBeGreaterThanOrEqual(16);
	expect(rows[2] - rows[1]).toBeGreaterThanOrEqual(16);
});
