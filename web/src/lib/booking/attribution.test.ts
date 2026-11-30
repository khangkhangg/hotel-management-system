import { beforeEach, describe, expect, test } from 'vitest';
import { captureAttribution } from './attribution.ts';

const visit = (search: string, referrer = '') => {
	history.replaceState(null, '', '/book/main-hotel' + search);
	Object.defineProperty(document, 'referrer', { value: referrer, configurable: true });
};

beforeEach(() => sessionStorage.clear());

describe('captureAttribution', () => {
	test('no tags and no referrer gives an empty object', () => {
		visit('');
		expect(captureAttribution()).toEqual({});
	});

	test('reads the utm tags', () => {
		visit('?utm_source=facebook&utm_medium=social&utm_campaign=december');
		expect(captureAttribution()).toEqual({ source: 'facebook', medium: 'social', campaign: 'december' });
	});

	test('keeps an outside referrer', () => {
		visit('', 'https://www.google.com/search?q=x');
		expect(captureAttribution()).toEqual({ referrer: 'https://www.google.com/search?q=x' });
	});

	test('ignores a referrer from the same host', () => {
		visit('', `${location.origin}/somewhere`);
		expect(captureAttribution()).toEqual({});
	});

	test('keeps the first source on a second page', () => {
		visit('?utm_source=facebook');
		captureAttribution();
		visit('?utm_source=other', 'https://google.com/');
		expect(captureAttribution()).toEqual({ source: 'facebook' });
	});

	test('still works when storage is blocked', () => {
		visit('?utm_source=facebook');
		const get = Storage.prototype.getItem;
		const set = Storage.prototype.setItem;
		Storage.prototype.getItem = Storage.prototype.setItem = () => {
			throw new Error('blocked');
		};
		try {
			expect(captureAttribution()).toEqual({ source: 'facebook' });
		} finally {
			Storage.prototype.getItem = get;
			Storage.prototype.setItem = set;
		}
	});

	test('passes long and odd values through unchanged', () => {
		const odd = 'x'.repeat(300) + '<script>é';
		visit('?utm_campaign=' + encodeURIComponent(odd));
		expect(captureAttribution()).toEqual({ campaign: odd });
	});
});
