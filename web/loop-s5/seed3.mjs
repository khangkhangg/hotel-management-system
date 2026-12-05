import { as } from './api.mjs';
const c = await as('mai@hotel.com');
const ing = (await c.get('/api/meals/ingredients')).body;
const i0 = ing[0]; console.log(Object.keys(i0).join(','));
for (const [n, len] of [['L60', 60], ['L1000', 1000]]) {
	const name = (n + ' ' + 'wordy-dish-name '.repeat(80)).slice(0, len).trim();
	const r = await c.post('/api/meals/dishes', { name, allergens: ['fish'], allergensRecorded: true, lines: [{ ingredientId: i0.id, quantity: 100 }] });
	console.log(n, r.status, JSON.stringify(r.body).slice(0, 120));
}
const o = await as('owner@hotel.com');
const ch = (await o.get('/api/sales-channels')).body;
const r = await o.post('/api/extras', { name: ('Extra with sixty chars name '.repeat(4)).slice(0, 100), kind: 'service', unit: 'each', price: 1234567, cost: 0, channelPrices: ch.map((x) => ({ channelId: x.id, price: null, notSold: false })) }); console.log(r.status);
