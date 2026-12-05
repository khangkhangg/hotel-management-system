import { expect, test } from 'vitest';
import { tooManyGuests } from './capacity.ts';

const types = [{ id: 't1', name: 'Deluxe', maxGuests: 3 }];

test('a line with more guests than the room sleeps names the room and its limit', () => {
	expect(tooManyGuests({ roomType: 't1', adults: '2', children: '2' }, types)).toEqual({ name: 'Deluxe', max: 3 });
});

test('a line inside the limit, or of an unknown room type, is fine', () => {
	expect(tooManyGuests({ roomType: 't1', adults: '2', children: '1' }, types)).toBeNull();
	expect(tooManyGuests({ roomType: 'x', adults: '9', children: '0' }, types)).toBeNull();
});
