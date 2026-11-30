import { fireEvent, render, screen } from '@testing-library/svelte';
import userEvent from '@testing-library/user-event';
import { expect, test, vi, beforeEach } from 'vitest';
import ChangeDates from './ChangeDates.svelte';

const post = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', () => ({ api: { post }, ApiError: class extends Error { code = '' } }));

const t = (key: string, p: Record<string, unknown> = {}) => key + (p.from ? ` ${p.from} ${p.to}` : '');
beforeEach(() => post.mockReset().mockResolvedValue(undefined));

test('the guest picks new dates, adds a note and sends the request', async () => {
	const onsent = vi.fn();
	render(ChangeDates, { token: 'tok', from: '2026-12-10', to: '2026-12-12', pending: null, t, onsent });
	await fireEvent.input(screen.getByLabelText('manage.dates.from'), { target: { value: '2026-12-14' } });
	await fireEvent.input(screen.getByLabelText('manage.dates.to'), { target: { value: '2026-12-16' } });
	await userEvent.type(screen.getByLabelText('manage.dates.note'), 'Flight moved');
	await userEvent.click(screen.getByRole('button', { name: 'manage.dates.send' }));
	expect(post).toHaveBeenCalledWith('/api/manage/tok/change-request', { from: '2026-12-14', to: '2026-12-16', note: 'Flight moved' });
	expect(onsent).toHaveBeenCalled();
});

test('while the hotel has not answered, the guest sees the dates asked for and no form', () => {
	render(ChangeDates, { token: 'tok', from: '2026-12-10', to: '2026-12-12', pending: { from: '2026-12-14', to: '2026-12-16' }, t, onsent: vi.fn() });
	expect(screen.getByText('manage.dates.waiting 2026-12-14 2026-12-16')).toBeInTheDocument();
	expect(screen.queryByRole('button', { name: 'manage.dates.send' })).not.toBeInTheDocument();
});
