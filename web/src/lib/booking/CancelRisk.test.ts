import { render, screen, waitFor } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import CancelRisk from './CancelRisk.svelte';

const get = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', () => ({ api: { get } }));

test('a low risk shows nothing, so the check-in screen is not filled with good news', async () => {
	get.mockResolvedValue({ score: 5, level: 'low', reasons: [{ code: 'unpaid', text: 'Nothing has been paid yet.' }] });
	const { container } = render(CancelRisk, { id: 'r1' });
	await waitFor(() => expect(get).toHaveBeenCalled());
	await new Promise((r) => setTimeout(r, 20));
	expect(container.textContent?.trim()).toBe('');
});

test('a medium or high risk shows its level, its reasons and that it is a rule of thumb', async () => {
	get.mockResolvedValue({ score: 60, level: 'high', reasons: [{ code: 'unpaid', text: 'Nothing has been paid yet.' }] });
	render(CancelRisk, { id: 'r2' });
	expect(await screen.findByText('Nothing has been paid yet.')).toBeInTheDocument();
	expect(screen.getByRole('heading', { name: 'Cancel risk' })).toBeInTheDocument();
	expect(screen.getByText(/rule of thumb/)).toBeInTheDocument();
});
