import { render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Sidebar from './Sidebar.svelte';

vi.mock('$app/state', () => ({ page: { url: new URL('http://x/today') } }));

test('the rail names its last button like the phone bar does', () => {
	render(Sidebar, { items: [], more: [{ id: 'g', label: 'G', items: [] }], expanded: false, overlay: false, hotel: 'H', ontoggle: vi.fn(), moreLabel: 'Menu' });
	expect(screen.getByRole('button', { name: 'Menu' })).toBeTruthy();
});
