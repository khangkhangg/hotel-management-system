import { expect, test } from 'vitest';
import pt from '../../messages/staff.pt.json';
import vi from '../../messages/staff.vi.json';

test('a held deposit is "not room money" in Vietnamese, not "not yet collected"', () => {
	expect(vi['deposit.held']).toContain('không phải tiền phòng');
});

test('Portuguese calls rent aluguel everywhere', () => {
	expect(Object.values(pt).filter((v) => /\brendas?\b/i.test(v))).toEqual([]);
});

test('the Portuguese room picker and column say Quarto, not Número', () => {
	expect(pt['rooms.number']).toBe('Quarto');
});

test('the Vietnamese deposit note on statements says "not money taken"', () => {
	expect(vi['statements.depositsNote']).toContain('không phải tiền đã thu');
});
