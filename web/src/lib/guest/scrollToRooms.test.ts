import { expect, test } from 'vitest';
import { scrollToRooms } from './scrollToRooms.ts';

test('the page scrolls to the top of the rooms under a sticky header, and again when the rooms move', async () => {
	document.body.innerHTML = '<header style="position: sticky"></header><ul id="rooms"></ul>';
	document.querySelector('header')!.getBoundingClientRect = () => ({ height: 64 }) as DOMRect;
	let y = 0;
	let docTop = 1000;
	Object.defineProperty(window, 'scrollY', { get: () => y, configurable: true });
	document.getElementById('rooms')!.getBoundingClientRect = () => ({ top: docTop - y }) as DOMRect;
	window.scrollTo = ((o: ScrollToOptions) => {
		y = o.top!;
		docTop = 1400; // the room cards arrive and push the list down
	}) as typeof window.scrollTo;
	await scrollToRooms();
	expect(y).toBe(1400 - 64 - 8);
});
