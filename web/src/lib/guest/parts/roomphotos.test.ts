import { render } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import { createBooking } from '../booking.svelte.ts';
import { full } from '../themes/fixtures.ts';
import RoomPhotos from './RoomPhotos.svelte';

vi.mock('$app/state', () => ({ page: { params: { slug: 'a1' }, url: new URL('http://x/book/a1') } }));

test('a room with several photos shows them all in a strip the guest can swipe, each with its caption', () => {
	const b = createBooking(() => full.info, 'a1', { preview: false });
	const photos = [1, 2, 3].map((n) => ({ id: `p${n}`, caption: `View ${n}`, width: 1600, height: 1066 }));
	const { container } = render(RoomPhotos, { b, photos });
	const imgs = container.querySelectorAll('[data-part="room-photos"] img');
	expect(imgs).toHaveLength(3);
	expect(imgs[1].getAttribute('alt')).toBe('View 2');
	expect(imgs[2].getAttribute('loading')).toBe('lazy');
});

test('a room with no photo shows nothing', () => {
	const b = createBooking(() => full.info, 'a1', { preview: false });
	expect(render(RoomPhotos, { b, photos: [] }).container.querySelector('[data-part="room-photos"]')).toBeNull();
});
