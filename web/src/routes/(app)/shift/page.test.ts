import { render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import { session } from '#lib/session.svelte.ts';
import Page from './+page.svelte';

const get = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get, post: vi.fn() } }));
vi.mock('$app/navigation', () => ({ goto: vi.fn() }));

test('the shift page speaks the chosen language even when the person speaks Vietnamese', async () => {
	session.current = { user: { id: 'u', name: 'U', email: 'u@x' }, organization: { id: 'o', name: 'O' }, memberships: [{ propertyId: 'p', propertyName: 'P', role: 'housekeeping' }], viewAs: '' };
	session.activeProperty = 'p';
	get.mockImplementation(async (path: string) =>
		path === '/api/duty/me' ? { timeZone: 'UTC', today: '2026-12-05', shift: null, autoClosed: null }
		: path === '/api/duty/staff/me' ? { phone: '', languages: ['vi'], skills: [] }
		: []
	);
	render(Page);
	expect(await screen.findByRole('button', { name: 'Clock in' })).toBeInTheDocument();
});
