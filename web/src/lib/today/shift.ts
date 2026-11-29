export type PlannedShift = { id: string; userId: string | null; day: string; start: number; end: number; team: string };

const hhmm = (m: number) => `${String(Math.floor(m / 60)).padStart(2, '0')}:${String(m % 60).padStart(2, '0')}`;

/** Where a housekeeper is in today's planned shift. Clocked in always wins over the clock. */
export function shiftState(mine: PlannedShift[], day: string, minute: number, clockedIn: boolean) {
	const s = mine.find((x) => x.day === day);
	if (!s) return { kind: 'off' as const };
	const at = { start: hhmm(s.start), end: hhmm(s.end) };
	if (clockedIn) return { kind: 'on' as const, ...at };
	if (minute < s.start) return { kind: 'before' as const, ...at };
	return { kind: (minute >= s.end ? 'over' : 'clockin') as 'over' | 'clockin', ...at };
}

/** Minutes since midnight on the hotel's own clock. */
export function minuteOfDay(now: Date, timeZone: string) {
	const [h, m] = new Intl.DateTimeFormat('en-GB', { timeZone, hour: '2-digit', minute: '2-digit', hourCycle: 'h23' }).format(now).split(':').map(Number);
	return h * 60 + m;
}
