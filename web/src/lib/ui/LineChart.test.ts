import { render } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import LineChart from './LineChart.svelte';

vi.stubGlobal('ResizeObserver', class { observe() {} unobserve() {} disconnect() {} });

test('the value axis shows the top and the bottom in short form, with the full amount as a tooltip', () => {
	const lines = [{ id: 'a', label: 'Revenue', values: [0, 1_500_000], tone: 'main' as const }];
	const { container } = render(LineChart, { label: 'Revenue', lines, xLabels: ['Jan', 'Feb'], format: (v: number) => `USD ${v}` });
	const axis = [...container.querySelectorAll('text.yaxis')];
	expect(axis.map((x) => x.firstChild?.textContent)).toEqual(['1.5M', '0']);
	expect(axis[0].querySelector('title')?.textContent).toBe('USD 1500000');
});
