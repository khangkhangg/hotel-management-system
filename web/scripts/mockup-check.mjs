// Loads every mockup page, reports overflow and broken links, saves screenshots. Dev tool, not product code.
import { chromium } from '@playwright/test';
import fs from 'node:fs';
import path from 'node:path';

const root = 'C:/Projects/Hotel PMS/docs/mockups';
const out = process.argv[2];
const folders = process.argv.slice(3);
fs.mkdirSync(out, { recursive: true });
const browser = await chromium.launch({ channel: 'msedge' });
const results = [];
for (const folder of folders) {
	const files = fs.readdirSync(path.join(root, folder)).filter((f) => f.endsWith('.html'));
	for (const f of files) {
		const phone = ['housekeeping'].includes(folder) || /phone|review|checkin-online|manage|offline/.test(f);
		const page = await browser.newPage({ viewport: { width: phone ? 600 : 1280, height: 900 } });
		const bad = [];
		page.on('response', (r) => r.status() >= 400 && bad.push(`${r.status()} ${r.url().replace('http://127.0.0.1:4180', '')}`));
		await page.goto(`http://127.0.0.1:4180/${folder}/${f}`, { waitUntil: 'load' });
		const info = await page.evaluate(() => {
			const de = document.documentElement;
			const links = [...document.querySelectorAll('a[href]')].map((a) => a.getAttribute('href')).filter((h) => h && !h.startsWith('#') && !h.startsWith('http'));
			return { over: de.scrollWidth - de.clientWidth, links, title: document.title };
		});
		const dead = [];
		for (const l of info.links) {
			const target = path.join(root, folder, l.split('#')[0]);
			if (!fs.existsSync(target)) dead.push(l);
		}
		await page.screenshot({ path: path.join(out, `${folder}-${f.replace('.html', '')}.png`), fullPage: true });
		results.push({ page: `${folder}/${f}`, over: info.over, dead, bad });
		await page.close();
	}
}
await browser.close();
for (const r of results) if (r.over > 0 || r.dead.length || r.bad.length) console.log(JSON.stringify(r));
console.log(`checked ${results.length} pages`);
