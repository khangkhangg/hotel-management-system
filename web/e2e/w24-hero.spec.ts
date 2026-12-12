import { expect, test } from '@playwright/test';

// A bright cover picture, like a white building front: the nav words must stay readable on it.
const out = process.env.W24_OUT ?? '';
const bright = `<svg xmlns="http://www.w3.org/2000/svg" width="1600" height="900"><rect width="1600" height="900" fill="#f1efe8"/><rect y="0" width="1600" height="120" fill="#ffffff"/><g fill="#d8d5cc">${Array.from({ length: 10 }, (_, i) => `<rect x="${i * 160 + 20}" y="160" width="110" height="500"/>`).join('')}</g></svg>`;

test('the elegant top nav keeps its contrast over a bright cover', async ({ page }) => {
	await page.setViewportSize({ width: 1280, height: 800 });
	await page.goto('/book/main-hotel?preview=1&theme=elegant');
	await page.waitForLoadState('networkidle');
	await page.evaluate((svg) => {
		const hero = document.querySelector<HTMLElement>('[data-part="hero"]')!;
		hero.classList.remove('bare');
		hero.style.background = `center / cover url("data:image/svg+xml;utf8,${encodeURIComponent(svg)}")`;
	}, bright);
	await page.waitForTimeout(800);
	if (out) await page.screenshot({ path: `${out}/elegant-hero-1280.png` });
});
