import { render, screen, fireEvent } from '@testing-library/svelte';import { expect, test, vi } from 'vitest';
import GlobalSearch from './GlobalSearch.svelte';

const get = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', () => ({ api: { get }, errorText: (e: unknown) => String(e) }));

const hit = (id: string, guestName: string, code: string) => ({ id, guestName, code, status: 'confirmed', from: '2026-12-10', to: '2026-12-12' });

test('typing a name lists matching bookings and choosing one opens it by id', async () => {
	get.mockResolvedValue([hit('r1', 'Ana Reyes', 'ABC123')]);
	const onpick = vi.fn();
	render(GlobalSearch, { onpick, delay: 0 });
	await fireEvent.input(screen.getByRole('searchbox'), { target: { value: 'ana' } });
	const row = await screen.findByText('Ana Reyes');
	expect(get).toHaveBeenCalledWith('/api/reservations?q=ana&limit=8');
	await fireEvent.click(row);
	expect(onpick).toHaveBeenCalledWith('r1');
});

test('Enter opens the first result and the slash key focuses the box', async () => {
	get.mockResolvedValue([hit('r1', 'Ana Reyes', 'ABC123'), hit('r2', 'Ana Lim', 'XYZ789')]);
	const onpick = vi.fn();
	render(GlobalSearch, { onpick, delay: 0 });
	await fireEvent.keyDown(window, { key: '/' });
	const box = screen.getByRole('searchbox');
	expect(document.activeElement).toBe(box);
	await fireEvent.input(box, { target: { value: 'ana' } });
	await screen.findByText('Ana Lim');
	await fireEvent.keyDown(box, { key: 'Enter' });
	expect(onpick).toHaveBeenCalledWith('r1');
});

test('a search with no match says so', async () => {
	get.mockResolvedValue([]);
	render(GlobalSearch, { onpick: vi.fn(), delay: 0 });
	await fireEvent.input(screen.getByRole('searchbox'), { target: { value: 'zzz' } });
	expect(await screen.findByText('No booking found for zzz')).toBeInTheDocument();
});

test('a result shows the dates the way every other screen does, and the status', async () => {
	get.mockResolvedValue([hit('r1', 'Ana Reyes', 'ABC123')]);
	render(GlobalSearch, { onpick: vi.fn(), delay: 0 });
	await fireEvent.input(screen.getByRole('searchbox'), { target: { value: 'ana' } });
	expect(await screen.findByText(/ABC123 · Dec 10 to Dec 12/)).toBeInTheDocument();
	expect(screen.getByText('Confirmed')).toBeInTheDocument();
});

test('the box names what it searches', () => {
	render(GlobalSearch, { onpick: vi.fn(), delay: 0 });
	expect(screen.getByRole('searchbox')).toHaveAttribute('placeholder', 'Search guest, code or phone');
});

test('on a narrow header the search is a button that opens the box, and choosing a result closes it again', async () => {
	get.mockResolvedValue([hit('r1', 'Ana Reyes', 'ABC123')]);
	const { container } = render(GlobalSearch, { onpick: vi.fn(), delay: 0 });
	const root = container.querySelector('.global')!;
	expect(root).not.toHaveAttribute('data-open');
	await fireEvent.click(screen.getByRole('button', { name: 'Search' }));
	expect(root).toHaveAttribute('data-open');
	expect(document.activeElement).toBe(screen.getByRole('searchbox'));
	await fireEvent.input(screen.getByRole('searchbox'), { target: { value: 'ana' } });
	await fireEvent.click(await screen.findByText('Ana Reyes'));
	expect(root).not.toHaveAttribute('data-open');
});

test('the slash key opens a collapsed search and Escape closes it', async () => {
	const { container } = render(GlobalSearch, { onpick: vi.fn(), delay: 0 });
	const root = container.querySelector('.global')!;
	await fireEvent.keyDown(window, { key: '/' });
	expect(root).toHaveAttribute('data-open');
	await fireEvent.keyDown(screen.getByRole('searchbox'), { key: 'Escape' });
	expect(root).not.toHaveAttribute('data-open');
});

test('a slow answer to an earlier keystroke does not replace the answer to the full code', async () => {
	const slow: ((v: unknown) => void)[] = [];
	get.mockImplementation((path: string) => {
		if (path.includes('q=ab1')) return Promise.resolve([hit('r2', 'Abe Lim', 'AB1234')]);
		return new Promise((r) => slow.push((v) => r(path.startsWith('/api/reservations') ? v : [])));
	});
	render(GlobalSearch, { onpick: vi.fn(), delay: 0 });
	const box = screen.getByRole('searchbox');
	await fireEvent.input(box, { target: { value: 'ab' } });
	await new Promise((r) => setTimeout(r, 20));
	await fireEvent.input(box, { target: { value: 'ab1' } });
	expect(await screen.findByText('Abe Lim')).toBeInTheDocument();
	slow.forEach((f) => f([hit('r1', 'Ana Reyes', 'ABC123')]));
	await new Promise((r) => setTimeout(r, 20));
	expect(screen.queryByText('Ana Reyes')).toBeNull();
	expect(screen.getByText('Abe Lim')).toBeInTheDocument();
});
