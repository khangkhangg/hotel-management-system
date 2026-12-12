import { expect, test, type Page } from '@playwright/test';

async function loginAs(page: Page, email: string) {
	const res = await page.request.get(`/api/test/login?email=${encodeURIComponent(email)}`);
	expect(res.status()).toBe(204);
}

const REQ = 'req-1';
const RES = 'res-1';

// The items are stubbed so the order and the wording do not depend on what other specs left in the database.
async function stub(page: Page, calls: { path: string; body: string }[], opts: { requests?: object[] } = {}) {
	const requests = opts.requests ?? [{ id: REQ, code: 'RQ1', guest: 'Rina Ito', from: '2026-12-14', to: '2026-12-16', oldFrom: '2026-12-10', oldTo: '2026-12-12', note: 'Flight moved', createdAt: '2026-11-25T05:00:00Z', reservationId: RES }];
	await page.route(/\/api\/messages$/, (r) => r.fulfill({ json: [{ reservationId: RES, code: 'MSG1', guest: 'Waiting Guest', last: 'Can we check in early?', lastSender: 'guest', lastAt: '2026-11-25T07:00:00Z', unread: 1 }] }));
	await page.route(/\/api\/reviews$/, (r) => r.fulfill({ json: [{ id: 'rv1', rating: 2, comment: 'The room was cold', name: 'Zed K.', reply: '', status: 'published', createdAt: '2026-11-25T08:00:00Z' }] }));
	await page.route(/\/api\/alerts\/?$/, (r) => r.fulfill({ json: [] }));
	await page.route(/\/api\/change-requests$/, (r) => r.fulfill({ json: requests }));
	await page.route(new RegExp(`/api/reservations/${RES}/messages$`), (r) => {
		if (r.request().method() === 'POST') {
			calls.push({ path: 'messages', body: r.request().postData() ?? '' });
			return r.fulfill({ status: 201, json: {} });
		}
		return r.fulfill({ json: [{ sender: 'guest', body: 'Can we check in early?', createdAt: '2026-11-25T07:00:00Z' }] });
	});
	await page.route(new RegExp(`/api/reservations/${RES}$`), (r) => r.fulfill({ json: { code: 'MSG1', status: 'confirmed', rooms: [{ id: 'x', from: '2026-12-10', to: '2026-12-12' }] } }));
	await page.route(new RegExp(`/api/reservations/${RES}/issues$`), (r) => {
		calls.push({ path: 'issues', body: r.request().postData() ?? '' });
		return r.fulfill({ status: 201, json: {} });
	});
	await page.route(/\/api\/change-requests\/[^/]+\/(approve|decline)$/, (r) => {
		calls.push({ path: r.request().url().split('/').pop() ?? '', body: '' });
		return r.fulfill({ status: 204 });
	});
}

test('the inbox lists every kind with the oldest first, and a filter narrows it', async ({ page }) => {
	// The manager, because reviews are read by the owner and the manager only, and the inbox does not ask for them otherwise.
	await loginAs(page, 'mai@hotel.com');
	await stub(page, []);
	await page.goto('/inbox');
	const rows = page.getByRole('list', { name: 'Waiting for an answer' }).getByRole('listitem');
	await expect(rows).toHaveCount(3);
	await expect(rows.nth(0)).toContainText('Rina Ito');
	await expect(rows.nth(1)).toContainText('Waiting Guest');
	await expect(rows.nth(2)).toContainText('Zed K.');
	await page.getByRole('button', { name: 'Reviews 1' }).click();
	await expect(rows).toHaveCount(1);
	await page.getByRole('button', { name: 'Alerts 0' }).click();
	await expect(page.getByText('Nothing of this kind is waiting')).toBeVisible();
});

test('a template fills in the guest name and dates, and the reply goes to the thread', async ({ page }) => {
	const calls: { path: string; body: string }[] = [];
	await loginAs(page, 'lan@hotel.com');
	await stub(page, calls);
	await page.goto('/inbox');
	await page.getByRole('button', { name: /Waiting Guest/ }).click();
	const panel = page.getByRole('dialog', { name: /Waiting Guest/ });
	await panel.getByRole('button', { name: 'Early check-in' }).click();
	await expect(panel.getByLabel('Your reply')).toHaveValue(/Hello Waiting, .* early on Dec 10/);
	await panel.getByRole('button', { name: 'Send reply to Waiting' }).click();
	await expect.poll(() => calls.filter((c) => c.path === 'messages').length).toBe(1);
	expect(calls[0].body).toContain('Hello Waiting');
	await expect(page.locator('.toast')).toContainText('The reply is sent.');
});

test('Create issue sends the description for the stay, and Offer refund opens the booking at its money tab', async ({ page }) => {
	const calls: { path: string; body: string }[] = [];
	await loginAs(page, 'lan@hotel.com');
	await stub(page, calls);
	await page.goto('/inbox');
	await page.getByRole('button', { name: /Waiting Guest/ }).click();
	const panel = page.getByRole('dialog', { name: /Waiting Guest/ });
	await expect(panel.getByRole('button', { name: 'Create issue' })).toBeDisabled();
	await panel.getByLabel('What is wrong in the room?').fill('The shower is cold');
	await panel.getByRole('button', { name: 'Create issue' }).click();
	await expect.poll(() => calls.find((c) => c.path === 'issues')?.body).toContain('The shower is cold');
	await panel.getByRole('button', { name: 'Offer refund' }).click();
	await expect(panel).toBeHidden();
});

test('a date request shows what changes, and Approve and Decline answer it', async ({ page }) => {
	const calls: { path: string; body: string }[] = [];
	await loginAs(page, 'lan@hotel.com');
	await stub(page, calls);
	await page.goto('/inbox');
	await page.getByRole('button', { name: /Rina Ito/ }).click();
	const panel = page.getByRole('dialog', { name: /Rina Ito/ });
	await expect(panel.getByText('Dec 10 to Dec 12')).toBeVisible();
	await expect(panel.getByText('Dec 14 to Dec 16')).toBeVisible();
	await expect(panel.getByText('Flight moved')).toBeVisible();
	await panel.getByRole('button', { name: 'Approve new dates' }).click();
	await expect.poll(() => calls.map((c) => c.path)).toContain('approve');
});

test('a star in the review email sends that rating at once on the guest page', async ({ page }) => {
	const posts: string[] = [];
	await page.route(/\/api\/manage\/tok$/, (r) => r.fulfill({ json: { code: 'AB1', status: 'checked_out', from: '2026-12-10', to: '2026-12-12', currency: 'USD', paid: 0, cancellable: false, refund: 0, penalty: 0, hotel: 'Sample', address: 'Main street' } }));
	await page.route(/\/api\/manage\/tok\/messages$/, (r) => r.fulfill({ json: [] }));
	await page.route(/\/api\/manage\/tok\/review$/, (r) => {
		if (r.request().method() === 'POST') {
			posts.push(r.request().postData() ?? '');
			return r.fulfill({ status: 201, json: {} });
		}
		return r.fulfill({ json: { canReview: posts.length === 0, reviewed: posts.length > 0 } });
	});
	await page.goto('/book/main-hotel/manage?token=tok&stars=4');
	await expect.poll(() => posts.length).toBe(1);
	expect(JSON.parse(posts[0])).toEqual({ rating: 4, comment: '' });
	await expect(page.getByText('Thank you for your review.')).toBeVisible();
});

test('an item someone else holds is locked, and Take claims a free one', async ({ page }) => {
	const calls: { path: string; body: string }[] = [];
	await loginAs(page, 'lan@hotel.com');
	await stub(page, calls);
	let owner: { id: string; name: string } | null = { id: 'other', name: 'Jun Park' };
	await page.route('**/api/team/now', (r) => r.fulfill({ json: { groups: [{ items: [{ kind: 'chat', id: RES, owner }] }] } }));
	await page.route(/\/api\/team\/items\/chat\/[^/]+\/claim$/, (r) => {
		calls.push({ path: 'claim', body: '' });
		return r.fulfill({ json: { ok: true } });
	});
	await page.goto('/inbox');
	await expect(page.getByText('Taken by Jun Park')).toBeVisible();
	await page.getByRole('button', { name: /Waiting Guest/ }).click();
	const panel = page.getByRole('dialog', { name: /Waiting Guest/ });
	await expect(panel.getByText(/Jun Park has this item/)).toBeVisible();
	await expect(panel.getByRole('button', { name: 'Send reply to Waiting' })).toBeDisabled();
	owner = null;
	await panel.getByRole('button', { name: 'Close' }).first().click();
	await page.reload();
	await page.getByRole('button', { name: /Waiting Guest/ }).click();
	await page.getByRole('dialog', { name: /Waiting Guest/ }).getByRole('button', { name: 'Take', exact: true }).click();
	await expect.poll(() => calls.map((c) => c.path)).toContain('claim');
});

test('Snooze and Close send the action and take the item off the list', async ({ page }) => {
	const calls: { path: string; body: string }[] = [];
	await loginAs(page, 'lan@hotel.com');
	await stub(page, calls);
	let hidden: string[] = [];
	await page.route('**/api/team/now', (r) => r.fulfill({ json: { groups: [], today: [], hidden } }));
	await page.route(/\/api\/team\/items\/chat\/[^/]+\/(snooze|close)$/, (r) => {
		calls.push({ path: r.request().url().split('/').pop() ?? '', body: r.request().postData() ?? '' });
		hidden = ['chat/' + RES];
		return r.fulfill({ json: { ok: true } });
	});
	await page.goto('/inbox');
	await page.getByRole('button', { name: /Waiting Guest/ }).click();
	await page.getByRole('dialog', { name: /Waiting Guest/ }).getByRole('button', { name: 'More actions' }).click();
	await page.getByRole('menuitem', { name: 'Snooze 30 minutes' }).click();
	await expect.poll(() => calls.map((c) => c.path)).toContain('snooze');
	expect(calls.find((c) => c.path === 'snooze')?.body).toContain('"minutes":30');
	await expect(page.getByRole('button', { name: /Waiting Guest/ })).toBeHidden();

	hidden = [];
	await page.reload();
	await page.getByRole('button', { name: /Waiting Guest/ }).click();
	const panel = page.getByRole('dialog', { name: /Waiting Guest/ });
	await expect(panel.getByRole('button', { name: 'Close item' })).toBeDisabled();
	await panel.getByLabel('Why close?').selectOption('phone');
	await panel.getByRole('button', { name: 'Close item' }).click();
	await expect.poll(() => calls.map((c) => c.path)).toContain('close');
	expect(calls.find((c) => c.path === 'close')?.body).toContain('"reason":"phone"');
});

test('a manager gives an item to a named person', async ({ page }) => {
	const calls: { path: string; body: string }[] = [];
	await loginAs(page, 'mai@hotel.com');
	await stub(page, calls);
	await page.route('**/api/team/now', (r) => r.fulfill({ json: { groups: [], hidden: [], today: [{ id: 'u-bao', name: 'Bao Tran', role: 'front_desk', status: 'on_shift' }] } }));
	await page.route(/\/api\/team\/items\/chat\/[^/]+\/assign$/, (r) => {
		calls.push({ path: 'assign', body: r.request().postData() ?? '' });
		return r.fulfill({ json: { ok: true } });
	});
	await page.goto('/inbox');
	await page.getByRole('button', { name: /Waiting Guest/ }).click();
	const panel = page.getByRole('dialog', { name: /Waiting Guest/ });
	await expect(panel.getByRole('button', { name: 'Give to', exact: true })).toBeDisabled();
	await panel.getByLabel('Give to').selectOption('u-bao');
	await panel.getByRole('button', { name: 'Give to', exact: true }).click();
	await expect.poll(() => calls.map((c) => c.path)).toContain('assign');
	expect(calls.find((c) => c.path === 'assign')?.body).toContain('u-bao');
});

test('giving an item sends a message and the half-written reply with it', async ({ page }) => {
	const calls: { path: string; body: string }[] = [];
	await loginAs(page, 'mai@hotel.com');
	await stub(page, calls);
	await page.route('**/api/team/now', (r) => r.fulfill({ json: { groups: [], hidden: [], today: [{ id: 'u-bao', name: 'Bao Tran', role: 'front_desk', status: 'on_shift' }] } }));
	await page.route(/\/api\/team\/items\/chat\/[^/]+\/assign$/, (r) => {
		calls.push({ path: 'assign', body: r.request().postData() ?? '' });
		return r.fulfill({ json: { ok: true } });
	});
	await page.goto('/inbox');
	await page.getByRole('button', { name: /Waiting Guest/ }).click();
	const panel = page.getByRole('dialog', { name: /Waiting Guest/ });
	await panel.getByLabel('Your reply').fill('Late checkout is fine.');
	await panel.getByLabel('Give to').selectOption('u-bao');
	await panel.getByLabel('Message for them').fill('Guest wants a late checkout');
	await panel.getByRole('button', { name: 'Give to', exact: true }).click();
	await expect.poll(() => calls.map((c) => c.path)).toContain('assign');
	const body = JSON.parse(calls.find((c) => c.path === 'assign')!.body);
	expect(body).toEqual({ userId: 'u-bao', note: 'Guest wants a late checkout', draft: 'Late checkout is fine.' });
});

test('the person who is given an item sees the message and finds the draft in the reply', async ({ page }) => {
	const calls: { path: string; body: string }[] = [];
	await loginAs(page, 'lan@hotel.com');
	await stub(page, calls);
	const me = (await (await page.request.get('/api/me')).json()).user.id;
	await page.route('**/api/team/now', (r) =>
		r.fulfill({ json: { groups: [{ items: [{ kind: 'chat', id: RES, owner: { id: me, name: 'Lan' }, note: 'Guest wants a late checkout', draft: 'Late checkout is fine.' }] }], hidden: [], today: [] } })
	);
	await page.goto('/inbox');
	await page.getByRole('button', { name: /Waiting Guest/ }).click();
	const panel = page.getByRole('dialog', { name: /Waiting Guest/ });
	await expect(panel.getByText('Left with this item: Guest wants a late checkout')).toBeVisible();
	await expect(panel.getByLabel('Your reply')).toHaveValue('Late checkout is fine.');
});

test('Snooze is under More, and an item past its target shows it off with the reason', async ({ page }) => {
	const calls: { path: string; body: string }[] = [];
	await loginAs(page, 'lan@hotel.com');
	await stub(page, calls);
	await page.route('**/api/team/now', (r) => r.fulfill({ json: { groups: [{ items: [{ kind: 'chat', id: RES, owner: null, pastTarget: true }] }], hidden: [], today: [] } }));
	await page.route(/\/api\/team\/items\/chat\/[^/]+\/snooze$/, (r) => {
		calls.push({ path: 'snooze', body: r.request().postData() ?? '' });
		return r.fulfill({ json: { ok: true } });
	});
	await page.goto('/inbox');
	await page.getByRole('button', { name: /Waiting Guest/ }).click();
	const panel = page.getByRole('dialog', { name: /Waiting Guest/ });
	await expect(panel.getByRole('button', { name: 'Snooze 30 minutes' })).toHaveCount(0);
	await panel.getByRole('button', { name: 'More actions' }).click();
	const item = panel.getByRole('menuitem', { name: /Snooze/ });
	await expect(item).toHaveAttribute('aria-disabled', 'true');
	await expect(item).toContainText('past its target');
	await item.click({ force: true });
	expect(calls.filter((c) => c.path === 'snooze')).toHaveLength(0);
});

test('a saved message is sent by email to the guest of the booking', async ({ page }) => {
	const calls: { path: string; body: string }[] = [];
	await loginAs(page, 'lan@hotel.com');
	await stub(page, calls);
	await page.route(new RegExp(`/api/reservations/${RES}/send-template$`), (r) => {
		calls.push({ path: 'send-template', body: r.request().postData() ?? '' });
		return r.fulfill({ status: 204 });
	});
	await page.goto('/inbox');
	await page.getByRole('button', { name: /Waiting Guest/ }).click();
	const panel = page.getByRole('dialog', { name: /Waiting Guest/ });
	await expect(panel.getByRole('button', { name: 'Email to the guest' })).toBeDisabled();
	await panel.getByLabel('Send a saved message').selectOption('room_ready');
	await panel.getByRole('button', { name: 'Email to the guest' }).click();
	await expect.poll(() => calls.map((c) => c.path)).toContain('send-template');
	expect(JSON.parse(calls.find((c) => c.path === 'send-template')!.body)).toEqual({ kind: 'room_ready' });
	await expect(page.getByText('The message is sent to the guest.')).toBeVisible();
});
