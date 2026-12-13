import { readFileSync } from 'node:fs';
import { expect, test } from 'vitest';

// Bills and the screens where someone types or confirms a payment write every digit, so none of them may round.
const full = [
	'lib/booking/ReservationPanel.svelte', 'lib/booking/DepositBlock.svelte', 'lib/booking/RecurringCharges.svelte', 'lib/booking/NoticeBlock.svelte', 'lib/booking/RenewBlock.svelte',
	'lib/booking/EarlyCheckOut.svelte', 'lib/booking/LateFeeWaiver.svelte', 'lib/booking/InvoiceBlock.svelte', 'lib/meals/MealsBlock.svelte', 'lib/meals/RecordPurchase.svelte',
	'lib/today/RefundPanel.svelte', 'lib/guest/booking.svelte.ts', 'lib/guest/Bills.svelte', 'lib/guest/GuestMeals.svelte', 'lib/guest/mystay/MyStay.svelte', 'lib/guest/mystay/ServiceRequest.svelte',
	'lib/guest/kiosk/Pay.svelte', 'routes/book/[slug]/manage/+page.svelte', 'routes/(app)/money/statements/+page.svelte', 'routes/(app)/money/invoices/+page.svelte',
	'routes/(app)/money/invoices/[id]/print/+page.svelte', 'routes/(app)/money/end-of-day/+page.svelte', 'routes/(app)/money/payouts/+page.svelte'
];

test.each(full)('%s writes money in full', (file) => {
	const source = readFileSync(`src/${file}`, 'utf8');
	expect(source).toContain('fullMoney');
	expect(source).not.toMatch(/\b(formatMoney|roundMoney)\b/);
});

test('the panels of the money page and the cancel dialog of a risky booking write money in full', () => {
	const payments = readFileSync('src/routes/(app)/money/payments/+page.svelte', 'utf8');
	expect(payments).toMatch(/<OverPaid extra=\{fullMoney\(/);
	expect(payments).toMatch(/payments\.expectEffect'.*amount: fullMoney\(/);
	const risk = readFileSync('src/routes/(app)/risk/+page.svelte', 'utf8');
	expect(risk).not.toMatch(/formatMoney/);
});
