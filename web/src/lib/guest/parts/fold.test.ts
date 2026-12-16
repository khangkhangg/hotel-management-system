import { readFileSync } from 'node:fs';
import { render } from '@testing-library/svelte';
import { afterEach, expect, test, vi } from 'vitest';
import { createBooking } from '../booking.svelte.ts';
import { full } from '../themes/fixtures.ts';
import StaySummary from './StaySummary.svelte';

vi.mock('$app/state', () => ({ page: { params: { slug: 'a1' }, url: new URL('http://x/book/a1') } }));

const summary = () => {
	const b = createBooking(() => full.info, 'a1', { preview: false });
	b.quotes = full.quotes;
	b.searched = true;
	b.chosen = { typeId: 'deluxe', planId: 'p1' };
	return render(StaySummary, { b }).container;
};

afterEach(() => vi.unstubAllGlobals());

test('on a phone the stay summary folds to one line with the room, the dates and the total', () => {
	vi.stubGlobal('matchMedia', (q: string) => ({ matches: true, media: q, addEventListener() {}, removeEventListener() {} }));
	const fold = summary().querySelector<HTMLDetailsElement>('details[data-part="fold"]')!;
	expect(fold.open).toBe(false);
	expect(fold.querySelector('summary')!.textContent).toMatch(/Deluxe.*Dec 2.*\$120\.00/);
	// A plain block, so the line wraps as text with its spaces instead of as flex boxes.
	expect(fold.querySelector('summary')!.classList.contains('folded')).toBe(true);
});

test('on a wide screen the summary stays open with no fold', () => {
	expect(summary().querySelector('details[data-part="fold"]')).toBeNull();
});

test("the room card's Price details fold draws the same arrow as the nights fold, open and shut", () => {
	const css = readFileSync('src/lib/guest/parts/parts.css', 'utf8');
	expect(css).toMatch(/details\.nights > summary::after/);
	expect(css).toMatch(/details\.nights\[open\] > summary::after/);
});
