import { readFileSync } from 'node:fs';
import { expect, test } from 'vitest';

const html = readFileSync('src/app.html', 'utf8');

test('the page is not blank before JavaScript runs: a skeleton shows, then yields to the app', () => {
	expect(html).toMatch(/<div[^>]*id="boot"[^>]*aria-hidden="true"/);
	// the skeleton leaves as soon as the app has put something in its container
	expect(html).toMatch(/#app:not\(:empty\)\s*~\s*#boot\s*\{\s*display:\s*none/);
	expect(html).toMatch(/<div[^>]*id="app"[^>]*>%sveltekit\.body%<\/div>/);
	// it uses the theme colours when they are loaded, with a neutral fallback while they are not
	expect(html).toMatch(/var\(--color-surface,/);
	expect(html).toContain('<noscript>');
});

test('the offline worker is told about every file loaded before it took over, past the browser limit of 250', () => {
	expect(html.indexOf('setResourceTimingBufferSize(2000)')).toBeGreaterThan(-1);
	expect(html.indexOf('setResourceTimingBufferSize')).toBeLessThan(html.indexOf('%sveltekit.head%'));
});
