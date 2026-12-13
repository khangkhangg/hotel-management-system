import { render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Sidebar from './Sidebar.svelte';

vi.mock('$app/state', () => ({ page: { url: new URL('http://x/today') } }));

test('the rail names its last button like the phone bar does', () => {
	render(Sidebar, { items: [], more: [{ id: 'g', label: 'G', items: [] }], expanded: false, overlay: false, hotel: 'H', ontoggle: vi.fn(), moreLabel: 'Menu' });
	expect(screen.getByRole('button', { name: 'Menu' })).toBeTruthy();
});

const screenItem = (id: string) => ({ id, href: `/${id}`, label: id, icon: 'inbox' as const });

test('a long More list folds every group but the one holding the open screen', () => {
	const more = [{ id: 'hotel', label: 'Hotel', items: [screenItem('today')] }, { id: 'admin', label: 'Admin', items: Array.from({ length: 11 }, (_, i) => screenItem(`s${i}`)) }];
	const { container } = render(Sidebar, { items: [], more, expanded: true, overlay: false, hotel: 'H', ontoggle: vi.fn(), counts: { s0: { text: '3' } } });
	expect([...container.querySelectorAll('details')].map((d) => d.open)).toEqual([true, false]);
	expect(container.querySelectorAll('summary')[1].textContent).toContain('3');
});

test('the group holding Money starts open, because Money is a daily screen', () => {
	const more = [{ id: 'admin', label: 'Admin', items: [screenItem('money')] }, { id: 'hotel', label: 'Hotel', items: Array.from({ length: 11 }, (_, i) => screenItem(`s${i}`)) }];
	const { container } = render(Sidebar, { items: [], more, expanded: true, overlay: false, hotel: 'H', ontoggle: vi.fn() });
	expect([...container.querySelectorAll('details')].map((d) => d.open)).toEqual([true, false]);
});
