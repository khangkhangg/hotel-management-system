import { chromium } from '@playwright/test';
const out = 'C:/Users/khang/AppData/Local/Temp/claude/063c9199d13b48d5/82418471-5a99-4b44-bb48-1e3e6993db43/scratchpad/sched-shots/';
const names = process.argv.slice(2);
const b = await chromium.launch({ channel: 'msedge' });
const p = await b.newPage({ viewport: { width: 1400, height: 1000 } });
for (const n of names) {
	await p.goto(`http://127.0.0.1:8761/${n}.dc.html`);
	await p.waitForTimeout(1500);
	await p.screenshot({ path: out + n + '.png', fullPage: true });
}
await b.close();
