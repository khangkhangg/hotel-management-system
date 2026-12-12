import { expect, test } from 'vitest';
import { applyLocale, loadLocale } from '#lib/i18n.ts';
import { engineText } from './engineText.ts';

test('the pricing engines English reads in the staff language', async () => {
	applyLocale('vi');
	await loadLocale('vi');
	const said = [
		'Occupancy is 2 percent, so the price goes down 10 percent.', 'Occupancy is 90 percent, so the price goes up 10 percent.',
		'The competitors you entered charge about 1,200,000 VND, so the price moves 30 percent of the way there.',
		'The ceiling you set is 2,000,000 VND, so the price stops there.', 'The floor you set is 900,000 VND, so the price stops there.',
		'Season', 'Recent bookings', 'Same weekday', 'Lead time', 'Rivals', 'Limit', 'Last-minute gap', 'Sold-out Saturdays',
		'5 in the last 7 days', 'usually 2', '3 of the last 4 Saturdays sold out', 'tonight', '1 day out', '3 days out', '6 of 12 rooms still free',
		'charge 1,200,000 VND', 'your rule adds 8 percent', 'wanted 900,000 VND',
		'Above ceiling 2,000,000 VND', 'Below floor 900,000 VND', 'No ceiling set', 'No floor or ceiling set', 'More than 15 percent in one night'
	].map(engineText);
	for (const text of said) expect(text).not.toMatch(/price|percent|room|booking|last|floor|ceiling|night|day|usually|wanted|charge|Season|Rivals|Limit|Saturday|\{/);
	expect(said[0]).toContain('10%');
	expect(engineText('Tet holiday')).toBe('Tet holiday');
	applyLocale('en');
});
