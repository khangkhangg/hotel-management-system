import { describe, expect, test } from 'vitest';
import { salesRows } from './sales.ts';

const days = ['2026-12-09', '2026-12-10', '2026-12-11', '2026-12-12', '2026-12-13'];
const rooms = [{ id: 'r', number: '101', floor: 1, status: 'clean', roomTypeId: 't', roomTypeName: 'Deluxe' }];

describe('salesRows', () => {
	test('a stop-sell run and a held group each become one bar on the shown nights', () => {
		const rows = salesRows(days, rooms, [{ roomTypeId: 't', from: '2026-12-11', to: '2026-12-13' }], [{ id: 'g', name: 'Pham wedding', from: '2026-12-10', to: '2026-12-12', rooms: 2, unlinked: 1, releaseOn: '2026-12-01' }]);
		expect(rows).toEqual([
			{ key: 'hold-g', kind: 'hold', name: 'Pham wedding', unlinked: 1, start: 1, span: 2 },
			{ key: 'stop-t-2026-12-11', kind: 'stop', name: 'Deluxe', unlinked: 0, start: 2, span: 2 }
		]);
	});
	test('runs outside the shown days are left out', () => {
		expect(salesRows(days, rooms, [{ roomTypeId: 't', from: '2027-01-01', to: '2027-01-03' }], [])).toEqual([]);
	});
});
