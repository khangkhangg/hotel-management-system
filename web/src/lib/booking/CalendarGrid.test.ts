import { render, screen } from '@testing-library/svelte';
import { expect, test } from 'vitest';
import CalendarGrid from './CalendarGrid.svelte';
import type { Room } from './types.ts';

const room = (id: string, number: string, status: string) => ({ id, number, status, roomTypeId: 't', roomTypeName: 'Deluxe' }) as Room;
const props = (rooms: Room[]) => ({ days: ['2026-11-24'], rooms, stays: [], today: '2026-11-24', unread: [], onpick: () => {}, onday: () => {}, onbook: () => {}, onchange: () => {} });

test('a clean room shows no status word, a dirty room does', () => {
	render(CalendarGrid, props([room('a', '101', 'clean'), room('b', '102', 'dirty')]));
	expect(screen.queryByText('clean')).toBeNull();
	expect(screen.getByText('dirty')).toBeTruthy();
});
