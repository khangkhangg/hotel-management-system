import { test } from '@playwright/test';
import { bookAs, checkTheme } from './theme-checks';

test('retreat passes the theme checks at every width and in 3 languages', async ({ page }) => {
	test.setTimeout(600_000);
	await checkTheme(page, 'retreat');
});

test('a guest books Deluxe by bank transfer in retreat', async ({ page }) => {
	await bookAs(page, 'retreat');
});
