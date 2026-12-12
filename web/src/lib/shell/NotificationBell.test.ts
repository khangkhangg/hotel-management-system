import { render, screen, fireEvent, within } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import NotificationBell from './NotificationBell.svelte';
import { api } from '#lib/api.ts';

const item = vi.hoisted(() => (id: string, level: string, title: string) => ({ id, level, key: id, title, body: '', actionURL: '', count: 1, openedAt: null, resolvedAt: null }));
vi.mock('#lib/api.ts', () => ({ api: { get: vi.fn(async () => ({ unread: 2, items: [item('1', 'info', 'A booking arrived'), item('2', 'urgent', 'Room 205 not ready')] })), post: vi.fn() } }));
vi.mock('$app/navigation', () => ({ goto: vi.fn() }));

test('urgent items sit in their own group above the others', async () => {
	vi.stubGlobal('EventSource', class { addEventListener() {} close() {} });
	render(NotificationBell);
	await fireEvent.click(await screen.findByRole('button', { name: 'Notifications, 2 unread' }));
	const urgent = screen.getByRole('region', { name: 'Urgent (1)' });
	expect(within(urgent).getByText('Room 205 not ready')).toBeInTheDocument();
	expect(within(urgent).queryByText('A booking arrived')).toBeNull();
});

test('the list opens when nothing is urgent', async () => {
	vi.stubGlobal('EventSource', class { addEventListener() {} close() {} });
	vi.mocked(api.get).mockResolvedValueOnce({ unread: 1, items: [item('1', 'info', 'A booking arrived')] });
	render(NotificationBell);
	await fireEvent.click(await screen.findByRole('button', { name: 'Notifications, 1 unread' }));
	expect(screen.getByText('A booking arrived')).toBeInTheDocument();
});
