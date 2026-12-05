import { expect, test } from 'vitest';
import { atRisk, type Plan } from './plan.ts';

const room = (number: string, lateMinutes: number) => ({ roomId: 'id' + number, number, arrival: '12:00', readyBy: '12:30', lateMinutes });

test('rooms at risk are the late ones from every lane, latest first, with the cleaner', () => {
	const plan: Plan = {
		asOf: '11:05', applied: false, cleaners: 1, noCleaner: [], off: [], atLimit: [],
		lanes: [
			{ id: 'a', name: 'Tuan Le', minutes: 60, finishes: '13:00', rooms: [room('205', 2), room('203', 0)] },
			{ id: 'b', name: 'Hoa Dang', minutes: 30, finishes: '12:30', rooms: [room('112', 20)] }
		]
	};
	expect(atRisk(plan).map((r) => [r.number, r.cleaner])).toEqual([['112', 'Hoa Dang'], ['205', 'Tuan Le']]);
});
