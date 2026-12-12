import { render, screen, fireEvent, within } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';
import { session } from '#lib/session.svelte.ts';

const get = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', () => ({ api: { get }, errorText: (e: unknown) => String(e) }));
vi.mock('$app/navigation', () => ({ goto: vi.fn() }));

// Rooms and room types are set, nothing else is.
function mock(more: Record<string, unknown> = {}) {
	get.mockImplementation(async (path: string) => {
		for (const [start, answer] of Object.entries(more)) if (path.startsWith(start)) return answer;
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
	expect(screen.getByText('1 of 4 done')).toBeInTheDocument();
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

const rowOf = async (name: string) => (await screen.findByRole('button', { name })).closest('li')!;

test('the checklist asks for what guests read: hotel rules, policies, branding, room descriptions and photos', async () => {
	mock();
	render(Page);
	for (const name of ['Hotel rules: country and VAT', 'Policies', 'Branding', 'Room descriptions and photos']) expect(await rowOf(name)).toHaveTextContent('Not done');
});

test('policies open the policy texts and room photos open the room list, not the same spot', async () => {
	mock();
	render(Page);
	const link = async (name: string) => {
		await fireEvent.click(await screen.findByRole('button', { name }));
		return within(await screen.findByRole('dialog')).getByRole('link', { name: /Open|Set up/ });
	};
	expect(await link('Policies')).toHaveAttribute('href', '/setup/site-content#policies');
	await fireEvent.keyDown(document.body, { key: 'Escape' });
	expect(await link('Room descriptions and photos')).toHaveAttribute('href', '/setup/site-content#rooms');
});

test('hotel contact and location is a step: not done until an address or phone is set, then it opens guest details', async () => {
	mock();
	const { unmount } = render(Page);
	const row = await rowOf('Hotel contact and location');
	expect(row).toHaveTextContent('Not done');
	unmount();
	mock({ '/api/public-contact': { address: '1 Beach Rd', phone: '' } });
	render(Page);
	expect(await rowOf('Hotel contact and location')).toHaveTextContent('Done');
	await fireEvent.click(screen.getByRole('button', { name: 'Hotel contact and location' }));
	expect(within(await screen.findByRole('dialog')).getByRole('link', { name: /Open|Set up/ })).toHaveAttribute('href', '/setup/guest-details');
});

test('room types and prices is not done until a plan has a price, and the guest steps tick as they are filled in', async () => {
	mock();
	render(Page);
	expect(await rowOf('Room types and prices')).toHaveTextContent('Not done');
});

test('hotel rules are not done until a country is chosen, because every hotel has a VAT rate', async () => {
	mock({ '/api/rules': { country: '', vatPercent: 8 } });
	render(Page);
	expect(await rowOf('Hotel rules: country and VAT')).toHaveTextContent('Not done');
});

test('every guest step is done once it is filled in', async () => {
	const night = { days: [{ price: 10000 }] };
	mock({
		'/api/price-grid': [night],
		'/api/rules': { country: 'VN' },
		'/api/site/rooms': [{ photos: [{}], descriptions: { en: 'A bright room' } }],
		'/api/site': { photos: [], amenities: [], texts: { en: { pets: 'No pets' } }, logo: 'l1' }
	});
	render(Page);
	for (const name of ['Room types and prices', 'Hotel rules: country and VAT', 'Policies', 'Branding', 'Room descriptions and photos']) expect(await rowOf(name)).toHaveTextContent('Done');
});

test('a done row says Done once: the bare "Set" text beside the badge is left out', async () => {
	mock({ '/api/payment-types': [{ enabled: true }] });
	render(Page);
	const row = await rowOf('Payment methods');
	expect(row).toHaveTextContent('Done');
	expect(within(row as HTMLElement).queryByText('Set')).toBeNull();
});

test('the overall count leaves out the optional step', async () => {
	mock();
	render(Page);
	expect(await screen.findByText(/^\d+ of 10 required steps done\./)).toBeInTheDocument();
});

test('a step that is done folds to its name and status, without its explanation', async () => {
	mock();
	render(Page);
	expect(await screen.findByText('3 rooms')).toBeInTheDocument();
	expect(screen.queryByText('Add each room so it can be booked.')).toBeNull();
});
