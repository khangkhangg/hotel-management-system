import AxeBuilder from '@axe-core/playwright';
import type { Browser, Page } from '@playwright/test';
import en from '../messages/en.json' with { type: 'json' };
import vi from '../messages/staff.vi.json' with { type: 'json' };
import { personPage } from './auto-helpers';
import { englishLeft, outsideScreen } from './journey-checks';

const English = en as Record<string, string>;
export const viWords = vi as Record<string, string>;

/** A name regexp for a button, label or heading: every Vietnamese text whose English text is `text`. */
export function v(text: string, exact = false): RegExp {
	const found = Object.keys(English).filter((k) => English[k] === text && viWords[k]).map((k) => viWords[k]);
	if (!found.length) throw new Error(`no Vietnamese text for "${text}"`);
	const any = [...new Set(found)].map((s) => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')).join('|');
	return new RegExp(exact ? `^(${any})$` : any);
}

/** A person's browser context with the staff app set to Vietnamese. */
export async function viPage(browser: Browser, baseURL: string | undefined, email: string, width = 1280) {
	const p = await personPage(browser, baseURL, email, { width, height: 900 });
	await p.ctx.addInitScript(() => localStorage.setItem('staffLocale', 'vi'));
	return p;
}

/** Message keys shown as text (staff.x.y, nav.today) and {placeholders} left unfilled, in text and in labels. */
export async function rawKeys(page: Page): Promise<string[]> {
	return page.evaluate((keys) => {
		const known = new Set(keys);
		const seen = new Set<string>();
		const scan = (s: string | null) => {
			for (const m of (s ?? '').matchAll(/[A-Za-z][A-Za-z0-9]*(?:\.[A-Za-z0-9_-]+)+/g)) if (known.has(m[0])) seen.add(m[0]);
			for (const m of (s ?? '').matchAll(/\{\w+\}/g)) seen.add(m[0]);
		};
		const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
		for (let n; (n = walker.nextNode()); ) if (n.parentElement && !n.parentElement.closest('script,style')) scan(n.nodeValue);
		for (const e of document.querySelectorAll('[aria-label],[placeholder],[title]'))
			for (const a of ['aria-label', 'placeholder', 'title']) scan(e.getAttribute(a));
		return [...seen];
	}, Object.keys(English));
}

/** Opens a staff screen in Vietnamese and returns what is wrong with it, as short lines. */
export async function viProblems(page: Page, path: string, who: string, width: number): Promise<string[]> {
	const tag = `${who} ${width}px ${path}`;
	const found: string[] = [];
	const onResponse = (r: { status(): number; url(): string }) => {
		if (r.status() >= 500) found.push(`${tag}: ${r.status()} from ${r.url()}`);
	};
	const onConsole = (m: { type(): string; text(): string }) => {
		if (m.type() === 'error' && !/403|404|Failed to load resource/.test(m.text())) found.push(`${tag}: console error ${m.text().slice(0, 120)}`);
	};
	const onError = (e: Error) => found.push(`${tag}: page error ${e.message.slice(0, 120)}`);
	page.on('response', onResponse);
	page.on('console', onConsole);
	page.on('pageerror', onError);
	try {
		await page.setViewportSize({ width, height: 900 });
		await page.goto(path);
		await page.waitForLoadState('networkidle');
		await page.evaluate(() => Promise.all(document.getAnimations().map((a) => a.finished.catch(() => undefined))));
		const lang = await page.evaluate(() => document.documentElement.lang);
		if (lang !== 'vi') found.push(`${tag}: html lang is "${lang}"`);
		const text = (await page.locator('body').innerText().catch(() => '')).trim();
		if (!text) found.push(`${tag}: blank page`);
		const keys = await rawKeys(page);
		if (keys.length) found.push(`${tag}: raw keys ${keys.slice(0, 5).join(', ')}`);
		// Flexible is the sample hotel's own rate plan name, and the calendar grid scrolls inside its own box.
		const left = (await englishLeft(page, English, viWords)).filter((w) => w !== 'Flexible' && w !== 'Family') /* Family is a room type screens.spec adds */;
		if (left.length) found.push(`${tag}: English left ${JSON.stringify(left.slice(0, 5))}`);
		const out = path === '/calendar' ? [] : await outsideScreen(page);
		if (out.length) found.push(`${tag}: outside the screen ${out.join(' | ')}`);
		const sideways = await page.evaluate(() => document.documentElement.scrollWidth > document.documentElement.clientWidth);
		if (sideways) found.push(`${tag}: scrolls sideways`);
		const axe = (await new AxeBuilder({ page }).analyze()).violations.map((x) => `${x.id}: ${x.nodes[0]?.html.slice(0, 80)}`);
		if (axe.length) found.push(`${tag}: axe ${axe.join(' | ')}`);
	} catch (e) {
		found.push(`${tag}: ${(e as Error).message.split('\n')[0].slice(0, 160)}`);
	} finally {
		page.off('response', onResponse);
		page.off('console', onConsole);
		page.off('pageerror', onError);
	}
	return found;
}
