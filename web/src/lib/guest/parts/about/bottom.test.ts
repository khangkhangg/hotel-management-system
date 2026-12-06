// The bottom of the guest page: stay facts, policies, Find us and the footer.
import { render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import { createBooking } from '../../booking.svelte.ts';
import GuestFooter from '../../GuestFooter.svelte';
import { full, sparse } from '../../themes/fixtures.ts';
import AboutBottom from './AboutBottom.svelte';
import Policies from './Policies.svelte';
import Visit from './Visit.svelte';

vi.mock('$app/state', () => ({ page: { params: { slug: 'a1' }, url: new URL('http://x/book/a1'), data: {} } }));

const make = (more: object = {}, base = full) => createBooking(() => ({ ...base.info, ...more }), 'a1', { preview: false });
const texts = (o: Record<string, string>) => ({ site: { ...full.info.site, texts: { en: o } } });

test('stay facts put an icon and a plain label on every fact', () => {
	const { container } = render(AboutBottom, { b: make({ visit: { mapUrl: '', whatsapp: '', checkOut: '12:00' } }) });
	const facts = container.querySelectorAll('[data-part="facts"] li');
	expect(facts.length).toBeGreaterThanOrEqual(3);
	for (const f of facts) expect(f.querySelector('.icon')).not.toBeNull();
	expect(screen.getByText('Check-out by 12:00.')).toBeInTheDocument();
	expect(screen.getByText('Payment')).toBeInTheDocument();
	expect(screen.getByText('Taxes')).toBeInTheDocument();
});

test('with nothing to say the bottom shows no heading at all', () => {
	const { container } = render(AboutBottom, { b: make({ address: '', visit: undefined, payments: [], ratePlans: [], legal: { ...sparse.info.legal, vatPercent: 0 }, checkIn: '' }, sparse) });
	expect(container.querySelector('h2, h3')).toBeNull();
});

test('Find us shows phone and email as whole-row links with icons', () => {
	const { container } = render(Visit, { b: make({ visit: { mapUrl: '', whatsapp: '84123456789', checkOut: '12:00', deskHours: '' } }) });
	const tel = container.querySelector('a[href^="tel:"]');
	expect(tel?.querySelector('.icon')).not.toBeNull();
	expect(container.querySelector('a[href^="mailto:"] .icon')).not.toBeNull();
	expect(container.querySelector('a[href^="https://wa.me/"] .icon')).not.toBeNull();
	expect(container.querySelectorAll('h3').length).toBe(0);
});

test('Find us with only the owner contact still has a finished card', () => {
	const { container } = render(Visit, { b: make({ address: '', visit: undefined }) });
	expect(container.querySelector('h2')?.textContent).toBe('Find us');
	expect(container.querySelector('a[href^="tel:"]')).not.toBeNull();
});

test('a few short policies show in full, a long list folds the rest', () => {
	const short = render(Policies, { b: make(texts({ pets: 'No pets.', smoking: 'No smoking.' })) });
	expect(short.container.querySelector('details:not(.fold)')).toBeNull();
	short.unmount();
	const long = 'x'.repeat(300);
	const { container } = render(Policies, { b: make(texts({ checkIn: long, checkOut: long, children: long, pets: long, smoking: long })) });
	expect(container.querySelectorAll('.item').length).toBe(5);
	expect(container.querySelector('details:not(.fold) summary')?.textContent).toContain('2');
});

test('the footer names the hotel in a copyright line and links to manage a booking', () => {
	const t = (k: string, p: Record<string, string | number> = {}) => (k === 'guest.footer.copyright' ? `© ${p.year} ${p.name}` : k);
	const { container } = render(GuestFooter, { legal: full.info.legal, slug: 'a1', name: 'Main hotel', manage: true, credit: true, t });
	expect(container.querySelector('a[href="/book/a1/manage"]')).not.toBeNull();
	expect(container.textContent).toContain(`© ${new Date().getFullYear()} Main hotel`);
	expect(container.textContent).toContain('guest.photoCredit');
});

const media = (matches: boolean) => vi.stubGlobal('matchMedia', (media: string) => ({ media, matches, addEventListener() {}, removeEventListener() {} }));

test('on a phone each bottom section is a closed fold whose heading sits in its summary, and the content stays in the page', () => {
	media(false);
	const { container } = render(AboutBottom, { b: make({ visit: { mapUrl: '', whatsapp: '', checkOut: '12:00', deskHours: '' } }) });
	const folds = [...container.querySelectorAll('details.fold')] as HTMLDetailsElement[];
	expect(folds.length).toBeGreaterThanOrEqual(3);
	for (const f of folds) {
		expect(f.open).toBe(false);
		expect(f.querySelector(':scope > summary h2')).not.toBeNull();
	}
	expect(container.querySelectorAll('[data-part="facts"] li').length).toBeGreaterThanOrEqual(3);
	vi.unstubAllGlobals();
});

test('on a wide screen the folds are open', async () => {
	media(true);
	const { container } = render(AboutBottom, { b: make({ visit: { mapUrl: '', whatsapp: '', checkOut: '12:00', deskHours: '' } }) });
	await Promise.resolve();
	for (const f of container.querySelectorAll('details.fold') as NodeListOf<HTMLDetailsElement>) expect(f.open).toBe(true);
	vi.unstubAllGlobals();
});
