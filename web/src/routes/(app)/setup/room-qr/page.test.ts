import { render, screen, fireEvent } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const get = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', () => ({ api: { get }, errorText: (e: unknown) => String(e) }));

const rooms = Array.from({ length: 30 }, (_, i) => ({ roomId: `r${i}`, number: String(100 + i), code: `c${i}`, url: `http://x/stay/c${i}` }));

test('a long room list shows 12 rooms, finds one by number, and can show all', async () => {
	get.mockResolvedValue({ hotel: 'H', rooms });
	render(Page);
	expect(await screen.findByText('Room 100')).toBeInTheDocument();
	expect(screen.queryByText('Room 112')).toBeNull();
	await fireEvent.click(screen.getByRole('button', { name: 'Show all 30 rooms' }));
	expect(screen.getByText('Room 129')).toBeInTheDocument();
	await fireEvent.input(screen.getByRole('searchbox', { name: 'Find a room' }), { target: { value: '117' } });
	expect(screen.getByText('Room 117')).toBeInTheDocument();
	expect(screen.queryByText('Room 118')).toBeNull();
});
