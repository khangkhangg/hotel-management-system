import { describe, expect, test } from 'vitest';
import { detectDevice } from './platform.ts';

const ua = {
	iphone: 'Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 Mobile/15E148 Safari/604.1',
	ipad: 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 Version/17.0 Safari/605.1.15',
	android: 'Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 Chrome/120.0 Mobile Safari/537.36',
	windows: 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/120.0 Safari/537.36',
	mac: 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 Version/17.0 Safari/605.1.15'
};

describe('detectDevice', () => {
	test('iPhone and Android phones', () => {
		expect(detectDevice(ua.iphone)).toBe('ios');
		expect(detectDevice(ua.android)).toBe('android');
	});
	test('an iPad says it is a Mac but has a touch screen', () => {
		expect(detectDevice(ua.ipad, 5)).toBe('ios');
		expect(detectDevice(ua.mac, 0)).toBe('desktop');
	});
	test('everything else is a computer', () => {
		expect(detectDevice(ua.windows)).toBe('desktop');
		expect(detectDevice('')).toBe('desktop');
	});
});
