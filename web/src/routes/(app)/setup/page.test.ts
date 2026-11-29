import { render, screen, fireEvent, within } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';
import { session } from '#lib/session.svelte.ts';

const get = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', () => ({ api: { get }, errorText: (e: unknown) => String(e) }));
vi.mock('$app/navigation', () => ({ goto: vi.fn() }));

// Rooms and room types are set, nothing else is.
function mock() {
	get.mockImplementation(async (path: string) => {
		if (path === '/api/rooms') return [{}, {}, {}];
		if (path === '/api/room-types') return [{}];
		if (path === '/api/rate-plans') return [{}];
		if (path === '/api/staff') return [{}];
		if (path === '/api/site') return { photos: [], amenities: [] };
		return [];
	});
	session.current = { user: { id: 'u', name: 'U', email: 'u@x' }, organization: { id: 'o', name: 'O' }, memberships: [{ propertyId: 'p', propertyName: 'P', role: 'owner' }], viewAs: '' };
}

test('rows are grouped into steps and each step counts its own progress', async () => {
	mock();
	render(Page);
	expect(await screen.findByRole('heading', { name: 'Before your first booking' })).toBeInTheDocument();
	expect(screen.getByRole('heading', { name: 'To sell online' })).toBeInTheDocument();
	expect(screen.getByRole('heading', { name: 'Optional' })).toBeInTheDocument();
	expect(screen.getByText('2 of 3 done')).toBeInTheDocument();
	expect(screen.getByText('3 rooms')).toBeInTheDocument();
});

test('a row opens a step panel with its note and a link to the screen', async () => {
	mock();
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Payment methods' }));
	const panel = await screen.findByRole('dialog');
	expect(within(panel).getByRole('link', { name: 'Set up' })).toHaveAttribute('href', '/setup/booking-site');
	expect(within(panel).getByText('Choose how guests can pay on the booking site.')).toBeInTheDocument();
});
