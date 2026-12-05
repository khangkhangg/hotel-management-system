import { render, screen, fireEvent } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const { get } = vi.hoisted(() => ({ get: vi.fn() }));
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get, post: vi.fn(), put: vi.fn(), delete: vi.fn() } }));
const session = vi.hoisted(() => ({ today: '2026-12-05', effectiveRole: 'manager', activeProperty: 'p' }));
vi.mock('#lib/session.svelte.ts', () => ({ session }));
vi.stubGlobal('matchMedia', () => ({ matches: false, addEventListener() {}, removeEventListener() {} }));

const days = ['2026-12-07', '2026-12-08', '2026-12-09', '2026-12-10', '2026-12-11', '2026-12-12', '2026-12-13'];
const fixes = days.flatMap((day) => (['housekeeping', 'front_desk'] as const).map((team) => ({ day, team, kind: 'short', start: 420, end: 900, minutes: 60, suggestion: null })));
const win = { start: 420, end: 900, missing: 1 };
const cover = { needMinutes: 60, haveMinutes: 0, ifApprovedMinutes: 0, extraMinutes: 0, needByHour: [], haveByHour: [], ifApprovedByHour: [], short: [win], shortIfApproved: [win], status: 'short' };
const week = { start: '2026-12-07', days, budgetMinutes: 0, plannedMinutes: 0, nightOnCall: '', published: false, publishedAt: null, changed: false, people: [], shifts: [{ id: 's', userId: null, day: days[0], start: 420, end: 900, team: 'housekeeping' }], leave: [], load: {}, cover: Object.fromEntries(days.map((d) => [d, { housekeeping: cover, front_desk: cover }])), fixes };

test('a long list of things to fix shows a few and offers the rest', async () => {
	get.mockResolvedValue(week);
	render(Page);
	const more = await screen.findByRole('button', { name: 'Show all 14' });
	expect(document.querySelectorAll('button.fix').length).toBe(4);
	await fireEvent.click(more);
	expect(document.querySelectorAll('button.fix').length).toBe(14);
});
