import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const { list } = vi.hoisted(() => ({ list: vi.fn() }));
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { list, get: vi.fn(async () => []) } }));
vi.mock('#lib/session.svelte.ts', () => ({ session: { effectiveRole: 'front_desk', today: '2026-12-05' } }));
vi.stubGlobal('matchMedia', () => ({ matches: false, addEventListener() {}, removeEventListener() {} }));

const rows = (from: number, n: number) => Array.from({ length: n }, (_, k) => ({ id: `r${from + k}`, code: `BKG-${from + k}`, status: 'confirmed', guestId: 'g', guestName: `Guest ${from + k}`, from: '2026-12-10', to: '2026-12-12', rooms: 1, total: 100000, currency: 'VND', source: 'direct' }));

beforeEach(() => {
	list.mockReset();
});

test('the first 25 of 60 bookings show with a count, and Show 25 more adds the next 25', async () => {
	list.mockImplementation(async (path: string) => (path.includes('offset=25') ? { items: rows(25, 25), total: 60 } : { items: rows(0, 25), total: 60 }));
	render(Page);
	expect(await screen.findByText('Showing 25 of 60 bookings')).toBeInTheDocument();
	await fireEvent.click(screen.getByRole('button', { name: 'Show 25 more' }));
	expect(await screen.findByText('Showing 50 of 60 bookings')).toBeInTheDocument();
	expect(screen.getByText('BKG-0')).toBeInTheDocument();
	expect(screen.getByText('BKG-49')).toBeInTheDocument();
	expect(list).toHaveBeenLastCalledWith(expect.stringContaining('offset=25'));
});

test('no Show more button once every booking is on the screen', async () => {
	list.mockResolvedValue({ items: rows(0, 3), total: 3 });
	render(Page);
	await screen.findByText('Showing 3 of 3 bookings');
	expect(screen.queryByRole('button', { name: /Show .* more/ })).toBeNull();
});

test('the Cancelled chip starts again from the first booking and asks only for cancelled', async () => {
	list.mockResolvedValue({ items: rows(0, 2), total: 2 });
	render(Page);
	await screen.findByText('Showing 2 of 2 bookings');
	await fireEvent.click(screen.getByRole('button', { name: 'Cancelled' }));
	await waitFor(() => expect(list).toHaveBeenLastCalledWith(expect.stringMatching(/status=cancelled/)));
	expect(list).toHaveBeenLastCalledWith(expect.stringContaining('offset=0'));
});

test('a search with no match names the problem and Clear filters brings the list back', async () => {
	list.mockImplementation(async (path: string) => (path.includes('q=zed') ? { items: [], total: 0 } : { items: rows(0, 2), total: 2 }));
	render(Page);
	await screen.findByText('Showing 2 of 2 bookings');
	await fireEvent.input(screen.getByRole('searchbox', { name: 'Search bookings' }), { target: { value: 'zed' } });
	expect(await screen.findByText('No booking matches')).toBeInTheDocument();
	await fireEvent.click(screen.getByRole('button', { name: 'Clear filters' }));
	expect(await screen.findByText('Showing 2 of 2 bookings')).toBeInTheDocument();
});

test('a confirmed booking whose first night has passed says the arrival is late', async () => {
	const [late, ok] = rows(0, 2);
	list.mockResolvedValue({ items: [{ ...late, from: '2026-11-03' }, ok], total: 2 });
	render(Page);
	await screen.findByText('Showing 2 of 2 bookings');
	expect(screen.getAllByText('Arrival passed')).toHaveLength(1);
});
