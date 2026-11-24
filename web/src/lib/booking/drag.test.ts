import { expect, test } from 'vitest';
import { cellsToSpan, resizeEdge, shift } from './drag.ts';

const days = ['2026-11-24', '2026-11-25', '2026-11-26', '2026-11-27'];

test('dragging across cells books each night from the first cell to the last', () => {
	expect(cellsToSpan(days, 1, 2)).toEqual({ from: '2026-11-25', to: '2026-11-27' });
});

test('dragging backwards gives the same nights, and one cell is one night', () => {
	expect(cellsToSpan(days, 2, 1)).toEqual({ from: '2026-11-25', to: '2026-11-27' });
	expect(cellsToSpan(days, 3, 3)).toEqual({ from: '2026-11-27', to: '2026-11-28' });
});

test('moving shifts both dates and keeps the number of nights', () => {
	expect(shift({ from: '2026-11-25', to: '2026-11-27' }, 2)).toEqual({ from: '2026-11-27', to: '2026-11-29' });
	expect(shift({ from: '2026-11-25', to: '2026-11-27' }, -1)).toEqual({ from: '2026-11-24', to: '2026-11-26' });
});

test('resizing moves one edge and never leaves less than one night', () => {
	const s = { from: '2026-11-25', to: '2026-11-27' };
	expect(resizeEdge(s, 'end', 2)).toEqual({ from: '2026-11-25', to: '2026-11-29' });
	expect(resizeEdge(s, 'start', -1)).toEqual({ from: '2026-11-24', to: '2026-11-27' });
	expect(resizeEdge(s, 'end', -5)).toEqual({ from: '2026-11-25', to: '2026-11-26' });
	expect(resizeEdge(s, 'start', 5)).toEqual({ from: '2026-11-26', to: '2026-11-27' });
});
