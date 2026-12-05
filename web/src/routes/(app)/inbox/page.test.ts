import { render, screen, fireEvent } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import { ApiError } from '#lib/api.ts';
import Page from './+page.svelte';

const { get, post } = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn() }));
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get, post } }));
vi.mock('#lib/session.svelte.ts', () => ({ session: { today: '2026-11-27', effectiveRole: 'front_desk', current: { user: { id: 'u' } } } }));
vi.mock('$app/state', () => ({ page: { url: new URL('http://x/inbox') } }));
vi.mock('$app/navigation', () => ({ goto: vi.fn() }));
vi.mock('#lib/shell/connection.svelte.ts', () => ({ connection: { online: true } }));
vi.stubGlobal('matchMedia', () => ({ matches: false, addEventListener() {}, removeEventListener() {} }));

const thread = { reservationId: 'res1', code: 'SUN-1', guest: 'Ivan Petrov', last: 'A cot?', lastSender: 'guest', lastAt: '2026-11-27T10:38:00Z', unread: 1 };
const first = { sender: 'guest', body: 'A cot?', createdAt: '2026-11-27T10:38:00Z' };
let messages = [first];

beforeEach(() => {
	post.mockReset();
	messages = [first];
	get.mockImplementation(async (path: string) => {
		if (path === '/api/messages') return [thread];
		if (path === '/api/reservations/res1/messages') return messages;
		if (path === '/api/reservations/res1') return { code: 'SUN-1', status: 'confirmed', rooms: [] };
		if (path === '/api/team/now') return { groups: [] };
		return [];
	});
});

async function write() {
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: /Ivan Petrov/ }));
	await screen.findByText('A cot?', { selector: 'p' });
	await fireEvent.input(screen.getByLabelText('Your reply'), { target: { value: 'Yes' } });
	await fireEvent.submit(document.getElementById('reply-form')!);
}

test('a reply the guest overtook is held, shows the new message and can be sent anyway', async () => {
	post.mockImplementationOnce(async () => {
		messages = [first, { sender: 'guest', body: 'And a lift?', createdAt: '2026-11-27T10:59:00Z' }];
		throw new ApiError(409, 'wrote_again', 'The guest wrote again.');
	});
	post.mockResolvedValue(undefined);
	await write();
	expect(await screen.findByText('And a lift?', { selector: 'p' })).toBeInTheDocument();
	expect(screen.getByText('The guest wrote again, so nothing was sent. Your text is kept.')).toBeInTheDocument();
	expect(screen.getByLabelText('Your reply')).toHaveValue('Yes');
	await fireEvent.click(screen.getByRole('button', { name: 'Send anyway' }));
	expect(post.mock.calls.map((c) => c[1])).toEqual([{ body: 'Yes', seen: 1 }, { body: 'Yes', seen: 2 }]);
});

test('a reply a colleague got to first is held', async () => {
	post.mockRejectedValue(new ApiError(409, 'already_replied', 'A colleague replied first.'));
	await write();
	expect(await screen.findByText('A colleague replied while you were writing, so nothing was sent. Your text is kept.')).toBeInTheDocument();
});

test('a reply lost on the way says so and offers to try again', async () => {
	post.mockRejectedValue(new TypeError('Failed to fetch'));
	await write();
	expect(await screen.findByText('The reply was not sent. Check your connection. Your text is kept.')).toBeInTheDocument();
	expect(screen.getByRole('button', { name: 'Try sending again' })).toBeInTheDocument();
});

test('the close controls sit below the message and the reply, not above them', async () => {
	await write();
	const reply = screen.getByLabelText('Your reply');
	const why = screen.getByLabelText('Why close?');
	expect(reply.compareDocumentPosition(why) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
});
