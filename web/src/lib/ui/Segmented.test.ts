import { render } from '@testing-library/svelte';
import { expect, test } from 'vitest';
import Segmented from './Segmented.svelte';

const opts = (...labels: string[]) => labels.map((label, i) => ({ id: String(i), label }));

test('five short choices stay on one row, so Quý and Năm never drop alone to a second row', () => {
	const { container } = render(Segmented, { options: opts('Ngày', 'Tuần', 'Tháng', 'Quý', 'Năm'), value: '0' });
	expect(container.querySelector('.segmented')?.classList.contains('fit')).toBe(true);
});

test('five long choices still wrap in a grid', () => {
	const { container } = render(Segmented, { options: opts('Last seven days', 'Last month', 'This quarter', 'This year', 'All the time'), value: '0' });
	expect(container.querySelector('.segmented')?.classList.contains('fit')).toBe(false);
	expect(container.querySelector('.segmented')?.classList.contains('chips')).toBe(true); // they flow into as few rows as the room allows
});
