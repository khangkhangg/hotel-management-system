import { as } from './api.mjs';
const c = await as('mai@hotel.com'); const t = c.today;
const pk = Object.fromEntries((await c.get('/api/meals/packages')).body.map((p) => [p.name, p.id]));
const st = (await c.get('/api/reservations')).body.filter((s) => s.status === 'checked_in').slice(0, 4);
for (const [i, s] of st.entries()) { const r = await c.post(`/api/reservations/${s.id}/meals`, { packageId: pk['Dinner set'], slot: 'dinner', dates: [t], portions: 1 + (i % 2) }); console.log(r.status, JSON.stringify(r.body).slice(0, 100)); }
