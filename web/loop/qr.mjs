import { chromium, request } from '@playwright/test';
const web = 'http://127.0.0.1:5801';
const ctx = await request.newContext({ baseURL: web });
await ctx.get('/api/test/login?email=owner@hotel.com');
const props = await (await ctx.get('/api/properties')).json();
const r = await (await ctx.get('/api/room-qr', { headers: { 'X-Property-Id': props[0].id } })).json();
console.log(JSON.stringify(r).slice(0, 400));
