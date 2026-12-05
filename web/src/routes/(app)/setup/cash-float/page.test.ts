import { render, screen, fireEvent } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const get = vi.hoisted(() => vi.fn());
const put = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', () => ({ api: { get, put }, errorText: (e: unknown) => String(e) }));

test('the saved float shows as a plain amount and a new one is saved in the smallest unit', async () => {
	get.mockResolvedValue({ amount: 20000, currency: 'USD' });
	put.mockResolvedValue(undefined);
	render(Page);
	const box = (await screen.findByLabelText('Starting cash (USD)')) as HTMLInputElement;
	expect(box.value).toBe('200.00');
	await fireEvent.input(box, { target: { value: '250.50' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Save' }));
	expect(put).toHaveBeenCalledWith('/api/cash-float', { amount: 25050 });
	expect(await screen.findByText('The float is saved.')).toBeInTheDocument();
});

test('no float at all can be saved as zero, and a word cannot', async () => {
	get.mockResolvedValue({ amount: 20000, currency: 'USD' });
	put.mockClear();
	render(Page);
	const box = (await screen.findByLabelText('Starting cash (USD)')) as HTMLInputElement;
	await fireEvent.input(box, { target: { value: '0' } });
	expect(screen.getByRole('button', { name: 'Save' })).toBeEnabled();
	await fireEvent.click(screen.getByRole('button', { name: 'Save' }));
	expect(put).toHaveBeenCalledWith('/api/cash-float', { amount: 0 });
	await fireEvent.input(box, { target: { value: 'lots' } });
	expect(screen.getByRole('button', { name: 'Save' })).toBeDisabled();
	expect(screen.getByText('Enter an amount of 0 or more.')).toBeInTheDocument();
});

test('the float is grouped while typed, shows the currency sign, and saves the number', async () => {
	get.mockResolvedValue({ amount: 450000, currency: 'VND' });
	put.mockClear();
	render(Page);
	const box = (await screen.findByLabelText('Starting cash (VND)')) as HTMLInputElement;
	expect(box.value).toBe('450,000');
	expect(box).toHaveAttribute('inputmode', 'decimal');
	expect(box.closest('.control')).toHaveTextContent('₫');
	await fireEvent.input(box, { target: { value: '1234567' } });
	expect(box.value).toBe('1,234,567');
	await fireEvent.click(screen.getByRole('button', { name: 'Save' }));
	expect(put).toHaveBeenCalledWith('/api/cash-float', { amount: 1234567 });
});
