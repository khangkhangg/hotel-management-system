import { render, screen, fireEvent, within } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';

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
