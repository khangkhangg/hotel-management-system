import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const get = vi.hoisted(() => vi.fn());
const patch = vi.hoisted(() => vi.fn());
const post = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', () => ({ api: { get, patch, post }, errorText: (e: unknown) => String(e) }));
vi.mock('#lib/session.svelte.ts', () => ({ session: { role: 'owner', effectiveRole: 'owner', currency: 'USD', today: '2026-11-30' } }));

test('Add extra waits for the sales channels, because the panel has one price field for each', () => {
	get.mockReturnValue(new Promise(() => {}));
	render(Page);
	expect(screen.getByRole('button', { name: 'Add extra' })).toBeDisabled();
});

test('three tabs: packages with dishes sit beside extras, then room offers and seller packages', async () => {
	get.mockImplementation(async (url: string) => {
		if (url === '/api/meals/packages') return [{ id: 'p1', name: 'Lunch set', category: 'lunch', priceModel: 'order', price: 1200, cost: 141, marginPct: 88, active: true, parts: [] }];
		if (url === '/api/extras/overview') return { from: '2026-11-01', to: '2026-11-30', revenue: 0, kept: 0, keptPct: 0, sharePct: 0, lastYearRevenue: 0, extras: [], sources: [], suggestions: [] };
		if (url === '/api/meals/offers') return { offers: [], plans: [] };
		return [];
	});
	render(Page);
	expect(await screen.findByText('Lunch set')).toBeInTheDocument();
	expect(screen.getByRole('button', { name: 'New package' })).toBeInTheDocument();
	await fireEvent.click(screen.getByRole('button', { name: 'Room offers' }));
	expect(screen.getByText('No room offers yet')).toBeInTheDocument();
	expect(screen.queryByText('Lunch set')).toBeNull();
	await fireEvent.click(screen.getByRole('button', { name: 'Seller packages' }));
	expect(screen.getByRole('button', { name: 'New seller package' })).toBeInTheDocument();
});

test('room offers list their added price and margin, and open the editor', async () => {
	const offer = { id: 'o1', name: 'Anniversary night', ratePlanIds: ['fd'], addedPrice: 6500, priceModel: 'stay', saleFrom: '', saleTo: '', minNights: 1, onSale: true, description: '', hasPhoto: false, items: [], marginPct: 60, margin: 3908 };
	get.mockImplementation(async (url: string) => {
		if (url === '/api/meals/offers') return { offers: [offer], plans: [{ id: 'fd', name: 'Flexible', roomTypeId: 'd', roomType: 'Deluxe', price: 8000, freeCancelDays: 2, penalty: 'first_night' }] };
		if (url === '/api/extras/overview') return { from: '2026-11-01', to: '2026-11-30', revenue: 0, kept: 0, keptPct: 0, sharePct: 0, lastYearRevenue: 0, extras: [], sources: [], suggestions: [] };
		return [];
	});
	render(Page);
	await fireEvent.click(screen.getByRole('button', { name: 'Room offers' }));
	expect((await screen.findAllByText('Anniversary night')).length).toBeGreaterThan(0);
	expect(screen.getAllByText('$65.00 per stay').length).toBeGreaterThan(0);
	expect(screen.getAllByText('60% $39.08').length).toBeGreaterThan(0);
	await fireEvent.click(screen.getByRole('button', { name: 'New room offer' }));
	expect(screen.getByRole('button', { name: 'Save room offer' })).toBeInTheDocument();
});

test('the nudge names the sources and keeps the extra as it is written', async () => {
	get.mockImplementation(async (url: string) => {
		if (url === '/api/extras/overview') return { from: '2026-11-01', to: '2026-11-30', revenue: 1600, cost: 400, kept: 1200, keptPct: 75, sharePct: 6, lastYearRevenue: 0, extras: [], sources: [], suggestions: [{ extraName: 'Hoi An old town tour', source: 'direct', ratePct: 5, bestSource: 'booking_page', bestRatePct: 11 }] };
		if (url === '/api/meals/offers') return { offers: [], plans: [] };
		return [];
	});
	render(Page);
	expect(await screen.findByText('Direct guests buy extras on 5% of stays, Booking page guests on 11%.')).toBeInTheDocument();
	// the button was cut: it led to the reports page, where no offer can be made
	expect(screen.queryByRole('link', { name: /Offer Hoi An/ })).toBeNull();
	expect(screen.queryByText('Revenue')).toBeNull();
});

test('an extra with no cost says so and shows no margin', async () => {
	get.mockImplementation(async (url: string) => {
		if (url === '/api/extras?all=1') return [{ id: 'e1', name: 'Spa massage', kind: 'service', unit: 'each', price: 45000, active: true, cost: 0, marginPct: 100, prices: [] }];
		if (url === '/api/extras/overview') return { from: '2026-11-01', to: '2026-11-30', revenue: 0, cost: 0, kept: 0, keptPct: 0, sharePct: 0, lastYearRevenue: 0, extras: [], sources: [], suggestions: [] };
		if (url === '/api/meals/offers') return { offers: [], plans: [] };
		return [];
	});
	render(Page);
	expect(await screen.findByText('Spa massage')).toBeInTheDocument();
	expect(screen.getByText('Not set')).toBeInTheDocument();
	expect(screen.queryByText('100%')).toBeNull();
});

test('a sale of unknown cost shows what was kept as unknown, not as a number', async () => {
	get.mockImplementation(async (url: string) => {
		if (url === '/api/extras/overview') return { from: '2026-11-01', to: '2026-11-30', revenue: 1600, cost: null, kept: null, keptPct: null, sharePct: 6, lastYearRevenue: 0, extras: [], sources: [], suggestions: [] };
		if (url === '/api/meals/offers') return { offers: [], plans: [] };
		return [];
	});
	render(Page);
	expect(await screen.findByText(/What you kept is unknown, because an ingredient had no price\./)).toBeInTheDocument();
});

test('the extra name field stops at 100 characters', async () => {
	get.mockImplementation(async (url: string) => (url === '/api/extras/overview' ? { from: '2026-11-01', to: '2026-11-30', revenue: 0, kept: 0, keptPct: 0, sharePct: 0, lastYearRevenue: 0, extras: [], sources: [], suggestions: [] } : []));
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Add extra' }));
	expect(await screen.findByLabelText('Name')).toHaveAttribute('maxlength', '100');
});

test('a blank cost shows no margin in the panel, because 100% would be a false claim', async () => {
	get.mockImplementation(async (url: string) => (url === '/api/extras/overview' ? { from: '2026-11-01', to: '2026-11-30', revenue: 0, kept: 0, keptPct: 0, sharePct: 0, lastYearRevenue: 0, extras: [], sources: [], suggestions: [] } : []));
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Add extra' }));
	await fireEvent.input(await screen.findByLabelText('Price'), { target: { value: '100' } });
	expect(screen.getByText('Cost not set, so no margin.')).toBeInTheDocument();
	expect(screen.queryByText('Margin 100%')).toBeNull();
});

test('a cost of 0 can be saved and then shows as a cost, not as missing', async () => {
	post.mockResolvedValue({});
	get.mockImplementation(async (url: string) => {
		if (url === '/api/extras?all=1') return [{ id: 'e1', name: 'Late checkout', kind: 'service', unit: 'each', price: 100000, active: true, cost: 0, costSet: true, marginPct: 100, prices: [] }];
		if (url === '/api/extras/overview') return { from: '2026-11-01', to: '2026-11-30', revenue: 0, kept: 0, keptPct: 0, sharePct: 0, lastYearRevenue: 0, extras: [], sources: [], suggestions: [] };
		if (url === '/api/meals/offers') return { offers: [], plans: [] };
		return [];
	});
	render(Page);
	expect((await screen.findAllByText('100%')).length).toBeGreaterThan(0);
	await fireEvent.click(screen.getByRole('button', { name: 'Late checkout' }));
	expect(await screen.findByLabelText('Cost to you')).toHaveValue('0.00');
	await fireEvent.click(screen.getByRole('button', { name: 'Cancel' }));
	await fireEvent.click(screen.getByRole('button', { name: 'Add extra' }));
	await fireEvent.input(await screen.findByLabelText('Name'), { target: { value: 'Umbrella' } });
	await fireEvent.input(screen.getByLabelText('Price'), { target: { value: '100' } });
	await fireEvent.input(screen.getByLabelText('Cost to you'), { target: { value: '0' } });
	await fireEvent.click(screen.getAllByRole('button', { name: 'Add extra' }).at(-1)!);
	await waitFor(() => expect(post).toHaveBeenCalledWith('/api/extras', expect.objectContaining({ cost: 0, costSet: true })));
});

test('price and cost boxes group thousands as you type', async () => {
	get.mockImplementation(async (url: string) => (url === '/api/extras/overview' ? { from: '2026-11-01', to: '2026-11-30', revenue: 0, kept: 0, keptPct: 0, sharePct: 0, lastYearRevenue: 0, extras: [], sources: [], suggestions: [] } : []));
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Add extra' }));
	const price = await screen.findByLabelText('Price');
	await fireEvent.input(price, { target: { value: '450000' } });
	expect(price).toHaveValue('450,000');
	const cost = screen.getByLabelText('Cost to you');
	await fireEvent.input(cost, { target: { value: '1200000' } });
	expect(cost).toHaveValue('1,200,000');
});

test('an extra can be marked as arranged by the hotel and linked to a meal and a dish', async () => {
	patch.mockResolvedValue({});
	get.mockImplementation(async (url: string) => {
		if (url === '/api/extras?all=1') return [{ id: 'e1', name: 'Breakfast buffet', kind: 'service', unit: 'per_person_night', price: 120000, active: true, prices: [] }];
		if (url === '/api/extras/overview') return { from: '2026-11-01', to: '2026-11-30', revenue: 0, kept: 0, keptPct: 0, sharePct: 0, lastYearRevenue: 0, extras: [], sources: [], suggestions: [] };
		if (url === '/api/meals/offers') return { offers: [], plans: [] };
		if (url === '/api/meals/dishes') return { dishes: [{ id: 'd1', name: 'Eggs and bread' }] };
		return [];
	});
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Breakfast buffet' }));
	await fireEvent.click(await screen.findByLabelText('The hotel arranges this'));
	expect(screen.getByText('A request goes to the front desk when a guest books it')).toBeInTheDocument();
	await fireEvent.change(screen.getByLabelText('Meal slot'), { target: { value: 'breakfast' } });
	await fireEvent.change(await screen.findByLabelText('Dish'), { target: { value: 'd1' } });
	await fireEvent.click(screen.getByRole('button', { name: /^Save/ }));
	await waitFor(() => expect(patch).toHaveBeenCalledWith('/api/extras/e1', expect.objectContaining({ needsArranging: true, mealSlot: 'breakfast', mealDishId: 'd1' })));
});

test('a price that cannot be read is named at its field', async () => {
	get.mockImplementation(async (url: string) => {
		if (url === '/api/extras/overview') return { from: '2026-11-01', to: '2026-11-30', revenue: 0, kept: 0, keptPct: 0, sharePct: 0, lastYearRevenue: 0, extras: [], sources: [], suggestions: [] };
		if (url === '/api/meals/offers') return { offers: [], plans: [] };
		return [];
	});
	render(Page);
	const add = screen.getByRole('button', { name: 'Add extra' });
	await waitFor(() => expect(add).toBeEnabled());
	await fireEvent.click(add);
	expect(screen.queryByText('Enter a price above zero.')).toBeNull();
	for (const [label, low, zeroOk] of [['Price', 'Enter a price above zero.', false], ['Cost', 'Enter 0 or more.', true]] as const) {
		const field = screen.getByLabelText(label, { exact: false });
		await fireEvent.input(field, { target: { value: '-1' } });
		expect(screen.getByText(low), label).toBeInTheDocument();
		await fireEvent.input(field, { target: { value: '0' } });
		expect(screen.queryByText(low) === null, label).toBe(zeroOk);
		await fireEvent.input(field, { target: { value: 'abc' } });
		expect(screen.getByText('Enter the amount as a plain number, such as 12.50.'), label).toBeInTheDocument();
		expect(screen.queryByText(low), label).toBeNull();
		await fireEvent.input(field, { target: { value: '5' } });
		expect(screen.queryByText(low), label).toBeNull();
	}
});

test('the add form asks for a name and price only when one is missing', async () => {
	get.mockImplementation(async (url: string) => {
		if (url === '/api/extras/overview') return { from: '2026-11-01', to: '2026-11-30', revenue: 0, kept: 0, keptPct: 0, sharePct: 0, lastYearRevenue: 0, extras: [], sources: [], suggestions: [] };
		if (url === '/api/meals/offers') return { offers: [], plans: [] };
		return [];
	});
	render(Page);
	const add = screen.getByRole('button', { name: 'Add extra' });
	await waitFor(() => expect(add).toBeEnabled());
	await fireEvent.click(add);
	const hint = () => screen.queryByText('Enter a name and a base price to save.');
	expect(hint()).toBeInTheDocument();
	await fireEvent.input(screen.getByLabelText('Name', { exact: false }), { target: { value: 'Taxi' } });
	await fireEvent.input(screen.getByLabelText('Price', { exact: false }), { target: { value: '5' } });
	await fireEvent.input(screen.getByLabelText('Cost', { exact: false }), { target: { value: '-1' } });
	expect(hint()).toBeNull();
});

test('letters typed in Price are not repeated as grey hints in the seller price boxes', async () => {
	get.mockImplementation(async (url: string) => {
		if (url === '/api/sales-channels') return [{ id: 'c1', name: 'Booking.com', commissionBp: 1500 }];
		if (url === '/api/extras/overview') return { from: '2026-11-01', to: '2026-11-30', revenue: 0, kept: 0, keptPct: 0, sharePct: 0, lastYearRevenue: 0, extras: [], sources: [], suggestions: [] };
		if (url === '/api/meals/offers') return { offers: [], plans: [] };
		return [];
	});
	render(Page);
	const add = screen.getByRole('button', { name: 'Add extra' });
	await waitFor(() => expect(add).toBeEnabled());
	await fireEvent.click(add);
	const price = screen.getByLabelText('Price');
	await fireEvent.input(price, { target: { value: 'abc' } });
	expect(screen.getByLabelText('Booking.com')).not.toHaveAttribute('placeholder', 'abc');
	await fireEvent.input(price, { target: { value: '12' } });
	expect(screen.getByLabelText('Booking.com')).toHaveAttribute('placeholder', '12');
});
