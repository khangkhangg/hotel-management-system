import { render, screen } from '@testing-library/svelte';
import userEvent from '@testing-library/user-event';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const post = vi.hoisted(() => vi.fn());
vi.mock('$app/state', () => ({ page: { params: { slug: 'a1' }, url: new URL('http://x/book/a1') } }));
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get: vi.fn(), post } }));

const monthly = { model: 'all_in', includes: '', rent: 140000, cleaningFee: 6000, deposit: 50000, extras: [], today: 196000, stayCost: 426000, periods: [{ from: '2027-01-10', to: '2027-02-08', dueOn: '2027-01-10', amount: 146000 }, { from: '2027-02-09', to: '2027-03-10', dueOn: '2027-02-09', amount: 140000 }, { from: '2027-03-11', to: '2027-04-09', dueOn: '2027-03-11', amount: 140000 }], freeCancelDays: 7, lateCancelCost: 'first_month', noticeDays: 30, graceDays: 5, lateFee: 0, lateFeePercent: 0, depositReturnDays: 7 };
const plan = { roomTypeId: 't', freeCancelUntilDays: 0, lateCancelPenalty: 'none', lateCancelPercent: 0 };
const info = { name: 'H', currency: 'USD', defaultLocale: 'en', address: '', legal: { name: '', taxCode: '', address: '', phone: '', email: '', vatPercent: 0, vatPeriods: [] }, payments: ['hotel', 'bank_transfer'], roomTypes: [{ id: 't', name: 'Studio', baseGuests: 2, maxGuests: 2, sizeM2: 0, beds: '', amenities: [] }], ratePlans: [{ ...plan, id: 'night', name: 'Flexible' }, { ...plan, id: 'long', name: 'Monthly stay', monthly: true }], longStay: { minNights: 28, maxNights: 365 }, extras: [], checkIn: '', directSaving: 0, sellerName: '', site: { color: '', logo: '', texts: {}, auto: {}, amenities: [], photos: [] }, reviews: { count: 0, average: 0, recent: [] } };

test('a long stay shows one monthly card, its bills, and books by bank transfer', async () => {
	post.mockImplementation(async (path: string) => {
		if (path.endsWith('/bookings')) return { code: 'AB12', status: 'pending', currency: 'USD', total: 426000, bankDetails: 'Account: 123', monthly: { ...monthly, reference: 'LS-7K2M4A', payBy: '2026-12-04T10:00:00Z' } };
		const base = { currency: 'USD', soldOut: false, free: 1, rooms: 1, lines: [] };
		return { plans: { long: { ...base, total: 426000, monthly }, night: { ...base, total: 630000 } } };
	});
	render(Page, { data: { info } });
	const from = await screen.findByLabelText('Arrival', { exact: true });
	await userEvent.clear(from);
	await userEvent.type(from, '2027-01-10');
	await userEvent.clear(screen.getByLabelText('Departure'));
	await userEvent.type(screen.getByLabelText('Departure'), '2027-04-10');
	await userEvent.click(screen.getByRole('button', { name: 'Show rooms' }));

	expect(await screen.findByText('$4,260.00 for 90 nights')).toBeInTheDocument();
	expect(screen.queryByText('Flexible')).toBeNull();
	expect(screen.getByText('$2,040.00 less than 90 nights at the nightly price of $6,300.00')).toBeInTheDocument();
	await userEvent.click(screen.getByRole('button', { name: 'Select room' }));

	// The amount due today and the deposit are open in the summary.
	expect(screen.getByText('Today $1,960.00')).toBeInTheDocument();
	expect(screen.getByRole('row', { name: 'Deposit, returned later $500.00' })).toBeInTheDocument();
	expect(screen.queryByRole('radio')).toBeNull();
	await userEvent.type(screen.getByLabelText('Full name'), 'Marta');
	await userEvent.type(screen.getByLabelText('Email'), 'marta@example.com');
	await userEvent.click(screen.getAllByRole('button', { name: 'Confirm and get bank details' })[0]);
	expect(post).toHaveBeenLastCalledWith('/api/public/a1/bookings', expect.objectContaining({ paymentKind: 'bank_transfer' }));
	expect(await screen.findByText('LS-7K2M4A')).toBeInTheDocument();
});
