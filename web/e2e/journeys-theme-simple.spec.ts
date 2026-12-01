import { test } from '@playwright/test';
import { bookAs, checkTheme } from './theme-checks';

test('simple passes the theme checks at every width and in 3 languages', async ({ page }) => {
	test.setTimeout(600_000);
	await checkTheme(page, 'simple');
});

test('a guest books Deluxe by bank transfer in simple', async ({ page }) => {
	await bookAs(page, 'simple');
});
