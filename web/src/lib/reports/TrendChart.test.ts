import { render } from '@testing-library/svelte';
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
