import { render, screen, waitFor } from '@testing-library/svelte';
import userEvent from '@testing-library/user-event';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const { get, put } = vi.hoisted(() => ({ get: vi.fn(), put: vi.fn() }));
vi.mock('#lib/api.ts', () => ({ api: { get, put }, errorText: (e: unknown) => String(e) }));

function setup() {
	get.mockImplementation(async (path: string) => {
		if (path === '/api/public-contact') return { phone: '+84 28 1234 5678', email: 'hello@inn.example', checkIn: '14:00' };
		if (path === '/api/vat-periods') return { periods: [{ from: '2027-02-05', to: '2027-02-09', percent: 10 }] };
		return { vatPercent: 8 };
	});
	put.mockResolvedValue(undefined);
	return render(Page);
}

test('shows what the guest pages show today', async () => {
	setup();
	expect(await screen.findByLabelText('Phone')).toHaveValue('+84 28 1234 5678');
	expect(screen.getByLabelText('Check-in from')).toHaveValue('14:00');
	expect(screen.getByLabelText('Starts on')).toHaveValue('2027-02-05');
	expect(screen.getByLabelText('VAT rate (%)')).toHaveValue('10');
});

test('saves the contact and check-in time', async () => {
	setup();
	const time = await screen.findByLabelText('Check-in from');
	await userEvent.clear(time);
	await userEvent.type(time, '15:00');
	await userEvent.click(screen.getByRole('button', { name: 'Save contact' }));
	await waitFor(() => expect(put).toHaveBeenCalledWith('/api/public-contact', { phone: '+84 28 1234 5678', email: 'hello@inn.example', checkIn: '15:00' }));
});

test('adds and removes VAT periods, then saves them', async () => {
	setup();
	await screen.findByLabelText('Starts on');
	await userEvent.click(screen.getByRole('button', { name: 'Add a period' }));
	expect(screen.getAllByLabelText('Starts on')).toHaveLength(2);
	await userEvent.click(screen.getAllByRole('button', { name: 'Remove period' })[1]);
	expect(screen.getAllByLabelText('Starts on')).toHaveLength(1);
	await userEvent.click(screen.getByRole('button', { name: 'Save VAT periods' }));
	await waitFor(() => expect(put).toHaveBeenCalledWith('/api/vat-periods', { periods: [{ from: '2027-02-05', to: '2027-02-09', percent: 10 }] }));
});
