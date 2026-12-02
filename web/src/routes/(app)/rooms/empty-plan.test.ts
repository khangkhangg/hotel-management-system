import { render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const get = vi.hoisted(() => vi.fn());
const session = vi.hoisted(() => ({ today: '2026-11-27', effectiveRole: 'owner', current: { user: { id: 'u' }, timeZone: 'UTC' } }));
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get } }));
vi.mock('#lib/session.svelte.ts', () => ({ session }));
vi.stubGlobal('matchMedia', () => ({ matches: false, addEventListener() {}, removeEventListener() {} }));

test('an empty Rooms page does not show the cleaning plan', async () => {
	get.mockImplementation(async (path: string) => (path === '/api/team/plan' ? { lanes: [], risk: [], off: [], atLimit: [], applied: false, asOf: '08:00' } : []));
	render(Page);
	expect(await screen.findByText('No rooms yet')).toBeInTheDocument();
	expect(screen.queryByText('Nobody is on shift for housekeeping, so there is no plan yet.')).not.toBeInTheDocument();
});
