import { request } from '@playwright/test';
const W = 'http://127.0.0.1:5815';
export async function as(email) {
	const c = await request.newContext({ baseURL: W }); await c.get(`/api/test/login?email=${email}`);
	const props = await (await c.get('/api/properties')).json(); const csrf = (await (await c.get('/api/csrf')).json()).token;
	const h = { 'X-Property-Id': props[0].id, 'X-CSRF-Token': csrf, Accept: 'application/json' };
	const call = async (method, path, body) => { const r = await c.fetch(path, { method, headers: h, data: body }); const t = await r.text(); let b = t; try { b = JSON.parse(t); } catch {} return { status: r.status(), body: b }; };
	return { today: props[0].today, call, get: (p) => call('GET', p), post: (p, b) => call('POST', p, b), put: (p, b) => call('PUT', p, b) };
}
export const day = (d, n) => new Date(Date.parse(d) + n * 86400000).toISOString().slice(0, 10);
