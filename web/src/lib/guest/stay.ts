/** The adults and children of each room: every room gets an adult, the rest are shared in order. */
export function splitGuests(rooms: number, adults: number, children: number): { adults: number; children: number }[] | null {
	if (adults < rooms) return null;
	const share = (n: number, i: number) => Math.floor(n / rooms) + (i < n % rooms ? 1 : 0);
	return Array.from({ length: rooms }, (_, i) => ({ adults: share(adults, i), children: share(children, i) }));
}

// shortcut: one rate for the whole stay and prices that already include it; a rate per date (Tet) needs the quote to carry it
export const vatIncluded = (total: number, percent: number): number => Math.round((total * percent) / (100 + percent));

/** The bank text the hotel wrote, one row per line, so each value can be copied alone. */
export function bankFields(text: string): { label?: string; value: string }[] {
	return text
		.split('\n')
		.map((l) => l.trim())
		.filter(Boolean)
		.map((l) => {
			const i = l.indexOf(':');
			return i > 0 && i < l.length - 1 ? { label: l.slice(0, i).trim(), value: l.slice(i + 1).trim() } : { value: l };
		});
}
