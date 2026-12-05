import { render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import RoomLine from './RoomLine.svelte';

vi.mock('#lib/api.ts', async (real) => ({ ...(await real<typeof import('#lib/api.ts')>()), api: { get: vi.fn(async () => ({ nights: 1, total: 1, currency: 'USD', available: true })) } }));

const types = [{ id: 't1', name: 'Deluxe' }] as never;
const plans = [
	{ id: 'flex', roomTypeId: 't1', name: 'Flexible' },
	{ id: 'month', roomTypeId: 't1', name: 'Monthly all-in', minNights: 28 }
] as never;
const line = () => ({ from: '', to: '', roomType: 't1', ratePlan: 'flex', adults: '2', children: '0', quote: null, error: '' });

test('a plan with a longer minimum stay is not offered for a 1-night stay', () => {
	render(RoomLine, { line: line(), number: 1, arrival: '2026-12-06', departure: '2026-12-07', types, plans });
	expect(screen.getByText('Flexible')).toBeTruthy();
	expect(screen.queryByText('Monthly all-in')).toBeNull();
});

test('the same plan is offered once the stay is long enough', () => {
	render(RoomLine, { line: line(), number: 1, arrival: '2026-12-06', departure: '2027-01-10', types, plans });
	expect(screen.getByRole('button', { name: 'Monthly all-in' })).toBeTruthy();
});
