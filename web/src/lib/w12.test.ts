// Rounds 4 and 5 leftovers: one test per finding that has logic.
import { readFileSync } from 'node:fs';
import { fireEvent, render, screen } from '@testing-library/svelte';
import { createRawSnippet } from 'svelte';
import { expect, test, vi } from 'vitest';
import { createBooking } from './guest/booking.svelte.ts';
import { full } from './guest/themes/fixtures.ts';
import { themes } from './guest/themes/index.ts';
import { weekDay } from './schedule.ts';
import { collapseTasks, type Item } from './team/team.ts';
import { doneBy, type Task } from './today/manager.ts';
import { toasts } from './ui/toast.svelte.ts';
import Button from './ui/Button.svelte';

vi.mock('$app/state', () => ({ page: { params: { slug: 'a1' }, url: new URL('http://x/book/a1'), data: {} } }));

const css = (p: string) => readFileSync(`src/lib/${p}`, 'utf8');
const booking = (info = full.info) => {
	const b = createBooking(() => info, 'a1', { preview: false });
	[b.from, b.to] = ['2026-12-02', '2026-12-04'];
	b.quotes = full.quotes;
	b.searched = true;
	return b;
};
const home = (name: keyof typeof themes, info = full.info) => render(themes[name]!.Home, { b: booking(info) }).container;

test('schedule days read like every other screen', () => {
	expect(weekDay('2026-12-09')).toBe('Wed, Dec 9');
});

const item = (id: string, over: Partial<Item> = {}) => ({ id, kind: 'housekeeping_task', subject: id, owner: null, suggested: null, pastTarget: true, waitingMinutes: 1, ...over }) as Item;

test('three or more alike cleaning tasks become one row, others stay', () => {
	const rows = collapseTasks([item('101'), item('x', { kind: 'alert' }), item('102'), item('103'), item('104', { pastTarget: false })]);
	expect(rows.map((r) => [r.id, r.same?.length ?? 0])).toEqual([['101', 3], ['x', 0], ['104', 0]]);
	expect(collapseTasks([item('101'), item('102')])).toHaveLength(2);
});

test('the same item twice shows once, and three identical imported-guest alerts become one row', () => {
	const alert = (id: string, subject: string, text = 'Imported guest arrives today') => item(id, { kind: 'alert', subject, text, pastTarget: false });
	expect(collapseTasks([alert('a', 'r1'), alert('a', 'r1')])).toHaveLength(1);
	const rows = collapseTasks([alert('a', 'r1'), alert('b', 'r2'), alert('c', 'r3'), alert('d', 'r4', 'Other')]);
	expect(rows.map((r) => [r.id, r.same?.length ?? 0])).toEqual([['a', 3], ['d', 0]]);
});

test('rooms a housekeeper has finished are counted', () => {
	const task = (status: string, assignedTo: string) => ({ status, assignedTo }) as Task;
	expect(doneBy([task('done', 'u1'), task('done', 'u2'), task('todo', 'u1')], 'u1')).toBe(1);
});

test('the same message without an undo shows once', () => {
	toasts.clear();
	toasts.show('Refund approved.');
	toasts.show('Refund approved.');
	expect(toasts.items).toHaveLength(1);
	toasts.clear();
});

test('a busy button says so and cannot be pressed', () => {
	render(Button, { busy: true, children: createRawSnippet(() => ({ render: () => '<span>Create</span>' })) });
	expect(screen.getByRole('button')).toBeDisabled();
	expect(screen.getByRole('button')).toHaveAttribute('aria-busy', 'true');
});

test.each(['modern', 'tech'] as const)('%s: the h1 is the hotel name and the tagline is not in it', (name) => {
	const h1 = home(name).querySelectorAll('h1');
	expect(h1).toHaveLength(1);
	expect(h1[0].textContent!.trim()).toBe(full.info.name);
});

test.each(Object.keys(themes) as (keyof typeof themes)[])('%s shows the machine note and the seller price', (name) => {
	const b = booking({ ...full.info, sellerName: 'E2E Tours' });
	b.note = (field) => `machine ${field}`;
	Object.defineProperty(b, 'seller', { get: () => 's1' });
	const { container } = render(themes[name]!.Home, { b });
	expect(container.textContent).toContain('machine ');
	expect(container.textContent).toContain('E2E Tours');
});

test('tech: the hotel text has a read more button', async () => {
	const el = home('tech');
	const more = [...el.querySelectorAll('button')].find((x) => x.textContent!.trim() === 'See more')!;
	await fireEvent.click(more);
	expect(el.querySelector('.words.all')).not.toBeNull();
});

test('busy: the hidden amenities chip says what it opens', () => {
	const el = home('busy', { ...full.info, site: { ...full.info.site, amenities: ['wifi', 'pool', 'parking', 'breakfast', 'gym', 'spa', 'bar', 'restaurant', 'lift', 'laundry'] } });
	expect(el.querySelector('.more-chips')!.textContent).toBe('See more (+2)');
});

test('theme and panel styles', () => {
	expect(css('guest/themes/retreat/Home.svelte')).not.toContain('mask');
	expect(css('guest/parts/about/Times.svelte')).not.toContain('text-align: center');
	expect(css('guest/themes/tech/Home.svelte')).not.toMatch(/nav button \{[^}]*flex-direction: column/);
	expect(css('guest/themes/busy/theme.css')).toMatch(/\.buy \.button \{[^}]*inline-size: 144px/);
	expect(css('guest/themes/busy/Home.svelte')).toMatch(/\.contents \.count \{\s*display: none/);
	expect(css('guest/themes/modern/theme.css')).toMatch(/\[data-part='summary'\] \{[^}]*background: var\(--modern-navy\)/);
	expect(css('ui/Segmented.svelte')).toContain('(pointer: coarse)');
	expect(css('booking/Thread.svelte')).not.toContain('type="checkbox"');
});

test('a team alert row is worded from its facts, and keeps the server sentence without them', async () => {
	const { sentence } = await import('./team/team.ts');
	expect(sentence(item('a', { kind: 'alert', text: 'SERVER', checkKind: 'unassigned_arrival', facts: { guest: 'Cy Dao' } }))).toBe('Cy Dao arrives today and has no room number.');
	expect(sentence(item('a', { kind: 'alert', text: 'SERVER' }))).toBe('SERVER');
});
