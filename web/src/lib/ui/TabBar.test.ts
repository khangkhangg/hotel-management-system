import { render, screen, fireEvent, within } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import TabBar from './TabBar.svelte';
import { goto } from '$app/navigation';
import { groupsFor, tabsFor } from '#lib/nav.ts';

vi.mock('$app/navigation', () => ({ goto: vi.fn() }));

const show = (role: 'owner' | 'revenue', value: string) => {
	render(TabBar, { tabs: tabsFor(role, '/setup'), groups: groupsFor(role, '/setup'), value, label: 'Setup' });
	return within(screen.getByRole('navigation', { name: 'Setup' }));
};

test('grouped tabs show the groups, then only the screens of the open group, all as tabs with a selected one', async () => {
	const nav = show('owner', 'cash-float');
	const groups = nav.getAllByRole('tab').filter((x) => x.closest('.segmented'));
	expect(groups.map((b) => b.textContent)).toEqual(['Hotel', 'Daily work', 'Website', 'Systems']);
	expect(nav.getByRole('tab', { name: 'Daily work' }).getAttribute('aria-selected')).toBe('true');
	expect(nav.getAllByRole('tab').filter((x) => !x.closest('.segmented')).map((a) => a.textContent)).toEqual(['Check-out rules', 'Cash float', 'Food budget and approvals', 'Long stay']);
	expect(nav.getByRole('tab', { name: 'Cash float' }).getAttribute('aria-selected')).toBe('true');
	await fireEvent.click(nav.getByRole('tab', { name: 'Website' }));
	expect(goto).toHaveBeenCalledWith('/setup/booking-site');
});

test('a role with one group gets its screens without a group control', () => {
	const nav = show('revenue', 'channels');
	expect(nav.queryAllByRole('tab').filter((x) => x.closest('.segmented'))).toEqual([]);
	expect(nav.getAllByRole('tab').map((a) => a.textContent)).toEqual(['Channels', 'Sync log', 'Chain plans']);
});

test('six tabs on a phone wrap as links instead of one wide segmented strip', () => {
	vi.stubGlobal('matchMedia', () => ({ matches: true, addEventListener: () => {}, removeEventListener: () => {} }));
	const tabs = tabsFor('owner', '/money');
	render(TabBar, { tabs, groups: [], value: 'payments', label: 'Money' });
	const all = within(screen.getByRole('navigation', { name: 'Money' })).getAllByRole('tab');
	expect(all).toHaveLength(tabs.length);
	expect(all.filter((x) => x.closest('.segmented'))).toEqual([]);
	vi.unstubAllGlobals();
});

test('four tabs wrap as links only on a very narrow phone, where the strip would scroll', () => {
	const stub = (narrow: boolean) => vi.stubGlobal('matchMedia', (q: string) => ({ matches: q.includes('639') || narrow, addEventListener: () => {}, removeEventListener: () => {} }));
	const tabs = [1, 2, 3, 4].map((n) => ({ id: `t${n}`, label: `Tab ${n}`, href: `/t${n}` }));
	stub(false);
	const wide = render(TabBar, { tabs, groups: [], value: 't1', label: 'Money' });
	expect(within(wide.container).getAllByRole('tab').filter((x) => x.closest('.segmented'))).toHaveLength(4);
	wide.unmount();
	stub(true);
	const narrow = render(TabBar, { tabs, groups: [], value: 't1', label: 'Money' });
	expect(within(narrow.container).getAllByRole('tab').filter((x) => x.closest('.segmented'))).toEqual([]);
	vi.unstubAllGlobals();
});
