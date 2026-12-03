// Security headers for every page. The booking pages may be framed by this app itself
// (the theme preview in Setup); everything else refuses framing.
// shortcut: 'unsafe-inline' for scripts and styles because SvelteKit writes an inline start script; replace with nonces via kit.csp.
export function securityHeaders(pathname: string): Record<string, string> {
	const own = pathname.startsWith('/book/');
	const csp = [
		"default-src 'self'",
		"script-src 'self' 'unsafe-inline'",
		"style-src 'self' 'unsafe-inline'",
		"img-src 'self' data: blob:",
		"font-src 'self' data:",
		"connect-src 'self'",
		"frame-src 'self' https://www.google.com", // the map on the Find us block, and the theme preview in Setup
		"object-src 'none'",
		"base-uri 'self'",
		"form-action 'self'",
		`frame-ancestors ${own ? "'self'" : "'none'"}`
	].join('; ');
	return {
		'strict-transport-security': 'max-age=31536000',
		'x-content-type-options': 'nosniff',
		'x-frame-options': own ? 'SAMEORIGIN' : 'DENY',
		'referrer-policy': 'strict-origin-when-cross-origin',
		'permissions-policy': 'geolocation=(), microphone=(), payment=(), usb=(), camera=(self)',
		'content-security-policy': csp
	};
}
