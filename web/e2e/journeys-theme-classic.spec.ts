import { test } from '@playwright/test';
import { bookAs, checkTheme } from './theme-checks';

test('classic passes the theme checks at every width and in 3 languages', async ({ page }) => {
	test.setTimeout(600_000);
	await checkTheme(page, 'classic');
});

test('a guest books Deluxe by bank transfer in classic', async ({ page }) => {
	await bookAs(page, 'classic');
});
