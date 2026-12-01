import { render, screen, fireEvent, waitFor, within } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import PackageEditor from './PackageEditor.svelte';

const get = vi.hoisted(() => vi.fn());
const post = vi.hoisted(() => vi.fn());
const put = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', () => ({ api: { get, post, put }, errorText: (e: unknown) => String(e) }));
vi.mock('#lib/session.svelte.ts', () => ({ session: { currency: 'USD' } }));

const dish = (id: string, name: string, cost: number) => ({ id, name, cost, allergens: [], allergensRecorded: true, inUse: true, hasPhoto: false, lines: [] });
const dishes = [dish('eggs', 'Eggs and bread', 94), dish('pho', 'Pho bo', 210), dish('bass', 'Grilled sea bass', 446)];
const part = (over: object) => ({ dishId: null, name: '', quantity: 1, day: 'arrival', choice: 0, isDefault: false, priceShare: 0, vatPercent: null, ...over });
const anniversary = {
	id: 'p1', name: 'Anniversary dinner', category: 'anniversary', priceModel: 'included', price: 0, active: true, mealSlot: 'dinner',
	cutoffHours: null, noticeHours: 48, description: '', hasPhoto: false, roomTypeIds: ['deluxe'], roomIds: [],
	parts: [
		part({ dishId: 'bass', name: 'Grilled sea bass', cost: 446, quantity: 2, priceShare: 34 }),
		part({ name: 'Small cake', cost: 900, priceShare: 35 }),
		part({ name: 'Flowers', cost: 800, priceShare: 31, vatPercent: 8 })
	]
};

beforeEach(() => {
	get.mockReset().mockImplementation(async (url: string) =>
		url === '/api/room-types' ? [{ id: 'deluxe', name: 'Deluxe' }] : [{ id: 'r201', number: '201' }]
	);
	post.mockReset().mockResolvedValue({ id: 'new' });
	put.mockReset().mockResolvedValue(undefined);
});

const open = (pkg: unknown) => render(PackageEditor, { pkg: pkg as never, dishes, onclose: vi.fn(), onsaved: vi.fn() });

test('a breakfast package with a pick 1 of is saved with the first dish as default and the whole price', async () => {
	open(null);
	await fireEvent.input(screen.getByLabelText('Name'), { target: { value: 'Hotel breakfast' } });
	await fireEvent.input(screen.getByLabelText('Price'), { target: { value: '8' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Add “pick 1 of”' }));
	for (const id of ['eggs', 'pho']) await fireEvent.change(screen.getByLabelText('Add a choice'), { target: { value: id } });
	await fireEvent.click(screen.getByRole('button', { name: 'Save package' }));
	const choice = { quantity: 1, day: 'chosen', choice: 1, priceShare: 100, vatPercent: null };
	await waitFor(() =>
		expect(post).toHaveBeenCalledWith('/api/meals/packages', {
			name: 'Hotel breakfast', category: 'breakfast', priceModel: 'order', price: 800, active: true, mealSlot: 'breakfast',
			cutoffHours: null, noticeHours: null, staffOwner: null, setupNote: '', needsApproval: false, dailyLimit: null, description: '', roomTypeIds: [], roomIds: [],
			parts: [
				{ dishId: 'eggs', name: '', ...choice, isDefault: true },
				{ dishId: 'pho', name: '', ...choice, isDefault: false }
			]
		})
	);
});

test('a saved package shows its cost and share total, and is saved as it was', async () => {
	open(anniversary);
	expect(screen.getByText('Cost $25.92')).toBeInTheDocument();
	expect(screen.getByText('Price shares total 100%')).toBeInTheDocument();
	expect(screen.queryByLabelText('Price')).toBeNull();
	expect(await screen.findByRole('checkbox', { name: 'Deluxe' })).toBeChecked();
	await fireEvent.click(screen.getByRole('button', { name: 'Save package' }));
	await waitFor(() => expect(put).toHaveBeenCalled());
	const [url, body] = put.mock.calls[0];
	expect(url).toBe('/api/meals/packages/p1');
	expect(body.roomTypeIds).toEqual(['deluxe']);
	expect(body.parts).toEqual([
		{ dishId: 'bass', name: '', quantity: 2, day: 'arrival', choice: 0, isDefault: false, priceShare: 34, vatPercent: null },
		{ dishId: null, name: 'Small cake', cost: 900, quantity: 1, day: 'arrival', choice: 0, isDefault: false, priceShare: 35, vatPercent: null },
		{ dishId: null, name: 'Flowers', cost: 800, quantity: 1, day: 'arrival', choice: 0, isDefault: false, priceShare: 31, vatPercent: 8 }
	]);
});

test('an added item counts in the cost, and removing a part takes it out', async () => {
	open(anniversary);
	await fireEvent.click(screen.getByRole('button', { name: 'Add item' }));
	const item = screen.getByRole('group', { name: 'Part 4' });
	await fireEvent.input(within(item).getByLabelText('Item name'), { target: { value: 'Candles' } });
	await fireEvent.input(within(item).getByLabelText('Cost each'), { target: { value: '1.08' } });
	expect(screen.getByText('Cost $27.00')).toBeInTheDocument();
	await fireEvent.click(screen.getByRole('button', { name: 'Remove Candles' }));
	expect(screen.getByText('Cost $25.92')).toBeInTheDocument();
});

test('a server refusal keeps what was typed', async () => {
	put.mockRejectedValueOnce('The price shares must add up to 100.');
	open(anniversary);
	await fireEvent.click(screen.getByRole('button', { name: 'Save package' }));
	expect(await screen.findByRole('alert')).toHaveTextContent('add up to 100');
	expect(screen.getByLabelText('Name')).toHaveValue('Anniversary dinner');
});

test('an occasion package keeps its staff owner from the desk and its setup note', async () => {
	get.mockImplementation(async (url: string) => (url.startsWith('/api/colleagues') ? [{ id: 'lan', name: 'Lan', role: 'front_desk' }, { id: 'hoa', name: 'Hoa', role: 'kitchen' }] : []));
	open({ ...anniversary, staffOwner: null, setupNote: '' });
	await screen.findByRole('option', { name: 'Lan' });
	expect(screen.queryByRole('option', { name: 'Hoa' })).not.toBeInTheDocument();
	await fireEvent.change(screen.getByLabelText('Staff owner'), { target: { value: 'lan' } });
	await fireEvent.input(screen.getByLabelText('Setup note'), { target: { value: 'Set up before 18:00.' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Save package' }));
	await waitFor(() => expect(put).toHaveBeenCalledWith('/api/meals/packages/p1', expect.objectContaining({ staffOwner: 'lan', setupNote: 'Set up before 18:00.' })));
});
