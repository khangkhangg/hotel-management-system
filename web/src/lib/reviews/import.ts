export type ImportRow = { reference: string; score: number; name: string; comment: string };

/** Splits CSV text into rows of fields. A field in quotes may hold commas, new lines and doubled quotes. */
function parseCsv(text: string): string[][] {
	const rows: string[][] = [];
	let row: string[] = [];
	let field = '';
	let quoted = false;
	for (let i = 0; i < text.length; i++) {
		const c = text[i];
		if (quoted) {
			if (c === '"' && text[i + 1] === '"') (field += '"'), i++;
			else if (c === '"') quoted = false;
			else field += c;
		} else if (c === '"') quoted = true;
		else if (c === ',') (row.push(field), (field = ''));
		else if (c === '\n' || c === '\r') {
			if (c === '\r' && text[i + 1] === '\n') i++;
			row.push(field);
			field = '';
			rows.push(row);
			row = [];
		} else field += c;
	}
	if (field || row.length) rows.push([...row, field]);
	return rows.filter((r) => r.some((f) => f.trim()));
}

const column = (header: string[], names: string[]) => header.findIndex((h) => names.includes(h.trim().toLowerCase()));

/** Reads a Booking.com review file by its column names. Lines without a booking number or a score from 1 to 10 are counted in `bad`. */
export function readBookingCsv(text: string): { rows: ImportRow[]; bad: number } {
	const [header = [], ...lines] = parseCsv(text);
	const ref = column(header, ['reference', 'reservation number', 'booking number']);
	const name = column(header, ['name', 'guest name']);
	const score = column(header, ['score', 'review score']);
	const comment = column(header, ['comment', 'review']);
	const parts = ['positive', 'negative'].map((n) => column(header, [n])).filter((i) => i >= 0);
	if (ref < 0 || score < 0) return { rows: [], bad: 0 };
	const rows: ImportRow[] = [];
	let bad = 0;
	for (const l of lines) {
		const s = Number(l[score]);
		const reference = (l[ref] ?? '').trim();
		if (!reference || !(s >= 1 && s <= 10)) {
			bad++;
			continue;
		}
		const words = comment >= 0 ? (l[comment] ?? '') : parts.map((i) => (l[i] ?? '').trim()).filter(Boolean).join(' ');
		rows.push({ reference, name: name >= 0 ? (l[name] ?? '').trim() : '', score: Math.round(s), comment: words.trim() });
	}
	return { rows, bad };
}
