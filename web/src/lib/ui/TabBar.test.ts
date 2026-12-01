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

test('grouped tabs show the groups, then only the screens of the open group as links', async () => {
	const nav = show('owner', 'cash-float');
	expect(nav.getAllByRole('button').map((b) => b.textContent)).toEqual(['Hotel', 'Daily work', 'Website', 'Systems']);
	expect(nav.getByRole('button', { name: 'Daily work' }).getAttribute('aria-pressed')).toBe('true');
	expect(nav.getAllByRole('link').map((a) => a.textContent)).toEqual(['Check-out rules', 'Cash float', 'Food budget and approvals', 'Long stay']);
	expect(nav.getByRole('link', { name: 'Cash float' }).getAttribute('aria-current')).toBe('page');
	await fireEvent.click(nav.getByRole('button', { name: 'Website' }));
	expect(goto).toHaveBeenCalledWith('/setup/booking-site');
});

test('a role with one group gets its screens without a group control', () => {
	const nav = show('revenue', 'channels');
	expect(nav.queryAllByRole('button')).toEqual([]);
	expect(nav.getAllByRole('link').map((a) => a.textContent)).toEqual(['Channels', 'Sync log', 'Chain plans']);
});
