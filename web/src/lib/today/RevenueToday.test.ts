import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import RevenueToday from './RevenueToday.svelte';

const api = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn() }));
vi.mock('#lib/api.ts', () => ({ api, errorText: (e: unknown) => String(e) }));
vi.mock('#lib/session.svelte.ts', () => ({ session: { currency: 'USD', today: '2026-12-14', timeZone: 'UTC' } }));

const sug = (id: string, plan: string, risk: 'safe' | 'check', to: number) => ({
	id, kind: 'price', title: `Standard City View (${plan}), 2026-12-14`, target: 'Standard City View 2026-12-14',
	change: { from: 10000, to, limit: risk === 'safe' ? '' : 'No floor or ceiling set' },
	reason: [{ label: 'Recent bookings', value: '5 in the last 7 days', note: 'usually 2' }],
	expectedEffect: to - 10000, risk, confidence: 'high', state: 'open'
});
let queue = [sug('a', 'Flexible', 'safe', 10500), sug('b', 'Saver', 'check', 9800)];

beforeEach(() => {
	queue = [sug('a', 'Flexible', 'safe', 10500), sug('b', 'Saver', 'check', 9800)];
	api.get.mockReset().mockImplementation(async (path: string) => (path === '/api/suggestions' ? queue : null));
	api.post.mockReset().mockResolvedValue({ approved: ['a'], left: [] });
});

test('Today counts the same queue the Suggestions page shows', async () => {
	render(RevenueToday, { today: '2026-12-14' });
	expect(await screen.findByRole('heading', { name: 'Inside your limits (1)' })).toBeInTheDocument();
	expect(screen.getByText(/^2 price changes waiting/)).toBeInTheDocument();
	await fireEvent.click(screen.getByRole('button', { name: 'Apply 1 safe changes' }));
	await waitFor(() => expect(api.post).toHaveBeenCalledWith('/api/suggestions/approve-safe', { ids: ['a'] }));
});

test('a change that needs a person is not offered as safe', async () => {
	queue = [sug('b', 'Saver', 'check', 9800)];
	render(RevenueToday, { today: '2026-12-14' });
	expect(await screen.findByRole('heading', { name: 'Inside your limits (0)' })).toBeInTheDocument();
	expect(screen.queryByRole('button', { name: /safe changes/ })).not.toBeInTheDocument();
});

test('one row shows its reasons and applies its own suggestion', async () => {
	render(RevenueToday, { today: '2026-12-14' });
	await fireEvent.click(await screen.findByRole('button', { name: 'Why' }));
	expect(screen.getByText(/5 in the last 7 days/)).toBeInTheDocument();
	await fireEvent.click(screen.getByRole('button', { name: 'Apply' }));
	await waitFor(() => expect(api.post).toHaveBeenCalledWith('/api/suggestions/approve-safe', { ids: ['a'] }));
});

test('two plans of one room type are told apart, and both prices are named for the phone card', async () => {
	queue = [sug('a', 'Flexible', 'safe', 10500), sug('b', 'Saver', 'safe', 9800)];
	const { container } = render(RevenueToday, { today: '2026-12-14' });
	expect(await screen.findByText('Standard City View (Flexible), Mon Dec 14')).toBeInTheDocument();
	expect(screen.getByText('Standard City View (Saver), Mon Dec 14')).toBeInTheDocument();
	expect([...container.querySelectorAll('tbody tr:first-child td[data-label]')].map((td) => td.getAttribute('data-label'))).toEqual(['Now', 'Suggested', 'Confidence']);
});

test('a failed apply shows the error, keeps the rows and offers a retry', async () => {
	api.post.mockRejectedValueOnce(new Error('boom'));
	render(RevenueToday, { today: '2026-12-14' });
	await fireEvent.click(await screen.findByRole('button', { name: 'Apply' }));
	expect((await screen.findByRole('alert')).textContent).toContain('boom');
	expect(screen.getByText(/Standard City View \(Flexible/)).toBeInTheDocument();
	await fireEvent.click(screen.getByRole('button', { name: 'Try again' }));
	await waitFor(() => expect(api.post).toHaveBeenCalledTimes(2));
	await waitFor(() => expect(screen.queryByRole('alert')).not.toBeInTheDocument());
});

