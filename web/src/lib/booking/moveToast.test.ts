import { expect, test } from 'vitest';
import { movedText } from './moveToast.ts';

test('the toast for a moved stay names the guest, the room and the dates', () => {
	expect(movedText('Ana Reyes', '102', { from: '2026-12-10', to: '2026-12-12' }, ' Total $100.00, was $90.00.')).toBe('Ana Reyes: Room 102, Dec 10 to Dec 12. Total $100.00, was $90.00.');
	expect(movedText('Ana Reyes', '', { from: '2026-12-10', to: '2026-12-12' }, '')).toBe('Ana Reyes: Dec 10 to Dec 12.');
});
