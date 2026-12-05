import { render, screen, fireEvent, within } from '@testing-library/svelte';
import { createRawSnippet } from 'svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import Layout from '../+layout.svelte';
import Organizations from './+page.svelte';
import Organization from './organizations/[id]/+page.svelte';
import Users from './users/+page.svelte';
import System from './system/+page.svelte';
import { ApiError } from '#lib/api.ts';

const api = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn(), patch: vi.fn(), delete: vi.fn() }));
vi.mock('#lib/api.ts', async (real) => ({ ...(await real<typeof import('#lib/api.ts')>()), api }));
vi.mock('$app/navigation', () => ({ goto: vi.fn(), afterNavigate: vi.fn() }));
vi.mock('$app/state', () => ({ page: { url: new URL('http://x/admin'), params: { id: 'o1' } } }));

const org = {
	id: 'o1',
	name: 'Sunrise Hotels',
	plan: 'standard',
	active: true,
	createdAt: '2026-11-01T00:00:00Z',
	properties: [{ id: 'p1', name: 'Sunrise Hanoi', slug: 'sunrise', timeZone: 'Asia/Ho_Chi_Minh', currency: 'VND' }],
	members: [
		{ userId: 'u1', email: 'lan@sunrise.test', name: 'Lan', role: 'owner', status: 'active', propertyId: null },
		{ userId: 'u2', email: 'ben@sunrise.test', name: 'Ben', role: 'front_desk', status: 'active', propertyId: 'p1' }
	]
};

beforeEach(() => {
	for (const f of Object.values(api)) f.mockReset();
});

test('the layout shows the pages to a platform admin', async () => {
	api.get.mockResolvedValue({ admin: true });
	render(Layout, { children: createRawSnippet(() => ({ render: () => '<p>inside</p>' })) });
	expect(await screen.findByText('inside')).toBeInTheDocument();
	expect(screen.getByRole('link', { name: 'Organizations' })).toHaveAttribute('href', '/admin');
});

test('the layout says so, and shows no page, when the person is not a platform admin', async () => {
	api.get.mockRejectedValue(new ApiError(403, 'forbidden', 'x'));
	render(Layout, { children: createRawSnippet(() => ({ render: () => '<p>inside</p>' })) });
	expect(await screen.findByText('You do not have access to platform admin.')).toBeInTheDocument();
	expect(screen.queryByText('inside')).toBeNull();
});

test('the organization list shows plan, status and property count', async () => {
	api.get.mockResolvedValue([{ ...org, members: undefined }, { ...org, id: 'o2', name: 'Lotus', active: false, properties: [] }]);
	render(Organizations);
	const row = (await screen.findByText('Sunrise Hotels')).closest('tr')!;
	expect(within(row).getByText('Active')).toBeInTheDocument();
	expect(within(screen.getByText('Lotus').closest('tr')!).getByText('Inactive')).toBeInTheDocument();
	await fireEvent.input(screen.getByRole('searchbox'), { target: { value: 'lot' } });
	await vi.waitFor(() => expect(screen.queryByText('Sunrise Hotels')).toBeNull());
});

test('an organization opens read only, with a banner that says so', async () => {
	api.get.mockResolvedValue(org);
	render(Organization);
	expect(await screen.findByRole('status')).toHaveTextContent('Read-only view of Sunrise Hotels');
	expect(screen.getByText('Sunrise Hanoi')).toBeInTheDocument();
	expect(api.get).toHaveBeenCalledWith('/api/admin/organizations/o1');
});

test('saving the organization sends only name, plan and active', async () => {
	api.get.mockResolvedValue(org);
	api.patch.mockResolvedValue({ ...org, name: 'Sunrise Group' });
	render(Organization);
	const name = await screen.findByLabelText('Name');
	await fireEvent.input(name, { target: { value: 'Sunrise Group' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Save organization' }));
	expect(api.patch).toHaveBeenCalledWith('/api/admin/organizations/o1', { name: 'Sunrise Group', plan: 'standard', active: true });
});

test('owners can be added by email and removed', async () => {
	api.get.mockResolvedValue(org);
	api.post.mockResolvedValue(org);
	api.delete.mockResolvedValue(org);
	render(Organization);
	await fireEvent.input(await screen.findByLabelText('Owner email'), { target: { value: 'new@sunrise.test' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Add owner' }));
	expect(api.post).toHaveBeenCalledWith('/api/admin/organizations/o1/owners', { email: 'new@sunrise.test' });
	await fireEvent.click(screen.getByRole('button', { name: 'Remove owner lan@sunrise.test' }));
	await fireEvent.click(screen.getByRole('button', { name: 'Remove', exact: true }));
	expect(api.delete).toHaveBeenCalledWith('/api/admin/organizations/o1/owners/u1');
});

test('a refused change shows the server words and keeps the form', async () => {
	api.get.mockResolvedValue(org);
	api.delete.mockRejectedValue(new ApiError(409, 'last_owner', 'An organization needs at least one owner. Add another owner first.'));
	render(Organization);
	await fireEvent.click(await screen.findByRole('button', { name: 'Remove owner lan@sunrise.test' }));
	await fireEvent.click(screen.getByRole('button', { name: 'Remove', exact: true }));
	expect(await screen.findByRole('alert')).toHaveTextContent('An organization needs at least one owner.');
});

test('the user list searches on the server', async () => {
	api.get.mockResolvedValue([{ id: 'u1', email: 'lan@sunrise.test', name: 'Lan', status: 'active', lastSignInAt: null, organizations: 2 }]);
	render(Users);
	expect(await screen.findByText('lan@sunrise.test')).toBeInTheDocument();
	await fireEvent.input(screen.getByRole('searchbox'), { target: { value: 'lan' } });
	await vi.waitFor(() => expect(api.get).toHaveBeenCalledWith('/api/admin/users?q=lan'));
});

test('system shows version and migrations, and a reseed asks first', async () => {
	api.get.mockResolvedValue({ version: 'abc1234', migrations: { applied: 80, latest: 620 }, sweepers: [{ name: 'alerts', every: '1m0s', since: '2026-12-02T01:00:00Z', lastRun: '2026-12-02T01:05:00Z' }, { name: 'meals', every: '1m0s', since: '2026-12-02T01:00:00Z', lastRun: null }] });
	api.post.mockResolvedValue({ requested: true });
	render(System);
	expect(await screen.findByText('abc1234')).toBeInTheDocument();
	expect(screen.getByText('80 applied, latest 620')).toBeInTheDocument();
	await fireEvent.click(screen.getByRole('button', { name: 'Reseed the demo hotel' }));
	expect(api.post).not.toHaveBeenCalled();
	await fireEvent.click(screen.getByRole('button', { name: 'Reseed now' }));
	expect(api.post).toHaveBeenCalledWith('/api/admin/demo/reseed');
	expect(await screen.findByText('Demo hotel reset.')).toBeInTheDocument();
	expect(screen.getByText('2026-12-02 01:05')).toBeInTheDocument();
	expect(screen.getByText('Not since start')).toBeInTheDocument();
});
