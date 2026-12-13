// Times and days are read in the hotel's zone, never the browser's: staff may work from a device set elsewhere.
import { readdirSync, readFileSync } from 'node:fs';
import { render, screen } from '@testing-library/svelte';
import { expect, test } from 'vitest';
import WorkingToday from './today/WorkingToday.svelte';
import { session } from './session.svelte.ts';

// Sign-in and sign-up have no hotel yet, so the browser's zone is the right one there.
const exempt = /\(auth\)/;
const browserZone = /toLocaleTimeString|toDateString\(\)|timeStyle: 'short' (?!.*timeZone)|hour: 'numeric', minute: '2-digit' \}\)|iso\(new Date\((Date\.now|\))/;

test('no screen writes a time or picks today by the browser zone', () => {
	const files = readdirSync('src', { recursive: true, encoding: 'utf8' }).filter((f) => f.endsWith('.svelte'));
	const bad = files.filter((f) => !exempt.test(f)).flatMap((f) => readFileSync(`src/${f}`, 'utf8').split('\n').filter((l) => browserZone.test(l) && !l.includes('${r.date}T')).map((l) => `${f}: ${l.trim()}`));
	expect(bad).toEqual([]);
});

test('a shift start is written in the hotel zone', () => {
	session.properties = [{ id: 'p', name: 'H', currency: 'USD', today: '2020-03-05', timeZone: 'Asia/Tokyo' }];
	session.activeProperty = 'p';
	render(WorkingToday, { now: { today: [{ id: 'm1', name: 'Lan', role: 'front_desk', status: 'starts', at: '2020-03-05T00:30:00Z' }], off: [], office: [] } as never });
	expect(screen.getByText(/09:30/)).toBeTruthy();
});
