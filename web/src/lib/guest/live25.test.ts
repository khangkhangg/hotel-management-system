import { fireEvent, render } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import { createBooking } from './booking.svelte.ts';
import { ruleLines } from './cancellation.ts';
import Confirmation from './parts/Confirmation.svelte';
import RoomPhotos from './parts/RoomPhotos.svelte';
import StaySummary from './parts/StaySummary.svelte';
import { full } from './themes/fixtures.ts';
import { themes } from './themes/index.ts';

vi.mock('$app/state', () => ({ page: { params: { slug: 'a1' }, url: new URL('http://x/book/a1') } }));
vi.stubGlobal('ResizeObserver', class { observe() {} unobserve() {} disconnect() {} });

const booking = (info = full.info, quotes = full.quotes) => {
	const b = createBooking(() => info, 'a1', { preview: false });
	[b.from, b.to] = ['2026-12-02', '2026-12-03'];
	b.quotes = quotes;
	b.searched = true;
	return b;
};

test('a plan that every room type has is listed once in the cancelling rule', () => {
	const flex = { name: 'Flexible', freeCancelUntilDays: 2, lateCancelPenalty: 'full', lateCancelPercent: 0 };
	const saver = { ...flex, name: 'Saver', freeCancelUntilDays: 0 };
	expect(ruleLines([flex, flex, flex, saver], (key) => key)).toEqual(['Flexible: guest.cancel.full', 'Saver: guest.cancel.none']);
});

test('the confirmation gives the check-in policy when the hotel set no check-in hour', () => {
	const site = { ...full.info.site, texts: { en: { checkIn: 'Check-in from 2 pm. Early check-in on request.' } } };
	const b = booking({ ...full.info, checkIn: '', site });
	b.made = { code: 'ABC', status: 'confirmed', currency: 'USD', total: 100 } as never;
	expect(render(Confirmation, { b }).container.textContent).toContain('Check-in from 2 pm.');
});

// The words in a closed dialog or a closed fold are not on the page.
const onPage = (root: Element) => [...root.querySelectorAll('*')].filter((e) => !e.children.length && /sold out for/i.test(e.textContent ?? '') && !e.closest('dialog, details:not([open]) > :not(summary)'));

test.each(Object.values(themes))('$name says a sold-out room is sold out once, with a way to other dates', (theme) => {
	const suite = full.info.ratePlans.filter((p) => p.roomTypeId === 'suite').map((p) => p.id);
	const two = { ...full.info.ratePlans.find((p) => p.id === suite[0])!, id: 'p9', name: 'Saver' };
	const quotes = { ...full.quotes, [suite[0]]: { ...full.quotes[suite[0]], soldOut: true, free: 0 } };
	quotes.p9 = quotes[suite[0]];
	const b = booking({ ...full.info, ratePlans: [...full.info.ratePlans, two] }, quotes);
	const root = render(theme.Home, { b }).container;
	const room = [...root.querySelectorAll('[data-part="room"]')].find((r) => r.textContent!.includes('Suite'))!;
	expect(onPage(room)).toHaveLength(1);
	expect([...room.querySelectorAll('button')].filter((x) => x.textContent!.includes('See the next free dates'))).toHaveLength(1);
});

test('the details summary puts the night above the discount on it', () => {
	const b = booking();
	b.chosen = { planId: 'p1', typeId: 'deluxe' };
	b.quotes = { ...full.quotes, p1: { ...full.quotes.p1, lines: [{ description: 'Promo SPRING15', amount: -10 }, { description: 'Deluxe, night of 2026-12-02', amount: 100 }] } };
	const text = render(StaySummary, { b }).container.textContent!;
	expect(text.indexOf('night of')).toBeLessThan(text.indexOf('Promo SPRING15'));
});

test('a mouse can turn the photos of a room, which have no scrollbar', async () => {
	const b = booking();
	const photos = [1, 2].map((n) => ({ id: `p${n}`, caption: `View ${n}` }));
	const { container, getByRole } = render(RoomPhotos, { b, photos });
	const strip = container.querySelector<HTMLElement>('.strip')!;
	Object.defineProperty(strip, 'clientWidth', { value: 300 });
	strip.scrollBy = vi.fn() as never;
	await fireEvent.click(getByRole('button', { name: 'Next' }));
	await fireEvent.click(getByRole('button', { name: 'Previous' }));
	expect(vi.mocked(strip.scrollBy).mock.calls.map(([o]) => (o as unknown as ScrollToOptions).left)).toEqual([300, -300]);
	expect(render(RoomPhotos, { b, photos: photos.slice(0, 1) }).container.querySelector('button')).toBeNull();
});
