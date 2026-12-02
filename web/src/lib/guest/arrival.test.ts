import { describe, expect, it } from 'vitest';
import { wifiPayload } from './arrival.ts';

describe('wifiPayload', () => {
	it('writes the standard wifi text', () => {
		expect(wifiPayload('Hotel', 'secret')).toBe('WIFI:T:WPA;S:Hotel;P:secret;H:false;;');
	});
	it('escapes backslash, semicolon, comma and colon, backslash first', () => {
		expect(wifiPayload('a;b,c:d\\e', 'p\\;')).toBe('WIFI:T:WPA;S:a\\;b\\,c\\:d\\\\e;P:p\\\\\\;;H:false;;');
	});
	it('marks a network with no password as open', () => {
		expect(wifiPayload('Cafe', '')).toBe('WIFI:T:nopass;S:Cafe;;');
	});
});
