import { render, screen, fireEvent, waitFor, within } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import { toasts } from '#lib/ui/toast.svelte.ts';
import Page from './+page.svelte';

const get = vi.hoisted(() => vi.fn());
const post = vi.hoisted(() => vi.fn());
const patch = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', () => ({ api: { get, post, patch }, errorText: (e: unknown) => String(e) }));
vi.stubGlobal('matchMedia', () => ({ matches: false, addEventListener() {}, removeEventListener() {} }));

get.mockImplementation(async (path: string) =>
	path === '/api/room-types'
		? [{ id: 't', name: 'Studio' }]
		: [
				{ id: 'n', roomTypeId: 't', name: 'Flexible', lateCancelPenalty: 'none', mealPlan: 'none' },
				{ id: 'l', roomTypeId: 't', name: 'Monthly', lateCancelPenalty: 'none', mealPlan: 'none', monthlyRent: 140000, minNights: 28, maxNights: 365, freeCancelDays: 7, lateCancelCost: 'first_month' }
			]
);

test('a long stay row shows the badge, the monthly price, the cancel rule and Edit', async () => {
	render(Page);
	const row = (await screen.findByText('Monthly')).closest('tr')!;
	expect(row).toHaveTextContent('Long stay');
	expect(row).toHaveTextContent('Monthly $1,400.00, 28 to 365 nights');
	expect(row).toHaveTextContent('Free cancel until 7 days before, then first month');
	expect(row.querySelector('a')).toHaveAttribute('href', '/prices/plans/long-stay?plan=l');
	expect(screen.getByText('Flexible').closest('tr')!.querySelector('a')).toHaveAttribute('href', '/prices/rates?plan=n');
});

test('a new long stay plan carries its name and room type to the editor', async () => {
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'New rate plan' }));
	await fireEvent.click(screen.getByRole('button', { name: 'Long stay' }));
	await fireEvent.input(screen.getByRole('textbox', { name: 'Name' }), { target: { value: 'Monthly itemized' } });
	expect(screen.getByRole('link', { name: 'Continue' })).toHaveAttribute('href', '/prices/plans/long-stay?plan=new&type=t&name=Monthly+itemized');
});

test('a new nightly plan carries its meal plan', async () => {
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'New rate plan' }));
	await fireEvent.input(screen.getByRole('textbox', { name: 'Name' }), { target: { value: 'Half board' } });
	await fireEvent.input(screen.getByRole('textbox', { name: 'Meal plan' }), { target: { value: 'Breakfast included' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Create plan' }));
	expect(post).toHaveBeenCalledWith('/api/rate-plans', expect.objectContaining({ mealPlan: 'Breakfast included' }));
});

test('a created plan is in the list at once and a toast says so, with a way to set its rates', async () => {
	let plans: unknown[] = [];
	get.mockImplementation(async (path: string) => (path === '/api/room-types' ? [{ id: 't', name: 'Studio' }] : plans));
	post.mockImplementation(async () => {
		plans = [{ id: 'n', roomTypeId: 't', name: 'Half board', lateCancelPenalty: 'none', mealPlan: 'Breakfast' }];
		return { id: 'n' };
	});
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'New rate plan' }));
	await fireEvent.input(screen.getByRole('textbox', { name: 'Name' }), { target: { value: 'Half board' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Create plan' }));
	expect(await screen.findByText('Half board')).toBeInTheDocument();
	expect(toasts.items.map((x) => x.message)).toContain('Rate plan Half board created.');
});

test('New rate plan is not greyed out when there is no room type yet: it points to adding one', async () => {
	get.mockImplementation(async (path: string) => (path === '/api/room-types' ? [] : []));
	render(Page);
	const empty = await screen.findByRole('link', { name: 'Add a room type first' });
	expect(empty).toHaveAttribute('href', '/rooms');
});

test('Create plan is disabled only while the name is empty, and says so', async () => {
	get.mockImplementation(async (path: string) => (path === '/api/room-types' ? [{ id: 't', name: 'Studio' }] : path === '/api/rate-plans' ? [] : []));
	render(Page);
	await fireEvent.click((await screen.findAllByRole('button', { name: 'New rate plan' }))[0]);
	expect(screen.getByRole('button', { name: 'Create plan' })).toBeDisabled();
	expect(screen.getByText('Give the plan a name to create it.')).toBeInTheDocument();
	await fireEvent.input(screen.getByLabelText('Name'), { target: { value: 'Flexible' } });
	expect(screen.queryByText('Give the plan a name to create it.')).toBeNull();
});

test('a plan name and meal plan stop at 60 characters, so one long name cannot break the list', async () => {
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'New rate plan' }));
	expect(screen.getByLabelText('Name')).toHaveAttribute('maxlength', '60');
	expect(screen.getByLabelText('Meal plan')).toHaveAttribute('maxlength', '60');
});

test('a nightly plan with free days says so, from the field the API sends', async () => {
	get.mockImplementation(async (path: string) => (path === '/api/room-types' ? [{ id: 't', name: 'Studio' }] : [{ id: 'n', roomTypeId: 't', name: 'Flexible', freeCancelUntilDays: 2, lateCancelPenalty: 'first_night', mealPlan: '' }]));
	render(Page);
	const row = (await screen.findByText('Flexible')).closest('tr')!;
	expect(row).toHaveTextContent('Free until 2 days before arrival, then the first night');
});

test('a nightly plan shows its lowest price, and a plan without one says so', async () => {
	get.mockImplementation(async (path: string) => (path === '/api/room-types' ? [{ id: 't', name: 'Studio' }] : [
		{ id: 'n', roomTypeId: 't', name: 'Flexible', lateCancelPenalty: 'none', mealPlan: 'none', lowestPrice: 8000 },
		{ id: 'o', roomTypeId: 't', name: 'Saver', lateCancelPenalty: 'none', mealPlan: 'none', lowestPrice: null }
	]));
	render(Page);
	expect((await screen.findByText('Flexible')).closest('tr')!).toHaveTextContent('Studio$80.00');
	expect((await screen.findByText('Saver')).closest('tr')!).toHaveTextContent('StudioNone');
});

test('the owner sets the lowest price of a plan, and clears it with an empty field', async () => {
	get.mockImplementation(async (path: string) => (path === '/api/room-types' ? [{ id: 't', name: 'Studio' }] : [{ id: 'n', roomTypeId: 't', name: 'Flexible', lateCancelPenalty: 'none', mealPlan: 'none', lowestPrice: 8000 }]));
	patch.mockResolvedValue({});
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Lowest price' }));
	const field = screen.getByRole('textbox', { name: 'Lowest price' });
	expect(field).toHaveValue('80.00');
	await fireEvent.input(field, { target: { value: '95' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Save' }));
	expect(patch).toHaveBeenCalledWith('/api/rate-plans/n', { lowestPrice: 9500 });
	expect(toasts.items.map((x) => x.message)).toContain('Lowest price of Flexible saved.');
	await fireEvent.click(await screen.findByRole('button', { name: 'Lowest price' }));
	await fireEvent.input(screen.getByRole('textbox', { name: 'Lowest price' }), { target: { value: '' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Save' }));
	expect(patch).toHaveBeenLastCalledWith('/api/rate-plans/n', { lowestPrice: null });
});

test('a new nightly plan with a lowest price saves it with a patch right after the create', async () => {
	post.mockResolvedValue({ id: 'n' });
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'New rate plan' }));
	await fireEvent.input(screen.getByRole('textbox', { name: 'Name' }), { target: { value: 'Half board' } });
	await fireEvent.input(within(screen.getByRole('dialog', { name: 'New rate plan' })).getByLabelText('Lowest price'), { target: { value: '95' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Create plan' }));
	await waitFor(() => expect(patch).toHaveBeenCalledWith('/api/rate-plans/n', { lowestPrice: 9500 }));
});

test('a new plan with no lowest price makes no patch', async () => {
	patch.mockClear();
	post.mockResolvedValue({ id: 'n' });
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'New rate plan' }));
	await fireEvent.input(screen.getByRole('textbox', { name: 'Name' }), { target: { value: 'Half board' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Create plan' }));
	await waitFor(() => expect(post).toHaveBeenCalled());
	expect(patch).not.toHaveBeenCalled();
});

test('the lowest price panel warns when the room type ceiling is below it', async () => {
	get.mockImplementation(async (path: string) =>
		path === '/api/room-types' ? [{ id: 't', name: 'Studio' }] : path === '/api/price-limits' ? [{ roomTypeId: 't', floor: null, ceiling: 9000 }] : [{ id: 'n', roomTypeId: 't', name: 'Flexible', lateCancelPenalty: 'none', mealPlan: 'none', lowestPrice: 8000 }]
	);
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Lowest price' }));
	const field = within(screen.getByRole('dialog', { name: 'Lowest price' })).getByLabelText('Lowest price');
	await fireEvent.input(field, { target: { value: '95' } });
	expect(await screen.findByText(/highest price set for Studio is \$90\.00/)).toBeInTheDocument();
	await fireEvent.input(field, { target: { value: '85' } });
	expect(screen.queryByText(/highest price set for Studio/)).toBeNull();
});

