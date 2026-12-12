import { expect, test } from 'vitest';
import vi_ from '../../messages/staff.vi.json';

test('Vietnamese staff screens use one word for a channel manager', () => {
	expect(Object.entries(vi_).filter(([, v]) => /channel manager/i.test(String(v))).map(([k]) => k)).toEqual([]);
});

// the month value already reads "Tháng 12"
test('Vietnamese does not say month twice', () => {
	expect(Object.values(vi_).filter((v) => /tháng \{month\}/i.test(String(v)))).toEqual([]);
});
