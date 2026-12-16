import { cleanup, render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import { session } from '#lib/session.svelte.ts';
import { plainMoney } from '#lib/prices/grid.ts';
import { afterEach, beforeEach, expect, test, vi } from 'vitest';
import { ApiError } from '#lib/api.ts';
import Page from './+page.svelte';

const { get, put } = vi.hoisted(() => ({ get: vi.fn(), put: vi.fn() }));
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get, put } }));
// the grids hold 2026-12 nights, so "today" stays put and they never turn into past nights
beforeEach(() => { vi.useFakeTimers({ toFake: ['Date'] }); vi.setSystemTime(new Date('2026-12-08T12:00:00')); });
afterEach(() => vi.useRealTimers());
vi.stubGlobal('matchMedia', () => ({ matches: false, addEventListener() {}, removeEventListener() {} }));

test('a refused second save names the other editor, keeps what was typed and then saves over the fresh price', async () => {
	let price = 10000;
	get.mockImplementation(async (path: string) =>
		path.startsWith('/api/price-grid')
			? [{ ratePlanId: 'p', ratePlanName: 'Flexible', roomTypeId: 't', roomType: 'Deluxe', floor: null, ceiling: null, days: [{ date: '2026-12-10', price, sold: 0, total: 4, closed: false, minStay: 1 }] }]
			: []
	);
	put.mockImplementationOnce(async () => {
		price = 14000;
		throw new ApiError(409, 'changed', 'Someone saved this before you did.', undefined, { changedBy: 'Linh' });
	});
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: /Deluxe/ }));
	const field = screen.getByLabelText('Price for this night');
	await fireEvent.input(field, { target: { value: '120' } });
	await fireEvent.submit(document.getElementById('night-form')!);
	await waitFor(() => expect(document.getElementById('night-form')!).toHaveTextContent('Linh changed this just before you. What you typed is kept.'));
	expect(field).toHaveValue('120');
	await fireEvent.submit(document.getElementById('night-form')!);
	await waitFor(() => expect(put).toHaveBeenCalledTimes(2));
	expect(put.mock.calls[0][1].changes[0].expected).toEqual({ price: 10000, closed: false, minStay: 1 });
	expect(put.mock.calls[1][1].changes[0]).toMatchObject({ price: 12000, expected: { price: 14000, closed: false, minStay: 1 } });
});

test('a refused bulk save keeps the typed price', async () => {
	get.mockImplementation(async (path: string) =>
		path.startsWith('/api/price-grid')
			? [{ ratePlanId: 'p', ratePlanName: 'Flexible', roomTypeId: 't', roomType: 'Deluxe', floor: null, ceiling: null, days: [{ date: '2026-12-10', price: 10000, sold: 0, total: 4, closed: false, minStay: 1 }] }]
			: []
	);
	put.mockReset();
	put.mockRejectedValueOnce(new ApiError(409, 'changed', 'x', undefined, { changedBy: 'Linh' }));
	render(Page);
	await screen.findByRole('button', { name: /Deluxe/ });
	await fireEvent.click(screen.getByRole('button', { name: 'Set rates' }));
	const field = screen.getByRole('textbox', { name: 'Deluxe' });
	await fireEvent.input(field, { target: { value: '120' } });
	await fireEvent.submit(document.getElementById('set-form')!);
	await waitFor(() => expect(document.getElementById('set-form')!).toHaveTextContent('Linh changed this just before you. What you typed is kept.'));
	expect(screen.getByRole('textbox', { name: 'Deluxe' })).toHaveValue('120');
	expect(put.mock.calls[0][1].changes[0].expected).toEqual({ price: 10000, closed: false, minStay: 1 });
});

test('the price for one night opens with thousands separators, like the number the person sees in the list', async () => {
	get.mockImplementation(async (path: string) => (path.startsWith('/api/price-grid') ? [{ ratePlanId: 'p', ratePlanName: 'Flexible', roomTypeId: 't', roomType: 'Deluxe', floor: null, ceiling: null, days: Array.from({ length: 30 }, (_, i) => ({ date: new Date(Date.now() + i * 864e5).toISOString().slice(0, 10), price: 1397750, sold: 0, total: 4, closed: false, minStay: 1 })) }] : []));
	render(Page);
	await fireEvent.click((await screen.findAllByRole('button', { name: /Deluxe/ }))[0]);
	await waitFor(() => expect(screen.getByLabelText('Price for this night')).toHaveValue('13,977.50'));
});

const grid = (days = [{ date: '2026-12-10', price: 10000, sold: 0, total: 4, closed: false, minStay: 1 }]) => [{ ratePlanId: 'p', ratePlanName: 'Flexible', roomTypeId: 't', roomType: 'Deluxe', floor: null, ceiling: null, days }];

async function openSetRates() {
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: /Deluxe/ }));
	await fireEvent.click(screen.getByRole('button', { name: 'Set rates' }));
}

test('a price field says its currency and shows thousands separators once typed', async () => {
	get.mockImplementation(async (path: string) => (path.startsWith('/api/price-grid') ? grid() : []));
	await openSetRates();
	const field = screen.getByRole('textbox', { name: 'Deluxe' });
	expect(document.getElementById('set-form')).toHaveTextContent('$');
	await fireEvent.input(field, { target: { value: '1234.5' } });
	expect(field).toHaveValue('1,234.5'); // grouped while typing, before the field is left
	await fireEvent.blur(field);
	expect(field).toHaveValue('1,234.50');
});

test('a range longer than 14 nights sets every night in it, past the nights shown', async () => {
	get.mockImplementation(async (path: string) => (path.startsWith('/api/price-grid') ? grid() : []));
	put.mockReset();
	await openSetRates();
	await fireEvent.input(screen.getByRole('textbox', { name: 'Deluxe' }), { target: { value: '100' } });
	await fireEvent.input(screen.getByLabelText('From night'), { target: { value: '2026-12-01' } });
	await fireEvent.input(screen.getByLabelText('To night'), { target: { value: '2027-01-04' } });
	await fireEvent.submit(document.getElementById('set-form')!);
	await waitFor(() => expect(put).toHaveBeenCalled());
	const changes = put.mock.calls.flatMap((c) => c[1].changes);
	expect(changes).toHaveLength(35);
	expect(changes[0]).toMatchObject({ ratePlanId: 'p', date: '2026-12-01', price: 10000 });
	expect(changes.at(-1)).toMatchObject({ date: '2027-01-04', price: 10000 });
});

test('after the owner sets a price the suggestion for that night is not offered again', async () => {
	const suggestion = { date: '2026-12-10', ratePlanId: 'p', ratePlanName: 'Flexible', roomType: 'Deluxe', current: 10000, price: 11000, occupancy: 0.75, competitor: null, reasons: [], held: '', confidence: 'low', sold: 3, total: 4, floor: null, ceiling: null };
	get.mockImplementation(async (path: string) => (path.startsWith('/api/price-grid') ? grid() : path.startsWith('/api/price-suggestions') ? [suggestion] : path === '/api/suggestions' ? (put.mock.calls.length ? [] : [suggestion]) : []));
	put.mockReset();
	await openSetRates();
	expect(await screen.findByRole('link', { name: 'Review 1 suggestion' })).toBeInTheDocument();
	await fireEvent.input(screen.getByRole('textbox', { name: 'Deluxe' }), { target: { value: '120' } });
	await fireEvent.submit(document.getElementById('set-form')!);
	await waitFor(() => expect(put).toHaveBeenCalled());
	await waitFor(() => expect(screen.queryByRole('link', { name: 'Review 1 suggestion' })).not.toBeInTheDocument());
});

test('two rows of one room type are told apart by their plan name, and a plan named like the room adds nothing', async () => {
	const row = (id: string, plan: string, type = 'Deluxe') => ({ ratePlanId: id, ratePlanName: plan, roomTypeId: 't', roomType: type, floor: null, ceiling: null, days: [{ date: '2026-12-10', price: 10000, sold: 0, total: 4, closed: false, minStay: 1 }] });
	get.mockImplementation(async (path: string) => (path.startsWith('/api/price-grid') ? [row('p', 'Flexible'), row('q', 'Non-refundable'), row('s', 'Suite', 'Suite')] : []));
	render(Page);
	expect(await screen.findByText('Non-refundable · 4 rooms')).toBeInTheDocument();
	expect(screen.getByText('Flexible · 4 rooms')).toBeInTheDocument();
	expect(screen.getByText('4 rooms')).toBeInTheDocument();
});

test('a suggestion that would not change the price is not counted for review', async () => {
	const s = { date: '2026-12-10', ratePlanId: 'p', ratePlanName: 'Flexible', roomTypeId: 't', roomType: 'Deluxe', current: 10000, price: 10000, occupancy: 0.75, competitor: null, reasons: [], held: '', confidence: 'low', sold: 3, total: 4, floor: null, ceiling: null };
	get.mockImplementation(async (path: string) => (path.startsWith('/api/price-grid') ? grid() : path.startsWith('/api/price-suggestions') ? [s] : []));
	render(Page);
	await screen.findByRole('button', { name: /Deluxe/ });
	expect(screen.queryByRole('link', { name: /Review/ })).not.toBeInTheDocument();
});

test('arriving from a room type opens the prices with that type selected', async () => {
	const row = (id: string, name: string) => ({ ratePlanId: 'p', ratePlanName: 'Flexible', roomTypeId: id, roomType: name, floor: null, ceiling: null, days: [{ date: '2026-12-10', price: 10000, sold: 0, total: 4, closed: false, minStay: 1 }] });
	get.mockImplementation(async (path: string) => (path.startsWith('/api/price-grid') ? [row('t', 'Deluxe'), row('s', 'Suite')] : []));
	localStorage.setItem('rates.view', 'list');
	history.pushState({}, '', '/prices/rates?type=Suite');
	render(Page);
	await waitFor(() => expect(screen.getByRole('button', { name: 'Suite' })).toHaveAttribute('aria-pressed', 'true'));
	history.pushState({}, '', '/');
	localStorage.removeItem('rates.view');
});

function asRole(role: string, viewAs = '') {
	session.current = { user: { id: 'u', name: 'Lan', email: 'l@x' }, organization: { id: 'o', name: 'S' }, memberships: [{ propertyId: '', propertyName: '', role }], viewAs } as never;
}
const capped = { ratePlanId: 'p', ratePlanName: 'Flexible', roomTypeId: 't', roomType: 'Deluxe', floor: null, ceiling: 12000, days: [{ date: '2026-12-10', price: 10000, sold: 0, total: 4, closed: false, minStay: 1 }] };
async function typeAboveCeiling() {
	get.mockImplementation(async (path: string) => (path.startsWith('/api/price-grid') ? [capped] : []));
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: /Deluxe/ }));
	await fireEvent.input(screen.getByLabelText('Price for this night'), { target: { value: '150' } });
}

test('an owner can save a price above the ceiling with a typed reason', async () => {
	asRole('owner');
	put.mockReset();
	put.mockResolvedValue({});
	await typeAboveCeiling();
	await fireEvent.input(screen.getByLabelText('Why is this price outside the limits?'), { target: { value: 'Concert night' } });
	await fireEvent.submit(document.getElementById('night-form')!);
	await waitFor(() => expect(put).toHaveBeenCalledTimes(1));
	expect(put.mock.calls[0][1].override).toEqual({ reason: 'Concert night' });
});

test('revenue gets no override box, even when an owner views as revenue', async () => {
	for (const [role, viewAs] of [['revenue', ''], ['owner', 'revenue']]) {
		asRole(role, viewAs);
		await typeAboveCeiling();
		expect(screen.queryByLabelText('Why is this price outside the limits?')).toBeNull();
		cleanup();
	}
});

test('a night that has passed cannot be saved and says why before Save', async () => {
	asRole('owner');
	session.properties = [{ id: 'p1', name: 'P', currency: 'VND', today: '2026-12-11', timeZone: 'UTC' }];
	session.activeProperty = 'p1';
	await typeAboveCeiling(); // the capped night is 2026-12-10, one day before "today"
	expect(screen.getByText('That night has already passed, so its price cannot change.')).toBeInTheDocument();
	expect(screen.getByRole('button', { name: /^Save/ })).toBeDisabled();
	session.properties = [];
});

test('once an owner types a reason the red limit block becomes a neutral note', async () => {
	asRole('owner');
	await typeAboveCeiling();
	expect(screen.getByRole('alert')).toHaveTextContent('The maximum for Deluxe');
	await fireEvent.input(screen.getByLabelText('Why is this price outside the limits?'), { target: { value: 'Concert night' } });
	expect(screen.queryByRole('alert')).toBeNull();
	expect(screen.getByText('Outside your limits. Saved with your reason.')).toBeInTheDocument();
});

test('on a phone the 30 nights fold into weeks and the review action stays in reach', async () => {
	vi.stubGlobal('matchMedia', () => ({ matches: true, addEventListener() {}, removeEventListener() {} }));
	asRole('owner');
	const days = Array.from({ length: 14 }, (_, i) => ({ date: `2026-12-${String(7 + i).padStart(2, '0')}`, price: 10000, sold: 0, total: 4, closed: false, minStay: 1 }));
	const sug = { date: '2026-12-08', ratePlanId: 'p', roomType: 'Deluxe', current: 10000, price: 9000, occupancy: 0.1, competitor: null, reasons: [], held: '', confidence: 'low', sold: 0, total: 4, floor: null, ceiling: null };
	get.mockImplementation(async (path: string) => (path.startsWith('/api/price-grid') ? [{ ...capped, ceiling: null, days }] : path.startsWith('/api/price-suggestions') ? [sug] : []));
	render(Page);
	await waitFor(() => expect(document.querySelectorAll('details.week').length).toBe(2));
	// the two paging arrows share one row on a phone, so they are icons with a hidden name
	expect(screen.getByRole('button', { name: 'Previous 30 nights' }).querySelector('.visually-hidden')).not.toBeNull();
	expect(screen.getAllByRole('link', { name: /Check 1 suggested price/ }).length).toBe(1);
	const bar = document.querySelector('.reviewbar a');
	// in the flow above the weeks, never floating over their rows
	expect(bar).not.toBeNull();
	expect(bar!.compareDocumentPosition(document.querySelector('details.week')!) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
	vi.stubGlobal('matchMedia', () => ({ matches: false, addEventListener() {}, removeEventListener() {} }));
});

test('on a phone a week with one night reads 1 night, not 1 nights', async () => {
	vi.stubGlobal('matchMedia', () => ({ matches: true, addEventListener() {}, removeEventListener() {} }));
	asRole('owner');
	const days = Array.from({ length: 8 }, (_, i) => ({ date: `2026-12-${String(7 + i).padStart(2, '0')}`, price: 10000, sold: 0, total: 4, closed: false, minStay: 1 }));
	const sug = { date: '2026-12-08', ratePlanId: 'p', roomType: 'Deluxe', current: 10000, price: 9000, occupancy: 0.1, competitor: null, reasons: [], held: '', confidence: 'low', sold: 0, total: 4, floor: null, ceiling: null };
	get.mockImplementation(async (path: string) => (path.startsWith('/api/price-grid') ? [{ ...capped, ceiling: null, days }] : path.startsWith('/api/price-suggestions') ? [sug] : []));
	render(Page);
	await waitFor(() => expect(document.querySelectorAll('details.week').length).toBe(2));
	expect(screen.getByText(/, 1 night$/)).toBeInTheDocument();
	vi.stubGlobal('matchMedia', () => ({ matches: false, addEventListener() {}, removeEventListener() {} }));
});

const openNight = async () => {
	get.mockImplementation(async (path: string) => (path.startsWith('/api/price-grid') ? grid() : []));
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: /Deluxe/ }));
	return screen.getByLabelText('Price for this night');
};

test('nothing changed means nothing to save', async () => {
	const field = await openNight();
	const save = () => document.querySelector('button[form="night-form"]')!;
	expect(save()).toBeDisabled();
	expect(save()).toHaveTextContent(/^Save$/);
	await fireEvent.input(field, { target: { value: '120' } });
	expect(save()).toBeEnabled();
});

test('a price of zero says why, and letters stay in the field with a reason', async () => {
	const field = await openNight();
	await fireEvent.input(field, { target: { value: '0' } });
	expect(screen.getByText('The price must be above 0. To stop selling this night, tick Closed.')).toBeInTheDocument();
	await fireEvent.input(field, { target: { value: 'abc' } });
	expect(field).toHaveValue('abc');
	expect(screen.getByText('Use digits only, such as 100.00.')).toBeInTheDocument();
});

test('a suggestion held at the lowest price of the plan says so', async () => {
	vi.stubGlobal('matchMedia', () => ({ matches: true, addEventListener() {}, removeEventListener() {} }));
	asRole('owner');
	const sug = { date: '2026-12-10', ratePlanId: 'p', ratePlanName: 'Flexible', roomTypeId: 't', roomType: 'Deluxe', current: 10000, price: 9000, occupancy: 0.1, competitor: null, reasons: [], held: 'lowest', confidence: 'low', sold: 0, total: 4, floor: null, ceiling: null };
	get.mockImplementation(async (path: string) => (path.startsWith('/api/price-grid') ? grid() : path.startsWith('/api/price-suggestions') ? [sug] : []));
	render(Page);
	expect(await screen.findByText('Held at the lowest price')).toBeInTheDocument();
	vi.stubGlobal('matchMedia', () => ({ matches: false, addEventListener() {}, removeEventListener() {} }));
});

const lowestGrid = (lowest: number | null) => [{ ratePlanId: 'p', ratePlanName: 'Flexible', roomTypeId: 't', roomType: 'Deluxe', floor: null, ceiling: null, lowest, days: [{ date: '2026-12-10', price: 10000, sold: 0, total: 4, closed: false, minStay: 1 }] }];

test('a save refused below the lowest price keeps the grid, says the price with its currency, once', async () => {
	get.mockImplementation(async (path: string) => (path.startsWith('/api/price-grid') ? lowestGrid(9999999900) : []));
	put.mockReset();
	put.mockRejectedValueOnce(new ApiError(400, 'below_lowest', 'That price is below the lowest price of this rate plan, 99,999,999.'));
	render(Page);
	await screen.findByRole('button', { name: /Deluxe/ });
	await fireEvent.click(screen.getByRole('button', { name: 'Set rates' }));
	await fireEvent.input(screen.getByRole('textbox', { name: 'Deluxe' }), { target: { value: '120' } });
	await fireEvent.submit(document.getElementById('set-form')!);
	await waitFor(() => expect(document.querySelectorAll('.notice.danger')).toHaveLength(1));
	expect(document.querySelector('.notice.danger')!.textContent).toContain(plainMoney(9999999900, session.currency));
	expect(screen.getAllByRole('button', { name: /Deluxe/ }).length).toBeGreaterThan(0);
});

test('a night cell is named with its rate plan, and the night panel shows the plan lowest price', async () => {
	get.mockImplementation(async (path: string) => (path.startsWith('/api/price-grid') ? lowestGrid(8000) : []));
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: /Deluxe, Flexible/ }));
	await waitFor(() => expect(screen.getAllByText(plainMoney(8000, session.currency)).length).toBeGreaterThan(0));
	expect(screen.queryByText('No floor or ceiling set.')).toBeNull();
});
