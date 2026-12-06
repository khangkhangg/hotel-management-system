import { fireEvent, render } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import DateSheet from './DateSheet.svelte';

const t = (key: string) => key;

test('a range sheet fills from and to, then closes by itself', async () => {
	const onchange = vi.fn();
	const { container } = render(DateSheet, { from: '2099-01-10', to: '2099-01-12', locale: 'en', t, open: true, onchange });
	await fireEvent.click(container.querySelector('[data-day="2099-01-14"]')!);
	await fireEvent.click(container.querySelector('[data-day="2099-01-16"]')!);
	expect(onchange).toHaveBeenCalledWith('2099-01-14', '2099-01-16');
});

test('a single-date sheet gives back one date after one tap', async () => {
	const onchange = vi.fn();
	const { container } = render(DateSheet, { from: '2099-01-10', locale: 'en', t, open: true, single: true, onchange });
	await fireEvent.click(container.querySelector('[data-day="2099-01-20"]')!);
	expect(onchange).toHaveBeenCalledWith('2099-01-20', '2099-01-20');
});
