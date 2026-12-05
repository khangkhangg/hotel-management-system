import { render, screen, fireEvent } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import SignIn from './+page.svelte';

const api = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn() }));
vi.mock('#lib/api.ts', async (real) => ({ ...(await real<typeof import('#lib/api.ts')>()), api }));
vi.mock('$app/navigation', () => ({ goto: vi.fn() }));
vi.mock('$app/state', () => ({ page: { url: new URL('http://x/sign-in'), params: {} } }));
import { goto } from '$app/navigation';
import { ApiError } from '#lib/api.ts';

const openDemo = async () => fireEvent.click(await screen.findByRole('button', { name: 'Try the demo' }));

const roles = [
	{ role: 'owner', label: 'Owner', description: 'Sees every number.' },
	{ role: 'front_desk', label: 'Front desk', description: 'Runs arrivals.' },
	{ role: 'kitchen', label: 'Kitchen', description: 'Cooks the orders.' }
];

beforeEach(() => {
	api.get.mockReset();
	api.post.mockReset();
	vi.mocked(goto).mockReset();
});

test('without demo roles the page shows only the sign-in form', async () => {
	api.get.mockRejectedValue(new Error('404'));
	render(SignIn);
	expect(await screen.findByRole('heading', { name: 'Sign in to your hotel' })).toBeInTheDocument();
	expect(screen.queryByRole('heading', { name: 'Try the demo' })).toBeNull();
});

test('demo roles show as cards with a description and a button', async () => {
	api.get.mockResolvedValue(roles);
	render(SignIn);
	await openDemo();
	expect(await screen.findByRole('heading', { name: 'Try the demo' })).toBeInTheDocument();
	expect(screen.getByText('Arrivals, check-in, bookings, payments and guest messages.')).toBeInTheDocument();
	expect(screen.getAllByRole('button', { name: /^Try as / })).toHaveLength(3);
});

test('offers the staff languages', async () => {
	api.get.mockRejectedValue(new Error('404'));
	render(SignIn);
	expect(await screen.findByRole('combobox', { name: 'Language' })).toBeInTheDocument();
});

test('choosing a role starts the demo and opens that role home', async () => {
	api.get.mockResolvedValue(roles);
	api.post.mockResolvedValue({});
	render(SignIn);
	await openDemo();
	await fireEvent.click(await screen.findByRole('button', { name: 'Try as Kitchen' }));
	expect(api.post).toHaveBeenCalledWith('/api/demo/login', { role: 'kitchen' });
	await vi.waitFor(() => expect(goto).toHaveBeenCalledWith('/meals'));
});

test('a failed demo start says so and stays on the page', async () => {
	api.get.mockResolvedValue(roles);
	api.post.mockRejectedValue(new Error('x'));
	render(SignIn);
	await openDemo();
	await fireEvent.click(await screen.findByRole('button', { name: 'Try as Owner' }));
	expect(await screen.findByRole('alert')).toHaveTextContent('The demo did not start. Try again.');
	expect(goto).not.toHaveBeenCalled();
});

test('role names and descriptions follow the staff language, not the English the API sends', async () => {
	const { loadLocale, applyLocale, t } = await import('#lib/i18n.ts');
	await loadLocale('es');
	applyLocale('es');
	api.get.mockResolvedValue(roles);
	render(SignIn);
	fireEvent.click(await screen.findByRole('button', { name: t('signIn.demoTitle') }));
	expect(await screen.findByText('Recepción')).toBeInTheDocument();
	expect(screen.getByText(/Llegadas, check-in/)).toBeInTheDocument();
	expect(screen.queryByText('Front desk')).toBeNull();
	applyLocale('en');
});

test('a refused demo start says how long to wait', async () => {
	api.get.mockResolvedValue(roles);
	api.post.mockRejectedValue(new ApiError(429, 'too_many_attempts', 'Too many', 600));
	render(SignIn);
	await openDemo();
	await fireEvent.click(await screen.findByRole('button', { name: 'Try as Kitchen' }));
	expect(await screen.findByRole('alert')).toHaveTextContent(/10 minutes/);
});

test('while a demo role starts, the dialog says so instead of going quiet', async () => {
	api.get.mockResolvedValue(roles);
	api.post.mockReturnValue(new Promise(() => {}));
	render(SignIn);
	await openDemo();
	await fireEvent.click(await screen.findByRole('button', { name: 'Try as Kitchen' }));
	expect(await screen.findByRole('status')).toHaveTextContent('Starting the demo');
});
