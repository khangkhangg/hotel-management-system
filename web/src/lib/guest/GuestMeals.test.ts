import { render, screen, within } from '@testing-library/svelte';
import userEvent from '@testing-library/user-event';
import { beforeEach, expect, test, vi } from 'vitest';
import GuestMeals from './GuestMeals.svelte';
import { translate } from './locale.ts';

const post = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { post } }));

const dish = (id: string, name: string, allergens: string[] = []) => ({ id, name, allergens, allergensRecorded: true, isDefault: id === 'bass' });
const data = {
	on: true,
	currency: 'USD',
	included: [{ date: '2026-12-05', slot: 'breakfast', dishes: [{ name: 'Eggs and bread', portions: 2 }] }],
	orders: [{ id: 'o1', date: '2026-12-05', slot: 'dinner', name: 'Lunch set', dishes: [{ name: 'Pho bo', portions: 1 }], amount: 1200, status: 'ordered', canCancel: true }],
	menu: [
		{
			packageId: 'set', name: 'Dinner set', description: '', price: 1800, perPerson: false, needsApproval: false, slot: 'dinner', from: '18:00', to: '21:30',
			dishes: [], choices: [[dish('bass', 'Sea bass', ['fish']), dish('pho', 'Pho bo')]], items: [],
			days: [{ date: '2026-12-05', state: 'closed' }, { date: '2026-12-06', state: 'open' }, { date: '2026-12-07', state: 'sold_out' }]
		}
	]
};
const t = (key: string, params: Record<string, string | number> = {}) => translate('en', key, params);
const changed = vi.fn();
const show = () => render(GuestMeals, { token: 'tk', data, locale: 'en', t, onchange: changed });

beforeEach(() => post.mockReset().mockResolvedValue({ requested: false }));

test('a guest orders for the first open day, and a failed send keeps its key for the next tap', async () => {
	post.mockRejectedValueOnce(new Error('offline'));
	show();
	expect(screen.getByText(/Sold out for Dec 7/)).toBeInTheDocument();
	expect(screen.getByText(/Contains fish/i)).toBeInTheDocument();
	await userEvent.selectOptions(screen.getByLabelText('Quantity'), '2');
	expect(screen.getByText('Total with taxes: $36.00')).toBeInTheDocument();
	await userEvent.click(screen.getByRole('button', { name: 'Order' }));
	await userEvent.click(screen.getByRole('button', { name: 'Order' }));
	const [first, second] = post.mock.calls;
	expect(second[0]).toBe('/api/manage/tk/meals');
	expect(second[1]).toMatchObject({ packageId: 'set', date: '2026-12-06', quantity: 2, dishIds: ['bass'] });
	expect(second[1].key).toBe(first[1].key);
	expect(changed).toHaveBeenCalledOnce();
});

test('a guest cancels their own order', async () => {
	show();
	const orders = screen.getByRole('list', { name: 'Your meals' });
	await userEvent.click(within(orders).getByRole('button', { name: 'Cancel Lunch set on Dec 5' }));
	expect(post).toHaveBeenCalledWith('/api/manage/tk/meals/o1/cancel');
});
