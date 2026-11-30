import { describe, expect, it } from 'vitest';
import { returning } from './returning.ts';

describe('returning guest', () => {
	it('counts the stays that are over and names the last departure', () => {
		const stays = [
			{ status: 'checked_out', to: '2026-03-04' },
			{ status: 'checked_out', to: '2026-08-19' },
			{ status: 'confirmed', to: '2026-12-31' },
			{ status: 'cancelled', to: '2026-10-01' }
		];
		expect(returning(stays)).toEqual({ count: 2, last: '2026-08-19' });
	});

	it('is nothing for a guest with no finished stay', () => {
		expect(returning([{ status: 'confirmed', to: '2026-12-31' }])).toBeNull();
		expect(returning([])).toBeNull();
	});
});
