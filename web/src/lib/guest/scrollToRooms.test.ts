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

test('a refusal is what gets scrolled to, not the rooms under it', async () => {
	document.body.innerHTML = '<p data-refusal>Up to 30 nights</p><ul id="rooms"></ul>';
	Object.defineProperty(window, 'scrollY', { get: () => 0, configurable: true });
	document.querySelector('p')!.getBoundingClientRect = () => ({ top: 300 }) as DOMRect;
	document.getElementById('rooms')!.getBoundingClientRect = () => ({ top: 900 }) as DOMRect;
	const tops: number[] = [];
	window.scrollTo = ((o: ScrollToOptions) => void tops.push(o.top!)) as typeof window.scrollTo;
	await scrollToRooms();
	expect(tops[0]).toBe(300 - 8);
});
