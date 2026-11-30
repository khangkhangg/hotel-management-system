import { expect, test } from 'vitest';
import { channelName, sourcesOf } from './risk.ts';

test('the facts a score came from are named once each, in the order they were found', () => {
	expect(sourcesOf([{ code: 'disposable_email' }, { code: 'many_for_email' }, { code: 'many_from_address' }, { code: 'unknown' }])).toEqual(['email', 'address']);
	expect(sourcesOf([])).toEqual([]);
});

test('a channel is named the way the hotel knows it', () => {
	expect(channelName('direct')).toBe('Direct');
	expect(channelName('booking_com')).toBe('Booking.com');
	expect(channelName('some_new_site')).toBe('Some new site');
});
