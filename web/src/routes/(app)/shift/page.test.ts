import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import { session } from '#lib/session.svelte.ts';
import Page from './+page.svelte';

const get = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get, post: vi.fn() } }));
vi.mock('$app/navigation', () => ({ goto: vi.fn() }));

test('the shift page speaks the chosen language even when the person speaks Vietnamese', async () => {
	session.current = { user: { id: 'u', name: 'U', email: 'u@x' }, organization: { id: 'o', name: 'O' }, memberships: [{ propertyId: 'p', propertyName: 'P', role: 'housekeeping' }], viewAs: '' };
	session.activeProperty = 'p';
	get.mockImplementation(async (path: string) =>
		path === '/api/duty/me' ? { timeZone: 'UTC', today: '2026-12-05', shift: null, autoClosed: null }
		: path === '/api/duty/staff/me' ? { phone: '', languages: ['vi'], skills: [] }
		: []
	);
	render(Page);
	expect(await screen.findByRole('button', { name: 'Clock in' })).toBeInTheDocument();
});

test('a declined leave request shows the reason the manager gave', async () => {
	session.current = { user: { id: 'u', name: 'U', email: 'u@x' }, organization: { id: 'o', name: 'O' }, memberships: [{ propertyId: 'p', propertyName: 'P', role: 'housekeeping' }], viewAs: null } as never;
	session.activeProperty = 'p';
	get.mockImplementation(async (path: string) =>
		path === '/api/duty/me' ? { timeZone: 'UTC', today: '2026-12-05', shift: null, autoClosed: null } : path === '/api/duty/staff/me' ? { phone: '', languages: [], skills: [] } : path === '/api/duty/week' ? { published: true, nextPublished: true, days: [] } : path === '/api/duty/leave' ? [{ id: 'l', day: '2026-12-09', halfDay: false, reason: '', state: 'declined', declineReason: 'Two people are off' }] : []
	);
	render(Page);
	await fireEvent.click(await screen.findByText('Next 7 days'));
	expect(await screen.findByText('Reason: Two people are off')).toBeTruthy();
});

test('the week list names the weekday, so a cleaner can see which day is which', async () => {
	session.current = { user: { id: 'u', name: 'U', email: 'u@x' }, organization: { id: 'o', name: 'O' }, memberships: [{ propertyId: 'p', propertyName: 'P', role: 'housekeeping' }], viewAs: null } as never;
	session.activeProperty = 'p';
	get.mockImplementation(async (path: string) =>
		path === '/api/duty/me' ? { timeZone: 'UTC', today: '2026-12-05', shift: null, autoClosed: null } : path === '/api/duty/staff/me' ? { phone: '', languages: [], skills: [] } : path === '/api/duty/week' ? { published: true, nextPublished: true, days: [{ date: '2026-12-07', start: '07:00', end: '15:00', off: false }] } : []
	);
	render(Page);
	await fireEvent.click(await screen.findByText('Next 7 days'));
	expect(await screen.findByText(/\bMon\b/)).toBeTruthy();
});

test('the leave panel has a Cancel button that closes it', async () => {
	session.current = { user: { id: 'u', name: 'U', email: 'u@x' }, organization: { id: 'o', name: 'O' }, memberships: [{ propertyId: 'p', propertyName: 'P', role: 'housekeeping' }], viewAs: null } as never;
	session.activeProperty = 'p';
	get.mockImplementation(async (path: string) =>
		path === '/api/duty/me' ? { timeZone: 'UTC', today: '2026-12-05', shift: null, autoClosed: null } : path === '/api/duty/staff/me' ? { phone: '', languages: [], skills: [] } : path === '/api/duty/week' ? { published: true, nextPublished: true, days: [] } : []
	);
	render(Page);
	await fireEvent.click(await screen.findByText('Next 7 days'));
	await fireEvent.click(await screen.findByRole('button', { name: 'Ask for leave' }));
	await fireEvent.click(await screen.findByRole('button', { name: 'Cancel' }));
	await waitFor(() => expect(document.querySelector('dialog')?.hasAttribute('open')).toBeFalsy());
});
