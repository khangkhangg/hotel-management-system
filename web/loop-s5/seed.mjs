import { as, day } from './api.mjs';
const c = await as('mai@hotel.com'); const t = c.today;
const pk = Object.fromEntries((await c.get('/api/meals/packages')).body.map((p) => [p.name, p.id]));
const st = (await c.get('/api/reservations')).body.filter((s) => s.status === 'checked_in').slice(0, 4);
const plan = [['Hotel breakfast', 'breakfast'], ['Lunch set', 'lunch'], ['Dinner set', 'dinner']];
for (const [i, s] of st.entries()) for (const [n, slot] of plan) {
	if (i === 3 && slot === 'lunch') continue;
	const r = await c.post(`/api/reservations/${s.id}/meals`, { packageId: pk[n], slot, dates: [day(t, 1), day(t, 2)], portions: 1 + (i % 2) });
	console.log(s.guestName, n, r.status, r.status > 299 ? JSON.stringify(r.body).slice(0, 150) : '');
}
