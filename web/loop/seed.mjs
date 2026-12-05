// Adds stays with meals so the kitchen screens have data. Safe to run once.
import { request } from '@playwright/test';
const ctx = await request.newContext({ baseURL: 'http://127.0.0.1:5805' });
const ok = async (r, what) => { if (!r.ok()) throw new Error(what + ' ' + r.status() + ' ' + (await r.text()).slice(0, 200)); return r.status() === 204 ? null : r.json(); };
await ok(await ctx.get('/api/test/login?email=owner@hotel.com'), 'login');
const props = await (await ctx.get('/api/properties')).json();
const hdr = { 'X-Property-Id': props[0].id, Accept: 'application/json' };
const call = async (m, p, data) => {
	const h = { ...hdr }; if (m !== 'GET') h['X-CSRF-Token'] = (await (await ctx.get('/api/csrf')).json()).token;
	return ctx.fetch(p, { method: m, headers: h, data });
};
const day = (o) => new Date(Date.now() + o * 86400000).toISOString().slice(0, 10);
const dishes = (await (await call('GET', '/api/meals/dishes')).json()).dishes;
const id = (n) => dishes.find((d) => d.name === n).id;
const have = (await (await call('GET', '/api/meals/packages')).json());
const mk = async (name, slot, price, parts) => (Array.isArray(have) ? have : have.packages ?? []).find((x) => x.name === name) ?? ok(await call('POST', '/api/meals/packages', { name, category: slot === 'dinner' ? 'dining' : slot, priceModel: 'order', price, active: true, mealSlot: slot, parts: parts.map((n) => ({ dishId: id(n), quantity: 1, day: 'chosen', priceShare: 100 / parts.length })) }), 'package ' + name);
const dinner = await mk('Dinner set', 'dinner', 200000, ['Grilled sea bass', 'Chicken rice']);
const brk = await mk('Breakfast set', 'breakfast', 100000, ['Eggs and bread', 'Pho bo']);
const types = await (await call('GET', '/api/room-types')).json();
const plans = await (await call('GET', '/api/rate-plans')).json();
const plan = plans.find((p) => p.roomTypeId === types[0].id && !/chain/i.test(p.name)) ?? plans[0];
const rooms = (await (await call('GET', '/api/rooms')).json()).filter((r) => r.roomTypeId === types[0].id);
let ri = 2;
async function stay(name, from, to) {
	const r = await ok(await call('POST', '/api/reservations', { guest: { name, email: name.toLowerCase().replace(/\W+/g, '.') + '@example.com', phone: '+84 90 000 0000' }, rooms: [{ roomTypeId: types[0].id, ratePlanId: plan.id, from, to, adults: 2, children: 0 }] }), 'stay');
	for (let i = ri; i < rooms.length; i++) { const a = await call('POST', `/api/reservations/${r.id}/assign`, { roomId: rooms[i].id }); if (a.status() === 204) { ri = i + 1; break; } }
	return r.id;
}
const s1 = await stay('Fay Loop' + Date.now() % 1000, day(0), day(4));
const s2 = await stay('Gus Loop' + Date.now() % 1000, day(0), day(2));
const out = {};
for (const [s, who] of [[s1, 'fay'], [s2, 'gus']]) {
	out[who] = s;
	await ok(await call('POST', `/api/reservations/${s}/meals`, { packageId: dinner.id, slot: 'dinner', dates: [day(1), day(2)], portions: 2 }), 'order dinner');
	await ok(await call('POST', `/api/reservations/${s}/meals`, { packageId: dinner.id, slot: 'dinner', dates: [day(0)], portions: 2, lateReason: 'Guests asked at the desk' }), 'late dinner');
	await ok(await call('POST', `/api/reservations/${s}/meals`, { packageId: brk.id, slot: 'breakfast', dates: [day(1), day(2)], portions: 2 }), 'order breakfast');
}
await ok(await call('PUT', `/api/reservations/${s1}/diet`, { people: [{ person: 1, status: 'allergens', allergens: ['fish'] }] }), 'diet');
console.log(JSON.stringify(out));
