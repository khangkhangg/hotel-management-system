import { render, screen, waitFor } from '@testing-library/svelte';
import userEvent from '@testing-library/user-event';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const { get, put } = vi.hoisted(() => ({ get: vi.fn(), put: vi.fn() }));
vi.mock('#lib/api.ts', () => ({ api: { get, put }, errorText: (e: unknown) => String(e) }));

test('the hotel contact and location are read, edited and saved together', async () => {
	get.mockImplementation(async (path: string) => {
		if (path === '/api/public-contact') return { address: '1 Beach Rd', mapLink: 'https://maps.example/inn', phone: '+84 1', email: 'a@inn.test', whatsapp: '+84 2', checkIn: '14:00', checkOut: '12:00' };
		if (path === '/api/vat-periods') return { periods: [] };
		if (path === '/api/sales-channels') return [];
		if (path === '/api/site') return { slug: 'inn' };
		return { vatPercent: 8 };
	});
	put.mockResolvedValue(undefined);
	render(Page);
	expect(await screen.findByLabelText('Address')).toHaveValue('1 Beach Rd');
	expect(screen.getByLabelText('Map link or point')).toHaveValue('https://maps.example/inn');
	expect(screen.getByLabelText('WhatsApp')).toHaveValue('+84 2');
	expect(screen.getByLabelText('Check-out until')).toHaveValue('12:00');
	const out = screen.getByLabelText('Check-out until');
	await userEvent.clear(out);
	await userEvent.type(out, '11:00');
	await userEvent.click(screen.getByRole('button', { name: 'Save contact' }));
	await waitFor(() =>
		expect(put).toHaveBeenCalledWith('/api/public-contact', { address: '1 Beach Rd', mapLink: 'https://maps.example/inn', phone: '+84 1', email: 'a@inn.test', whatsapp: '+84 2', checkIn: '14:00', checkOut: '11:00', deskHours: '', distances: [] }),
	);
});
