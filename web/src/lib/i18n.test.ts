import { afterEach, describe, expect, test, vi } from 'vitest';
import { t, has, locale, status, translate, dictionaries, locales, offered, pickLocale, applyLocale, adoptLocale, loadLocale } from './i18n.ts';

test('t returns the English text for a key', () => {
	expect(t('signIn.title')).toBe('Sign in');
});

test('t fills {placeholders}', () => {
	expect(t('code.help', { email: 'mai@hotel.com' })).toBe('We sent a 6-digit code to mai@hotel.com. It works for 10 minutes.');
});

test('an unknown key shows the key, so a gap is visible', () => {
	expect(t('no.such.key')).toBe('no.such.key');
	expect(has('no.such.key')).toBe(false);
	expect(has('signIn.title')).toBe(true);
});

test('a placeholder with no value is left as written', () => {
	expect(t('code.help')).toContain('{email}');
});

test('a status word is translated, and an unlisted one is capitalised', () => {
	expect(status('out_of_order')).toBe('Out of order');
	expect(status('brand_new')).toBe('Brand new');
	dictionaries.xx = { 'status.dirty': 'Xdirty' };
	locales.push({ code: 'xx', name: 'XX', reviewed: false });
	applyLocale('xx');
	expect(status('dirty')).toBe('Xdirty');
	expect(status('clean')).toBe('Clean');
	locales.pop();
	delete dictionaries.xx;
	applyLocale('en');
});

describe('staff languages', () => {
	afterEach(() => {
		delete dictionaries.xx;
		applyLocale('en');
	});

	test('a key missing in the chosen language falls back to English, never a raw key', () => {
		dictionaries.xx = { 'signIn.email': 'XX email' };
		expect(translate('xx', 'signIn.email')).toBe('XX email');
		expect(translate('xx', 'signIn.title')).toBe('Sign in');
		expect(translate('xx', 'no.such.key')).toBe('no.such.key');
	});

	test('placeholders are filled in the chosen language', () => {
		dictionaries.xx = { 'code.help': 'Code to {email}' };
		expect(translate('xx', 'code.help', { email: 'a@b.c' })).toBe('Code to a@b.c');
	});

	test('only a language with a dictionary is offered; anything else is English', () => {
		expect(offered().map((l) => l.code)).not.toContain('xx');
		dictionaries.xx = {};
		locales.push({ code: 'xx', name: 'XX', reviewed: false });
		expect(pickLocale('xx')).toBe('xx');
		locales.pop();
		expect(pickLocale('xx')).toBe('en');
		expect(pickLocale('zz')).toBe('en');
		expect(pickLocale(null)).toBe('en');
	});

	test('applying a language sets the page language', () => {
		dictionaries.xx = {};
		locales.push({ code: 'xx', name: 'XX', reviewed: false });
		applyLocale('xx');
		locales.pop();
		expect(document.documentElement.lang).toBe('xx');
	});

	test('the language saved on the account wins over this browser and reloads once', () => {
		const reload = vi.fn();
		vi.stubGlobal('location', { reload });
		dictionaries.xx = {};
		locales.push({ code: 'xx', name: 'XX', reviewed: false });
		adoptLocale('xx');
		expect(localStorage.getItem('staffLocale')).toBe('xx');
		expect(reload).toHaveBeenCalledTimes(1);
		reload.mockClear();
		adoptLocale('xx');
		adoptLocale('');
		adoptLocale('zz');
		expect(reload).not.toHaveBeenCalled();
		locales.pop();
		vi.unstubAllGlobals();
	});
});

describe('staff language files load on demand', () => {
	test('only English is in memory until another language is asked for', async () => {
		expect(Object.keys(dictionaries)).toEqual(['en']);
		expect(offered().map((l) => l.code)).toContain('vi');
		await loadLocale('vi');
		expect(translate('vi', 'signIn.title')).not.toBe('Sign in');
		delete dictionaries.vi;
	});
});

test('with no saved choice, the first paint follows the browser language, so a Vietnamese browser never flashes English', () => {
	Object.defineProperty(navigator, 'languages', { value: ['vi-VN', 'en'], configurable: true });
	try {
		applyLocale(null);
		expect(locale).toBe('vi');
	} finally {
		Object.defineProperty(navigator, 'languages', { value: ['en-US'], configurable: true });
		applyLocale('en');
	}
});
