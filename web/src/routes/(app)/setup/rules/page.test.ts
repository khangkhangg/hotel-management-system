import { render, screen, fireEvent, within } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';
import { session } from '#lib/session.svelte.ts';

const get = vi.hoisted(() => vi.fn());
const post = vi.hoisted(() => vi.fn());
const put = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', () => ({ api: { get, post, put }, errorText: (e: unknown) => String(e) }));

const as = (role: 'owner' | 'manager') => (session.current = { user: { id: 'u', name: 'U', email: 'u@x' }, organization: { id: 'o', name: 'O' }, memberships: [{ propertyId: 'p', propertyName: 'P', role }], viewAs: '' });
const rules = { country: 'VN', vatPercent: 8, packs: [{ country: 'VN', verified: true }] };
const asks = (status: string) => [{ id: 'q1', note: 'Please set VAT to 10', status, askedBy: 'Mai', createdAt: '2026-11-30T03:00:00Z', answeredAt: null }];
const feed = (list: unknown[]) => get.mockImplementation(async (path: string) => (path === '/api/rules/requests' ? list : rules));

test('a manager reads the rules and asks the owner for a change in a panel', async () => {
	as('manager');
	feed([]);
	post.mockReset();
	post.mockResolvedValue({ id: 'q1' });
	render(Page);
	await screen.findByText('Vietnam');
	expect(screen.queryByRole('button', { name: 'Save rules' })).toBeNull();
	await fireEvent.click(screen.getByRole('button', { name: 'Ask the owner for a change' }));
	const panel = await screen.findByRole('dialog', { name: 'Ask the owner for a change' });
	const send = within(panel).getByRole('button', { name: 'Send ask' });
	expect(send).toBeDisabled();
	await fireEvent.input(within(panel).getByLabelText('What should change?'), { target: { value: 'Please set VAT to 10' } });
	await fireEvent.click(send);
	expect(post).toHaveBeenCalledWith('/api/rules/requests', { note: 'Please set VAT to 10' });
});

test('the owner opens an ask in a panel and marks it done', async () => {
	as('owner');
	feed(asks('open'));
	put.mockReset();
	put.mockResolvedValue({});
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: /Please set VAT to 10/ }));
	const panel = await screen.findByRole('dialog', { name: 'Ask from Mai' });
	expect(within(panel).getByText('Please set VAT to 10')).toBeInTheDocument();
	await fireEvent.click(within(panel).getByRole('button', { name: 'Mark done' }));
	expect(put).toHaveBeenCalledWith('/api/rules/requests/q1', { status: 'done' });
});

test('an answered ask opens without answer buttons', async () => {
	as('owner');
	feed(asks('declined'));
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: /Please set VAT to 10/ }));
	const panel = await screen.findByRole('dialog', { name: 'Ask from Mai' });
	expect(within(panel).queryByRole('button', { name: 'Mark done' })).toBeNull();
	expect(within(panel).getByText('Declined')).toBeInTheDocument();
});

test('the owner can save a country that is not checked, and the screen says so', async () => {
	as('owner');
	get.mockImplementation(async (path: string) => (path === '/api/rules/requests' ? [] : { ...rules, packs: [{ country: 'US', verified: false }, { country: 'VN', verified: true }] }));
	put.mockReset();
	put.mockResolvedValue({});
	render(Page);
	await fireEvent.change(await screen.findByLabelText('Country'), { target: { value: 'US' } });
	expect(screen.getByText(/The rules for United States are not checked yet/)).toBeInTheDocument();
	await fireEvent.click(screen.getByRole('button', { name: 'Save rules' }));
	expect(put).toHaveBeenCalledWith('/api/rules', { country: 'US', vatPercent: 8 });
});

test('the owner saves the hotel region with the rules', async () => {
	as('owner');
	feed([]);
	put.mockReset();
	put.mockResolvedValue({});
	render(Page);
	await fireEvent.input(await screen.findByLabelText('Region (optional)'), { target: { value: 'Da Nang' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Save rules' }));
	expect(put).toHaveBeenCalledWith('/api/rules', { country: 'VN', vatPercent: 8, region: 'Da Nang' });
});
