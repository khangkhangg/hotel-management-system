import { expect, test } from '@playwright/test';
import { personPage, tickPolicies } from './auto-helpers';
import { countActs, expectWithin, resetActs } from './budget';
import { expectCleanScreen } from './journey-checks';

// Ana books on her phone, so the guest journeys run at 390 wide.
test.use({ viewport: { width: 390, height: 844 } });

const day = (offset: number) => new Date(Date.now() + offset * 86400000).toISOString().slice(0, 10);

test('G1, G2 and G4: a guest books direct, then from the emailed link asks for other dates and writes to the hotel, and the desk sees both', async ({ page, browser, baseURL }) => {
	test.setTimeout(120_000);
	const tag = Date.now().toString(36).slice(-4);
	const name = `Journey Guest ${tag}`;
	const email = `journey.guest.${tag}@example.com`; // the hotel keeps one name per email address
	await page.goto('/book/main-hotel');
	await page.waitForLoadState('networkidle');
	await expect(page.getByRole('heading', { name: 'Main hotel', level: 1 })).toBeVisible();
	await page.getByRole('button', { name: /Change$/ }).click(); // on a phone the stay bar opens the fields
	await page.getByLabel('Arrival').fill(day(40));
	await page.getByLabel('Departure').fill(day(42));
	await countActs(page);
	await resetActs(page);

	// G1: dates, rooms, a room, the details, pay at the hotel, confirmed.
	await page.getByRole('button', { name: 'Show rooms' }).click();
	await page.getByRole('button', { name: 'Select room' }).first().click();
	await page.getByLabel('Full name').fill(name);
	await page.getByLabel('Email').fill(email);
	await page.getByRole('radio', { name: /Pay at the hotel/ }).check();
	await tickPolicies(page);
	await page.getByRole('button', { name: 'Confirm booking' }).click();
	await expect(page.getByRole('heading', { name: 'Your booking is confirmed' })).toBeVisible();
	await expectWithin(page, 6, 'G1');
	await expectCleanScreen(page, 'G1');
	const code = (await page.getByText('Booking code').locator('strong').textContent()) ?? '';

	// The link in the confirmation email opens the guest's own page.
	await page.goto('/book/main-hotel/manage');
	await page.getByLabel('Booking code').fill(code);
	await page.getByLabel('Email').fill(email);
	await page.getByRole('button', { name: 'Send me the link' }).click();
	await expect(page.getByText(/we have sent a link/)).toBeVisible();
	await page.goto(await (await page.request.get(`/api/test/last-link?email=${email}`)).text());
	await expect(page.getByText(code)).toBeVisible();

	// G4: ask the hotel something.
	await page.getByRole('button', { name: 'Messages', exact: true }).click();
	await page.getByLabel('Write a message').fill('Can we check in early, around noon?');
	await page.getByRole('button', { name: 'Send message' }).click();
	await expect(page.getByText('Can we check in early, around noon?')).toBeVisible();

	// G2: ask for other dates. The booking stays as it is until the hotel answers.
	await page.keyboard.press('Escape');
	await page.getByRole('button', { name: 'Change dates', exact: true }).click();
	await page.getByLabel('New arrival').fill(day(41));
	await page.getByLabel('New departure').fill(day(43));
	await page.getByRole('button', { name: 'Ask for these dates' }).click();
	await expect(page.getByText('Your request is sent. The hotel will answer by email.')).toBeVisible();
	await expectCleanScreen(page, 'G2 and G4');

	// The hotel side: the desk finds the guest's message and the date request in the Inbox.
	const desk = await personPage(browser, baseURL, 'lan@hotel.com', { width: 1280, height: 900 });
	try {
		await desk.page.goto('/inbox');
		const items = desk.page.getByRole('button', { name: new RegExp(name) });
		await expect(items).toHaveCount(2); // the message and the date request, both waiting
		await expect(items.filter({ hasText: 'Can we check in early' })).toHaveCount(1);
		await expect(items.filter({ hasText: 'New dates' })).toHaveCount(1);
	} finally {
		await desk.ctx.close();
	}
});
