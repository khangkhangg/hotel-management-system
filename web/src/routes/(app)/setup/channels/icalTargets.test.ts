import { describe, expect, test } from 'vitest';
import { importBody, importTargets } from './icalTargets.ts';

const types = [
	{ roomTypeId: 'T1', name: 'Deluxe', rooms: [{ roomId: 'R1', number: '101' }, { roomId: 'R2', number: '102' }] },
	{ roomTypeId: 'T2', name: 'Suite', rooms: [{ roomId: 'R3', number: '201' }] }
];
const label = { any: (n: string) => `Any ${n}`, room: (num: string, n: string) => `Room ${num}, ${n}` };

describe('import targets', () => {
	test('a type with two rooms offers the type and each room', () => {
		expect(importTargets(types, label).map((o) => o.label)).toEqual(['Any Deluxe', 'Room 101, Deluxe', 'Room 102, Deluxe', 'Any Suite', 'Room 201, Suite']);
	});
	test('the body names a room or a type, never both', () => {
		expect(importBody('r:R2', 'Airbnb', 'https://x')).toEqual({ roomId: 'R2', name: 'Airbnb', url: 'https://x' });
		expect(importBody('t:T1', 'Airbnb', 'https://x')).toEqual({ roomTypeId: 'T1', name: 'Airbnb', url: 'https://x' });
	});
});
