import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const { get, post } = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn() }));
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get, post, put: vi.fn(), del: vi.fn() } }));
vi.stubGlobal('matchMedia', () => ({ matches: false, addEventListener() {}, removeEventListener() {} }));

test('a new rule with no booking-site history says there is nothing to compare, not Net 0', async () => {
	get.mockImplementation(async (path: string) => (path.includes('board') ? { rules: [], suggestions: [] } : path.includes('room-types') ? [{ id: 't', name: 'Deluxe' }] : []));
	post.mockResolvedValue({ nights: 0, moved: 0, soldDirect: 0, empty: 0, net: 0 });
	render(Page);
	await fireEvent.click((await screen.findAllByRole('button', { name: 'New rule' }))[0]);
	await waitFor(() => expect(screen.getByText('No booking-site sales in the last 90 days, so there is nothing to compare yet.')).toBeInTheDocument());
	expect(screen.queryByText(/^Net/)).toBeNull();
});

test('a rule with dates shows them as Dec 20, not as 2026-12-20', async () => {
	const rule = { id: 'r', kind: 'auto_close', roomTypeId: null, from: '2026-12-20', to: '2026-12-28', value: 2, percent: 0, active: true, weekdays: 127 };
	get.mockImplementation(async (path: string) => (path.includes('board') ? { rules: [{ ...rule, result: { nights: 0, moved: 0, soldDirect: 0, empty: 0, net: 0 } }], suggestions: [] } : path.includes('room-types') ? [{ id: 't', name: 'Deluxe' }] : []));
	render(Page);
	expect(await screen.findByText(/From Dec 20 to Dec 28/)).toBeInTheDocument();
});

test('the new rule panel does not say Rule twice in a row', async () => {
	get.mockImplementation(async (path: string) => (path.includes('board') ? { rules: [], suggestions: [] } : path.includes('room-types') ? [{ id: 't', name: 'Deluxe' }] : []));
	render(Page);
	await fireEvent.click((await screen.findAllByRole('button', { name: 'New rule' }))[0]);
	await waitFor(() => expect(screen.getByLabelText('Rule')).toBeInTheDocument());
	expect(screen.queryByRole('heading', { name: 'Rule' })).toBeNull();
});
