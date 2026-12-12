import AxeBuilder from '@axe-core/playwright';
import { expect, type Page } from '@playwright/test';
import { addDays, api, book, hotelToday } from './auto-helpers';

/** The end of a journey: the screen has settled, does not scroll sideways, and axe finds nothing. */
export async function expectCleanScreen(page: Page, journey: string) {
	await page.waitForLoadState('networkidle');
	await page.evaluate(() => Promise.all(document.getAnimations().map((a) => a.finished.catch(() => undefined))));
	const sideways = await page.evaluate(() => document.documentElement.scrollWidth > document.documentElement.clientWidth);
	expect(sideways, `${journey} scrolls sideways`).toBe(false);
	const violations = (await new AxeBuilder({ page }).analyze()).violations.map((v) => `${v.id}: ${v.nodes[0]?.html}`);
	expect(violations, `${journey} axe`).toEqual([]);
}

/** A stay that starts today for the given guest: optionally in room number `roomIndex` of the first room type, paid, and checked in. */
export async function stayFromToday(page: Page, guest: string, nights: number, opts: { roomIndex?: number; checkIn?: boolean; paid?: boolean } = {}) {
	const today = await hotelToday(page);
	const id = await book(page, guest, today, addDays(today, nights));
	if (opts.roomIndex !== undefined) {
		const types = (await api<{ id: string }[]>(page, 'GET', '/api/room-types')).body;
		const rooms = (await api<{ id: string; roomTypeId: string }[]>(page, 'GET', '/api/rooms')).body.filter((r) => r.roomTypeId === types[0].id);
		// A room that a stay from an earlier run still holds is skipped, so the same server can run a spec twice.
		let assigned = false;
		for (let i = opts.roomIndex; i < rooms.length && !assigned; i++) {
			assigned = (await api(page, 'POST', `/api/reservations/${id}/assign`, { roomId: rooms[i].id })).status === 204;
		}
		expect(assigned, 'a free room for the stay').toBe(true);
	}
	if (opts.paid) {
		const folio = (await api<{ folioId: string; balance: number }>(page, 'GET', `/api/reservations/${id}/folio`)).body;
		expect((await api(page, 'POST', `/api/folios/${folio.folioId}/payments`, { method: 'cash', amount: folio.balance })).status).toBeLessThan(300);
	}
	if (opts.checkIn) expect((await api(page, 'POST', `/api/reservations/${id}/check-in`)).status).toBe(204);
	return id;
}

/** A paid stay whose whole payment the desk has asked to refund, which waits for a manager. Returns the reservation id. */
export async function refundWaiting(desk: Page, guest: string, roomIndex: number) {
	const id = await stayFromToday(desk, guest, 1, { roomIndex, paid: true });
	const folio = (await api<{ total: number; payments: { id: string; amount: number }[] }>(desk, 'GET', `/api/reservations/${id}/folio`)).body;
	const res = await api<{ status: string }>(desk, 'POST', `/api/payments/${folio.payments[0].id}/refunds`, { amount: folio.payments[0].amount, reason: 'Guest unhappy with the room' });
	expect(res.body.status, 'a refund this size waits for a manager').not.toBe('done');
	return id;
}

/** A room with a cleaning task today: a guest books, arrives and leaves the same day. Returns the room. */
export async function roomToClean(mgr: Page, guest: string, roomIndex: number) {
	const today = await hotelToday(mgr);
	const id = await book(mgr, guest, today, addDays(today, 1));
	const types = (await api<{ id: string }[]>(mgr, 'GET', '/api/room-types')).body;
	const rooms = (await api<{ id: string; number: string; roomTypeId: string }[]>(mgr, 'GET', '/api/rooms')).body.filter((r) => r.roomTypeId === types[0].id);
	// The first room from the end that no other stay holds tonight.
	let room = rooms[0];
	let assigned = false;
	for (let i = rooms.length - 2 - roomIndex; i >= 0 && !assigned; i--) {
		room = rooms[i];
		assigned = (await api(mgr, 'POST', `/api/reservations/${id}/assign`, { roomId: room.id })).status === 204;
	}
	expect(assigned, 'a free room for the stay').toBe(true);
	expect((await api(mgr, 'POST', `/api/reservations/${id}/check-in`)).status).toBe(204);
	expect((await api(mgr, 'POST', `/api/reservations/${id}/check-out`)).status).toBe(204);
	return room;
}

/** Words on the screen that are still English: text, labels, placeholders and titles that match an English message the chosen language has translated. */
export async function englishLeft(page: Page, en: Record<string, string>, words: Record<string, string>): Promise<string[]> {
	const left = new Set<string>();
	for (const [k, v] of Object.entries(en)) if (v.length > 3 && words[k] !== undefined && words[k] !== v && !v.includes('{') && k !== 'shell.languageName') left.add(v); // a language is named in itself
	return page.evaluate((list) => {
		const set = new Set(list);
		const seen: string[] = [];
		const add = (s: string | null | undefined) => { const x = (s ?? '').trim(); if (set.has(x)) seen.push(x); };
		const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
		for (let n; (n = walker.nextNode()); ) if (n.parentElement && n.parentElement.closest('script,style') === null) add(n.nodeValue);
		for (const e of document.querySelectorAll('[aria-label],[placeholder],[title]')) for (const a of ['aria-label', 'placeholder', 'title']) add(e.getAttribute(a));
		return [...new Set(seen)];
	}, [...left]);
}

/** Text that runs outside the screen on its start or end side, with the element named. Works in both directions. */
export async function outsideScreen(page: Page): Promise<string[]> {
	return page.evaluate(() => {
		const w = document.documentElement.clientWidth;
		// nobody sees these outside the screen: a phone table's hidden header row, and the tab row that scrolls in its own box
		const clippedAway = (e: HTMLElement) => !!e.closest('.screens') || (!!e.closest('thead') && getComputedStyle(e.closest('thead')!).clipPath !== 'none');
		return [...document.querySelectorAll<HTMLElement>('body *')]
			.filter((e) => e.offsetParent && e.getBoundingClientRect().width > 0 && (e.getBoundingClientRect().right > w + 1 || e.getBoundingClientRect().left < -1) && !e.closest('[aria-hidden="true"]') && !clippedAway(e))
			.slice(0, 5)
			.map((e) => `${e.tagName} ${e.className} ${(e.textContent ?? '').trim().slice(0, 30)}`);
	});
}
