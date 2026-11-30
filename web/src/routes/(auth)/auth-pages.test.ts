import { render, screen, fireEvent } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import Code from './sign-in/code/+page.svelte';
import Organization from './sign-in/organization/+page.svelte';
import SignUp from './sign-up/+page.svelte';
import Invite from './invite/[token]/+page.svelte';
import { ApiError } from '#lib/api.ts';
import { maskEmail, organizationChoices, pendingEmail } from '#lib/signin-steps.ts';

const api = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn() }));
vi.mock('#lib/api.ts', async (real) => ({ ...(await real<typeof import('#lib/api.ts')>()), api }));
vi.mock('$app/navigation', () => ({ goto: vi.fn() }));
vi.mock('$app/state', () => ({ page: { url: new URL('http://x/'), params: { token: 't' } } }));

beforeEach(() => { api.get.mockReset(); api.post.mockReset(); sessionStorage.clear(); });

test('an email address is masked after its first letter', () => {
	expect(maskEmail('lan@hotel.com')).toBe('l***@hotel.com');
	expect(maskEmail('your email')).toBe('your email');
});

test('the code page masks the address and holds Send a new code for 60 seconds after a send', async () => {
	pendingEmail.set('lan@hotel.com');
	api.post.mockResolvedValue(undefined);
	render(Code);
	expect(await screen.findByText(/l\*\*\*@hotel\.com/)).toBeInTheDocument();
	expect(screen.getByRole('button', { name: 'Send a new code in 60 seconds' })).toBeDisabled();
});

test('at the code limit the page says when to try again', async () => {
	vi.useFakeTimers({ toFake: ['Date', 'setInterval', 'clearInterval'] });
	vi.setSystemTime(new Date('2026-11-27T04:00:00Z'));
	api.post.mockRejectedValue(new ApiError(429, 'too_many_codes', 'x', 2400));
	render(Code);
	await vi.advanceTimersByTimeAsync(61_000);
	await fireEvent.click(screen.getByRole('button', { name: 'Send a new code' }));
	await vi.advanceTimersByTimeAsync(0);
	const at = new Intl.DateTimeFormat('en-GB', { hour: '2-digit', minute: '2-digit' }).format(new Date(Date.now() + 2400_000));
	expect(screen.getByRole('alert')).toHaveTextContent(`You asked for 5 codes this hour. Try again at ${at}.`);
	vi.useRealTimers();
});

test('choose a hotel shows the role under each name', async () => {
	organizationChoices.set([{ id: 'a', name: 'Sunrise Hotel', role: 'owner' }, { id: 'b', name: 'Lotus Homestay', role: 'front_desk' }]);
	render(Organization);
	expect(await screen.findByRole('button', { name: /Sunrise Hotel\s*Owner/ })).toBeInTheDocument();
	expect(screen.getByRole('button', { name: /Lotus Homestay\s*Front desk/ })).toBeInTheDocument();
});

test('sign-up picks the time zone from a list', () => {
	render(SignUp);
	const zone = screen.getByRole('combobox', { name: 'Time zone' });
	expect(zone.querySelectorAll('option').length).toBeGreaterThan(300);
});

test('a used invite link says the person already joined and offers sign in', async () => {
	api.get.mockRejectedValue(new ApiError(404, 'invite_used', 'You already joined.'));
	render(Invite);
	expect(await screen.findByRole('heading', { name: 'You already joined' })).toBeInTheDocument();
	expect(screen.getByRole('link', { name: 'Sign in' })).toHaveAttribute('href', '/sign-in');
});

test('an expired invite link names the person to ask', async () => {
	api.get.mockRejectedValue(new ApiError(404, 'invite_expired', 'This invite has expired. Ask Mai Pham for a new one.'));
	render(Invite);
	expect(await screen.findByText('This invite has expired. Ask Mai Pham for a new one.')).toBeInTheDocument();
});
