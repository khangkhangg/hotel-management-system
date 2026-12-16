import { render, screen, fireEvent, waitFor, cleanup } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const api = vi.hoisted(() => ({ get: vi.fn() }));
const session = vi.hoisted(() => ({ effectiveRole: 'kitchen', timeZone: 'UTC', today: '2026-12-01' }));
vi.mock('#lib/api.ts', () => ({ api, errorText: (e: unknown) => String(e) }));
vi.mock('#lib/session.svelte.ts', () => ({ session }));

const meal = {
	date: '2026-12-01', slot: 'breakfast', from: '06:30', to: '10:00', asOf: '2026-12-01T06:10:00Z',
	total: 7, included: 5, ordered: 2, waiting: 24,
	dishes: [
		{ name: 'Pho bo', allergens: [], allergensRecorded: true, included: 5, ordered: 2, waiting: 0, rooms: [{ room: '201', included: 5, ordered: 2, waiting: 0 }] },
		{ name: 'Dinner set', allergens: [], allergensRecorded: true, included: 0, ordered: 0, waiting: 24, rooms: [{ room: '308', included: 0, ordered: 0, waiting: 24 }] }
	],
	allergies: [{ room: '205', guest: 2, allergens: ['gluten'], has: [], conflicts: [{ dish: 'Eggs and bread', allergens: ['gluten'] }], unrecorded: [], changed: false }],
	notAsked: [{ room: '103', guests: 2 }, { room: '302', guests: 1 }],
	asked: 4, changes: [], next: null, serving: [], closed: null
};
let answer: object = meal;

beforeEach(() => {
	answer = meal;
	api.get.mockReset().mockImplementation(async () => structuredClone(answer));
});

test('the cook sees the totals, the allergy block and what waits apart', async () => {
	render(Page);
	expect(await screen.findByText('Breakfast, 7 portions')).toBeInTheDocument();
	expect(screen.getByText('06:30 to 10:00. 5 included, 2 ordered.')).toBeInTheDocument();
	expect(screen.getByText('205, guest 2: Gluten')).toBeInTheDocument();
	expect(screen.getByText('3 guests not asked')).toBeInTheDocument();
	expect(screen.getByText(/Allergen lists are not verified/)).toBeInTheDocument();
	expect(screen.getByText('Waiting, do not cook yet: 24 portions')).toBeInTheDocument();
	expect(screen.queryByRole('button', { name: /Dinner set/ })).toBeNull();
});

test('tapping a dish shows its rooms', async () => {
	render(Page);
	const dish = await screen.findByRole('button', { name: /Pho bo/ });
	expect(screen.queryByText('Room 201: 7')).toBeNull();
	await fireEvent.click(dish);
	expect(screen.getByText('Room 201: 7')).toBeInTheDocument();
});

test('another date or meal time loads again, and a second look asks for changes', async () => {
	render(Page);
	await screen.findByText('Breakfast, 7 portions');
	expect(api.get).toHaveBeenLastCalledWith('/api/meals/kitchen?');
	await fireEvent.click(screen.getByRole('button', { name: 'Next day' }));
	await waitFor(() => expect(api.get).toHaveBeenLastCalledWith('/api/meals/kitchen?date=2026-12-02&slot=breakfast'));
	await fireEvent.click(screen.getByRole('button', { name: 'Refresh' }));
	await waitFor(() => expect(api.get).toHaveBeenCalledTimes(3));
	expect(api.get.mock.calls[2][0]).toContain('since=2026-12-01T06%3A10%3A00Z');
});

test('the print preview has the sheet with its allergy time and rooms', async () => {
	answer = { ...meal, allergies: [{ ...meal.allergies[0], room: '201' }] };
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Print' }));
	expect(screen.getByText('Allergies as of 6:10 AM')).toBeInTheDocument();
	expect(screen.getByRole('columnheader', { name: 'Pho bo' })).toBeInTheDocument();
	expect(screen.getByRole('row', { name: /201/ })).toHaveTextContent('Guest 2: Gluten, conflict');
});

test('an empty meal names the next one', async () => {
	answer = { ...meal, total: 0, included: 0, ordered: 0, waiting: 0, dishes: [], allergies: [], notAsked: [], next: { date: '2026-12-02', slot: 'breakfast', portions: 14 } };
	render(Page);
	expect(await screen.findByText('Nothing to cook for Breakfast')).toBeInTheDocument();
	expect(screen.getByText('Next: Breakfast, Dec 2, 14 portions.')).toBeInTheDocument();
});

test('two stays with no room yet can have the same guest number', async () => {
	const unassigned = { ...meal.allergies[0], room: '' };
	answer = { ...meal, allergies: [unassigned, unassigned] };
	render(Page);
	expect(await screen.findAllByText('No room yet, guest 2: Gluten')).toHaveLength(2);
});

test('booked portions show by date', async () => {
	render(Page);
	await screen.findByText('Breakfast, 7 portions');
	answer = { days: [{ date: '2026-12-02', slot: 'breakfast', dish: 'Pho bo', portions: 6 }] };
	await fireEvent.click(screen.getByRole('button', { name: 'Booked portions' }));
	expect(await screen.findByText('Dec 2, Breakfast')).toBeInTheDocument();
	expect(api.get).toHaveBeenLastCalledWith('/api/meals/kitchen?from=2026-12-01&to=2026-12-07');
});

test('a booked row says how many are expected to be eaten when that differs', async () => {
	render(Page);
	await screen.findByText('Breakfast, 7 portions');
	answer = { days: [{ date: '2026-12-02', slot: 'breakfast', dish: 'Pho bo', portions: 6, expected: 4 }, { date: '2026-12-02', slot: 'breakfast', dish: 'Eggs', portions: 2, expected: 2 }] };
	await fireEvent.click(screen.getByRole('button', { name: 'Booked portions' }));
	expect(await screen.findByText('Expect 4 eaten')).toBeInTheDocument();
	expect(screen.getAllByText(/Expect \d+ eaten/)).toHaveLength(1);
});

test('an expected figure without counted meals behind it says it rests on little data', async () => {
	render(Page);
	await screen.findByText('Breakfast, 7 portions');
	answer = { days: [{ date: '2026-12-02', slot: 'breakfast', dish: 'Pho bo', portions: 6, expected: 4, littleData: true }, { date: '2026-12-02', slot: 'breakfast', dish: 'Eggs', portions: 6, expected: 4 }] };
	await fireEvent.click(screen.getByRole('button', { name: 'Booked portions' }));
	expect(await screen.findByText('Expect 4 eaten, little data')).toBeInTheDocument();
	expect(screen.getAllByText(/Expect 4 eaten/)).toHaveLength(2);
});

test('the booked list says how many walk-ins are usual for a meal', async () => {
	render(Page);
	await screen.findByText('Breakfast, 7 portions');
	answer = { days: [{ date: '2026-12-02', slot: 'breakfast', dish: 'Pho bo', portions: 6, expected: 6 }], walkIns: [{ date: '2026-12-02', slot: 'breakfast', portions: 5 }] };
	await fireEvent.click(screen.getByRole('button', { name: 'Booked portions' }));
	expect(await screen.findByText('Usually 5 walk-ins')).toBeInTheDocument();
});

test('booked days more than 2 ahead are labelled early', async () => {
	render(Page);
	await screen.findByText('Breakfast, 7 portions');
	answer = { days: ['2026-12-03', '2026-12-04'].map((date) => ({ date, slot: 'breakfast', dish: 'Pho bo', portions: 6, expected: 6 })) };
	await fireEvent.click(screen.getByRole('button', { name: 'Booked portions' }));
	expect((await screen.findByText('Early')).closest('h3')).toHaveTextContent('Dec 4, Breakfast');
	expect(screen.getAllByText('Early')).toHaveLength(1);
});

test('a meal on tomorrow says Tomorrow and Booked portions still starts today', async () => {
	answer = { ...meal, date: '2026-12-02' };
	render(Page);
	expect(await screen.findByText('Tomorrow')).toBeInTheDocument();
	await fireEvent.click(screen.getByRole('button', { name: 'Booked portions' }));
	expect(api.get).toHaveBeenLastCalledWith('/api/meals/kitchen?from=2026-12-01&to=2026-12-07');
});

test('the cook switches to serve and opens the close panel', async () => {
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Close meal' }));
	expect(screen.getByRole('button', { name: 'Save counted' })).toBeInTheDocument();
	await fireEvent.click(screen.getByRole('button', { name: 'Serve' }));
	expect(screen.getByText('Nothing to serve at this meal')).toBeInTheDocument();
});

test('a closed meal shows who closed it, and the front desk cannot close', async () => {
	answer = { ...meal, closed: { kind: 'counted', by: 'Linh', at: '2026-12-01T10:05:00Z' } };
	render(Page);
	expect(await screen.findByText('Closed as counted by Linh at 10:05 AM.')).toBeInTheDocument();
	expect(screen.queryByRole('button', { name: 'Close meal' })).toBeNull();
	cleanup();
	answer = meal;
	session.effectiveRole = 'front_desk';
	render(Page);
	await screen.findByText('Breakfast, 7 portions');
	expect(screen.queryByRole('button', { name: 'Close meal' })).toBeNull();
	session.effectiveRole = 'kitchen';
});

test('history opens from the page', async () => {
	render(Page);
	await screen.findByText('Breakfast, 7 portions');
	answer = { closes: [] };
	await fireEvent.click(screen.getByRole('button', { name: 'History' }));
	expect(await screen.findByText('No meal was closed on these dates.')).toBeInTheDocument();
});

test('a walk-in figure resting on fewer than 2 days says there are not enough days yet', async () => {
	render(Page);
	await screen.findByText('Breakfast, 7 portions');
	answer = { days: [{ date: '2026-12-02', slot: 'breakfast', dish: 'Pho bo', portions: 6, expected: 6 }], walkIns: [{ date: '2026-12-02', slot: 'breakfast', portions: 0, weeks: 1 }] };
	await fireEvent.click(screen.getByRole('button', { name: 'Booked portions' }));
	expect(await screen.findByText('Not enough days yet')).toBeInTheDocument();
	expect(screen.queryByText(/Usually 0 walk-ins/)).toBeNull();
});

test('closing a meal with a room still waiting asks first, and a meal with no portions has no close button', async () => {
	answer = { ...meal, serving: [{ stay: 's1', room: '201', status: 'waiting', by: '', notAsked: 0, dishes: [{ id: 'd', name: 'Pho bo', portions: 2, served: 0 }], allergies: [] }] };
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Close meal' }));
	expect(screen.getByText(/Still waiting: 201/)).toBeInTheDocument();
	expect(screen.queryByRole('button', { name: 'Save counted' })).toBeNull();
	await fireEvent.click(screen.getByRole('button', { name: 'Close anyway' }));
	expect(await screen.findByRole('button', { name: 'Save counted' })).toBeInTheDocument();
	cleanup();
	answer = { ...meal, total: 0 };
	render(Page);
	await screen.findByText(/No portions to close/);
	expect(screen.queryByRole('button', { name: 'Close meal' })).toBeNull();
});

test('a walk-in line with no weeks at all, before the first close, says there are not enough days yet', async () => {
	render(Page);
	await screen.findByText('Breakfast, 7 portions');
	answer = { days: [{ date: '2026-12-02', slot: 'breakfast', dish: 'Pho bo', portions: 6, expected: 6 }], walkIns: [{ date: '2026-12-02', slot: 'breakfast', portions: 0 }] };
	await fireEvent.click(screen.getByRole('button', { name: 'Booked portions' }));
	expect(await screen.findByText('Not enough days yet')).toBeInTheDocument();
	expect(screen.queryByText(/Usually 0 walk-ins/)).toBeNull();
});
