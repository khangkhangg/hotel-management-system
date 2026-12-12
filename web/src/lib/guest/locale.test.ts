import { describe, expect, it } from 'vitest';
import { direction, offered, pickLocale, translate } from './locale.ts';

describe('pickLocale', () => {
	it('prefers the address, then the saved choice, then the browser, then the hotel', () => {
		expect(pickLocale({ url: 'en', saved: 'en', browser: ['en'], fallback: 'en' })).toBe('en');
		expect(pickLocale({ url: undefined, saved: 'en', browser: ['fr'], fallback: 'en' })).toBe('en');
		expect(pickLocale({ url: undefined, saved: undefined, browser: ['de-DE', 'en-GB'], fallback: 'en' })).toBe('en');
		expect(pickLocale({ url: undefined, saved: undefined, browser: ['de'], fallback: 'en' })).toBe('en');
	});
	it('offers all ten languages, and falls back to English for any other', () => {
		expect(offered().map((l) => l.code)).toEqual(['en', 'vi', 'zh-Hans', 'hi', 'es', 'fr', 'ar', 'bn', 'pt', 'ru', 'ur']);
		expect(pickLocale({ url: undefined, saved: undefined, browser: ['vi-VN', 'en'], fallback: 'en' })).toBe('vi');
		expect(pickLocale({ url: 'es', saved: 'ar', browser: ['fr'], fallback: 'en' })).toBe('es');
		expect(pickLocale({ url: 'de', saved: undefined, browser: ['de'], fallback: 'en' })).toBe('en');
	});
});

describe('direction', () => {
	it('is right to left for Arabic and Urdu only', () => {
		expect(direction('ar')).toBe('rtl');
		expect(direction('ur')).toBe('rtl');
		expect(direction('en')).toBe('ltr');
		expect(direction('zh-Hans')).toBe('ltr');
	});
});

describe('translate', () => {
	it('writes numbers with the digits of the language', () => {
		expect(translate('bn', 'manage.minutesLeft', { m: 12 })).toContain('১২');
		expect(translate('ar', 'manage.minutesLeft', { m: 12 })).toContain(new Intl.NumberFormat('ar').format(12));
		expect(translate('en', 'manage.minutesLeft', { m: 12 })).toBe('12 min');
	});

	it('fills placeholders and falls back to English, then to the key', () => {
		expect(translate('en', 'guest.nights', { count: 2 })).toBe('2 nights');
		expect(translate('en', 'guest.nights', { count: 1 })).toBe('1 night');
		expect(translate('de', 'guest.total')).toBe(translate('en', 'guest.total'));
		expect(translate('en', 'nope.nothing')).toBe('nope.nothing');
	});
});

it('a language with no form for one counts in its own words, not in English', () => {
	for (const code of ['vi', 'zh-Hans', 'hi', 'es', 'fr', 'ar', 'bn', 'pt', 'ru', 'ur'])
		for (const bed of ['single', 'double', 'king', 'queen', 'twin', 'sofa'])
			expect(translate(code, `guest.bedKind.${bed}`, { count: 1 }), `${code} ${bed}`).not.toBe(translate('en', `guest.bedKind.${bed}`, { count: 1 }));
});

it('beds are plural where the language has a plural', () => {
	expect(translate('es', 'guest.bedKind.single', { count: 2 })).toBe('2 camas individuales');
	expect(translate('ru', 'guest.bedKind.double', { count: 1 })).toBe('1 двуспальная кровать');
	expect(translate('ar', 'guest.bedKind.king', { count: 2 })).toBe('سريران كينغ');
});
