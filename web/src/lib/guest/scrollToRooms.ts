import { tick } from 'svelte';

/** Scrolls to the top of the rooms list, under a sticky header, once the page has settled (a closing sheet gives the scroll back to the page). */
export async function scrollToRooms() {
	await tick();
	await new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done)));
	const list = document.getElementById('rooms');
	if (!list) return;
	const bar = document.querySelector('header');
	const sticky = bar && ['sticky', 'fixed'].includes(getComputedStyle(bar).position) ? bar.getBoundingClientRect().height : 0;
	window.scrollTo({ top: list.getBoundingClientRect().top + window.scrollY - sticky - 8 });
}
