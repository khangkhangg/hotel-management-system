import { as } from './api.mjs';
const c = await as('owner@hotel.com');
const ch = (await c.get('/api/sales-channels')).body;
for (const [name, kind, unit, price, cost] of [['Airport pickup', 'service', 'each', 450000, 200000], ['Spa massage', 'service', 'per_person', 380000, 0], ['Hoi An old town tour with a very long name that keeps going on and on', 'tour', 'per_person', 650000, 300000]]) {
	const r = await c.post('/api/extras', { name, kind, unit, price, cost, channelPrices: ch.map((x) => ({ channelId: x.id, price: null, notSold: false })) });
	console.log(name.slice(0, 20), r.status, r.status > 299 ? JSON.stringify(r.body).slice(0, 120) : '');
}
