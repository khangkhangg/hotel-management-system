import { render, screen, fireEvent, within } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import KioskSettings from './KioskSettings.svelte';

const { get, post, put, del } = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn(), put: vi.fn(), del: vi.fn() }));
vi.mock('#lib/api.ts', () => ({ api: { get, post, put, delete: del }, errorText: (e: unknown) => String(e) }));

const off = { enabled: false, rules: '', keyText: '', wifiName: '', wifiPassword: '', breakfast: '' };
const tablet = { id: 'd1', name: 'Lobby iPad', lastSeenAt: '2026-12-02T08:00:00Z' };

function serve(settings = off, devices: unknown[] = []) {
	get.mockImplementation(async (path: string) => (path === '/api/kiosk/settings' ? settings : path === '/api/kiosk/devices' ? devices : { slug: 'inn' }));
}

test('self check-in is off until the owner turns it on', async () => {
	serve();
	render(KioskSettings);
	expect((await screen.findByRole('switch', { name: 'Let guests check in on a tablet' })).getAttribute('aria-checked')).toBe('false');
});

test('the key, wifi and breakfast texts sit under "Arrival information"', async () => {
	serve();
	render(KioskSettings);
	const group = within(await screen.findByRole('group', { name: 'Arrival information' }));
	expect(group.getByLabelText('Where to get the key')).toBeTruthy();
	expect(group.getByLabelText('Wi-Fi name')).toBeTruthy();
	expect(group.getByLabelText('Breakfast times')).toBeTruthy();
});

test('a failed save keeps the typed text', async () => {
	serve();
	put.mockRejectedValue(new Error('down'));
	render(KioskSettings);
	const wifi = await screen.findByLabelText('Wi-Fi name');
	await fireEvent.input(wifi, { target: { value: 'Guest-5G' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Save' }));
	expect(await screen.findByText('Could not save. Your changes are still here.')).toBeTruthy();
	expect((screen.getByLabelText('Wi-Fi name') as HTMLInputElement).value).toBe('Guest-5G');
});

test('the pairing code shows once and the address to open comes with it', async () => {
	serve();
	post.mockResolvedValue({ code: '12345678', expiresAt: '2026-12-02T08:10:00Z' });
	const first = render(KioskSettings);
	await fireEvent.input(await screen.findByLabelText('Tablet name'), { target: { value: 'Lobby iPad' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Get a pairing code' }));
	expect(await screen.findByText('12345678')).toBeTruthy();
	expect(post).toHaveBeenCalledWith('/api/kiosk/pairing-codes', { name: 'Lobby iPad' });
	expect(screen.getByText(/\/book\/inn\/kiosk/)).toBeTruthy();
	first.unmount();
	render(KioskSettings);
	await screen.findByLabelText('Tablet name');
	expect(screen.queryByText('12345678')).toBeNull();
});

test('Remove asks first', async () => {
	serve(off, [tablet]);
	render(KioskSettings);
	await fireEvent.click(await screen.findByRole('button', { name: 'Remove Lobby iPad' }));
	const ask = await screen.findByRole('dialog');
	expect(within(ask).getByText('Remove Lobby iPad? It shows the pairing screen at once.')).toBeTruthy();
	expect(del).not.toHaveBeenCalled();
	await fireEvent.click(within(ask).getByRole('button', { name: 'Keep it' }));
	expect(del).not.toHaveBeenCalled();
	await fireEvent.click(screen.getByRole('button', { name: 'Remove Lobby iPad' }));
	del.mockResolvedValue(undefined);
	await fireEvent.click(within(await screen.findByRole('dialog')).getByRole('button', { name: 'Remove tablet' }));
	expect(del).toHaveBeenCalledWith('/api/kiosk/devices/d1');
});

test('no tablets shows an empty state', async () => {
	serve();
	render(KioskSettings);
	expect(await screen.findByRole('heading', { name: 'No tablet is paired yet' })).toBeTruthy();
	expect(screen.getByText('Pair one to turn this on.')).toBeTruthy();
});
