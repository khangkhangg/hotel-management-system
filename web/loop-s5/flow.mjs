// usage: node flow.mjs <name> <role> <width> ; steps are in steps/<name>.mjs exporting async (page, shot)
import { chromium } from '@playwright/test';
import fs from 'node:fs';
const [, , name, role, w = '390'] = process.argv;
const email = { owner: 'owner@hotel.com', manager: 'mai@hotel.com', front: 'daniel@hotel.com', kitchen: 'kitchen@hotel.com' }[role];
const steps = (await import(`./steps/${name}.mjs`)).default;
const b = await chromium.launch({ channel: 'msedge' });
const ctx = await b.newContext({ viewport: { width: +w, height: 900 }, locale: process.env.LOC || 'en' });
const page = await ctx.newPage();
await page.request.get(`http://127.0.0.1:5815/api/test/login?email=${email}`);
const dir = `../docs/screenshots/loop/${name.split('-')[0] === 'extras' ? 'extras' : name.split('-')[0] === 'meals' ? 'meals' : name}`; fs.mkdirSync(dir, { recursive: true });
const shot = async (s, full = false) => { await page.waitForTimeout(600); await page.screenshot({ path: `${dir}/${role}-${name}-${s}-${w}.png`, fullPage: full }); console.log('shot', s); };
page.on('pageerror', (e) => console.log('PAGEERROR', e.message));
page.on('console', (m) => m.type() === 'error' && console.log('CONSOLE', m.text().slice(0, 150)));
try { await steps(page, shot, +w); } catch (e) { console.log('FAIL', e.message.split('\n')[0]); await shot('fail'); }
await b.close();
