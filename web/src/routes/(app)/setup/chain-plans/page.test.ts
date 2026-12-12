import { render, screen, fireEvent, within } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';
import { session } from '#lib/session.svelte.ts';

const get = vi.hoisted(() => vi.fn());
const post = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', () => ({ api: { get, post }, errorText: (e: unknown) => String(e) }));

test('a plan opens a contract panel that can add it to this property', async () => {
	get.mockImplementation(async (path: string) =>
		path === '/api/rate-plan-templates'
			? [{ id: 't1', name: 'Flexible', freeCancelUntilDays: 3, lateCancelPenalty: 'first_night', lateCancelPercent: null, mealPlan: 'breakfast' }]
			: [{ id: 'r1', name: 'Double' }]
	);
	post.mockResolvedValue({});
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Flexible' }));
	const panel = await screen.findByRole('dialog', { name: 'Flexible' });
	expect(within(panel).getByText('Free cancellation until 3 days before')).toBeInTheDocument();
	expect(within(panel).getByText('Fee of the first night')).toBeInTheDocument();
	await fireEvent.click(within(panel).getByRole('button', { name: 'Add to this property' }));
	expect(post).toHaveBeenCalledWith('/api/rate-plan-templates/t1/link', { roomTypeId: 'r1' });
});

const owner = { user: { id: 'u', name: 'U', email: 'u@x' }, organization: { id: 'o', name: 'O' }, memberships: [{ propertyId: 'p', propertyName: 'P', role: 'owner' as const }], viewAs: '' };
const plans = (stopped: boolean) => async (path: string) =>
	path === '/api/rate-plan-templates' ? [{ id: 't1', name: 'Flexible', freeCancelUntilDays: 3, lateCancelPenalty: 'none', lateCancelPercent: null, mealPlan: 'none', stopped }] : [{ id: 'r1', name: 'Double' }];

test('the owner stops a plan after a dialog that names the effect', async () => {
	session.current = owner;
	get.mockImplementation(plans(false));
	post.mockClear();
	post.mockResolvedValue({});
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Flexible' }));
	await fireEvent.click(await screen.findByRole('button', { name: 'Stop this plan' }));
	const ask = await screen.findByRole('dialog', { name: 'Stop Flexible?' });
	expect(within(ask).getByText(/Hotels that already added it keep it/)).toBeInTheDocument();
	expect(post).not.toHaveBeenCalled();
	await fireEvent.click(within(ask).getByRole('button', { name: 'Stop plan' }));
	expect(post).toHaveBeenCalledWith('/api/rate-plan-templates/t1/stop');
});

test('a stopped plan cannot be added to a property', async () => {
	session.current = owner;
	get.mockImplementation(plans(true));
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Flexible' }));
	const panel = await screen.findByRole('dialog', { name: 'Flexible' });
	expect(within(panel).getByText('Stopped. Hotels can no longer add it.')).toBeInTheDocument();
	expect(within(panel).queryByRole('button', { name: 'Add to this property' })).toBeNull();
	expect(within(panel).queryByRole('button', { name: 'Stop this plan' })).toBeNull();
});

test('the room type picker waits until there is a plan to add', async () => {
	session.current = owner;
	get.mockImplementation(async (path: string) => (path === '/api/rate-plan-templates' ? [] : [{ id: 'r1', name: 'Double' }]));
	render(Page);
	await screen.findByRole('button', { name: 'New chain rate plan' });
	expect(screen.queryByLabelText('Add to room type')).toBeNull();
});
