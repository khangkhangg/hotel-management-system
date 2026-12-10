import { render, screen } from '@testing-library/svelte';
import userEvent from '@testing-library/user-event';
import { expect, test, vi } from 'vitest';
import { session } from '#lib/session.svelte.ts';
import { toasts } from '#lib/ui/toast.svelte.ts';
import Page from './+page.svelte';

vi.mock('$app/navigation', () => ({ goto: vi.fn() }));
vi.mock('$app/state', () => ({ page: { url: new URL('http://x/calendar') } }));
vi.mock('#lib/api.ts', () => ({
	api: {
		post: async () => ({ clashes: [] }),
		get: async (path: string) =>
			path.startsWith('/api/calendar')
				? { rooms: [{ id: 'r', number: '101', roomTypeId: 't', roomTypeName: 'Standard' }], stays: [], holds: [{ id: 'g', name: 'Pham wedding', from: '2026-12-10', to: '2026-12-12', rooms: 2, unlinked: 2, releaseOn: '' }] }
				: path === '/api/notes/unread' ? { reservationIds: [] } : []
	},
	ApiError: Error,
	errorText: String
}));
vi.mock('#lib/session.svelte.ts', () => ({ session: { effectiveRole: 'revenue', today: '2026-11-30', currency: 'USD' } }));

test('a held group with no release date still shows in the Groups tab', async () => {
	window.matchMedia = () => ({ matches: false, addEventListener() {}, removeEventListener() {} }) as unknown as MediaQueryList;
	render(Page);
	await userEvent.click(await screen.findByRole('button', { name: 'Held groups (1)' }));
	expect(screen.getByText('Pham wedding')).toBeInTheDocument();
});

test('saving a block says so', async () => {
	(session as { effectiveRole: string }).effectiveRole = 'manager';
	const toast = vi.spyOn(toasts, 'show');
	window.matchMedia = (() => ({ matches: false, addEventListener() {}, removeEventListener() {} })) as unknown as typeof window.matchMedia;
	render(Page);
	await userEvent.click(await screen.findByRole('button', { name: 'Block a room' }));
	await userEvent.type(await screen.findByLabelText('Reason'), 'Repairs');
	await userEvent.click(screen.getByRole('button', { name: 'Block room' }));
	await vi.waitFor(() => expect(toast).toHaveBeenCalledWith('Room blocked.'));
});
