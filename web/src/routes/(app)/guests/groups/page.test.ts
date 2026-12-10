import { render, screen, fireEvent, waitFor, within } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const api = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn(), put: vi.fn(), delete: vi.fn() }));
vi.mock('#lib/api.ts', () => ({ api, errorText: (e: unknown) => String(e) }));
vi.mock('#lib/session.svelte.ts', () => ({ session: { today: '2026-12-09', role: 'front_desk', effectiveRole: 'front_desk', can: () => true } }));

const group = { id: 'g1', name: 'Pham wedding', arrival: '2026-12-10', departure: '2026-12-12', rooms: 4, status: 'open', releaseOn: '', linked: 0, roomsTaken: 0, held: 4 };

beforeEach(() => {
	for (const f of Object.values(api)) f.mockReset();
	api.get.mockImplementation(async (p: string) => {
		if (p === '/api/room-types') return [];
		if (p === '/api/group-bookings') return [group];
		return { group, stays: [], revenue: { total: 0, currency: 'USD' }, contact: { name: 'Mai Pham', email: 'mai@example.com' } };
	});
	api.put.mockResolvedValue(undefined);
	api.delete.mockResolvedValue(undefined);
});

async function openPanel() {
	render(Page);
	await fireEvent.click(await screen.findByText('Pham wedding'));
	return screen.findByRole('dialog', { name: 'Pham wedding' });
}

test('a group can be edited from its panel', async () => {
	const panel = await openPanel();
	await fireEvent.click(within(panel).getByRole('button', { name: 'Edit group' }));
	const name = within(await screen.findByRole('dialog', { name: 'Edit group' })).getByLabelText('Group name');
	await fireEvent.input(name, { target: { value: 'Pham family' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Save changes' }));
	await waitFor(() => expect(api.put).toHaveBeenCalledWith('/api/group-bookings/g1', expect.objectContaining({ name: 'Pham family' })));
});

test('a group with no stays can be deleted after a confirmation', async () => {
	const panel = await openPanel();
	await fireEvent.click(within(panel).getByRole('button', { name: 'Delete group' }));
	await fireEvent.click(await screen.findByRole('button', { name: 'Delete this group' }));
	await waitFor(() => expect(api.delete).toHaveBeenCalledWith('/api/group-bookings/g1'));
});

test('the panel offers to book a room for the group on the group dates', async () => {
	const panel = await openPanel();
	const link = within(panel).getByRole('link', { name: 'Book a room for this group' });
	expect(link.getAttribute('href')).toBe('/bookings/new?from=2026-12-10&to=2026-12-12&group=g1');
});

test('the list says whether each group is open or released', async () => {
	render(Page);
	const row = (await screen.findByText('Pham wedding')).closest('tr')!;
	expect(within(row).getByText('Open')).toBeInTheDocument();
});
