import { render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const { get } = vi.hoisted(() => ({ get: vi.fn() }));
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get, post: vi.fn(), put: vi.fn(), patch: vi.fn() } }));
const session = vi.hoisted(() => ({ today: '2026-11-27', effectiveRole: 'front_desk', role: 'front_desk' }));
vi.mock('#lib/session.svelte.ts', () => ({ session }));
vi.mock('$app/state', () => ({ page: { url: new URL('http://x/guests') } }));
vi.mock('$app/navigation', () => ({ goto: vi.fn(), replaceState: vi.fn() }));
vi.stubGlobal('matchMedia', () => ({ matches: false, addEventListener() {}, removeEventListener() {} }));

test('the list says how many guests there are in all and gives each guest a last stay', async () => {
	get.mockImplementation(async () => [{ id: 'g1', name: 'Imported guest', stays: 1, lastStay: '2026-11-20', total: 61 }, { id: 'g2', name: 'Cy Dao', stays: 2, lastStay: '', total: 61 }]);
	render(Page);
	expect(await screen.findByText('Showing 2 of 61 guests')).toBeInTheDocument();
	expect((await screen.findAllByText(/Nov 20/)).length).toBeGreaterThan(0);
});
