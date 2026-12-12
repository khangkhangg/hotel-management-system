import { render, screen, fireEvent, within } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';
import { applyLocale, loadLocale } from '#lib/i18n.ts';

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

test('the week arrows sit beside the date range, and an empty plan does not say 0 h planned', async () => {
	get.mockResolvedValue(week);
	render(Page);
	await screen.findAllByText(/Mon, Dec 7 to Sun, Dec 13/);
	const bar = document.querySelector('.weekbar')!;
	expect(bar.textContent).toContain('Mon, Dec 7 to Sun, Dec 13');
	expect(bar).toBeTruthy();
	expect(within(bar as HTMLElement).getByRole('button', { name: 'Previous week' })).toBeTruthy();
	expect(within(bar as HTMLElement).getByRole('button', { name: 'Next week' })).toBeTruthy();
	expect(document.querySelector('.page-header .note')!.textContent).not.toMatch(/planned/);
});

test('a published week with no changes hides Publish changes instead of showing it greyed out', async () => {
	get.mockResolvedValue({ ...week, published: true, changed: false });
	render(Page);
	await screen.findAllByText(/Mon, Dec 7 to Sun, Dec 13/);
	expect(screen.queryByRole('button', { name: /^Publish/ })).toBeNull();
	expect(screen.getByRole('button', { name: 'Add shift' })).toBeTruthy();
});

test('a short day with nobody free gives one button to add an open shift, not a paragraph of advice', async () => {
	get.mockResolvedValue(week);
	render(Page);
	await screen.findAllByText(/Mon, Dec 7 to Sun, Dec 13/);
	expect(screen.queryByText(/^Fix:/)).toBeNull();
	expect(screen.getAllByRole('button', { name: 'Add an open shift' }).length).toBeGreaterThan(0);
});

test('the phone day strip explains the red dot', async () => {
	get.mockResolvedValue(week);
	render(Page);
	await screen.findAllByText(/Mon, Dec 7 to Sun, Dec 13/);
	expect(document.querySelector('.phonekey')!.textContent).toContain('Short');
});

test('a seeded job label reads in the staff language', async () => {
	applyLocale('vi');
	await loadLocale('vi');
	const person = (userId: string, label: string) => ({ userId, name: userId, team: 'housekeeping', kind: 'full', label, maxWeekMinutes: 2880, weekMinutes: 0, atLimit: false, freeDays: [] });
	get.mockResolvedValue({ ...week, people: [person('a', 'Part time'), person('b', 'Casual'), person('c', 'Manager'), person('d', 'Night lead')] });
	render(Page);
	await screen.findAllByText('Night lead');
	const text = document.body.textContent!;
	expect(text).toContain('Bán thời gian');
	expect(text).toContain('Thời vụ');
	expect(text).not.toMatch(/Part time|Casual|Manager/);
	applyLocale('en');
});
