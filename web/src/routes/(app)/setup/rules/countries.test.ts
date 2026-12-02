import { render, screen, within } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';
import { session } from '#lib/session.svelte.ts';

const get = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', () => ({ api: { get, put: vi.fn(), post: vi.fn() }, errorText: (e: unknown) => String(e) }));

test('each country is listed once and without a checked label', async () => {
	session.current = { user: { id: 'u', name: 'U', email: 'u@x' }, organization: { id: 'o', name: 'O' }, memberships: [{ propertyId: 'p', propertyName: 'P', role: 'owner' }], viewAs: '' };
	get.mockImplementation(async (path: string) =>
		path === '/api/rules/requests' ? [] : { country: 'VN', vatPercent: 8, packs: [{ country: 'CW', verified: false }, { country: 'CW', verified: false }, { country: 'VN', verified: true }] },
	);
	render(Page);
	const names = within(await screen.findByLabelText('Country')).getAllByRole('option').map((o) => o.textContent ?? '');
	expect(names.filter((n) => /Cura/.test(n))).toHaveLength(1);
	expect(names.some((n) => /not checked yet/.test(n))).toBe(false);
});
