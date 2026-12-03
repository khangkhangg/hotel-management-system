import { describe, expect, it } from 'vitest';
import { securityHeaders } from './securityHeaders';

const pages = ['/', '/sign-in', '/rooms', '/book/riverside', '/book/riverside/kiosk', '/book/riverside/manage', '/stay/abc'];

describe('securityHeaders', () => {
	it.each(pages)('sets the fixed headers on %s', (p) => {
		const h = securityHeaders(p);
		expect(h['strict-transport-security']).toBe('max-age=31536000');
		expect(h['x-content-type-options']).toBe('nosniff');
		expect(h['referrer-policy']).toBeTruthy();
		expect(h['permissions-policy']).toContain('geolocation=()');
		expect(h['content-security-policy']).toContain("default-src 'self'");
		expect(h['content-security-policy']).toContain("object-src 'none'");
		expect(h['content-security-policy']).toContain("img-src 'self' data:");
		expect(h['content-security-policy']).toContain("frame-src 'self' https://www.google.com");
		expect(h['content-security-policy']).not.toContain('fonts.googleapis');
	});
	it.each(['/', '/sign-in', '/rooms', '/stay/abc'])('refuses framing on %s', (p) => {
		const h = securityHeaders(p);
		expect(h['x-frame-options']).toBe('DENY');
		expect(h['content-security-policy']).toContain("frame-ancestors 'none'");
	});
	it.each(['/book/riverside', '/book/riverside/kiosk', '/book/riverside/manage'])('lets the app frame %s (theme preview)', (p) => {
		const h = securityHeaders(p);
		expect(h['x-frame-options']).toBe('SAMEORIGIN');
		expect(h['content-security-policy']).toContain("frame-ancestors 'self'");
	});
});
