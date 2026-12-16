import { render, screen, waitFor } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import AttentionPanel from './AttentionPanel.svelte';

const get = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', () => ({ api: { get }, errorText: (e: unknown) => String(e) }));
vi.mock('$app/navigation', () => ({ goto: vi.fn() }));

const alert = (id: string, role: string, text: string) => ({ id, checkKind: 'k' + id, severity: 'warning', reason: { text }, action: null, targetRole: role });

test('for the owner it lists only what needs a decision, and counts the rest as the team\'s', async () => {
	get.mockImplementation(async (path: string) =>
		path.endsWith('/status')
			? { lastRun: null }
			: [alert('1', 'owner', 'A refund waits for you.'), alert('2', 'front_desk', 'Ana has no room.'), alert('3', 'front_desk', 'Ben has not paid.')]
	);
	render(AttentionPanel, { audience: 'decisions' });
	expect(await screen.findByText('A refund waits for you.')).toBeInTheDocument();
	expect(screen.queryByText('Ana has no room.')).not.toBeInTheDocument();
	expect(screen.getByText('2 tasks are with the team.')).toBeInTheDocument();
});

test('for everyone else it lists every alert, as before', async () => {
	get.mockImplementation(async (path: string) => (path.endsWith('/status') ? { lastRun: null } : [alert('2', 'front_desk', 'Ana has no room.')]));
	render(AttentionPanel, {});
	expect(await screen.findByText('Ana has no room.')).toBeInTheDocument();
});

test('a screen that already shows some kinds of alert can leave them out', async () => {
	get.mockImplementation(async (path: string) => (path.endsWith('/status') ? { lastRun: null } : [alert('1', 'front_desk', 'Ana has no room.'), alert('2', 'front_desk', 'Ben has not paid.')]));
	render(AttentionPanel, { exclude: ['k1'] });
	expect(await screen.findByText('Ben has not paid.')).toBeInTheDocument();
	expect(screen.queryByText('Ana has no room.')).not.toBeInTheDocument();
});

test('when no alert is open but Today has bookings that need the desk, it says so instead of nothing', async () => {
	get.mockImplementation(async (path: string) => (path.endsWith('/status') ? { lastRun: null } : []));
	render(AttentionPanel, { elsewhere: 4 });
	expect(await screen.findByText('4 bookings need the desk. See Today.')).toBeInTheDocument();
	expect(screen.queryByText(/Nothing needs attention/)).not.toBeInTheDocument();
});

test('a screen that lists bookings needing the desk never says nothing needs attention', async () => {
	get.mockImplementation(async (path: string) => (path.endsWith('/status') ? { lastRun: null } : []));
	render(AttentionPanel, { onScreen: 3 });
	expect(await screen.findByText(/No other decisions/)).toBeInTheDocument();
	expect(screen.queryByText(/Nothing needs attention/)).not.toBeInTheDocument();
});

test('a Decisions list with nothing above it says no decisions wait, not "no other"', async () => {
	get.mockImplementation(async (path: string) => (path.endsWith('/status') ? { lastRun: null } : []));
	render(AttentionPanel, { title: 'Decisions' });
	expect(await screen.findByText('No decisions waiting.')).toBeInTheDocument();
	expect(screen.queryByText(/No other decisions/)).toBeNull();
});

test('an alert about an arrival without a room is written from its facts, so it follows the staff language', async () => {
	const server = 'Ana Reyes llega hoy sin habitación.';
	get.mockImplementation(async (path: string) => (path.endsWith('/status') ? { lastRun: null } : [{ ...alert('1', 'front_desk', server), checkKind: 'unassigned_arrival', reason: { text: server, facts: { guest: 'Ana Reyes', code: 'AB12' } } }]));
	render(AttentionPanel, {});
	expect(await screen.findByText('Ana Reyes arrives today and has no room number.')).toBeInTheDocument();
	expect(screen.queryByText(server)).toBeNull();
});

test('no alert button is filled, and marking a guest as no-show reads as destructive', async () => {
	const act = (id: string, label: string) => ({ ...alert(id, 'front_desk', label + '?'), action: { kind: 'do', label, changes: [] } });
	get.mockImplementation(async (path: string) => (path.endsWith('/status') ? { lastRun: null } : [act('1', 'Mark as no-show'), act('2', 'Take payment at check-in')]));
	const { container } = render(AttentionPanel, {});
	expect(await screen.findByRole('button', { name: 'Mark as no-show' })).toHaveClass('danger');
	expect(container.querySelector('.button.primary:not(dialog *)')).toBeNull();
});

test('a new refresh number asks the server for the alerts again', async () => {
	get.mockImplementation(async (path: string) => (path.endsWith('/status') ? { lastRun: null } : []));
	const { rerender } = render(AttentionPanel, { refresh: 0 });
	await waitFor(() => expect(get).toHaveBeenCalledWith('/api/alerts'));
	const before = get.mock.calls.filter((c) => c[0] === '/api/alerts').length;
	await rerender({ refresh: 1 });
	await waitFor(() => expect(get.mock.calls.filter((c) => c[0] === '/api/alerts').length).toBe(before + 1));
});
