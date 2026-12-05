import { cleanup, render, waitFor } from '@testing-library/svelte';
import { session } from '#lib/session.svelte.ts';
import { afterEach, expect, test, vi } from 'vitest';
import Page from './+page.svelte';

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
