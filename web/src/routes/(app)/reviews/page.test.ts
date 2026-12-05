import { render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const { get } = vi.hoisted(() => ({ get: vi.fn() }));
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get, post: vi.fn() } }));

const review = { id: 'r1', rating: 4, name: 'Liam Chen', comment: 'Nice.', reply: '', createdAt: '2026-12-03T10:00:00Z', status: 'published', source: 'booking_page', reportedReason: null, replyState: '' };

test('a very long comment is cut with a Show more toggle', async () => {
	get.mockResolvedValue([{ ...review, comment: 'x'.repeat(400) }]);
	render(Page);
	expect(await screen.findByRole('button', { name: 'Show more' })).toBeInTheDocument();
});

test('the reply box holds several lines', async () => {
	get.mockResolvedValue([review]);
	render(Page);
	expect((await screen.findByLabelText('Your reply (shown under the review)')).tagName).toBe('TEXTAREA');
});

test('a reply that is already live says so and offers Update reply', async () => {
	get.mockResolvedValue([{ ...review, reply: 'Thank you' }]);
	render(Page);
	expect(await screen.findByText('Your reply is live on your booking page.')).toBeInTheDocument();
	expect(screen.getByRole('button', { name: 'Update reply' })).toBeInTheDocument();
});


test('the reply field stops at the length the server accepts', async () => {
	get.mockResolvedValue([review]);
	render(Page);
	expect(await screen.findByLabelText(/Your reply/)).toHaveAttribute('maxlength', '1000');
});
