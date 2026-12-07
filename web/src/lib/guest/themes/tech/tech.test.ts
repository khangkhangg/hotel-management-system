import { readdirSync, readFileSync } from 'node:fs';
import { fireEvent, render } from '@testing-library/svelte';
import { describe, expect, test, vi } from 'vitest';
import { createBooking } from '../../booking.svelte.ts';
import { full } from '../fixtures.ts';
import Home from './Home.svelte';
import theme from './index.ts';

vi.mock('$app/state', () => ({ page: { params: { slug: 'a1' }, url: new URL('http://x/book/a1'), data: {} } }));

function draw(to = '2026-12-03') {
	const b = createBooking(() => full.info, 'a1', { preview: false });
	[b.from, b.to] = ['2026-12-02', to];
	[b.quotes, b.searched] = [full.quotes, true];
	return render(Home, { b }).container;
}
const shown = (el: Element) => [...el.querySelectorAll('[data-part="room"][data-shown] .stage h3')].map((h) => h.textContent);

describe('tech', () => {
	test('every room name and total is listed beside the stage', () => {
		const rows = [...draw().querySelectorAll('[data-part="room-list"] button')].map((r) => r.textContent);
		expect(rows).toHaveLength(2);
		expect(rows[0]).toContain('Deluxe');
		expect(rows[0]).toContain('$120.00');
		expect(rows[1]).toContain('Suite');
		expect(rows[1]).toContain('$300.00');
	});

	test('choosing a room changes the stage', async () => {
		const el = draw();
		expect(shown(el)).toEqual(['Deluxe']);
		await fireEvent.click(el.querySelectorAll('[data-part="room-list"] button')[1]);
		expect(shown(el)).toEqual(['Suite']);
	});

	test('the console is one capsule button with the dates and guests, and it opens the shared sheet', async () => {
		const el = draw();
		const console = el.querySelector('[data-part="console"]')!;
		expect(console.querySelectorAll('button')).toHaveLength(1);
		expect(el.querySelector('[data-sheet="stay"]')).toBeNull();
		await fireEvent.click(console.querySelector('button')!);
		expect(el.ownerDocument.querySelector('[data-sheet="stay"]')).not.toBeNull();
	});

	test('primary buttons are amber, and the hotel colour fills only the logo mark', () => {
		const folder = 'src/lib/guest/themes/tech';
		const css = readFileSync(`${folder}/theme.css`, 'utf8');
		expect(css).toMatch(/--color-action: #ffc46b;/);
		expect(css).toMatch(/--color-action-text: #17100a;/);
		expect(css).toMatch(/color-scheme: dark;/);
		expect(theme.themeColor).toBe('#070A12');
		const uses = readdirSync(folder)
			.filter((f) => /\.(svelte|css)$/.test(f))
			.flatMap((f) => [...readFileSync(`${folder}/${f}`, 'utf8').matchAll(/var\(--brand\)/g)].map(() => f));
		expect(uses).toEqual(['Mark.svelte']);
	});

	test('the header name wraps whole words and is never clamped to a few letters', () => {
		const css = readFileSync('src/lib/guest/themes/tech/Header.svelte', 'utf8');
		expect(css).not.toMatch(/line-clamp|overflow-wrap: anywhere/);
	});

	test('rooms that are not chosen stay in the page but are hidden and inert, so one panel is on screen', () => {
		const rooms = [...draw().querySelectorAll('[data-part="rooms"] > li')];
		expect(rooms.filter((li) => !li.hasAttribute('hidden'))).toHaveLength(1);
		for (const li of rooms.filter((l) => l.hasAttribute('hidden'))) expect((li as HTMLElement & { inert?: boolean }).inert || li.hasAttribute('inert')).toBeTruthy();
	});

	const src = (f: string) => readFileSync(`src/lib/guest/themes/tech/${f}`, 'utf8');

	test('a sold-out room chip says so in text and carries an icon', () => {
		const sold = { ...full, quotes: { ...full.quotes, p2: { ...full.quotes.p2, soldOut: true, free: 0 } } };
		const b = createBooking(() => sold.info, 'a1', { preview: false });
		[b.from, b.to] = ['2026-12-02', '2026-12-03'];
		b.quotes = sold.quotes;
		b.searched = true;
		const chip = render(Home, { b }).container.querySelector('[data-part="room-list"] bdi.sold')!;
		expect(chip.textContent).toContain('Sold out');
		expect(chip.closest('button')!.querySelector('svg')).not.toBeNull();
	});

	test('the room facts are 2 by 2 tiles in the panel', () => {
		expect(src('Room.svelte')).toMatch(/\.facts[\s\S]*?grid-template-columns:\s*repeat\(2/);
	});

	test('on desktop the list is 280 wide beside a 680 panel', () => {
		expect(src('Home.svelte')).toMatch(/minmax\(0, 280px\)[\s\S]*?minmax\(0, 680px\)/);
	});

	test('the confirmation is a logo chip, a condensed code and three tiles that are the buttons', () => {
		const css = src('theme.css');
		expect(css).toMatch(/\[data-part='confirmation'\][\s\S]*?\[data-part='code'\][\s\S]*?--tech-digits/);
		expect(css).toMatch(/\[data-part='confirmation'\] \.rest > \.row \.button[\s\S]*?border-radius:\s*20px/);
		expect(src('Mark.svelte')).toMatch(/\.hotel-chip[\s\S]*?--palette-text-inverse/);
	});

	test('every sticky bar turns static on a landscape phone', () => {
		expect(src('theme.css')).toMatch(/max-height:\s*500px[\s\S]*confirm-bar[\s\S]*position:\s*static/);
	});

	test('review fixes: a room chip grows with its sold-out text, accordion rows are tiles', () => {
		const home = readFileSync('src/lib/guest/themes/tech/Home.svelte', 'utf8');
		const css = readFileSync('src/lib/guest/themes/tech/theme.css', 'utf8');
		expect(home).not.toMatch(/max-block-size:\s*64px/);
		expect(css).toMatch(/details\.fold > summary[\s\S]*?min-block-size:\s*56px/);
		expect(css).toMatch(/\.page > :is\(button, a\)[\s\S]*?margin-inline:\s*20px/);
	});
});
