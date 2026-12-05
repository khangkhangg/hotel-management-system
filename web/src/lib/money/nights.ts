export type Night = { date: string; booked: number; pickup: number; pickupBefore: number; to?: string };

const quiet = (n: Night) => n.booked === 0 && n.pickup === 0 && n.pickupBefore === 0;

/** A run of two or more empty nights is one row, "Dec 10 to Dec 18", so a table of 14 nights does not repeat zeros. */
export function foldQuietNights(nights: Night[]): Night[] {
	const out: Night[] = [];
	let run: Night[] = [];
	const flush = () => {
		if (run.length === 1) out.push(run[0]);
		else if (run.length > 1) out.push({ ...run[0], to: run[run.length - 1].date });
		run = [];
	};
	for (const n of nights) {
		if (quiet(n)) run.push(n);
		else {
			flush();
			out.push(n);
		}
	}
	flush();
	return out;
}
