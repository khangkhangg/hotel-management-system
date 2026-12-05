import { expect, test } from 'vitest';
import { atRisk, planIdle, type Plan } from './plan.ts';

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

test('the plan is idle only when cleaners are on shift and nothing needs planning', () => {
	const none = { asOf: '08:00', applied: false, cleaners: 2, lanes: [], noCleaner: [], off: [], atLimit: [] } as Plan;
	expect(planIdle(none)).toBe(true);
	expect(planIdle({ ...none, cleaners: 0 })).toBe(false);
	expect(planIdle({ ...none, lanes: [{ id: 'a', name: 'A', minutes: 30, finishes: '09:00', rooms: [] }] })).toBe(false);
});
