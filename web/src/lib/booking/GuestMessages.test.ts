import { render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import GuestMessages from './GuestMessages.svelte';

const get = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', () => ({ api: { get }, errorText: (e: unknown) => String(e) }));

const thread = (guest: string, unread: number, last: string, lastSender = 'guest') => ({ reservationId: guest, code: 'C' + guest, guest, last, lastSender, lastAt: '2026-11-24T08:00:00Z', unread });

test('it lists the guests who wrote and have not been answered, with what they said', async () => {
	get.mockResolvedValue([thread('Ana Reyes', 2, 'Can we check in early?'), thread('Ben Carter', 0, 'Thanks', 'staff'), thread('Cy Dao', 1, 'Is there parking?')]);
	render(GuestMessages);
	expect(await screen.findByText('Can we check in early?')).toBeInTheDocument();
	expect(screen.getByText('Is there parking?')).toBeInTheDocument();
	expect(screen.queryByText('Thanks')).not.toBeInTheDocument();
	expect(screen.getByText('Can we check in early?').closest('a')).toHaveAttribute('href', '/messages?reservation=Ana%20Reyes');
});

test('it shows nothing when every guest has been answered', async () => {
	get.mockResolvedValue([thread('Ben Carter', 0, 'Thanks', 'staff')]);
	const { container } = render(GuestMessages);
	await vi.waitFor(() => expect(get).toHaveBeenCalled());
	expect(container.querySelector('section')).toBeNull();
});

test('a guest whose message was opened but not answered still waits, and an answered one does not', async () => {
	get.mockResolvedValue([thread('Ana Reyes', 0, 'Can we check in early?'), thread('Ben Carter', 1, 'Yes, there is parking.', 'staff')]);
	render(GuestMessages);
	expect(await screen.findByText('Can we check in early?')).toBeInTheDocument();
	expect(screen.queryByText('Yes, there is parking.')).not.toBeInTheDocument();
});
