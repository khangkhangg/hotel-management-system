import { describe, expect, it } from 'vitest';
import { qrSvg, shortUrl } from './roomqr.ts';

describe('qrSvg', () => {
	it('draws the address as an svg that scales to its box', () => {
		const svg = qrSvg('https://hotel.example/stay/abcd234567');
		expect(svg.startsWith('<svg')).toBe(true);
		expect(svg).toContain('viewBox');
		expect(svg.match(/^<svg[^>]*>/)![0]).not.toContain('width=');
	});
	it('draws the same picture for the same address and another one for another address', () => {
		expect(qrSvg('https://a.example/stay/aaaaaaaaaa')).toBe(qrSvg('https://a.example/stay/aaaaaaaaaa'));
		expect(qrSvg('https://a.example/stay/aaaaaaaaaa')).not.toBe(qrSvg('https://a.example/stay/bbbbbbbbbb'));
	});
});

describe('shortUrl', () => {
	it('drops the scheme so the card prints a short line to type', () => {
		expect(shortUrl('https://hotel.example/stay/abcd234567')).toBe('hotel.example/stay/abcd234567');
		expect(shortUrl('http://localhost:5173/stay/x')).toBe('localhost:5173/stay/x');
	});
});
