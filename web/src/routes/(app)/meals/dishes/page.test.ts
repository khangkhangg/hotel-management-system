import { render, screen, fireEvent, waitFor, within } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import Page from './+page.svelte';
import { toasts } from '#lib/ui/toast.svelte.ts';

const api = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn(), patch: vi.fn() }));
const session = vi.hoisted(() => ({ effectiveRole: 'kitchen', currency: 'USD' }));
vi.mock('#lib/api.ts', () => ({ api, errorText: (e: unknown) => String(e) }));
vi.mock('#lib/session.svelte.ts', () => ({ session }));

const line = (ingredientId: string, name: string, unitCost: number, quantity: number) => ({
	ingredientId, name, unit: 'kg', grade: 'A', qualityNote: '', quantity, unitCost
});
const phoBo = {
	id: 'd1', name: 'Pho bo', allergensRecorded: true, allergens: [], tags: [], inUse: true, hasPhoto: false, cost: 210,
	lines: [line('i1', 'Beef brisket', 1100, 100), line('i2', 'Rice noodles', 200, 150), line('i3', 'Beef bones', 400, 100), line('i4', 'Herbs', 600, 50)]
};
const ingredients = phoBo.lines.map((l) => ({ id: l.ingredientId, name: l.name, kind: 'food', unit: 'kg', packSize: 1000, unitCost: l.unitCost, grade: 'A', qualityNote: '' }));
let dishes: unknown[] = [];
let costShown = true;

beforeEach(() => {
	dishes = [phoBo];
	costShown = true;
	session.effectiveRole = 'kitchen';
	toasts.clear();
	api.get.mockReset().mockImplementation(async (path: string) =>
		path === '/api/meals/dishes' ? structuredClone({ dishes, allergens: ['eggs', 'milk'], costShown }) : structuredClone(ingredients)
	);
	api.post.mockReset().mockResolvedValue({ id: 'i9' });
	api.patch.mockReset().mockResolvedValue(undefined);
});

const open = async () => fireEvent.click(await screen.findByRole('button', { name: 'Pho bo' }));

test('an empty list asks for the first dish', async () => {
	dishes = [];
	render(Page);
	expect(await screen.findByText('Add your first dish')).toBeInTheDocument();
});

test('the list shows cost per portion, and none of these apart from not recorded', async () => {
	dishes = [phoBo, { ...phoBo, id: 'd2', name: 'Soup', allergensRecorded: false, cost: undefined }];
	render(Page);
	const row = (await screen.findByRole('button', { name: 'Pho bo' })).closest('tr')!;
	expect(row).toHaveTextContent('$2.10');
	expect(row).toHaveTextContent('None of these');
	expect(screen.getByRole('button', { name: 'Soup' }).closest('tr')).toHaveTextContent('Not recorded');
});

test('front desk reads dishes but cannot add or open one', async () => {
	session.effectiveRole = 'front_desk';
	costShown = false;
	render(Page);
	expect(await screen.findByText('Pho bo')).toBeInTheDocument();
	expect(screen.queryByRole('button', { name: 'Pho bo' })).toBeNull();
	expect(screen.queryByRole('button', { name: 'New dish' })).toBeNull();
	expect(screen.queryByText('Cost per portion')).toBeNull();
});

test('the cost per portion follows the amounts, and saving sends them', async () => {
	render(Page);
	await open();
	expect(screen.getByText('4 ingredients, $2.10 a portion')).toBeInTheDocument();
	await fireEvent.input(screen.getByLabelText('Beef brisket, g'), { target: { value: '200' } });
	expect(screen.getByText('4 ingredients, $3.20 a portion')).toBeInTheDocument();
	await fireEvent.click(screen.getByRole('button', { name: 'Save dish' }));
	await waitFor(() => expect(api.patch).toHaveBeenCalled());
	const [path, body] = api.patch.mock.calls[0];
	expect(path).toBe('/api/meals/dishes/d1');
	expect(body.lines[0]).toEqual({ ingredientId: 'i1', quantity: 200 });
});

test('a removed ingredient can be brought back', async () => {
	render(Page);
	await open();
	await fireEvent.click(screen.getByRole('button', { name: 'Remove Herbs' }));
	expect(screen.queryByLabelText('Herbs, g')).toBeNull();
	toasts.items[0].undo!.run();
	expect(await screen.findByLabelText('Herbs, g')).toBeInTheDocument();
});

test('a new dish says why Save is off until it has a name', async () => {
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'New dish' }));
	expect(screen.getByText(/Add a name to save./)).toBeInTheDocument();
	await fireEvent.input(screen.getByLabelText('Name'), { target: { value: 'Plain rice' } });
	expect(screen.queryByText(/Add a name to save./)).toBeNull();
});

test('none of these is sent as recorded with no allergens', async () => {
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'New dish' }));
	await fireEvent.input(screen.getByLabelText('Name'), { target: { value: 'Plain rice' } });
	expect(screen.getByText(/Allergens not recorded/)).toBeInTheDocument();
	await fireEvent.click(screen.getByLabelText('None of these'));
	await fireEvent.click(screen.getByRole('button', { name: 'Save dish' }));
	await waitFor(() => expect(api.post).toHaveBeenCalledWith('/api/meals/dishes', { name: 'Plain rice', names: {}, inUse: true, allergensRecorded: true, allergens: [], lines: [] }));
});

test('an ingredient that does not exist can be created and added', async () => {
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'New dish' }));
	await fireEvent.click(screen.getByRole('button', { name: 'Add ingredient' }));
	await fireEvent.input(screen.getByLabelText('Find ingredient'), { target: { value: 'Lime' } });
	expect(await screen.findByText('No ingredient called Lime.')).toBeInTheDocument();
	await fireEvent.input(screen.getByLabelText('Pack size'), { target: { value: '1' } });
	await fireEvent.input(screen.getByLabelText('Unit cost per kg'), { target: { value: '3.50' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Create and add' }));
	expect(await screen.findByLabelText('Lime, g')).toBeInTheDocument();
	expect(api.post).toHaveBeenCalledWith('/api/meals/ingredients', { name: 'Lime', kind: 'food', unit: 'kg', packSize: 1000, unitCost: 350, grade: 'A', qualityNote: '' });
});

test('changing a unit cost names the dishes it changes before saving', async () => {
	render(Page);
	await open();
	await fireEvent.click(screen.getByRole('button', { name: 'Beef brisket' }));
	const dialog = screen.getByRole('dialog');
	await fireEvent.input(within(dialog).getByLabelText('Unit cost per kg'), { target: { value: '14' } });
	expect(within(dialog).getByText('Changes the cost of 1 dishes: Pho bo')).toBeInTheDocument();
	await fireEvent.click(within(dialog).getByRole('button', { name: 'Save ingredient' }));
	await waitFor(() => expect(api.patch).toHaveBeenCalledWith('/api/meals/ingredients/i1', expect.objectContaining({ unitCost: 1400 })));
});

test('without cost no price is shown or sent', async () => {
	costShown = false;
	render(Page);
	await open();
	expect(screen.queryByText(/a portion/)).toBeNull();
	await fireEvent.click(screen.getByRole('button', { name: 'Beef brisket' }));
	expect(within(screen.getByRole('dialog')).queryByLabelText('Unit cost per kg')).toBeNull();
});
