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

test('six tabs on a phone are one picker row instead of wrapped links', () => {
	vi.stubGlobal('matchMedia', () => ({ matches: true, addEventListener: () => {}, removeEventListener: () => {} }));
	const tabs = tabsFor('owner', '/money');
	render(TabBar, { tabs, groups: [], value: 'payments', label: 'Money' });
	const picker = screen.getByRole('combobox', { name: 'Money' });
	expect(within(picker).getAllByRole('option')).toHaveLength(tabs.length);
	expect(screen.queryAllByRole('tab')).toEqual([]);
	vi.unstubAllGlobals();
});

test('four tabs stay one strip on a phone and become a picker on a 320 px screen', () => {
	const tabs = ['Today', 'Orders', 'Dishes', 'Buy'].map((label, i) => ({ id: String(i), label, href: `/meals/${i}` }));
	const media = (narrow: boolean) => vi.stubGlobal('matchMedia', (q: string) => ({ matches: narrow || q.includes('639'), addEventListener: () => {}, removeEventListener: () => {} }));
	const inStrip = () => screen.queryAllByRole('tab').filter((x) => x.closest('.segmented')).length;
	media(false);
	const first = render(TabBar, { tabs, groups: [], value: '0', label: 'Meals' });
	expect(inStrip()).toBe(4);
	first.unmount();
	media(true);
	render(TabBar, { tabs, groups: [], value: '0', label: 'Meals' });
	expect(inStrip()).toBe(0);
	expect(screen.getByRole('combobox', { name: 'Meals' })).toBeTruthy();
	vi.unstubAllGlobals();
});

test('a group with more than 3 screens becomes a picker under the group strip on a phone', () => {
	vi.stubGlobal('matchMedia', () => ({ matches: true, addEventListener: () => {}, removeEventListener: () => {} }));
	render(TabBar, { tabs: tabsFor('owner', '/setup'), groups: groupsFor('owner', '/setup'), value: 'booking-site', label: 'Setup' });
	const nav = screen.getByRole('navigation', { name: 'Setup' });
	expect(within(nav).getAllByRole('tab').filter((x) => !x.closest('.segmented'))).toEqual([]);
	expect(within(nav).getByRole('combobox', { name: 'Setup' })).toBeTruthy();
	vi.unstubAllGlobals();
});
