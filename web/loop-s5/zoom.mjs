import { chromium } from '@playwright/test';
const [, , route, role, w, x, y, cw, ch, out, sel] = process.argv;
const email = { owner: 'owner@hotel.com', manager: 'mai@hotel.com', front: 'daniel@hotel.com', kitchen: 'kitchen@hotel.com' }[role];
const b = await chromium.launch({ channel: 'msedge' });
const ctx = await b.newContext({ viewport: { width: +w, height: 900 }, deviceScaleFactor: 2 });
const page = await ctx.newPage(); await page.request.get(`http://127.0.0.1:5815/api/test/login?email=${email}`);
await page.goto('http://127.0.0.1:5815' + route); await page.waitForTimeout(2500);
if (sel) await page.locator(sel).first().hover();
await page.screenshot({ path: out, clip: { x: +x, y: +y, width: +cw, height: +ch } }); await b.close();
