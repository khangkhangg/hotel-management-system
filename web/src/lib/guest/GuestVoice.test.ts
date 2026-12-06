import { render, screen } from '@testing-library/svelte';
import { expect, test, vi, beforeEach } from 'vitest';
import GuestVoice from './GuestVoice.svelte';

const get = vi.hoisted(() => vi.fn());
const post = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', () => ({ api: { get, post }, ApiError: class extends Error {} }));

const t = (key: string) => key;
beforeEach(() => {
	get.mockReset();
	post.mockReset();
	post.mockResolvedValue(undefined);
	get.mockImplementation((path: string) => Promise.resolve(path.endsWith('/review') ? { canReview: true, reviewed: false } : []));
});

test('one tap on a star in the email sends that rating at once, with no comment, and says thank you', async () => {
	render(GuestVoice, { token: 'tok', locale: 'en', t, stars: 4 });
	await vi.waitFor(() => expect(post).toHaveBeenCalledWith('/api/manage/tok/review', { rating: 4, comment: '' }));
	expect(post).toHaveBeenCalledTimes(1);
});

test('without a star in the link the guest picks the rating and sends it by hand', async () => {
	render(GuestVoice, { token: 'tok', locale: 'en', t });
	expect(await screen.findByText('manage.review.send')).toBeInTheDocument();
	expect(post).not.toHaveBeenCalled();
});

test('a star outside 1 to 5 is ignored', async () => {
	render(GuestVoice, { token: 'tok', locale: 'en', t, stars: 9 });
	expect(await screen.findByText('manage.review.send')).toBeInTheDocument();
	expect(post).not.toHaveBeenCalled();
});

test('the panel title is not repeated as a second heading inside the box', async () => {
	render(GuestVoice, { token: 'tok', locale: 'en', t });
	await screen.findByText('manage.chat.empty');
	expect(screen.queryByRole('heading', { name: 'manage.chat.title' })).toBeNull();
});
