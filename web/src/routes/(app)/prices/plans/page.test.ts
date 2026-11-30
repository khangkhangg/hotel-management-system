import { render, screen, fireEvent } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const get = vi.hoisted(() => vi.fn());
const post = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', () => ({ api: { get, post }, errorText: (e: unknown) => String(e) }));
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
