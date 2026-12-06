import { render, screen, within } from '@testing-library/svelte';
import userEvent from '@testing-library/user-event';
import { tick } from 'svelte';
import { expect, test, vi } from 'vitest';
import { createBooking } from '../booking.svelte.ts';
import { full, type Fixture } from '../themes/fixtures.ts';
import Calendar from './Calendar.svelte';
import ConfirmBar from './ConfirmBar.svelte';
import RateList from './RateList.svelte';
import StaySummary from './StaySummary.svelte';
import Confirmation from './Confirmation.svelte';
import DetailsForm from './DetailsForm.svelte';
import Gallery from './about/Gallery.svelte';
import StatusChip from './StatusChip.svelte';
import Stepper from './Stepper.svelte';
// jsdom has no ResizeObserver, which the bar uses to measure its height.
vi.stubGlobal('ResizeObserver', class { observe() {} unobserve() {} disconnect() {} });

vi.mock('$app/state', () => ({ page: { params: { slug: 'a1' }, url: new URL('http://x/book/a1') } }));

const booking = (f: Fixture = full) => {
	const b = createBooking(() => f.info, 'a1', { preview: false });
	[b.from, b.to] = ['2026-12-02', '2026-12-03'];
	b.quotes = f.quotes;
	b.searched = true;
	return b;
};

test('RateList shows total, "with taxes", cancel rule and direct saving on every rate, and folds offers', () => {
	const offers = [13600, 14400, 18500].map((total, i) => ({ ...full.quotes.p1.offers![0], id: `o${i}`, name: `Offer ${i}`, total }));
	const b = booking({ info: full.info, quotes: { ...full.quotes, p1: { ...full.quotes.p1, offers } } });
	const { container } = render(RateList, { b, card: b.cards[0] });
	const rate = within(container.querySelector<HTMLElement>('[data-part="rate"]')!);
	expect(rate.getAllByText('$120.00').length).toBe(1);
	expect(rate.getAllByText('with taxes').length).toBeGreaterThan(0);
	expect(container.querySelectorAll('[data-part="rate"] [data-rule]').length).toBeGreaterThanOrEqual(1);
	expect(rate.getAllByText('5% less than on booking sites').length).toBe(1);
	const folded = container.querySelector('details[data-part="offers"]')!;
	expect(folded.hasAttribute('open')).toBe(false);
	expect(folded.querySelector('summary')!.textContent).toBe('With meals (3), from $136.00');
	for (const offer of folded.querySelectorAll('li[data-offer]')) expect(offer.textContent).toContain('No charge if you cancel 2 or more days before arrival.');
});

test('Calendar picks a range by keyboard, with past days off and day names in the guest language', async () => {
	const b = booking({ info: { ...full.info, today: '2026-12-15' }, quotes: {} });
	[b.from, b.to] = ['', ''];
	const { container } = render(Calendar, { b, months: 1 });
	const day = (iso: string) => container.querySelector<HTMLButtonElement>(`[data-day="${iso}"]`)!;
	expect(day('2026-12-14')).toBeDisabled();
	day('2026-12-15').focus();
	await userEvent.keyboard('{ArrowRight}{Enter}');
	expect(b.from).toBe('2026-12-16');
	await userEvent.keyboard('{ArrowDown}{Enter}');
	expect([b.from, b.to]).toEqual(['2026-12-16', '2026-12-23']);
	await userEvent.keyboard('{ArrowDown}{ArrowDown}');
	await tick();
	expect(document.activeElement).toBe(day('2027-01-06'));
	b.locale = 'fr';
	await tick();
	expect(screen.getByText('lun.')).toBeInTheDocument();
});

test('Stepper stays between its limits', async () => {
	const b = booking();
	render(Stepper, { b, label: 'Adults', value: '1', min: 1, max: 2 });
	expect(screen.getByRole('button', { name: 'Fewer Adults' })).toBeDisabled();
	await userEvent.click(screen.getByRole('button', { name: 'More Adults' }));
	expect(screen.getByRole('button', { name: 'More Adults' })).toBeDisabled();
});

test('ConfirmBar names what is missing, and hides while a text field has focus', async () => {
	const b = booking();
	await b.select('deluxe', 'p1');
	[b.name, b.email, b.kind] = ['Ana', 'ana@example.com', 'hotel'];
	b.chosen = { ...b.chosen!, offer: full.quotes.p1.offers![0] };
	b.answers = { 1: ['eggs'] };
	const field = document.body.appendChild(document.createElement('input'));
	const { container } = render(ConfirmBar, { b });
	expect(screen.queryByText('Tick the allergy consent')).toBeNull(); // not before the guest touched the form
	b.touched = true;
	await tick();
	expect(screen.getByText('Tick the allergy consent')).toBeInTheDocument();
	expect(screen.getByRole('button', { name: 'Confirm booking' })).toBeEnabled(); // a click explains what is missing
	field.focus();
	await tick();
	expect(container.querySelector('[data-part="confirm-bar"]')).toBeNull();
	field.blur();
	await tick();
	expect(container.querySelector('[data-part="confirm-bar"]')).not.toBeNull();
	field.remove();
});

test('errors, offline and hold warnings are filled StatusChips with an icon and words', () => {
	for (const tone of ['error', 'offline', 'warning'] as const) {
		const { container, unmount } = render(StatusChip, { tone, text: 'Something to know' });
		const chip = container.querySelector(`[data-part="status"][data-tone="${tone}"]`)!;
		expect(chip.querySelector('svg')).not.toBeNull();
		expect(chip.textContent).toContain('Something to know');
		expect(chip.getAttribute('role')).toBe(tone === 'offline' ? 'status' : 'alert');
		unmount();
	}
});

test('RateList names the VAT inside each rate', () => {
	const b = booking({ info: full.info, quotes: full.quotes });
	const { container } = render(RateList, { b, card: b.cards[0] });
	expect(within(container.querySelector<HTMLElement>('[data-part="rate"]')!).getByText(/^Includes VAT 8%: \$/)).toBeInTheDocument();
});

test('RateList names a plan only when its name differs from the room name', () => {
	const b = booking({ info: full.info, quotes: full.quotes });
	const card = b.cards[0];
	const named = (name: string) => ({ ...card, plans: card.plans.map((p) => ({ ...p, plan: { ...p.plan, name } })) });
	expect(render(RateList, { b, card: named(` ${card.type.name.toUpperCase()} `) }).container.querySelector('h3')).toBeNull();
	expect(render(RateList, { b, card: named('Flexible rate') }).container.querySelector('h3')?.textContent).toBe('Flexible rate');
});

test('StaySummary and Confirmation read the stay dates as guests do, never as ISO', () => {
	const b = booking({ info: full.info, quotes: full.quotes });
	b.chosen = { typeId: 'deluxe', planId: 'p1' };
	const summary = render(StaySummary, { b }).container;
	expect(summary.textContent).toContain('Wed, Dec 2');
	expect(summary.textContent).not.toContain('2026-12-02');
	b.made = { code: 'ABC123', total: 12000, currency: 'USD', status: 'confirmed' };
	const done = render(Confirmation, { b }).container;
	expect(done.textContent).toContain('Thu, Dec 3');
	expect(done.textContent).not.toMatch(/2026-12-0\d/);
});

test('Gallery gives each photo sizes to choose from, and its own shape so the page does not jump', () => {
	const b = booking({ info: { ...full.info, site: { ...full.info.site, photos: [{ id: 'g1', caption: 'Court', width: 1600, height: 1066 }] } }, quotes: {} });
	const img = render(Gallery, { b }).container.querySelector('img')!;
	expect(img.getAttribute('srcset')).toContain('?w=1600 1600w');
	expect(img.getAttribute('src')).not.toContain('w=400');
	expect(img.getAttribute('sizes')).toBeTruthy();
	expect([img.getAttribute('width'), img.getAttribute('height')]).toEqual(['1600', '1066']);
});

test('Confirmation shows the room, the hotel address and phone, both times, the arrival, the requests and the pay-at-hotel note', () => {
	const info = { ...full.info, address: '88 Bach Dang', checkIn: '14:00', legal: { ...full.info.legal, phone: '+84 236 3 555 888' }, visit: { ...full.info.visit, checkOut: '12:00' } };
	const b = booking({ info: info as never, quotes: full.quotes });
	b.made = { code: 'ABC123', total: 12000, currency: 'USD', status: 'confirmed', room: 'Deluxe', from: '2026-12-17', to: '2026-12-18', arrivalTime: '15:30', requests: 'High floor', paymentKind: 'hotel' };
	const text = render(Confirmation, { b }).container.textContent!;
	for (const want of ['Deluxe', '88 Bach Dang', '+84 236 3 555 888', 'from 14:00', 'by 12:00', '15:30', 'High floor', 'You pay at the front desk', 'Dec 17']) expect(text).toContain(want);
});

test('Confirmation adds no landmark regions, and its stay and check-in blocks are groups named by their headings', () => {
	const b = booking({ info: full.info, quotes: full.quotes });
	b.made = { code: 'ABC123', total: 12000, currency: 'USD', status: 'confirmed' };
	render(Confirmation, { b });
	expect(screen.queryAllByRole('region')).toHaveLength(0);
	for (const name of ['Your stay', 'At check-in']) expect(screen.getByRole('group', { name })).toBeInTheDocument();
});

test('RateList tells the price per night and the total for the stay', () => {
	const b = booking();
	b.to = '2026-12-04';
	b.quotes = full.quotes; // a new date clears the quotes
	const text = render(RateList, { b, card: b.cards[0] }).container.textContent!;
	expect(text).toContain('total for 2 nights');
	expect(text).toContain('per night');
});

test('the details form repeats the cancel rule next to the Confirm button', () => {
	const b = booking();
	b.chosen = { typeId: b.cards[0].type.id, planId: b.cards[0].plans[0].plan.id };
	b.step = 'details';
	const { container } = render(DetailsForm, { b });
	expect(container.querySelector('[data-part="trust"]')?.textContent).toContain('No charge if you cancel');
});

test('Confirmation shows the code large and one next step: manage the booking and check in online', () => {
	const b = booking();
	b.made = { code: 'ABC123', total: 12000, currency: 'USD', status: 'confirmed', room: 'Deluxe', from: '2026-12-17', to: '2026-12-18' };
	const { container } = render(Confirmation, { b });
	expect(container.querySelector('[data-part="code"]')?.textContent).toBe('ABC123');
	expect(container.querySelector('a[href="/book/a1/manage"]')?.textContent).toContain('Manage');
	expect(container.textContent).toContain('check in online');
});

test('RateList collapsed keeps the per-night rows in the DOM inside a closed disclosure', () => {
	const b = booking();
	const { container } = render(RateList, { b, card: b.cards[0], collapsed: true });
	const fold = container.querySelector('details[data-part="rates-fold"]')!;
	expect(fold.hasAttribute('open')).toBe(false);
	expect(fold.querySelector('summary')!.textContent).toContain('Rates from $120.00');
	expect(fold.querySelectorAll('[data-part="rate"]').length).toBeGreaterThan(0);
	expect(render(RateList, { b, card: b.cards[0] }).container.querySelector('[data-part="rates-fold"]')).toBeNull();
});
