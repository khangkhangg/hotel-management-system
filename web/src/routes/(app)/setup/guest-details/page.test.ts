import { render, screen, waitFor } from '@testing-library/svelte';
import userEvent from '@testing-library/user-event';
import { expect, test, vi } from 'vitest';
import { toasts } from '#lib/ui/toast.svelte.ts';
import Page from './+page.svelte';

const { get, put } = vi.hoisted(() => ({ get: vi.fn(), put: vi.fn() }));
vi.mock('#lib/api.ts', () => ({ api: { get, put }, errorText: (e: unknown) => String(e) }));

function setup() {
	get.mockImplementation(async (path: string) => {
		if (path === '/api/public-contact') return { phone: '+84 28 1234 5678', email: 'hello@inn.example', checkIn: '14:00' };
		if (path === '/api/vat-periods') return { periods: [{ from: '2027-02-05', to: '2027-02-09', percent: 10 }] };
		if (path === '/api/sales-channels')
			return [
				{ id: 'c1', name: 'Saigon Tours', kind: 'tour_agency', active: true, priceRuleKind: 'percent', priceRuleValue: 1000, commissionBp: 1200 },
				{ id: 'c2', name: 'Booking.com', kind: 'booking_site', active: true },
				{ id: 'c3', name: 'Old Tours', kind: 'tour_agency', active: false }
			];
		if (path === '/api/site') return { slug: 'inn' };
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

test('gives a booking link for each active tour agency only', async () => {
	setup();
	expect(await screen.findByLabelText('Link for Saigon Tours')).toHaveValue(`${location.origin}/book/inn?seller=c1`);
	expect(screen.getByText('Your price + 10%')).toBeInTheDocument();
	expect(screen.queryByLabelText('Link for Booking.com')).toBeNull();
	expect(screen.queryByLabelText('Link for Old Tours')).toBeNull();
});

test('saves the contact and check-in time', async () => {
	setup();
	const time = await screen.findByLabelText('Check-in from');
	await userEvent.clear(time);
	await userEvent.type(time, '15:00');
	await userEvent.click(screen.getByRole('button', { name: 'Save contact' }));
	await waitFor(() => expect(put).toHaveBeenCalledWith('/api/public-contact', expect.objectContaining({ phone: '+84 28 1234 5678', email: 'hello@inn.example', checkIn: '15:00' })));
});

test('the owner sets the desk hours and the distances guests see in Find us', async () => {
	setup();
	await screen.findByLabelText('Check-in from');
	await userEvent.type(screen.getByLabelText('Front desk hours'), 'Open 24 hours');
	await userEvent.click(screen.getByRole('button', { name: 'Add a distance' }));
	await userEvent.type(screen.getByLabelText('Place'), 'Airport');
	await userEvent.type(screen.getByLabelText('Distance'), '12.5');
	await userEvent.click(screen.getByRole('button', { name: 'Save contact' }));
	await waitFor(() => expect(put).toHaveBeenCalledWith('/api/public-contact', expect.objectContaining({ deskHours: 'Open 24 hours', distances: [{ label: 'Airport', amount: 12.5, unit: 'km' }] })));
});

test('each save says so in a toast', async () => {
	setup();
	await screen.findByLabelText('Check-in from');
	await userEvent.click(screen.getByRole('button', { name: 'Save contact' }));
	await waitFor(() => expect(toasts.items.map((x) => x.message)).toContain('Contact saved.'));
	await userEvent.click(screen.getByRole('button', { name: 'Save VAT periods' }));
	await waitFor(() => expect(toasts.items.map((x) => x.message)).toContain('VAT periods saved.'));
	expect(screen.queryByText('Saved')).toBeNull();
	toasts.clear();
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

test('shows each agency its price rule and lets the agency rate change', async () => {
	setup();
	const rate = await screen.findByLabelText('Agency rate for Saigon Tours (%)');
	expect(rate).toHaveValue('12');
	await userEvent.clear(rate);
	await userEvent.type(rate, '15');
	await userEvent.click(screen.getByRole('button', { name: 'Save rate for Saigon Tours' }));
	await waitFor(() => expect(put).toHaveBeenCalledWith('/api/sales-channels/c1', expect.objectContaining({ id: 'c1', name: 'Saigon Tours', commissionBp: 1500 })));
});

test('refuses an agency rate that is not a percent', async () => {
	setup();
	put.mockClear();
	const rate = await screen.findByLabelText('Agency rate for Saigon Tours (%)');
	await userEvent.clear(rate);
	await userEvent.type(rate, 'abc');
	await userEvent.click(screen.getByRole('button', { name: 'Save rate for Saigon Tours' }));
	expect(await screen.findByText('Type a percent between 0 and 100, such as 12 or 12.5.')).toBeInTheDocument();
	expect(put).not.toHaveBeenCalled();
});
