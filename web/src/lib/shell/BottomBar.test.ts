import { render, screen, fireEvent } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import BottomBar from './BottomBar.svelte';
import { session } from '#lib/session.svelte.ts';

vi.mock('$app/state', () => ({ page: { url: new URL('http://x/today') } }));

test('the owner sheet starts with the account rows, then the groups, and offers search', async () => {
	session.current = { user: { id: 'u', name: 'Linh Nguyen', email: 'l@x' }, organization: { id: 'o', name: 'S' }, memberships: [{ propertyId: '', propertyName: '', role: 'owner' }], viewAs: '' };
	render(BottomBar, { items: [], more: [{ id: 'hotel', label: 'Hotel', items: [] }], user: 'Linh Nguyen', role: 'Owner', onsignout: vi.fn() });
	await fireEvent.click(screen.getByRole('button', { name: 'More' }));
	const sheet = screen.getByRole('dialog', { name: 'More' });
	expect(sheet).toHaveTextContent(/Search.*View as.*Language.*Help and shortcuts.*Sign out.*Hotel/s);
});
