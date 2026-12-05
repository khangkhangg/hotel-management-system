import { render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const get = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get, post: vi.fn() } }));

test('the reply field stops at the length the server accepts and counts', async () => {
	get.mockResolvedValue([{ id: 'r1', rating: 4, comment: 'Nice', name: 'Quinn', reply: '', createdAt: '2026-11-30T10:00:00Z', status: 'published', source: 'booking_page', reportedReason: '', replyState: '' }]);
	render(Page);
	expect(await screen.findByLabelText(/Your reply/)).toHaveAttribute('maxlength', '1000');
});
