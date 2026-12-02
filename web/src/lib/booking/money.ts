import { numberFormat } from '#lib/format.ts';
const zeroDecimal = new Set(['VND', 'JPY', 'KRW', 'CLP', 'IDR']);

/** An amount in the currency's smallest unit, written for people: 20000 USD is $200.00. */
export function formatMoney(amount: number, currency: string): string {
	const digits = zeroDecimal.has(currency) ? 0 : 2;
	const value = digits === 0 ? amount : amount / 100;
	try {
		return numberFormat({ style: 'currency', currency, minimumFractionDigits: digits, maximumFractionDigits: digits }).format(value);
	} catch {
		return `${value.toFixed(digits)} ${currency}`;
	}
}

/** Typed text as an amount in the smallest unit, or null when it is not a plain positive amount. "1,500" is refused rather than read as 1.50. */
export function parseMoney(text: string, currency: string): number | null {
	const digits = zeroDecimal.has(currency) ? 0 : 2;
	let typed = text.trim();
	// Thousands groups are read only where they cannot be taken for decimals: any separator in a whole-unit currency, a comma before a point otherwise.
	if (digits === 0 ? /^\d{1,3}([.,]\d{3})+$/.test(typed) : /^\d{1,3}(,\d{3})+\.\d{1,2}$/.test(typed)) typed = typed.replace(digits === 0 ? /[.,]/g : /,/g, '');
	const match = new RegExp(`^(\\d+)(?:[.,](\\d{1,${digits || 1}}))?$`).exec(typed);
	if (!match || (digits === 0 && match[2] !== undefined)) return null;
	const whole = Number(match[1]);
	const fraction = digits === 0 ? 0 : Number((match[2] ?? '').padEnd(2, '0'));
	const amount = digits === 0 ? whole : whole * 100 + fraction;
	return amount > 0 ? amount : null;
}

/** An amount with thousands separators and no symbol, for a price field: 1500000 VND is "1,500,000". */
export function groupedAmount(amount: number, currency: string): string {
	const digits = zeroDecimal.has(currency) ? 0 : 2;
	return numberFormat({ minimumFractionDigits: digits, maximumFractionDigits: digits }).format(digits === 0 ? amount : amount / 100);
}

/** An amount in the smallest unit, written the way a person types it into a field: 24000 USD is 240.00. */
export function plainAmount(amount: number, currency: string): string {
	return zeroDecimal.has(currency) ? String(amount) : (amount / 100).toFixed(2);
}


/** The price of one meter unit. It is stored in thousandths of the smallest unit: 15000 USD is $0.15. */
export function formatUnitPrice(milli: number, currency: string): string {
	const digits = zeroDecimal.has(currency) ? 0 : 2;
	return numberFormat({ style: 'currency', currency, minimumFractionDigits: digits, maximumFractionDigits: digits + 3 }).format(milli / (1000 * 10 ** digits));
}

/** Typed text as a unit price, or null. A currency without decimals takes whole numbers, and "1,500" is refused. */
export function parseUnitPrice(text: string, currency: string): number | null {
	const whole = zeroDecimal.has(currency);
	const match = (whole ? /^\d{1,9}$/ : /^(?!\d+,\d{3}$)\d{1,9}(?:[.,]\d{1,5})?$/).exec(text.trim());
	const milli = match ? Math.round(Number(match[0].replace(',', '.')) * (whole ? 1000 : 100000)) : 0;
	return milli > 0 ? milli : null;
}
