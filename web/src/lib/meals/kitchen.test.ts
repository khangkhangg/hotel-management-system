import { render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import CookView from './CookView.svelte';
import { clock, walkInBasis, type KitchenMeal } from './kitchen.ts';

const session = vi.hoisted(() => ({ timeZone: 'Asia/Ho_Chi_Minh', effectiveRole: 'owner' }));
vi.mock('#lib/session.svelte.ts', () => ({ session }));

const meal = (guests: number) => ({
	serving: [], closed: null, date: '2026-12-10', slot: 'breakfast', from: '06:30', to: '10:00', asOf: '2026-12-09T20:00:00Z',
	total: 2, included: 0, ordered: 2, waiting: 2, dishes: [], allergies: [], notAsked: [{ room: '103', guests }], asked: 0, changes: [], next: null
}) as KitchenMeal;

test('the kitchen clock uses the same time style as the rest of the app', () => {
	expect(clock('2026-12-07T04:19:00Z', 'Asia/Ho_Chi_Minh')).toBe('11:19 AM');
});

test('one guest not asked reads "guest", not "guests"', () => {
	render(CookView, { meal: meal(1) });
	expect(screen.getByText('1 guest not asked')).toBeInTheDocument();
});

test('an empty kitchen says where to look next: the meal orders', async () => {
	const src = (await import('node:fs')).readFileSync('src/lib/meals/CookView.svelte', 'utf8');
	expect(src).toMatch(/<EmptyState title=\{t\('meals\.kitchen\.nothing'[\s\S]*href="\/meals\/orders"/);
});

test('an empty buy list also points to the meal orders', async () => {
	const src = (await import('node:fs')).readFileSync('src/routes/(app)/meals/buy/+page.svelte', 'utf8');
	expect(src).toMatch(/meals\.buy\.empty[\s\S]{0,200}href="\/meals\/orders"/);
});

test('the meal orders button shows only to roles that can open the orders', () => {
	session.effectiveRole = 'kitchen';
	const kitchen = render(CookView, { meal: meal(0) });
	expect(screen.queryByRole('link', { name: 'Meal orders' })).not.toBeInTheDocument();
	kitchen.unmount();
	session.effectiveRole = 'front_desk';
	render(CookView, { meal: meal(0) });
	expect(screen.getByRole('link', { name: 'Meal orders' })).toBeInTheDocument();
});

test('says which weekdays the usual walk-ins rest on', () => {
	expect(walkInBasis('2026-12-04', 8)).toBe('Based on the last 8 Fridays');
	expect(walkInBasis('2026-12-04', 1)).toBe('Based on last Friday only');
});
