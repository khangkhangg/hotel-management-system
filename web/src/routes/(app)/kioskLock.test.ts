import { render, waitFor } from '@testing-library/svelte';
import { createRawSnippet } from 'svelte';
import { expect, test, vi } from 'vitest';
import Layout from './+layout.svelte';

const { goto, get, page } = vi.hoisted(() => ({ goto: vi.fn(), get: vi.fn(), page: { url: new URL('http://x/rooms'), route: { id: '/(app)/rooms' } } }));
vi.mock('$app/navigation', () => ({ goto, afterNavigate: vi.fn() }));
vi.mock('$app/state', () => ({ page }));
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get, post: vi.fn(async () => undefined), list: vi.fn(async () => ({ items: [], total: 0 })) } }));
vi.stubGlobal('matchMedia', () => ({ matches: false, addEventListener() {}, removeEventListener() {} }));
vi.stubGlobal('EventSource', class { addEventListener() {} close() {} });

test('an address typed while the desk is in kiosk mode goes back to the kiosk and draws no staff screen', async () => {
	get.mockImplementation(async (path: string) => {
		if (path === '/api/me') return { user: { id: 'u', name: 'M', email: 'm@x' }, organization: { id: 'o', name: 'O' }, memberships: [{ propertyId: 'p', propertyName: 'P', role: 'manager' }], viewAs: '', kiosk: true };
		if (path === '/api/properties') return [{ id: 'p', name: 'P', currency: 'USD', today: '2026-12-13', timeZone: 'UTC' }];
		return [];
	});
	const view = render(Layout, { children: createRawSnippet(() => ({ render: () => '<p>the rooms screen</p>' })) });
	await waitFor(() => expect(goto).toHaveBeenCalledWith('/kiosk', { replaceState: true }));
	expect(view.queryByText('the rooms screen')).toBeNull();
});
