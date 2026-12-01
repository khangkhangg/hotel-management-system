import { expect, test, vi } from 'vitest';
import { guestLook } from './guestLook.ts';

const api = (site: object, ok = true) => vi.fn(async () => new Response(JSON.stringify({ site }), { status: ok ? 200 : 500 }));
const look = (path: string, fetch = api({ theme: 'retreat', color: '#6B3A6B' })) => guestLook(new URL(`http://x${path}`), fetch);

test('the stored theme and colour appear', async () => {
	expect(await look('/book/main-hotel')).toEqual({ attrs: 'data-theme="retreat" data-brand-scope style="--brand:#6B3A6B"', themeColor: '#E4E8DF' });
});

test('a preview address wins, and only with preview and a known name', async () => {
	expect((await look('/book/a1?preview=1&theme=tech')).attrs).toContain('data-theme="tech"');
	expect((await look('/book/a1?theme=tech')).attrs).toContain('data-theme="retreat"');
	expect((await look('/book/a1?preview=1&theme=spa')).attrs).toContain('data-theme="retreat"');
	expect((await look('/book/a1', api({ theme: 'spa', color: '' }))).attrs).toBe('data-theme="classic" data-brand-scope');
});

test('a failing API gives classic, and a colour that is not 6 hex digits is dropped', async () => {
	expect(await look('/book/a1', api({}, false))).toEqual({ attrs: 'data-theme="classic" data-brand-scope', themeColor: '#1F5F4F' });
	expect(await look('/book/a1', vi.fn(async () => Promise.reject(new Error('down'))))).toMatchObject({ attrs: 'data-theme="classic" data-brand-scope' });
	for (const color of ['red', '#FFF', '#1F5F4F;x', '"><script>']) expect((await look('/book/a1', api({ theme: 'classic', color }))).attrs).toBe('data-theme="classic" data-brand-scope');
});

test('staff paths get no attributes and no API call', async () => {
	for (const path of ['/calendar', '/booking-site', '/sign-in']) {
		const fetch = api({});
		expect(await look(path, fetch)).toEqual({ attrs: '', themeColor: '#1F5F4F' });
		expect(fetch).not.toHaveBeenCalled();
	}
});
