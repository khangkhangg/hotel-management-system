import { render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const get = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', () => ({ api: { get, put: vi.fn() }, errorText: (e: unknown) => String(e) }));

test('a late check-out fee of 0 is valid when the page loads', async () => {
	get.mockResolvedValue({ cutoff: '12:00', fee: 0, currency: 'VND' });
	render(Page);
	const field = await screen.findByLabelText('Late check-out fee (VND)');
	expect(field).toHaveValue('0');
	expect(field).not.toHaveAttribute('aria-invalid');
	expect(screen.queryByText('Enter an amount of 0 or more.')).toBeNull();
});
