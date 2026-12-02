import { render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';
import { session } from '#lib/session.svelte.ts';

vi.mock('$app/state', () => ({ page: { url: new URL('http://x/nope-page') } }));

test('an address that is not a screen says the page was not found, not that access is missing', () => {
	session.current = { user: { id: 'u', name: 'U', email: 'u@x' }, organization: { id: 'o', name: 'O' }, memberships: [{ propertyId: 'p', propertyName: 'P', role: 'owner' }], viewAs: '' } as never;
	render(Page);
	expect(screen.getByRole('heading', { name: 'We could not find this page' })).toBeInTheDocument();
	expect(screen.getByRole('link', { name: /^Go to / })).toHaveAttribute('href', '/today');
	expect(screen.queryByText(/cannot open/i)).toBeNull();
});
