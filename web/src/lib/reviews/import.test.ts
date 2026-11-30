import { expect, test } from 'vitest';
import { readBookingCsv } from './import.ts';

test('a Booking.com file is read by its column names, with quoted commas and new lines', () => {
	const text = 'Reservation number,Guest name,Review score,Positive,Negative\r\n123,"Lee, Anna",9.0,"Great, quiet\nroom",\n456,Bao,7,Clean,Noisy street\n';
	expect(readBookingCsv(text)).toEqual({
		rows: [
			{ reference: '123', name: 'Lee, Anna', score: 9, comment: 'Great, quiet\nroom' },
			{ reference: '456', name: 'Bao', score: 7, comment: 'Clean Noisy street' }
		],
		bad: 0
	});
});

test('a line without a booking number or a score from 1 to 10 is counted and left out', () => {
	const text = 'reference,name,score,comment\n,Ann,8,ok\n7,Bo,0,ok\n8,Cy,11,ok\n9,Di,10,fine\n';
	expect(readBookingCsv(text)).toEqual({ rows: [{ reference: '9', name: 'Di', score: 10, comment: 'fine' }], bad: 3 });
});

test('a file without a booking number column gives nothing to import', () => {
	expect(readBookingCsv('name,score\nAnn,9\n')).toEqual({ rows: [], bad: 0 });
});
