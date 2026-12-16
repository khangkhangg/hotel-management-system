import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { session } from '#lib/session.svelte.ts';
import { afterEach, expect, test, vi } from 'vitest';
import Page from './+page.svelte';
import { toasts } from '#lib/ui/toast.svelte.ts';

const { get, post } = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn() }));
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get, post } }));
vi.stubGlobal('matchMedia', () => ({ matches: false, addEventListener() {}, removeEventListener() {} }));

afterEach(() => { cleanup(); history.replaceState(null, '', '/'); vi.clearAllMocks(); });

test('arriving from the Rates check button with an empty queue works the suggestions out once', async () => {
	session.current = { user: { id: 'u', name: 'Lan', email: 'l@x' }, organization: { id: 'o', name: 'S' }, memberships: [{ propertyId: '', propertyName: '', role: 'owner' }], viewAs: undefined } as never;
	history.replaceState(null, '', '/prices/suggestions?check=1');
	get.mockResolvedValue([]);
	post.mockResolvedValue({});
	render(Page);
	await waitFor(() => expect(post).toHaveBeenCalledWith('/api/pricing/engine/run', {}));
	expect(post).toHaveBeenCalledTimes(1);
});

test('without the check flag an empty queue is left alone', async () => {
	history.replaceState(null, '', '/prices/suggestions');
	get.mockResolvedValue([]);
	render(Page);
	await waitFor(() => expect(get).toHaveBeenCalled());
	expect(post).not.toHaveBeenCalled();
});

test('a failed change with a failed reload shows the problem once', async () => {
	history.replaceState(null, '', '/prices/suggestions?check=1');
	get.mockResolvedValueOnce([]).mockRejectedValue(new TypeError('Failed to fetch'));
	post.mockRejectedValue(new TypeError('Failed to fetch'));
	const { findAllByText } = render(Page);
	await waitFor(() => expect(get).toHaveBeenCalledTimes(2));
	expect((await findAllByText('No connection. Check your internet and try again.')).length).toBe(1);
});

test('the suggestion panel and the button names say the day as the list does, not as 2026-12-19', async () => {
	session.current = { user: { id: 'u', name: 'Lan', email: 'l@x' }, organization: { id: 'o', name: 'S' }, memberships: [{ propertyId: '', propertyName: '', role: 'owner' }], viewAs: undefined } as never;
	get.mockResolvedValue([{ id: 's1', kind: 'price', title: 'Deluxe on 2026-12-19', target: 'Deluxe', change: { to: '12000', wanted: 12000 }, reason: [], expectedEffect: 0, risk: 'check', confidence: 'medium', state: 'open' }]);
	render(Page);
	await fireEvent.click((await screen.findAllByRole('button', { name: /Deluxe/ }))[0]);
	const panel = await screen.findByRole('dialog');
	expect(panel.textContent).not.toContain('2026-12-19');
	expect(screen.queryAllByRole('button', { name: /2026-12-19/ })).toHaveLength(0);
});

test('asking the owner shows a message, because the row leaves the list', async () => {
	session.current = { user: { id: 'u', name: 'Lan', email: 'l@x' }, organization: { id: 'o', name: 'S' }, memberships: [{ propertyId: '', propertyName: '', role: 'front_desk' }], viewAs: undefined } as never;
	get.mockResolvedValue([{ id: 's1', kind: 'price', title: 'Deluxe on 2026-12-19', target: 'Deluxe', change: { to: '12000', wanted: 12000 }, reason: [], expectedEffect: 0, risk: 'check', confidence: 'medium', state: 'open' }]);
	post.mockResolvedValue({});
	toasts.clear();
	render(Page);
	await fireEvent.click((await screen.findAllByRole('button', { name: /Ask owner/ }))[0]);
	await waitFor(() => expect(toasts.items.map((t) => t.message).join(' ')).toContain('Asked the owner'));
});
