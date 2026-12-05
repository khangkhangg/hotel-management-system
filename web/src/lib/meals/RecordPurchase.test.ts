import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import RecordPurchase from './RecordPurchase.svelte';

const api = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn() }));
vi.mock('#lib/api.ts', () => ({ api, errorText: (e: Error) => e.message }));
const shrinkPhoto = vi.hoisted(() => vi.fn(async (file: Blob) => file));
vi.mock('#lib/photo.ts', () => ({ shrinkPhoto }));
vi.mock('#lib/session.svelte.ts', () => ({ session: { currency: 'USD' } }));

const line = (key: string, name: string, more: object) => ({ key, name, unit: 'kg', buy: 1000, unitCost: 1100, cost: 1100, ...more });
const lines = [
	line('brisket', 'Beef brisket', {}),
	line('item:flowers', 'Flowers', { unit: 'each', unitCost: 800, cost: 800 }),
	line('shelf', 'Jasmine rice', { buy: 0, cost: 0 })
];
const dishes = { dishes: [{ id: 'pho', name: 'Pho bo', cost: 210, lines: [{ ingredientId: 'brisket', quantity: 100, unitCost: 1100 }, { ingredientId: 'rest', quantity: 1000, unitCost: 100 }] }] };
const onsaved = vi.fn();
const open = (more: object = {}) => render(RecordPurchase, { open: true, lines, names: ['Hoa', 'Minh'], costShown: true, onsaved, ...more });
const paid = (name: string, value: string) => fireEvent.input(screen.getByLabelText(`Paid for ${name}`), { target: { value } });
const save = (name = /^Save purchase/) => screen.getByRole('button', { name }) as HTMLButtonElement;

beforeEach(() => {
	api.get.mockReset().mockResolvedValue(dishes);
	api.post.mockReset().mockResolvedValue({ id: 'p1' });
	onsaved.mockClear();
});

test('a name is picked, and the lines to buy are sent as paid', async () => {
	open();
	expect(screen.queryByLabelText('Paid for Jasmine rice')).toBeNull();
	expect(save().disabled).toBe(true);
	await fireEvent.click(screen.getByRole('button', { name: 'Hoa' }));
	expect(save().textContent).toContain('$19.00');
	await fireEvent.click(save());
	await waitFor(() => expect(onsaved).toHaveBeenCalled());
	expect(api.post).toHaveBeenCalledWith('/api/meals/purchases', {
		key: expect.any(String),
		buyer: 'Hoa',
		reason: '',
		lines: [
			{ key: 'brisket', name: 'Beef brisket', expectedQuantity: 1000, quantity: 1000, paid: 1100, usePrice: false },
			{ key: 'item:flowers', name: 'Flowers', expectedQuantity: 1000, quantity: 1000, paid: 800, usePrice: false }
		]
	});
});

test('Save says why it is off until a buyer is picked', async () => {
	open();
	expect(screen.getByText('Pick who bought to save.')).toBeInTheDocument();
	await fireEvent.click(screen.getByRole('button', { name: 'Hoa' }));
	expect(screen.queryByText('Pick who bought to save.')).toBeNull();
});

test('a changed price shows what it does to a dish and can be used', async () => {
	open();
	await fireEvent.click(screen.getByRole('button', { name: 'Minh' }));
	await paid('Beef brisket', '14.00');
	expect(screen.getByText('Beef brisket cost $14.00 per kg, up 27%.')).toBeInTheDocument();
	expect(screen.getByText('The list expected $11.00 per kg.')).toBeInTheDocument();
	expect(await screen.findByText('Pho bo would go from $2.10 to $2.40 a portion, up 14%.')).toBeInTheDocument();
	await fireEvent.click(screen.getByLabelText('Use this price for Beef brisket'));
	await fireEvent.input(screen.getByLabelText('Why is it different?'), { target: { value: 'Market price' } });
	await fireEvent.click(screen.getByLabelText('Flowers'));
	await fireEvent.click(save());
	await waitFor(() => expect(onsaved).toHaveBeenCalled());
	expect(api.post.mock.calls[0][1]).toMatchObject({ reason: 'Market price', lines: [{ key: 'brisket', paid: 1400, usePrice: true }] });
});

test('a failed save keeps the key, and a failed photo is sent again alone', async () => {
	api.post.mockRejectedValueOnce(new Error('offline')).mockResolvedValueOnce({ id: 'p1' }).mockRejectedValueOnce(new Error('too big'));
	open();
	await fireEvent.click(screen.getByRole('button', { name: 'Hoa' }));
	const photo = new File(['x'], 'receipt.png', { type: 'image/png' });
	await fireEvent.change(screen.getByLabelText('Receipt photo'), { target: { files: [photo] } });
	await fireEvent.click(save());
	expect(await screen.findByText('offline')).toBeInTheDocument();
	await fireEvent.click(save());
	expect(await screen.findByText('The purchase is saved, but the photo is not. too big')).toBeInTheDocument();
	expect(api.post.mock.calls[1][1].key).toBe(api.post.mock.calls[0][1].key);
	await fireEvent.click(screen.getByRole('button', { name: 'Send photo again' }));
	await waitFor(() => expect(onsaved).toHaveBeenCalled());
	expect(api.post).toHaveBeenLastCalledWith('/api/meals/purchases/p1/photo', photo);
	expect(api.post).toHaveBeenCalledTimes(4);
});

test('hidden cost shows no expected money and offers no price change', async () => {
	open({ costShown: false, lines: [line('brisket', 'Beef brisket', { unitCost: undefined, cost: undefined })] });
	expect((screen.getByLabelText('Paid for Beef brisket') as HTMLInputElement).value).toBe('');
	await paid('Beef brisket', '14');
	expect(screen.queryByText(/expected|Use this price/)).toBeNull();
	expect(api.get).not.toHaveBeenCalled();
});

test('with no kitchen names it says who adds them', () => {
	open({ names: [] });
	expect(screen.getByText('A manager adds the kitchen names under Meal times before a purchase can be recorded.')).toBeInTheDocument();
});

test('buying an amount that waits asks why', async () => {
	open({ lines: [line('brisket', 'Beef brisket', { buy: 2000 })], waits: { brisket: 1000 } });
	await fireEvent.click(screen.getByRole('button', { name: 'Hoa' }));
	await fireEvent.input(screen.getByLabelText('Beef brisket bought, g'), { target: { value: '1000' } });
	expect(screen.queryByLabelText('Why buy before approval?')).toBeNull();
	await fireEvent.input(screen.getByLabelText('Beef brisket bought, g'), { target: { value: '2000' } });
	expect(save().disabled).toBe(true);
	await fireEvent.input(screen.getByLabelText('Why buy before approval?'), { target: { value: 'Guests early' } });
	await fireEvent.click(save());
	await waitFor(() => expect(onsaved).toHaveBeenCalled());
	expect(api.post.mock.calls[0][1]).toMatchObject({ reason: 'Guests early' });
});

test('a waiting list opens with the Buy now amounts, and held items unticked', () => {
	open({ lines: [line('brisket', 'Beef brisket', { buy: 2000, cost: 2200 }), line('butter', 'Butter', {})], waits: { brisket: 1000, butter: 0 } });
	expect((screen.getByLabelText('Beef brisket bought, g') as HTMLInputElement).value).toBe('1000');
	expect((screen.getByLabelText('Paid for Beef brisket') as HTMLInputElement).value).toBe('11.00');
	expect((screen.getByLabelText('Butter') as HTMLInputElement).checked).toBe(false);
});

test('the receipt photo is shrunk before it is sent', async () => {
	const small = new Blob(['small'], { type: 'image/jpeg' });
	shrinkPhoto.mockResolvedValueOnce(small);
	open();
	await fireEvent.click(screen.getByRole('button', { name: 'Hoa' }));
	await fireEvent.change(screen.getByLabelText('Receipt photo'), { target: { files: [new File(['big'], 'r.jpg', { type: 'image/jpeg' })] } });
	await fireEvent.click(save());
	await waitFor(() => expect(api.post).toHaveBeenCalledWith('/api/meals/purchases/p1/photo', small));
});

