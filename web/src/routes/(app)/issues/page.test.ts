import { render, screen, fireEvent } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const { get, post } = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn() }));
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get, post } }));
const session = vi.hoisted(() => ({ today: '2026-11-27', effectiveRole: 'manager' }));
vi.mock('#lib/session.svelte.ts', () => ({ session }));
vi.mock('$app/state', () => ({ page: { url: new URL('http://x/issues') } }));
vi.stubGlobal('matchMedia', () => ({ matches: false, addEventListener() {}, removeEventListener() {} }));

test('empty issues do not tell the front desk to report one', async () => {
	session.effectiveRole = 'front_desk';
	get.mockImplementation(async () => []);
	render(Page);
	expect(await screen.findByText('Housekeeping or a manager reports problems here.')).toBeInTheDocument();
	session.effectiveRole = 'manager';
});

test('a problem that clashes with a booking names the guest and offers to move them first', async () => {
	get.mockImplementation(async (path: string) => {
		if (path === '/api/rooms') return [{ id: 'r', number: '208', roomTypeId: 't' }];
		if (path === '/api/reservations/res1') return { id: 'res1', guest: { name: 'Kim Tran' }, rooms: [{ from: '2026-11-30', to: '2026-12-02' }] };
		return [];
	});
	post.mockResolvedValue({ id: 'k', clashes: ['res1'] });
	render(Page);
	await fireEvent.click((await screen.findAllByRole('button', { name: /report a problem/i }))[0]);
	await fireEvent.input(screen.getByLabelText('Problem'), { target: { value: 'Not cooling' } });
	await fireEvent.submit(document.getElementById('ticket-form')!);
	expect(await screen.findByText('Kim Tran, Nov 30 to Dec 2')).toBeInTheDocument();
	expect(screen.getByRole('link', { name: 'Move Kim first' })).toHaveAttribute('href', '/calendar?reservation=res1');
});
