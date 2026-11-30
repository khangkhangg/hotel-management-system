/** Bit 0 is Monday and bit 6 Sunday. No days and all seven days both mean no limit, stored as 0. */
export const maskOf = (days: boolean[]): number => {
	const mask = days.reduce((m, on, i) => (on ? m | (1 << i) : m), 0);
	return mask === 127 ? 0 : mask;
};

export const daysOf = (mask: number): boolean[] => Array.from({ length: 7 }, (_, i) => mask === 0 || (mask & (1 << i)) !== 0);

/** A money figure with its sign, so a gain and a loss read at a glance. */
export const signed = (n: number, format: (n: number) => string): string =>
	n > 0 ? `+${format(n)}` : n < 0 ? `−${format(-n)}` : format(0);

export const statusTone = (status: string): 'success' | 'info' | 'neutral' =>
	status === 'active' ? 'success' : status === 'scheduled' ? 'info' : 'neutral';
