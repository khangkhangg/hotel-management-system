/** The adults and children of each room: every room gets an adult, the rest are shared in order. */
export function splitGuests(rooms: number, adults: number, children: number): { adults: number; children: number }[] | null {
	if (adults < rooms) return null;
	const share = (n: number, i: number) => Math.floor(n / rooms) + (i < n % rooms ? 1 : 0);
	return Array.from({ length: rooms }, (_, i) => ({ adults: share(adults, i), children: share(children, i) }));
}

// A rate that holds for the whole stay, with the price already including it.
export const vatIncluded = (total: number, percent: number): number => Math.round((total * percent) / (100 + percent));

/** VAT inside a stay's total, night by night. The total is shared equally over the nights (shortcut: the real nightly prices differ a little, replace it when the quote carries the price of each night). */
export function vatForStay(total: number, from: string, to: string, base: number, periods: { from: string; to: string; percent: number }[]): { amount: number; rates: number[] } {
	const nights: number[] = [];
	for (let d = new Date(from + 'T00:00:00Z'); d < new Date(to + 'T00:00:00Z'); d.setUTCDate(d.getUTCDate() + 1)) {
		const day = d.toISOString().slice(0, 10);
		nights.push(periods.find((p) => p.from <= day && day <= p.to)?.percent ?? base);
	}
	if (!nights.length) return { amount: 0, rates: [] };
	return { amount: nights.reduce((sum, r) => sum + vatIncluded(total / nights.length, r), 0), rates: [...new Set(nights)] };
}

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

type KeptStay = { from: string; to: string; adults: string; children: string; rooms: string };

// The search stays on this device only, since the public booking status shows no stay details.
export function keepStay(code: string, stay: KeptStay) {
	try {
		localStorage.setItem(`guest-stay-${code}`, JSON.stringify(stay));
	} catch {
		/* storage blocked: the dates are not shown later */
	}
}

export function keptStay(code: string): KeptStay | null {
	try {
		return JSON.parse(localStorage.getItem(`guest-stay-${code}`) ?? 'null');
	} catch {
		return null;
	}
}
