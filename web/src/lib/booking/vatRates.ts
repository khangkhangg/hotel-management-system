/** The VAT of an invoice split by rate, lowest first. A line with no rate was issued before periods existed, so it has the invoice's. */
export function vatByRate(lines: { vat: number; vatPercent: number }[], invoiceRate: number): { percent: number; vat: number }[] {
	const sums = new Map<number, number>();
	for (const l of lines) {
		const p = l.vatPercent || invoiceRate;
		sums.set(p, (sums.get(p) ?? 0) + l.vat);
	}
	return [...sums].map(([percent, vat]) => ({ percent, vat })).sort((a, b) => a.percent - b.percent);
}
