import { expect, type Page } from '@playwright/test';

// A click budget counts clicks, taps and command keys, never typing.
// Call before the first goto; read with actsUsed after the journey.
const COMMAND_KEYS = ['/', 'Enter', 'Escape', 'Tab'];

export async function countActs(page: Page) {
	await page.addInitScript((keys) => {
		const w = window as unknown as { __acts: number };
		w.__acts = 0;
		addEventListener('click', (e) => {
			const label = (e.target as Element).closest?.('label');
			if (label?.control && label.control !== e.target) return; // the label passes the click on to its box
			if (e.isTrusted) w.__acts++;
		}, true);
		addEventListener('keydown', (e) => {
			const el = e.target as HTMLElement;
			const typing = /^(input|textarea)$/i.test(el.tagName) && e.key === '/';
			if (e.isTrusted && keys.includes(e.key) && !typing) w.__acts++;
		}, true);
	}, COMMAND_KEYS);
}

export const resetActs = (page: Page) => page.evaluate(() => ((window as unknown as { __acts: number }).__acts = 0));
export const actsUsed = (page: Page) => page.evaluate(() => (window as unknown as { __acts: number }).__acts);

export async function expectWithin(page: Page, budget: number, journey: string) {
	const used = await actsUsed(page);
	expect(used, `${journey} took ${used} actions, budget is ${budget}`).toBeLessThanOrEqual(budget);
}
