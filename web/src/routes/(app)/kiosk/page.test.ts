import { fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';
import { ApiError } from '#lib/api.ts';
import { session } from '#lib/session.svelte.ts';

const { get, post, goto } = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn(async () => undefined as unknown), goto: vi.fn() }));
vi.mock('$app/navigation', () => ({ goto }));
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get, post } }));

test('the PIN screen says how many digits once, so both buttons keep one height', async () => {
	get.mockImplementation(async (p: string) => (p === '/api/duty/kiosk' ? { people: [{ userId: 'u', name: 'Lan Vo', role: 'front_desk', clocked: true, hasPin: true }] } : { timeZone: 'Asia/Ho_Chi_Minh' }));
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: /Lan Vo/ }));
	expect(screen.getAllByText('Enter all 4 digits to clock out.')).toHaveLength(1);
});

const people = [
	{ userId: 'desk', name: 'Lan Vo', role: 'front_desk', clocked: false, hasPin: true },
	{ userId: 'boss', name: 'Bao Tran', role: 'manager', clocked: false, hasPin: true },
	{ userId: 'cook', name: 'Tu Le', role: 'kitchen', clocked: false, hasPin: true }
];
async function open(list: typeof people) {
	post.mockReset().mockResolvedValue(undefined);
	goto.mockReset();
	session.current = { user: { id: 'desk', name: 'Lan Vo', email: 'l@x' }, organization: { id: 'o', name: 'O' }, memberships: [], viewAs: '' };
	get.mockImplementation(async (p: string) => (p === '/api/duty/kiosk' ? { people: list } : { timeZone: 'Asia/Ho_Chi_Minh' }));
	const view = render(Page);
	await screen.findAllByRole('button', { name: /Lan Vo|Tu Le/ });
	return view;
}

test('opening the desk kiosk holds the session there', async () => {
	await open(people);
	expect(post).toHaveBeenCalledWith('/api/duty/kiosk/enter');
	expect(session.current?.kiosk).toBe(true);
});

test('leaving asks for the PIN of the signed-in person or a manager, and checks it on the server', async () => {
	await open(people);
	await fireEvent.click(screen.getByRole('button', { name: 'Leave kiosk' }));
	const dialog = within(await screen.findByRole('dialog'));
	const who = dialog.getByRole('combobox', { name: 'Who is unlocking' });
	expect([...who.querySelectorAll('option')].map((o) => o.textContent)).toEqual(['Lan Vo', 'Bao Tran']);
	expect(goto).not.toHaveBeenCalled();
	post.mockRejectedValueOnce(new ApiError(403, 'bad_pin', 'x'));
	await fireEvent.input(dialog.getByLabelText('PIN'), { target: { value: '0000' } });
	await fireEvent.click(dialog.getByRole('button', { name: 'Leave kiosk' }));
	expect(await dialog.findByText('That PIN is not right.')).toBeInTheDocument();
	expect(goto).not.toHaveBeenCalled();
	await fireEvent.input(dialog.getByLabelText('PIN'), { target: { value: '2222' } });
	await fireEvent.click(dialog.getByRole('button', { name: 'Leave kiosk' }));
	await waitFor(() => expect(goto).toHaveBeenCalledWith('/'));
	expect(post).toHaveBeenCalledWith('/api/duty/kiosk/leave', { userId: 'desk', pin: '2222' });
	expect(session.current?.kiosk).toBe(false);
});

test('when nobody who may unlock has a PIN, leaving signs out', async () => {
	await open([{ ...people[2] }]);
	await fireEvent.click(screen.getByRole('button', { name: 'Leave kiosk' }));
	await waitFor(() => expect(goto).toHaveBeenCalledWith('/sign-in'));
	expect(post).toHaveBeenCalledWith('/api/sign-out');
});
