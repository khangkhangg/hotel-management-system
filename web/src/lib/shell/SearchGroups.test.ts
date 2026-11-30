import { render, screen, fireEvent } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import GlobalSearch from './GlobalSearch.svelte';

const get = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', () => ({ api: { get }, errorText: (e: unknown) => String(e) }));

test('guests and rooms come back in their own groups, and picking one goes to it', async () => {
	get.mockImplementation(async (path: string) => {
		if (path.startsWith('/api/guests')) return [{ id: 'g1', name: 'Hana Kim' }];
		if (path === '/api/rooms') return [{ id: 'a', number: '110' }, { id: 'b', number: '205' }];
		return [{ id: 'r1', guestName: 'Minh Kim', code: 'SH-4960', status: 'confirmed', from: '2026-12-05', to: '2026-12-07' }];
	});
	const onopen = vi.fn();
	render(GlobalSearch, { onpick: vi.fn(), onopen, guests: true, rooms: true, delay: 0 });
	await fireEvent.input(screen.getByRole('searchbox'), { target: { value: '11' } });
	await screen.findByText('Room 110');
	expect(screen.queryByText('Room 205')).toBeNull();
	// digits are a room, a code or a phone number, so rooms and bookings come first
	expect(screen.getAllByRole('heading').map((h) => h.textContent)).toEqual(['Rooms (1)', 'Bookings (1)', 'Guests (1)']);
	expect(screen.getByText('3 results')).toBeInTheDocument();
	await fireEvent.click(screen.getByText('Hana Kim'));
	expect(onopen).toHaveBeenCalledWith('/guests?guest=g1');
});
