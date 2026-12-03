import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import Page from './+page.svelte';
import { session } from '#lib/session.svelte.ts';

const get = vi.hoisted(() => vi.fn());
const put = vi.hoisted(() => vi.fn());
const goto = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', () => ({ api: { get, put, post: vi.fn() }, errorText: (e: unknown) => String(e) }));
vi.mock('$app/navigation', () => ({ goto }));
vi.mock('$app/state', () => ({ page: { url: new URL('http://x/welcome') } }));

let progress: Record<string, unknown>;
beforeEach(() => {
	vi.clearAllMocks();
	progress = { started: true, step: 'basics', skipped: [], done: false };
	get.mockImplementation(async (path: string) => {
		if (path === '/api/onboarding') return progress;
		if (path === '/api/rules') return { country: '', vatPercent: 0, packs: [{ country: 'VN', verified: true }] };
		if (path === '/api/public-contact') return { address: '', phone: '', email: '', checkIn: '', checkOut: '', mapLink: '' };
		if (path === '/api/site') return { slug: 'inn', photos: [], texts: {} };
		return [];
	});
	put.mockResolvedValue(undefined);
	session.current = { user: { id: 'u', name: 'U', email: 'u@x' }, organization: { id: 'o', name: 'O' }, memberships: [{ propertyId: 'p', propertyName: 'Inn', role: 'owner' }], viewAs: '' };
	session.properties = [{ id: 'p', name: 'Inn', currency: 'USD', today: '2026-12-03', timeZone: 'Asia/Ho_Chi_Minh' }];
	session.activeProperty = 'p';
});

test('the wizard opens on the saved step and says how far along it is', async () => {
	progress.step = 'contact';
	render(Page);
	expect(await screen.findByText('Step 5 of 8')).toBeInTheDocument();
	expect(screen.getByRole('heading', { name: 'Contact and location' })).toBeInTheDocument();
});

test('skipping a step saves it as skipped and moves on, so it can be resumed later', async () => {
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Skip for now' }));
	await waitFor(() => expect(put).toHaveBeenCalledWith('/api/onboarding', { step: 'rooms', skipped: ['basics'] }));
	expect(await screen.findByText('Step 2 of 8')).toBeInTheDocument();
});

test('saving the contact step sends the details, then goes on to the next step', async () => {
	progress.step = 'contact';
	render(Page);
	await fireEvent.input(await screen.findByLabelText('Address'), { target: { value: '1 Beach Rd' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Save and continue' }));
	await waitFor(() => expect(put).toHaveBeenCalledWith('/api/public-contact', expect.objectContaining({ address: '1 Beach Rd' })));
	await waitFor(() => expect(put).toHaveBeenCalledWith('/api/onboarding', expect.objectContaining({ step: 'content' })));
});

test('the last step finishes the wizard and opens the Setup checklist', async () => {
	progress.step = 'golive';
	progress.skipped = ['prices'];
	render(Page);
	expect(await screen.findByText('Prices')).toBeInTheDocument(); // what was skipped is listed
	await fireEvent.click(screen.getByRole('button', { name: 'Open my checklist' }));
	await waitFor(() => expect(put).toHaveBeenCalledWith('/api/onboarding', { done: true }));
	expect(goto).toHaveBeenCalledWith('/setup');
});

test('the first step asks for a country and does not move on without it', async () => {
	render(Page);
	await screen.findByLabelText('Hotel name');
	await fireEvent.click(screen.getByRole('button', { name: 'Save and continue' }));
	expect(await screen.findByRole('alert')).toHaveTextContent('Choose the country the hotel is in.');
	expect(put).not.toHaveBeenCalled();
});

test('anyone but an owner is sent home', async () => {
	session.current!.memberships[0].role = 'manager';
	render(Page);
	await waitFor(() => expect(goto).toHaveBeenCalledWith('/', { replaceState: true }));
});
