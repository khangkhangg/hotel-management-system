import { expect, test } from 'vitest';
import { directionsUrl, embedUrl, hoursText, splitMap, telHref, waHref } from './visit.ts';

test('the Map line leaves the description and becomes the map point', () => {
	const r = splitMap('A quiet house.\nBreakfast is served.\nMap: https://maps.google.com/?q=10.7,106.7');
	expect(r.text).toBe('A quiet house.\nBreakfast is served.');
	expect(r.mapUrl).toBe('https://maps.google.com/?q=10.7,106.7');
	expect(splitMap('No map here')).toEqual({ text: 'No map here', mapUrl: '' });
});

test('directions go to the map point, else to a search for the address, else nowhere', () => {
	expect(directionsUrl('1 Main St', 'https://maps.example/x')).toBe('https://maps.example/x');
	expect(directionsUrl('1 Main St', '')).toBe('https://www.google.com/maps/search/?api=1&query=1%20Main%20St');
	expect(directionsUrl('', '')).toBe('');
});

test('the embedded map needs a map point and an address or point to show', () => {
	expect(embedUrl('1 Main St', 'https://maps.example/x')).toBe('https://www.google.com/maps?q=1%20Main%20St&output=embed');
	expect(embedUrl('1 Main St', '')).toBe('');
	expect(embedUrl('', 'https://maps.example/x')).toBe('https://www.google.com/maps?q=https%3A%2F%2Fmaps.example%2Fx&output=embed');
});

test('phone and WhatsApp links keep digits only', () => {
	expect(telHref('+84 28 3822 0000')).toBe('tel:+842838220000');
	expect(waHref('+84 90 123-4567')).toBe('https://wa.me/84901234567');
	expect(telHref('')).toBe('');
	expect(waHref('')).toBe('');
});

test('reception hours read from the check-in and check-out times', () => {
	expect(hoursText('14:00', '12:00')).toEqual({ checkIn: '14:00', checkOut: '12:00' });
	expect(hoursText('', '12:00:00')).toEqual({ checkIn: '', checkOut: '12:00' });
});
