import { render, screen, within } from '@testing-library/svelte';
import userEvent from '@testing-library/user-event';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const post = vi.hoisted(() => vi.fn());
vi.mock('$app/state', () => ({ page: { params: { slug: 'a1' }, url: new URL('http://x/book/a1') } }));
vi.mock('$app/navigation', () => ({ goto: vi.fn() }));
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get: vi.fn(), post } }));

const plan = { roomTypeId: 't', freeCancelUntilDays: 3, lateCancelPenalty: 'first_night', lateCancelPercent: 0 };
const info = { name: 'H', currency: 'USD', defaultLocale: 'en', address: '', legal: { name: '', taxCode: '', address: '', phone: '', email: '', vatPercent: 10, vatPeriods: [] }, payments: ['hotel'], roomTypes: [{ id: 't', name: 'Deluxe', baseGuests: 2, maxGuests: 2, sizeM2: 0, beds: '', amenities: [] }], ratePlans: [{ ...plan, id: 'p', name: 'Flexible' }], extras: [], checkIn: '', directSaving: 0, sellerName: '', site: { color: '', logo: '', texts: {}, auto: {}, amenities: [], photos: [] }, reviews: { count: 0, average: 0, recent: [] } };

const dish = (id: string, name: string, allergens: string[], isDefault: boolean) => ({ id, name, allergens, allergensRecorded: true, isDefault });
const offer = {
	id: 'o', name: 'Anniversary night', description: '', total: 14500, allergens: ['eggs', 'milk'],
	meals: [
		{ packageId: 'b', name: 'Breakfast', date: '2027-01-11', from: '06:30', to: '10:00', perPerson: true, dishes: [], items: [], choices: [{ count: 2, dishes: [dish('eggs', 'Eggs and bread', ['eggs'], true), dish('pho', 'Pho bo', [], false)] }] },
		{ packageId: 'd', name: 'Dinner', date: '2027-01-10', from: '19:00', to: '', perPerson: false, dishes: [dish('bass', 'Sea bass', ['milk'], false)], items: ['Small cake'], choices: [] }
	]
};

test('a guest books an offer with a dish for each person, and allergies only with consent', async () => {
	post.mockImplementation(async (path: string, body: { rooms: { offerId?: string }[] }) => {
		if (path.endsWith('/bookings')) return { code: 'AB12', status: 'confirmed', currency: 'USD', total: 14500 };
		const sold = body.rooms[0].offerId;
		const quote = { total: sold ? 14500 : 8000, currency: 'USD', soldOut: false, free: 1, rooms: 1, lines: [], offers: sold ? undefined : [offer] };
		return path.endsWith('/availability') ? { plans: { p: quote } } : quote;
	});
	render(Page, { data: { info } });
	const from = await screen.findByLabelText('Arrival', { exact: true });
	await userEvent.clear(from);
	await userEvent.type(from, '2027-01-10');
	await userEvent.clear(screen.getByLabelText('Departure'));
	await userEvent.type(screen.getByLabelText('Departure'), '2027-01-11');
	await userEvent.click(screen.getByRole('button', { name: 'Show rooms' }));

	expect(await screen.findByText('$145.00')).toBeInTheDocument();
	expect(screen.getByText(/Small cake: allergens not recorded, ask reception/)).toBeInTheDocument();
	await userEvent.click(screen.getByRole('button', { name: 'Select Anniversary night' }));

	const second = await screen.findByRole('group', { name: /^Guest 2: dish, Breakfast on Jan 11/ });
	await userEvent.click(within(second).getByRole('radio', { name: /Pho bo/ }));
	const allergies = screen.getByRole('group', { name: 'Guest 1: allergies' });
	await userEvent.click(within(allergies).getByRole('checkbox', { name: 'Eggs' }));
	await userEvent.type(screen.getByLabelText('Full name'), 'Mai');
	await userEvent.type(screen.getByLabelText('Email'), 'mai@hotel.com');
	expect(screen.queryByText(/Includes VAT/)).toBeNull();
	expect(screen.getByRole('button', { name: 'Confirm booking' })).toBeEnabled();
	await userEvent.click(screen.getByRole('checkbox', { name: /I agree/ }));
	await userEvent.click(screen.getByRole('button', { name: 'Confirm booking' }));

	const sent = post.mock.calls.at(-1)![1];
	expect(sent.consent).toBe(true);
	expect(sent.consentText).toContain('I agree that the hotel uses these allergy answers');
	expect(sent.consentLang).toBe('en');
	expect(sent.diet).toEqual([{ person: 1, allergens: ['eggs'] }]);
	expect(sent.rooms[0].offerId).toBe('o');
	expect(sent.rooms[0].picks).toEqual([{ packageId: 'b', date: '2027-01-11', dishes: [{ dishId: 'eggs', portions: 1 }, { dishId: 'pho', portions: 1 }] }]);
});
