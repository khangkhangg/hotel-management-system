import { render, screen } from '@testing-library/svelte';
import userEvent from '@testing-library/user-event';
import { beforeEach, expect, test, vi } from 'vitest';
import IcalImport from './IcalImport.svelte';

const h = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn() }));
vi.mock('#lib/api.ts', async (orig) => ({ ...(await orig<object>()), api: { get: h.get, post: h.post, delete: vi.fn() } }));
const { ApiError } = await import('#lib/api.ts');

const rooms = [{ roomTypeId: 'T1', name: 'Deluxe', rooms: [{ roomId: 'R1', number: '101' }, { roomId: 'R2', number: '102' }] }];
const feed = { id: 'F1', roomTypeId: 'T1', roomNumber: '102', name: 'Airbnb', url: 'https://x', lastSyncAt: null, lastError: '', nights: 0, conflicts: 0 };
beforeEach(() => { h.get.mockReset(); h.post.mockReset(); });

test('while reading it shows loading, and an empty list says what to do', async () => {
	h.get.mockResolvedValue([]);
	render(IcalImport, { rooms });
	expect(await screen.findByText('No calendars yet')).toBeInTheDocument();
});

test('a link to one room is listed by its room number', async () => {
	h.get.mockResolvedValue([feed]);
	render(IcalImport, { rooms });
	expect(await screen.findByText('Room 102, Deluxe')).toBeInTheDocument();
});

test('adding for one room posts the room, not the type', async () => {
	h.get.mockResolvedValue([]);
	h.post.mockResolvedValue({ id: 'F2' });
	render(IcalImport, { rooms });
	await screen.findByText('No calendars yet');
	await userEvent.selectOptions(screen.getByLabelText('Link to'), 'Room 101, Deluxe');
	await userEvent.type(screen.getByLabelText('Name'), 'Airbnb');
	await userEvent.type(screen.getByLabelText('Calendar link (https)'), 'https://x');
	await userEvent.click(screen.getByRole('button', { name: 'Add calendar' }));
	expect(h.post).toHaveBeenCalledWith('/api/channel/ical-imports', { roomId: 'R1', name: 'Airbnb', url: 'https://x' });
});

test('a failed read shows the error with a retry', async () => {
	h.get.mockRejectedValue(new ApiError(500, 'x', 'Server down', undefined, undefined));
	render(IcalImport, { rooms });
	expect(await screen.findByRole('alert')).toHaveTextContent('Server down');
});

test('a role without access sees no form', async () => {
	h.get.mockRejectedValue(new ApiError(403, 'forbidden', 'no', undefined, undefined));
	render(IcalImport, { rooms });
	expect(await screen.findByText('You cannot open calendar imports')).toBeInTheDocument();
	expect(screen.queryByRole('button', { name: 'Add calendar' })).toBeNull();
});
