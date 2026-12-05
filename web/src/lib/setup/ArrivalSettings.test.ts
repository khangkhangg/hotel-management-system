import { render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import ArrivalSettings from './ArrivalSettings.svelte';

const rooms = Array.from({ length: 3 }, (_, i) => ({ id: `r${i}`, number: `10${i + 1}`, pin: i === 0 ? '4821' : '', wifiName: '', wifiPassword: '', note: '' }));
vi.mock('#lib/api.ts', () => ({
	api: { get: vi.fn(async (p: string) => (p === '/api/arrival/rooms' ? rooms : { release: 'checkin', text: '', wifiName: '', wifiPassword: '' })), put: vi.fn() },
	errorText: (e: unknown) => String(e)
}));

test('each room is folded under its number, and one that already has details says so', async () => {
	render(ArrivalSettings);
	const first = (await screen.findByText('Room 101')).closest('details')!;
	expect(first).not.toHaveAttribute('open');
	expect(first).toHaveTextContent('Set');
	expect(screen.getByText('Room 102').closest('details')).not.toHaveTextContent('Set');
	expect(screen.getByText('Room 102').closest('details')).toContainElement(screen.getAllByLabelText('Door PIN')[1]);
});
