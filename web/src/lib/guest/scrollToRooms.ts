import { tick } from 'svelte';

/** Scrolls to the top of the rooms list, under a sticky header, and keeps correcting until the page stops moving (rooms arrive late, a closing sheet gives the scroll back to the page). */
export async function scrollToRooms() {
	await tick();
	const until = performance.now() + 2000;
	let calm = 0;
	while (performance.now() < until && calm < 3) {
		await new Promise((done) => requestAnimationFrame(done));
		const list = document.querySelector('[data-refusal]') ?? document.getElementById('rooms'); // a refused search has no rooms to show
		if (!list) return;
		const bar = document.querySelector('header');
		const sticky = bar && ['sticky', 'fixed'].includes(getComputedStyle(bar).position) ? bar.getBoundingClientRect().height : 0;
		const top = Math.round(list.getBoundingClientRect().top + window.scrollY - sticky - 8);
		if (Math.abs(top - window.scrollY) > 1) {
			window.scrollTo({ top, behavior: 'instant' });
			calm = 0;
		} else calm++;
	}
}
