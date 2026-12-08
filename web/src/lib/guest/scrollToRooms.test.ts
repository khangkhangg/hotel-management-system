import { expect, test, vi } from 'vitest';
import { scrollToRooms } from './scrollToRooms.ts';

test('the page scrolls to the top of the rooms, under a sticky header', async () => {
	document.body.innerHTML = '<header style="position: sticky"></header><ul id="rooms"></ul>';
	document.querySelector('header')!.getBoundingClientRect = () => ({ height: 64 }) as DOMRect;
	document.getElementById('rooms')!.getBoundingClientRect = () => ({ top: 1000 }) as DOMRect;
	const to = vi.fn();
	window.scrollTo = to;
	await scrollToRooms();
	expect(to).toHaveBeenCalledWith({ top: 1000 + window.scrollY - 64 - 8 });
});
