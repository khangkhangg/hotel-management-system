import { render, screen, fireEvent } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import UserMenu from './UserMenu.svelte';
import { session } from '#lib/session.svelte.ts';

const goto = vi.hoisted(() => vi.fn());
const where = vi.hoisted(() => ({ path: '/prices' }));
vi.mock('$app/navigation', () => ({ goto }));
vi.mock('$app/state', () => ({ page: { get url() { return new URL('http://x' + where.path); } } }));
vi.mock('#lib/api.ts', () => ({ api: { post: vi.fn(async () => ({})) }, resetApi: vi.fn(), setProperty: vi.fn() }));

async function viewAs(label: RegExp, path: string) {
	goto.mockClear();
	where.path = path;
	session.current = { user: { id: 'u', name: 'Linh Nguyen', email: 'l@x' }, organization: { id: 'o', name: 'S' }, memberships: [{ propertyId: '', propertyName: '', role: 'owner' }], viewAs: '' };
	render(UserMenu, { onsignout: vi.fn() });
	await fireEvent.click(screen.getByRole('button', { name: /account/i }));
	await fireEvent.click(screen.getByRole('menuitemradio', { name: label }));
	await vi.waitFor(() => expect(session.viewingAs).not.toBeNull());
}

test('View as kitchen on a page the kitchen may not open goes to /meals', async () => {
	await viewAs(/kitchen/i, '/prices');
	expect(goto).toHaveBeenCalledWith('/meals');
});

test('View as housekeeping on Rooms stays put because housekeeping may open it', async () => {
	await viewAs(/housekeeping/i, '/rooms');
	expect(goto).not.toHaveBeenCalled();
});
