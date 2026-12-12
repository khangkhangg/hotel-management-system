import { render, screen, fireEvent, within } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const get = vi.hoisted(() => vi.fn());
const post = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', () => ({ api: { get, put: vi.fn(), post }, errorText: (e: unknown) => String(e) }));
vi.mock('$app/navigation', () => ({ goto: vi.fn() }));

const rooms = [{ roomId: 'a', number: '101', token: '' }, { roomId: 'b', number: '102', token: '' }];

test('the per-room calendar links sit in a folded list, so many rooms do not push the page down', async () => {
	get.mockImplementation(async (p: string) => {
		if (p === '/api/channel/ical') return [{ roomTypeId: 't', name: 'Deluxe', token: '', rooms }];
		if (p === '/api/channel') return { connection: null, maps: [] };
		return [];
	});
	render(Page);
	const summary = await screen.findByText('Room links (2)');
	expect(summary.closest('details')).not.toHaveAttribute('open');
});

test('a new link replaces one that works, so it asks first, and a first link does not', async () => {
	get.mockImplementation(async (p: string) => {
		if (p === '/api/channel/ical') return [{ roomTypeId: 't', name: 'Deluxe', token: 'abc', rooms: [] }, { roomTypeId: 'u', name: 'Suite', token: '', rooms: [] }];
		if (p === '/api/channel') return { connection: null, maps: [] };
		return [];
	});
	post.mockResolvedValue(undefined);
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Make link' }));
	expect(post).toHaveBeenCalledWith('/api/channel/ical', { roomTypeId: 'u' });
	post.mockClear();
	await fireEvent.click(screen.getByRole('button', { name: 'Make a new link' }));
	expect(post).not.toHaveBeenCalled();
	const dialog = await screen.findByRole('dialog', { name: 'Replace the link for Deluxe?' });
	await fireEvent.click(within(dialog).getByRole('button', { name: 'Replace link' }));
	expect(post).toHaveBeenCalledWith('/api/channel/ical', { roomTypeId: 't' });
});

test('a saved connection that was never tested says so, and does not count as done', async () => {
	const profile = { id: 'fake', mode: 'channel_manager', name: 'Demo', recommended: true, fields: [], steps: [], reaches: [], verified: false, secretHint: '', bookings: true, access: '', connectable: true, markets: [], kind: 'channel_manager', connect: 'ask', commission: '' };
	get.mockImplementation(async (p: string) => {
		if (p === '/api/channel/providers') return [profile];
		if (p === '/api/channel') return { connection: { provider: 'fake', enabled: true, externalHotelId: 'DEMO', baseUrl: '' }, maps: [] };
		return [];
	});
	render(Page);
	expect(await screen.findByText('Saved, not tested')).toBeInTheDocument();
	expect(screen.getByText('1 of 4 steps done. Next: Step 2. Connect to Demo connection')).toBeInTheDocument();
});

test('a refusal to make a link shows beside the links, not at the top of the page', async () => {
	get.mockImplementation(async (p: string) => (p === '/api/channel/ical' ? [{ roomTypeId: 'u', name: 'Suite', token: '', rooms: [] }] : p === '/api/channel' ? { connection: null, maps: [] } : []));
	post.mockRejectedValue(new Error('The demo hotel allows 2 links.'));
	render(Page);
	const button = await screen.findByRole('button', { name: 'Make link' });
	await fireEvent.click(button);
	const alert = await screen.findByText(/The demo hotel allows 2 links./);
	expect(alert.closest('section')).toBe(button.closest('section'));
});

test('a running connection counts its test as passed, and Next names the first step that is not done', async () => {
	const answer = (state: string) => async (p: string) => {
		if (p === '/api/channel') return { connection: { mode: 'channel_manager', provider: 'fake', enabled: true, externalHotelId: 'D', baseUrl: '' }, maps: [{ ratePlanId: 'p', externalRoomId: 'r', externalRateId: 'x' }] };
		if (p === '/api/channel/status') return { connected: true, state };
		if (p === '/api/rate-plans') return [{ id: 'p', name: 'Flexible', roomTypeId: 't' }];
		return [];
	};
	get.mockImplementation(answer('never'));
	const first = render(Page);
	expect(await screen.findByText(/3 of 4 steps done\. Next: Step 2/)).toBeInTheDocument();
	first.unmount();
	get.mockImplementation(answer('ok'));
	render(Page);
	expect(await screen.findByText('4 of 4 steps done')).toBeInTheDocument();
});
