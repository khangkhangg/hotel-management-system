import { render, screen, fireEvent } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import KioskVisits from './KioskVisits.svelte';
import KioskSignature from './KioskSignature.svelte';

const { get, post } = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn() }));
vi.mock('#lib/api.ts', () => ({ api: { get, post }, errorText: (e: unknown) => String(e) }));

const waiting = { id: 'v1', reservationId: 'r1', code: 'AB12', guest: 'Mai Pham', device: 'Lobby', state: 'waiting', since: '2026-12-02T08:00:00Z' };
const help = { id: 'v2', reservationId: null, code: '', guest: '', device: 'Lobby', state: 'help', since: '2026-12-02T08:05:00Z' };

test('nothing renders when no guest is at a tablet', async () => {
	get.mockResolvedValue([]);
	const { container } = render(KioskVisits, { onopen: () => {} });
	await Promise.resolve();
	await new Promise((r) => setTimeout(r));
	expect(container.querySelector('section')).toBeNull();
	expect(screen.queryByText('Tablet check-ins')).toBeNull();
});

test('guests who need help come first and a row opens the stay', async () => {
	get.mockResolvedValue([waiting, help]);
	const onopen = vi.fn();
	render(KioskVisits, { onopen });
	await screen.findByText('Tablet check-ins');
	const rows = screen.getAllByRole('listitem');
	expect(rows[0].textContent).toContain('Needs help');
	expect(rows[1].textContent).toContain('Mai Pham');
	await fireEvent.click(screen.getByRole('button', { name: /Mai Pham/ }));
	expect(onopen).toHaveBeenCalledWith('r1');
});

test('Done closes a help row', async () => {
	get.mockResolvedValue([help]);
	post.mockResolvedValue(undefined);
	render(KioskVisits, { onopen: () => {} });
	await fireEvent.click(await screen.findByRole('button', { name: 'Done' }));
	expect(post).toHaveBeenCalledWith('/api/kiosk/visits/v2/close');
	await vi.waitFor(() => expect(screen.queryByText('Needs help')).toBeNull());
});

test('the stay panel shows the signature with its rules, and no section when there is none', async () => {
	get.mockResolvedValueOnce({ signature: 'data:image/png;base64,AAAA', rules: 'No smoking.', locale: 'ar', signedAt: '2026-12-02T08:00:00Z' });
	const first = render(KioskSignature, { id: 'r1' });
	expect(await screen.findByText('No smoking.')).toBeTruthy();
	expect(screen.getByAltText('Signature')).toBeTruthy();
	first.unmount();
	get.mockRejectedValueOnce(Object.assign(new Error('nope'), { status: 404 }));
	const second = render(KioskSignature, { id: 'r2' });
	await new Promise((r) => setTimeout(r));
	expect(second.container.textContent?.trim()).toBe('');
});
