import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import { session } from '#lib/session.svelte.ts';
import Page from './+page.svelte';
import { applyLocale, loadLocale } from '#lib/i18n.ts';
import vi_ from '../../../../../messages/staff.vi.json' with { type: 'json' };

const { get, put, post } = vi.hoisted(() => ({ get: vi.fn(), put: vi.fn(), post: vi.fn() }));
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get, put, post } }));

const as = (role: 'owner' | 'manager') => {
	session.current = { user: { id: 'u', name: 'U', email: 'u@x' }, organization: { id: 'o', name: 'O' }, memberships: [{ propertyId: 'p', propertyName: 'P', role }], viewAs: '' };
	session.activeProperty = 'p';
};

beforeEach(() => {
	let rate = 0;
	get.mockReset();
	put.mockReset();
	get.mockImplementation(async (path: string) =>
		path === '/api/profit/setup'
			? { payRates: [{ userId: 's1', name: 'Lan Vo', rate }] }
			: [{ id: 's1', name: 'Lan Vo', email: 'lan@x', role: 'front_desk', propertyName: 'P', lastSignInAt: null, status: 'active' }]
	);
	put.mockImplementation(async (_: string, body: { hourlyPay: number }) => {
		rate = body.hourlyPay;
	});
});

test('the owner sees who has no pay set and sets an hourly pay', async () => {
	as('owner');
	render(Page);
	expect((await screen.findAllByText('No pay')).length).toBeGreaterThan(0);
	await fireEvent.click(screen.getAllByRole('button', { name: 'Actions' })[0]);
	await fireEvent.click(screen.getByRole('menuitem', { name: 'Set pay' }));
	await fireEvent.input(screen.getByLabelText('Pay per hour'), { target: { value: '12.5' } });
	await fireEvent.submit(document.getElementById('pay-form')!);
	await waitFor(() => expect(put).toHaveBeenCalledWith('/api/staff/s1/pay', { hourlyPay: 1250 }));
	expect((await screen.findAllByText('$12.50 an hour')).length).toBeGreaterThan(0);
});

test('a manager gets no pay column, no pay button and no pay request', async () => {
	as('manager');
	render(Page);
	await screen.findAllByText('Lan Vo');
	expect(screen.queryByText('No pay')).toBeNull();
	expect(screen.queryByRole('button', { name: 'Set pay' })).toBeNull();
	expect(get).not.toHaveBeenCalledWith('/api/profit/setup');
});

test('reset sign-in asks before it signs somebody out everywhere', async () => {
	as('manager');
	render(Page);
	await fireEvent.click((await screen.findAllByRole('button', { name: 'Actions' }))[0]);
	await fireEvent.click(screen.getByRole('menuitem', { name: 'Reset sign-in' }));
	expect(post).not.toHaveBeenCalled();
	expect(screen.getByText('Sign Lan Vo out of every device?')).toBeInTheDocument();
	await fireEvent.click(screen.getByRole('button', { name: 'Sign Lan Vo out' }));
	await waitFor(() => expect(post).toHaveBeenCalledWith('/api/staff/s1/reset-sign-in'));
});

test('status and all properties are written in the chosen language', async () => {
	await loadLocale('vi');
	applyLocale('vi');
	as('manager');
	get.mockImplementation(async () => [{ id: 's2', name: 'An', email: 'an@x', role: 'owner', propertyId: null, propertyName: 'All properties', lastSignInAt: null, status: 'active' }]);
	render(Page);
	expect((await screen.findAllByText(vi_['status.active'])).length).toBeGreaterThan(0);
	expect(screen.getAllByText(vi_['staff.allProperties']).length).toBeGreaterThan(0);
	expect(screen.queryByText('All properties')).toBeNull();
	applyLocale('en');
});
