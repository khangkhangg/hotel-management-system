// The map frame can be refused by the map provider, so a directions link must always sit next to it.
import { render } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import { createBooking } from '../../booking.svelte.ts';
import { full } from '../../themes/fixtures.ts';
import Visit from './Visit.svelte';

vi.mock('$app/state', () => ({ page: { params: { slug: 'a1' }, url: new URL('http://x/book/a1'), data: {} } }));

const visit = (more: object) => render(Visit, { b: createBooking(() => ({ ...full.info, ...more }), 'a1', { preview: false }) }).container;

test('a map link shows the map and a Get directions link beside it, even with no street address', () => {
	const c = visit({ address: '', visit: { mapUrl: 'https://maps.example/x', whatsapp: '', checkOut: '' } });
	expect(c.querySelector('iframe.map')?.getAttribute('src')).toContain('output=embed');
	const link = c.querySelector('a[href="https://maps.example/x"]');
	expect(link?.textContent).toContain('Get directions');
	expect(c.querySelector('.map-fallback a')).toBe(link);
});

test('no map link means no frame, and the address still gets its directions link', () => {
	const c = visit({ address: '1 Main St', visit: undefined });
	expect(c.querySelector('iframe')).toBeNull();
	expect(c.querySelector('a[href^="https://www.google.com/maps/search"]')).not.toBeNull();
});
