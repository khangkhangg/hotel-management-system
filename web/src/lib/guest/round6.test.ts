import { readFileSync } from 'node:fs';
import { describe, expect, test } from 'vitest';
import { statusTone } from './mystay/mystay.ts';

// Round 6 guest findings that are CSS or markup: the source is the thing under test, like the other theme tests.
const read = (p: string) => readFileSync(`src/lib/guest/${p}`, 'utf8');
const manage = readFileSync('src/routes/book/[slug]/manage/+page.svelte', 'utf8');

describe('layout', () => {
	test('1: the elegant bank rows stack label, value and copy on a phone', () => {
		expect(read('themes/elegant/theme.css')).toMatch(/@media \(max-width: 600px\) \{[^@]*\[data-part='bank'\] li \{[^}]*grid-template-columns: 1fr auto/);
	});
	test('29: classic bank rows are one pattern, with no dotted leader beside a wrapped value', () => {
		expect(read('themes/classic/theme.css')).toMatch(/\[data-part='bank'\] li\.row::after \{\s*display: none/);
		expect(read('parts/Confirmation.svelte')).toMatch(/:global\(\[data-part='bank'\] li\) \{[^}]*grid-template-columns: 1fr auto/);
	});
	test('7: the elegant room dialog does not un-hide the close text', () => {
		expect(read('themes/elegant/theme.css')).not.toMatch(/header button \.visually-hidden/);
	});
	test('3: the date sheet columns may shrink below 44px so Sunday is not cut', () => {
		expect(read('parts/Calendar.svelte')).toMatch(/repeat\(7, minmax\(0, 1fr\)\)/);
	});
});

describe('tech phone header and dialog', () => {
	const tech = read('themes/tech/theme.css');
	test('6: the tech header wraps on a phone and the hotel name cannot run under the language box', () => {
		expect(tech).toMatch(/@media \(max-width: 479px\) \{\s*:root\[data-theme='tech'\] \[data-part='header'\] \{\s*flex-wrap: wrap/);
		expect(read('parts/GuestHeader.svelte')).toMatch(/h1 \{[^}]*min-inline-size: 0/);
	});
	test('6: the dialog Close button keeps its own width', () => {
		expect(tech).toMatch(/dialog > header \.button \{[^}]*flex: none/);
	});
});

describe('forms and themes', () => {
	test('8 and 31: guest field errors are body size and classic marks an invalid field', () => {
		expect(read('parts/DetailsForm.svelte')).toMatch(/\[data-part='form'\] \.error\) \{\s*font: var\(--font-body\)/);
		expect(read('themes/classic/theme.css')).toMatch(/\[data-part='form'\] input\[aria-invalid='true'\] \{[^}]*border-width: 0 0 3px/);
	});
	test('20 and 33: the section labels are one heading size, in busy too', () => {
		expect(read('parts/DetailsForm.svelte')).toMatch(/legend \{[^}]*font: var\(--font-heading\)/);
		expect(read('themes/busy/theme.css')).not.toMatch(/fieldset:has\(input\[name='kind'\]\) > legend/);
	});
	test('32: the sent-to line has a gap above the next block', () => {
		expect(read('parts/Confirmation.svelte')).toMatch(/p \+ div \{\s*margin-block-start/);
	});
	test('16: the online check-in form keeps a reading width', () => {
		expect(read('CheckInOnline.svelte')).toMatch(/\.stack \{[^}]*max-inline-size/);
	});
	test('17: the retreat manage card leaves room for the title under the arch', () => {
		expect(read('themes/retreat/theme.css')).toMatch(/section\.card\.stack:not\(\.loading\) \{[^}]*padding: 72px/);
	});
	test('23: the retreat date sheet mutes past days', () => {
		expect(read('themes/retreat/theme.css')).toMatch(/button\[data-day\]:disabled \{[^}]*opacity/);
	});
	test('34: the tech stay card comes before the buttons and shows the full date', () => {
		const done = read('themes/tech/Done.svelte');
		expect(done.indexOf('class="strip"')).toBeLessThan(done.indexOf('<Confirmation'));
		expect(read('themes/tech/Nights.svelte')).toMatch(/weekday: 'short', day: 'numeric', month: 'short', year: 'numeric'/);
	});
});

describe('words the hotel wrote and labels', () => {
	test('18: hotel text sits in its own direction run', () => {
		expect(read('parts/RoomFacts.svelte')).toContain('<li><bdi>{chip}</bdi></li>');
		for (const f of ['parts/about/Reviews.svelte', 'themes/modern/Home.svelte', 'themes/simple/Home.svelte', 'themes/retreat/Reviews.svelte']) expect(read(f), f).toMatch(/<bdi>\{(r|review)\.reply\}<\/bdi>/);
		expect(read('parts/Confirmation.svelte')).toContain('<p dir="auto">{b.info.address}</p>');
	});
	test('25: the phone field says it is optional', () => {
		expect(read('parts/DetailsForm.svelte')).toContain("b.t('guest.phoneOptional')");
	});
});

describe('more layout', () => {
	test('14: the manage page names the guest, the party and the nights', () => {
		expect(manage).toMatch(/view\.guest/);
		expect(manage).toMatch(/guest\.nights/);
	});
	test('30: a refused Confirm shows its reason in the sticky bar', () => {
		expect(read('parts/ConfirmBar.svelte')).toMatch(/\{#if b\.error\}/);
	});
	test('22: the photo grid and the amenity list cannot be wider than the phone', () => {
		expect(read('parts/about/Gallery.svelte')).toMatch(/minmax\(min\(var\(--card-min\), 100%\), 1fr\)/);
		expect(read('themes/simple/Home.svelte')).toMatch(/minmax\(min\(280px, 100%\), 1fr\)/);
	});
});

describe('manage page', () => {
	test('5: after a cancel the page loads the booking again and states the refund', () => {
		expect(manage).toMatch(/await load\(\);\s*confirming = false/);
		expect(manage).toMatch(/manage\.refundAsked/);
	});
	test('12: a cancelled booking shows cancelled requests and no change-dates line', () => {
		expect(manage).toMatch(/view\.status === 'cancelled' && r\.status !== 'done'/);
		expect(manage).toMatch(/\{:else if view\.status !== 'cancelled'\}\s*<p class="muted">\{t\('manage\.change'\)/);
		expect(statusTone('pending')).toBe('warning');
		expect(statusTone('cancelled')).toBe('error');
		expect(statusTone('confirmed')).toBe('info');
	});
	test('13: an extra asks to confirm with its price before it is added', () => {
		expect(manage).toMatch(/manage\.extras\.confirm/);
	});
	test('14: Cancel booking comes last, after the other buttons', () => {
		expect(manage.split("t('manage.cancel')}</Button>")).toHaveLength(2);
		expect(manage.indexOf("t('manage.cancel')}</Button>")).toBeGreaterThan(manage.indexOf('<CheckInOnline'));
	});
	test('11: a date request that waits shows on the page itself', () => {
		expect(manage).toMatch(/view\.changeRequest\}[^\n]*manage\.dates\.waiting/);
	});
	test('14: Messages sits inside the booking card, above Cancel', () => {
		expect(manage.indexOf('manage.chat.open')).toBeLessThan(manage.indexOf('</section>'));
		expect(manage.indexOf('manage.chat.open')).toBeLessThan(manage.indexOf("t('manage.cancel')}</Button>"));
	});
	test('15: the hold deadline uses the guest date format, not the raw locale string', () => {
		expect(manage).not.toMatch(/toLocaleString/);
	});
	test('27: a service request line has a date and a space before the time', () => {
		expect(manage).toMatch(/guestDay\(r\.date, locale\)/);
	});
});
