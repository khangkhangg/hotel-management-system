import { test } from '@playwright/test';
import { checkCheckin } from './checkin-checks';

test('tech passes the self check-in checks in English and Arabic at both tablet sizes', async ({ page }) => {
	test.setTimeout(900_000);
	await checkCheckin(page, 'tech');
});
