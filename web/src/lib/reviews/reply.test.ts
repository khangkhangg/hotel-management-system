import { expect, test } from 'vitest';
import { privateDetail } from './reply.ts';

test('a public reply may not name a room or a date, and says which words', () => {
	expect(privateDetail('Sorry about room 105')).toBe('room 105');
	expect(privateDetail('We saw you on 26 Nov')).toBe('26 Nov');
	expect(privateDetail('See you on 26/11')).toBe('26/11');
	expect(privateDetail('We are sorry and will do better')).toBe('');
});
