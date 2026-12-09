import { render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const get = vi.hoisted(() => vi.fn());
vi.mock('$app/state', () => ({ page: { url: new URL('http://x/team/schedule?day=today') } }));
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get, put: vi.fn(), post: vi.fn(), delete: vi.fn() } }));
const session = vi.hoisted(() => ({ today: '2026-12-09', effectiveRole: 'manager', activeProperty: 'p' }));
vi.mock('#lib/session.svelte.ts', () => ({ session }));
vi.stubGlobal('matchMedia', () => ({ matches: false, addEventListener() {}, removeEventListener() {} }));

test('Set today\'s shift opens this week in the day view on today', async () => {
	get.mockResolvedValue({ start: '2026-12-07', days: [], budget: 0, plannedMinutes: 0, nightOnCall: '', published: false, publishedAt: null, changed: false, people: [], shifts: [], fixes: [] });
	render(Page);
	await screen.findAllByText(/Dec 7/);
	expect(get).toHaveBeenCalledWith(expect.stringContaining('2026-12-07'));
});
