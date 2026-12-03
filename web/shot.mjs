import { chromium } from '@playwright/test';
const out = process.argv[2];
const roles = [['owner','Owner','Sees every number and every setting.'],['manager','Manager','Runs the day and approves what needs a second pair of eyes.'],['front_desk','Front desk','Checks guests in and out and takes payments.'],['revenue','Revenue','Sets prices and watches how the rooms sell.'],['housekeeping','Housekeeping','Cleans the rooms that are ready first.'],['kitchen','Kitchen','Cooks the meal orders for the day.']].map(([role,label,description])=>({role,label,description}));
const b = await chromium.launch({ channel: 'msedge' });
for (const [w,h] of [[1440,900],[1000,800],[744,1000],[390,844]]) {
  const p = await b.newPage({ viewport: { width: w, height: h } });
  await p.route('**/api/demo/roles', (r) => r.fulfill({ json: roles }));
  await p.goto('http://127.0.0.1:5751/sign-in'); await p.waitForSelector('h1');
  await p.screenshot({ path: `${out}/after-${w}.png`, fullPage: true });
  if (w === 1440 || w === 390) { await p.getByRole('button', { name: 'Try the demo' }).click(); await p.waitForTimeout(300); await p.screenshot({ path: `${out}/after-demo-${w}.png` }); }
  await p.close();
}
await b.close();
